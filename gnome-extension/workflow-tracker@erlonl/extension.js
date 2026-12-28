// Workflow Tracker: appends one JSON line per focus change to
// ~/.local/share/workflow-tracker/focus/focus.jsonl, in the format read by
// parseFocus in internal/sync/sync.go:
//   {"time":"<RFC3339 UTC>","kind":"start|focus|heartbeat|stop","app_id":"<id>"|null}
// Only application IDs are read, never window titles. GNOME disables
// extensions on the lock screen, so locked time shows up as a stop/start gap.

import GLib from 'gi://GLib';
import Gio from 'gi://Gio';
import Shell from 'gi://Shell';
import St from 'gi://St';

import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';

Gio._promisify(Gio.File.prototype, 'append_to_async');
Gio._promisify(Gio.OutputStream.prototype, 'write_bytes_async');
Gio._promisify(Gio.OutputStream.prototype, 'close_async');

const HEARTBEAT_SECONDS = 300;
const ICON_OK = 'media-record-symbolic';
const ICON_FAILED = 'dialog-warning-symbolic';
const COLOR_SYNCING = '#3584e4'; // blue while a sync runs
const COLOR_REPORT = '#33d17a'; // green while there is an unseen analysis
const COLOR_ANALYZING = '#ff7800'; // amber while an analysis runs
const SYNC_STALE_SECONDS = 600; // ignore a leftover "syncing" marker after this
const POLL_SECONDS = 60;

// Module-level so that writes from one enable/disable cycle (including the
// final stop line) stay ordered before the next cycle's start line.
let writeQueue = Promise.resolve();

async function appendLine(file, line) {
    const stream = await file.append_to_async(
        Gio.FileCreateFlags.PRIVATE, GLib.PRIORITY_DEFAULT, null);
    try {
        let bytes = new TextEncoder().encode(line);
        while (bytes.length > 0) {
            const n = await stream.write_bytes_async(
                new GLib.Bytes(bytes), GLib.PRIORITY_DEFAULT, null);
            bytes = bytes.subarray(n);
        }
    } finally {
        await stream.close_async(GLib.PRIORITY_DEFAULT, null);
    }
}

// Queues one line; onResult(ok) is called after the write, if given.
function enqueue(file, kind, appId, onResult) {
    const line = `${JSON.stringify({
        time: new Date().toISOString(),
        kind,
        app_id: appId,
    })}\n`;
    writeQueue = writeQueue
        .then(() => appendLine(file, line))
        .then(() => onResult?.(true), e => {
            console.warn(`workflow-tracker: write failed: ${e.message}`);
            onResult?.(false);
        });
}

function dataPath(...parts) {
    return GLib.build_filenamev([GLib.get_user_data_dir(), 'workflow-tracker', ...parts]);
}

function isSyncing() {
    try {
        const info = Gio.File.new_for_path(dataPath('syncing'))
            .query_info('time::modified', Gio.FileQueryInfoFlags.NONE, null);
        const age = GLib.get_real_time() / 1e6 - info.get_attribute_uint64('time::modified');
        return age < SYNC_STALE_SECONDS;
    } catch (e) {
        return false;
    }
}

// True while "workflow-tracker analyze" runs. The marker holds its process ID,
// which tells a live run from a marker that a crash left behind.
function isAnalyzing() {
    const pid = parseInt(readText(dataPath('analyzing')), 10);
    return pid > 0 && GLib.file_test(`/proc/${pid}`, GLib.FileTest.EXISTS);
}

// "Dec 28 07:24" for a run ID such as 20261228T072433Z (UTC), in local time.
function runLabel(id) {
    const m = /^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})Z$/.exec(id ?? '');
    if (!m)
        return id ?? '';
    const dt = GLib.DateTime.new_utc(+m[1], +m[2], +m[3], +m[4], +m[5], +m[6])?.to_local();
    return dt ? dt.format('%b %-d %H:%M') : id;
}

function readText(path) {
    try {
        const [ok, bytes] = Gio.File.new_for_path(path).load_contents(null);
        return ok ? new TextDecoder().decode(bytes).trim() : '';
    } catch (e) {
        return '';
    }
}

// Returns the newest run ID under reports/ that has a report.md, or null.
function newestReportId() {
    let best = null;
    try {
        const en = Gio.File.new_for_path(dataPath('reports'))
            .enumerate_children('standard::name,standard::type', Gio.FileQueryInfoFlags.NONE, null);
        let info;
        while ((info = en.next_file(null))) {
            const name = info.get_name();
            if (info.get_file_type() !== Gio.FileType.DIRECTORY)
                continue;
            if (!GLib.file_test(dataPath('reports', name, 'report.md'), GLib.FileTest.EXISTS))
                continue;
            if (best === null || name > best)
                best = name;
        }
        en.close(null);
    } catch (e) {
        return null;
    }
    return best;
}

function focusedAppId() {
    const win = global.display.focus_window;
    if (!win)
        return null;
    return Shell.WindowTracker.get_default().get_window_app(win)?.get_id() ?? null;
}

