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

Gio._promisify(Gio.File.prototype, 'append_to_async');
Gio._promisify(Gio.OutputStream.prototype, 'write_bytes_async');
Gio._promisify(Gio.OutputStream.prototype, 'close_async');

const HEARTBEAT_SECONDS = 300;
const ICON_OK = 'media-record-symbolic';
const ICON_FAILED = 'dialog-warning-symbolic';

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

        this._indicator = new PanelMenu.Button(0.0, this.metadata.name, true);
        this._icon = new St.Icon({
            icon_name: ICON_OK,
            style_class: 'system-status-icon',
        });
        this._indicator.add_child(this._icon);
        Main.panel.addToStatusArea(this.uuid, this._indicator);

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
        this._indicator.destroy();

        this._focusId = null;
        this._heartbeatId = null;
        this._indicator = null;
        this._icon = null;
        this._file = null;
        this._lastAppId = null;

        enqueue(file, 'stop', appId, null);
    }

    _write(kind, appId) {
        const icon = this._icon;
        enqueue(this._file, kind, appId, ok => {
            // The icon may be destroyed by the time the write finishes.
            if (this._icon === icon && icon)
                icon.icon_name = ok ? ICON_OK : ICON_FAILED;
        });
    }
}