export default class WorkflowTrackerExtension extends Extension {
    enable() {
        this._file = Gio.File.new_for_path(GLib.build_filenamev([
            GLib.get_user_data_dir(), 'workflow-tracker', 'focus', 'focus.jsonl',
        ]));

        this._failed = false;
        this._indicator = new PanelMenu.Button(0.0, this.metadata.name, false);
        this._openItem = new PopupMenu.PopupMenuItem('Open latest report');
        this._openItem.connect('activate', () => this._openReport());
        this._indicator.menu.addMenuItem(this._openItem);
        this._analyzeItem = new PopupMenu.PopupMenuItem('Analyze…');
        this._analyzeItem.connect('activate', () => this._openAnalyzeWindow());
        this._indicator.menu.addMenuItem(this._analyzeItem);
        this._statusItem = new PopupMenu.PopupMenuItem('', {reactive: false});
        this._indicator.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());
        this._indicator.menu.addMenuItem(this._statusItem);
        this._icon = new St.Icon({
            icon_name: ICON_OK,
            style_class: 'system-status-icon',
        });
        this._indicator.add_child(this._icon);
        Main.panel.addToStatusArea(this.uuid, this._indicator);

        // Watch the data dir for the "syncing" marker; poll for new reports.
        this._monitor = Gio.File.new_for_path(dataPath()).monitor_directory(
            Gio.FileMonitorFlags.NONE, null);
        this._monitorId = this._monitor.connect('changed', () => this._refresh());
        this._pollId = GLib.timeout_add_seconds(GLib.PRIORITY_DEFAULT, POLL_SECONDS, () => {
            this._refresh();
            return GLib.SOURCE_CONTINUE;
        });
        this._refresh();

        this._lastAppId = focusedAppId();
        this._write('start', this._lastAppId);

        this._focusId = global.display.connect('notify::focus-window', () => {
            const appId = focusedAppId();
            if (appId === this._lastAppId)
                return;
            this._lastAppId = appId;
            this._write('focus', appId);
        });

        this._heartbeatId = GLib.timeout_add_seconds(
            GLib.PRIORITY_DEFAULT, HEARTBEAT_SECONDS, () => {
                this._write('heartbeat', this._lastAppId);
                return GLib.SOURCE_CONTINUE;
            });
    }

    disable() {
        // Capture what the stop line needs before tearing down the instance.
        const file = this._file;
        const appId = this._lastAppId;

        global.display.disconnect(this._focusId);
        GLib.source_remove(this._heartbeatId);
        GLib.source_remove(this._pollId);
        this._monitor.disconnect(this._monitorId);
        this._monitor.cancel();
        this._indicator.destroy();

        this._focusId = null;
        this._heartbeatId = null;
        this._pollId = null;
        this._monitor = null;
        this._monitorId = null;
        this._indicator = null;
        this._openItem = null;
        this._analyzeItem = null;
        this._statusItem = null;
        this._icon = null;
        this._file = null;
        this._lastAppId = null;

        enqueue(file, 'stop', appId, null);
    }

    _write(kind, appId) {
        const icon = this._icon;
        enqueue(this._file, kind, appId, ok => {
            // The icon may be destroyed by the time the write finishes.
            if (this._icon === icon && icon) {
                this._failed = !ok;
                this._refresh();
            }
        });
    }

    // Warning icon if the last write failed; else amber while an analysis
    // runs, blue while syncing, green while an analysis is unseen, white
    // otherwise.
    _refresh() {
        if (!this._icon)
            return;
        this._icon.icon_name = this._failed ? ICON_FAILED : ICON_OK;
        const analyzing = isAnalyzing();
        let color = '';
        if (!this._failed) {
            if (analyzing)
                color = COLOR_ANALYZING;
            else if (isSyncing())
                color = COLOR_SYNCING;
            else if (this._unseenReport())
                color = COLOR_REPORT;
        }
        this._icon.style = color ? `color: ${color};` : '';

        const id = newestReportId();
        this._openItem.setSensitive(id !== null);
        this._statusItem.label.text = analyzing ? 'Analyzing…'
            : id === null ? 'No report yet' : `Latest report: ${runLabel(id)}`;
    }

    // Starts the window that runs an analysis now. A second start only brings
    // the open window forward: the application ID allows one instance.
    _openAnalyzeWindow() {
        try {
            Gio.Subprocess.new(
                ['gjs', '-m', GLib.build_filenamev([this.path, 'analyze-window.js'])],
                Gio.SubprocessFlags.NONE);
        } catch (e) {
            console.warn(`workflow-tracker: open analyze window failed: ${e.message}`);
        }
    }

    _unseenReport() {
        const id = newestReportId();
        return id !== null && id > readText(dataPath('reports', '.seen'));
    }

    // Opens the newest report in the default markdown handler and marks it seen.
    _openReport() {
        const id = newestReportId();
        if (id === null)
            return;
        try {
            Gio.File.new_for_path(dataPath('reports', '.seen'))
                .replace_contents(new TextEncoder().encode(id), null, false,
                    Gio.FileCreateFlags.PRIVATE, null);
            Gio.AppInfo.launch_default_for_uri(
                Gio.File.new_for_path(dataPath('reports', id, 'report.md')).get_uri(), null);
        } catch (e) {
            console.warn(`workflow-tracker: open report failed: ${e.message}`);
        }
        this._refresh();
    }
}
