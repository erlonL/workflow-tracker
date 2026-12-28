// Workflow Tracker: the window that runs an analysis now. Start it with
//   gjs -m analyze-window.js
// It only calls the CLI: "workflow-tracker sessions" to list the sessions of a
// week and "workflow-tracker analyze --append --session ID ..." to run. The
// binary is ~/.local/bin/workflow-tracker, or $WORKFLOW_TRACKER_BIN.

import Adw from 'gi://Adw?version=1';
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Gtk from 'gi://Gtk?version=4.0';
import System from 'system';

Gio._promisify(Gio.Subprocess.prototype, 'communicate_utf8_async', 'communicate_utf8_finish');
Gio._promisify(Gio.Subprocess.prototype, 'wait_async', 'wait_finish');
Gio._promisify(Gio.DataInputStream.prototype, 'read_line_async', 'read_line_finish_utf8');

const DEFAULT_MIN_MESSAGES = 4;
const MODELS = ['default', 'haiku', 'sonnet', 'opus'];
const EFFORTS = ['default', 'low', 'medium', 'high', 'xhigh', 'max'];
const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const LOG_LINES = 300;
const FOLD_AFTER = 3; // sessions shown per day before the rest fold

// Row status shows as colour: green tint for analyzed, amber ring and dim
// title for too short, blue tint for a ticked row (last, so it wins).
const CSS = `
row.status-done { background-color: alpha(@success_color, 0.12); }
row.status-short check { border-color: @warning_color; border-width: 2px; }
row.status-short check:checked { background-color: @warning_color; color: white; }
row.status-short .title { opacity: 0.55; }
row.picked { background-color: alpha(@accent_bg_color, 0.16); }
row.picked .title { opacity: 1; }
`;

function dataPath(...parts) {
    return GLib.build_filenamev([GLib.get_user_data_dir(), 'workflow-tracker', ...parts]);
}

function binary() {
    const env = GLib.getenv('WORKFLOW_TRACKER_BIN');
    if (env)
        return env;
    const local = GLib.build_filenamev([GLib.get_home_dir(), '.local', 'bin', 'workflow-tracker']);
    return GLib.file_test(local, GLib.FileTest.IS_EXECUTABLE) ? local : 'workflow-tracker';
}

const pad = n => String(n).padStart(2, '0');
const dateKey = d => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
const dayLabel = d => `${DAYS[d.getDay()]} ${d.getDate()} ${MONTHS[d.getMonth()]}`;
const clock = d => `${pad(d.getHours())}:${pad(d.getMinutes())}`;

function mondayOf(d) {
    const m = new Date(d.getFullYear(), d.getMonth(), d.getDate());
    m.setDate(m.getDate() - ((m.getDay() + 6) % 7));
    return m;
}

function addDays(d, n) {
    const r = new Date(d.getFullYear(), d.getMonth(), d.getDate());
    r.setDate(r.getDate() + n);
    return r;
}

function readText(path) {
    try {
        const [ok, bytes] = Gio.File.new_for_path(path).load_contents(null);
        return ok ? new TextDecoder().decode(bytes) : '';
    } catch (e) {
        return '';
    }
}

// The newest run ID under reports/ that has a report.md, or null.
function newestReportId() {
    let best = null;
    try {
        const en = Gio.File.new_for_path(dataPath('reports'))
            .enumerate_children('standard::name,standard::type', Gio.FileQueryInfoFlags.NONE, null);
        let info;
        while ((info = en.next_file(null))) {
            const name = info.get_name();
            if (info.get_file_type() === Gio.FileType.DIRECTORY &&
                GLib.file_test(dataPath('reports', name, 'report.md'), GLib.FileTest.EXISTS) &&
                (best === null || name > best))
                best = name;
        }
        en.close(null);
    } catch (e) {
        return null;
    }
    return best;
}

function suggestionCount(id) {
    if (id === null)
        return 0;
    return (readText(dataPath('reports', id, 'report.md')).match(/^### \d+\./gm) ?? []).length;
}

function openReport(id) {
    try {
        Gio.File.new_for_path(dataPath('reports', '.seen'))
            .replace_contents(new TextEncoder().encode(id), null, false,
                Gio.FileCreateFlags.PRIVATE, null);
        Gio.AppInfo.launch_default_for_uri(
            Gio.File.new_for_path(dataPath('reports', id, 'report.md')).get_uri(), null);
    } catch (e) {
        console.warn(`workflow-tracker: open report failed: ${e.message}`);
    }
}

class AnalyzeWindow {
    constructor(app) {
        this._weekStart = mondayOf(new Date());
        this._sessions = [];
        this._checks = new Map(); // session ID -> Gtk.CheckButton
        this._folds = []; // per day with more than FOLD_AFTER sessions: {day, sessions, rows, hint, chevron}
        this._expanded = new Set(); // day keys whose fold is open
        this._running = null;
        this._cancelled = false;
        this._loadSerial = 0;
        this._doneReport = null;
        this._loadFailed = false;

        this._window = new Adw.ApplicationWindow({
            application: app,
            title: 'Analyze',
            default_width: 560,
            default_height: 760,
        });
        const toolbar = new Adw.ToolbarView();
        toolbar.add_top_bar(new Adw.HeaderBar());

        this._banner = new Adw.Banner({revealed: false});
        this._banner.connect('button-clicked', () => {
            if (this._doneReport)
                openReport(this._doneReport);
        });
        toolbar.add_top_bar(this._banner);

        this._form = new Gtk.Box({orientation: Gtk.Orientation.VERTICAL, spacing: 18});
        this._buildWeekBar();
        this._strip = new Gtk.Box({homogeneous: true, spacing: 6});
        this._form.append(this._strip);
        this._list = new Gtk.Box({orientation: Gtk.Orientation.VERTICAL, spacing: 12});
        this._form.append(this._list);
        this._buildOptions();

        const page = new Gtk.Box({
            orientation: Gtk.Orientation.VERTICAL, spacing: 18,
            margin_top: 12, margin_bottom: 12, margin_start: 18, margin_end: 18,
        });
        page.append(this._form);
        this._buildLog(page);
        toolbar.set_content(new Gtk.ScrolledWindow({
            hscrollbar_policy: Gtk.PolicyType.NEVER,
            vexpand: true,
            child: page,
        }));

        this._button = new Gtk.Button({
            css_classes: ['suggested-action', 'pill'],
            halign: Gtk.Align.CENTER,
            margin_top: 8, margin_bottom: 8,
        });
        this._button.connect('clicked', () => this._running ? this._cancel() : this._run());
        toolbar.add_bottom_bar(this._button);

        const css = new Gtk.CssProvider();
        css.load_from_data(CSS, -1);
        Gtk.StyleContext.add_provider_for_display(
            Gdk.Display.get_default(), css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION);

        this._window.set_content(toolbar);
        this._refreshButton();
        this._load();
    }

    present() {
        this._window.present();
    }

    _buildWeekBar() {
        const bar = new Gtk.Box({spacing: 6});
        this._prev = Gtk.Button.new_from_icon_name('go-previous-symbolic');
        this._next = Gtk.Button.new_from_icon_name('go-next-symbolic');
        this._weekLabel = new Gtk.Label({hexpand: true, css_classes: ['heading']});
        const thisWeek = new Gtk.Button({label: 'This week'});
        this._prev.connect('clicked', () => this._moveWeek(-7));
        this._next.connect('clicked', () => this._moveWeek(7));
        thisWeek.connect('clicked', () => {
            this._weekStart = mondayOf(new Date());
            this._load();
        });
        for (const w of [this._prev, this._weekLabel, this._next, thisWeek])
            bar.append(w);
        this._form.append(bar);
    }

    _moveWeek(days) {
        this._weekStart = addDays(this._weekStart, days);
        this._load();
    }

    _buildOptions() {
        const group = new Adw.PreferencesGroup({title: 'Options'});

        this._minRow = Adw.SpinRow.new_with_range(1, 50, 1);
        this._minRow.title = 'Minimum user messages';
        this._minRow.subtitle = 'A session with fewer is too short for a retro';
        this._minRow.value = DEFAULT_MIN_MESSAGES;
        this._minRow.connect('notify::value', () => this._load());
        group.add(this._minRow);

        this._sessionModel = this._combo(group, 'Session model', MODELS);
        this._sessionEffort = this._combo(group, 'Session effort', EFFORTS);
        this._synthModel = this._combo(group, 'Merge model', MODELS);
        this._synthEffort = this._combo(group, 'Merge effort', EFFORTS);

        this._parallelRow = Adw.SpinRow.new_with_range(1, 8, 1);
        this._parallelRow.title = 'Parallel runs';
        this._parallelRow.value = 3;
        group.add(this._parallelRow);

        group.add(new Adw.ActionRow({
            title: 'Result',
            subtitle: 'Added to the newest report',
            activatable: false,
        }));
        this._form.append(group);
    }

    _combo(group, title, values) {
        const row = new Adw.ComboRow({title, model: Gtk.StringList.new(values)});
        group.add(row);
        return row;
    }

    _comboValue(row, values) {
        const v = values[row.selected];
        return v === 'default' ? null : v;
    }

    _buildLog(page) {
        this._logView = new Gtk.TextView({
            editable: false, cursor_visible: false, monospace: true,
            wrap_mode: Gtk.WrapMode.WORD_CHAR,
        });
        this._logBox = new Gtk.ScrolledWindow({
            child: this._logView, min_content_height: 160, visible: false,
            css_classes: ['card'],
        });
        page.append(this._logBox);
    }

    _appendLog(line) {
        const buf = this._logView.buffer;
        buf.insert(buf.get_end_iter(), `${line}\n`, -1);
        const extra = buf.get_line_count() - LOG_LINES;
        if (extra > 0) {
            const [, cut] = buf.get_iter_at_line(extra);
            buf.delete(buf.get_start_iter(), cut);
        }
        const mark = buf.create_mark(null, buf.get_end_iter(), false);
        this._logView.scroll_to_mark(mark, 0, false, 0, 0);
        buf.delete_mark(mark);
    }

    async _load() {
        const serial = ++this._loadSerial;
        const start = this._weekStart;
        const end = addDays(start, 7);
        const now = new Date();
        this._next.sensitive = start < mondayOf(now);
        this._weekLabel.label = `Week of ${dayLabel(start)} – ${dayLabel(addDays(end, -1))}`;
        try {
            const proc = Gio.Subprocess.new([
                binary(), 'sessions',
                '--since', dateKey(start), '--until', dateKey(end),
                '--min-messages', String(this._minRow.value),
            ], Gio.SubprocessFlags.STDOUT_PIPE | Gio.SubprocessFlags.STDERR_PIPE);
            const [out, err] = await proc.communicate_utf8_async(null, null);
            if (serial !== this._loadSerial)
                return;
            if (!proc.get_successful())
                throw new Error((err ?? '').trim() || 'sessions failed');
            this._sessions = JSON.parse(out).map(s => ({
                ...s, startDate: new Date(s.start), endDate: new Date(s.end),
            }));
            if (this._loadFailed) {
                this._loadFailed = false;
                this._banner.revealed = false;
            }
        } catch (e) {
            if (serial !== this._loadSerial)
                return;
            this._sessions = [];
            this._loadFailed = true;
            this._showBanner(`Could not list the sessions: ${e.message}`, null);
        }
        this._render();
    }

    _showBanner(title, reportId) {
        this._doneReport = reportId;
        this._banner.title = title;
        this._banner.button_label = reportId ? 'Open report' : null;
        this._banner.revealed = true;
    }

    // Every session can be ticked by hand. Only new ones start ticked.
    _status(s) {
        if (!s.valid)
            return 'short';
        return s.covered_by ? 'done' : 'new';
    }

    _tip(s) {
        if (s.covered_by)
            return `Analyzed by run ${s.covered_by}`;
        if (!s.valid)
            return `Too short, needs at least ${this._minRow.value} messages`;
        return '';
    }

    _render() {
        this._checks.clear();
        this._folds = [];
        for (const box of [this._strip, this._list]) {
            let c;
            while ((c = box.get_first_child()))
                box.remove(c);
        }

        const byDay = new Map();
        for (let i = 0; i < 7; i++)
            byDay.set(dateKey(addDays(this._weekStart, i)), []);
        for (const s of this._sessions) {
            const k = dateKey(s.startDate);
            if (!byDay.has(k))
                byDay.set(k, []);
            byDay.get(k).push(s);
        }

        // Coverage per day: analyzed of the sessions that are long enough.
        for (let i = 0; i < 7; i++) {
            const day = addDays(this._weekStart, i);
            const list = byDay.get(dateKey(day));
            const valid = list.filter(s => s.valid);
            const done = valid.filter(s => s.covered_by);
            const col = new Gtk.Button({css_classes: ['flat']});
            const inner = new Gtk.Box({orientation: Gtk.Orientation.VERTICAL, spacing: 4});
            inner.append(new Gtk.Label({label: `${DAYS[day.getDay()]} ${day.getDate()}`, css_classes: ['caption-heading']}));
            inner.append(new Gtk.LevelBar({min_value: 0, max_value: Math.max(valid.length, 1), value: done.length}));
            inner.append(new Gtk.Label({
                label: valid.length ? `${done.length} of ${valid.length}` : '·',
                css_classes: ['caption', 'dim-label'],
            }));
            col.set_child(inner);
            col.tooltip_text = `${list.length} sessions, ${valid.length} long enough, ${done.length} analyzed`;
            col.connect('clicked', () => this._selectDay(list));
            this._strip.append(col);
        }

        const days = [...byDay.keys()].sort().reverse().filter(k => byDay.get(k).length > 0);
        if (days.length === 0)
            this._list.append(new Gtk.Label({label: 'No sessions this week', css_classes: ['dim-label']}));
        const head = new Gtk.Box({spacing: 6});
        head.append(new Gtk.Label({label: 'Sessions', hexpand: true, xalign: 0, css_classes: ['heading']}));
        const selectNew = new Gtk.Button({label: 'Select new ones'});
        selectNew.connect('clicked', () => this._selectDay(this._sessions));
        head.append(selectNew);
        this._list.append(head);

        const min = this._minRow.value;
        for (const k of days) {
            const sessions = byDay.get(k).sort((a, b) => a.startDate - b.startDate);
            const group = new Adw.PreferencesGroup({title: dayLabel(sessions[0].startDate)});
            const rows = [];
            for (const s of sessions) {
                const row = new Adw.ActionRow({
                    title: GLib.markup_escape_text(s.project || 'unassigned', -1),
                    subtitle: GLib.markup_escape_text(this._subtitle(s, min), -1),
                });
                const check = new Gtk.CheckButton({valign: Gtk.Align.CENTER});
                row.add_css_class(`status-${this._status(s)}`);
                row.tooltip_text = this._tip(s);
                check.active = this._status(s) === 'new';
                this._markPicked(row, check.active);
                check.connect('toggled', () => {
                    this._markPicked(row, check.active);
                    this._refreshButton();
                });
                row.add_prefix(check);
                row.activatable_widget = check;
                this._checks.set(s.id, check);
                group.add(row);
                rows.push(row);
            }
            if (sessions.length > FOLD_AFTER)
                this._addFold(group, k, sessions, rows);
            this._list.append(group);
        }
        this._refreshButton();
    }

    // Every row exists (so ticks and _chosen see all of them); the ones past
    // FOLD_AFTER are hidden until the day's hint row is activated.
    _addFold(group, day, sessions, rows) {
        const hint = new Adw.ActionRow({activatable: true, css_classes: ['dim-label']});
        const chevron = new Gtk.Image();
        hint.add_suffix(chevron);
        const fold = {day, sessions, rows, hint, chevron};
        hint.connect('activated', () => {
            if (this._expanded.has(day))
                this._expanded.delete(day);
            else
                this._expanded.add(day);
            this._refreshFold(fold);
        });
        group.add(hint);
        this._folds.push(fold);
    }

    _refreshFold({day, sessions, rows, hint, chevron}) {
        const open = this._expanded.has(day);
        rows.forEach((row, i) => {
            row.visible = open || i < FOLD_AFTER;
        });
        const folded = sessions.slice(FOLD_AFTER);
        const ticked = folded.filter(s => this._checks.get(s.id)?.active).length;
        hint.title = open ? 'Show fewer' : `${ticked}/${folded.length} sessions selected`;
        chevron.icon_name = open ? 'pan-up-symbolic' : 'pan-down-symbolic';
    }

    _subtitle(s, min) {
        let t = `${clock(s.startDate)}–${clock(s.endDate)} · ${s.user_messages} messages`;
        if (!s.valid)
            t += ` · too short (needs at least ${min})`;
        return t;
    }

    // The tint of a ticked row comes from the CSS class, not the check button.
    _markPicked(row, on) {
        if (on)
            row.add_css_class('picked');
        else
            row.remove_css_class('picked');
    }

    _selectDay(list) {
        for (const s of list) {
            const c = this._checks.get(s.id);
            if (c && this._status(s) === 'new')
                c.active = true;
        }
    }

    _picked() {
        return this._sessions.filter(s => this._checks.get(s.id)?.active);
    }

    _chosen() {
        return this._picked().map(s => s.id);
    }

    _refreshButton() {
        this._folds.forEach(f => this._refreshFold(f));
        if (this._running) {
            this._button.label = 'Cancel';
            this._button.remove_css_class('suggested-action');
            this._button.add_css_class('destructive-action');
            this._button.sensitive = true;
            return;
        }
        this._button.remove_css_class('destructive-action');
        this._button.add_css_class('suggested-action');
        const picked = this._picked();
        const n = picked.length;
        const again = picked.filter(s => s.covered_by).length;
        this._button.label = (n === 1 ? 'Analyze 1 session' : `Analyze ${n} sessions`) +
            (again ? ` (${again} again)` : '');
        this._button.sensitive = n > 0;
    }

    _argv(ids) {
        const picked = this._picked();
        // A ticked analyzed session needs --all; a ticked too-short one needs
        // the minimum lowered, or the run would leave it out.
        const min = picked.some(s => !s.valid) ? 1 : this._minRow.value;
        const argv = [binary(), 'analyze', '--append',
            '--min-messages', String(min),
            '--parallel', String(this._parallelRow.value)];
        for (const id of ids)
            argv.push('--session', id);
        if (picked.some(s => s.covered_by))
            argv.push('--all');
        for (const [flag, v] of [
            ['--model', this._comboValue(this._sessionModel, MODELS)],
            ['--effort', this._comboValue(this._sessionEffort, EFFORTS)],
            ['--synth-model', this._comboValue(this._synthModel, MODELS)],
            ['--synth-effort', this._comboValue(this._synthEffort, EFFORTS)],
        ]) {
            if (v)
                argv.push(flag, v);
        }
        return argv;
    }

    async _run() {
        const ids = this._chosen();
        if (ids.length === 0)
            return;
        const before = newestReportId();
        const beforeCount = suggestionCount(before);
        this._logView.buffer.text = '';
        this._logBox.visible = true;
        this._banner.revealed = false;
        this._doneReport = null;
        this._cancelled = false;
        this._form.sensitive = false;
        let proc;
        try {
            proc = Gio.Subprocess.new(this._argv(ids),
                Gio.SubprocessFlags.STDERR_PIPE | Gio.SubprocessFlags.STDOUT_SILENCE);
        } catch (e) {
            this._form.sensitive = true;
            this._showBanner(`Could not start the analysis: ${e.message}`, null);
            return;
        }
        this._running = proc;
        this._refreshButton();

        const stream = new Gio.DataInputStream({base_stream: proc.get_stderr_pipe()});
        try {
            for (;;) {
                const [line] = await stream.read_line_async(GLib.PRIORITY_DEFAULT, null);
                if (line === null)
                    break;
                this._appendLog(line);
            }
            await proc.wait_async(null);
        } catch (e) {
            this._appendLog(`workflow-tracker: ${e.message}`);
        }
        this._running = null;
        this._form.sensitive = true;

        const after = newestReportId();
        if (this._cancelled) {
            this._showBanner('Analysis cancelled', null);
        } else if (proc.get_successful()) {
            const added = Math.max(suggestionCount(after) - beforeCount, 0);
            this._showBanner(`Added ${added} ${added === 1 ? 'suggestion' : 'suggestions'} to report ${after}`, after);
        } else {
            this._showBanner(`Analysis failed, see reports/${after}/run.json`, null);
        }
        this._load();
    }

    _cancel() {
        this._cancelled = true;
        this._running?.send_signal(15);
    }
}

const app = new Adw.Application({
    application_id: 'io.github.erlonl.WorkflowTracker.Analyze',
    flags: Gio.ApplicationFlags.DEFAULT_FLAGS,
});
let win = null;
app.connect('activate', () => {
    win ??= new AnalyzeWindow(app);
    win.present();
});
app.run([System.programInvocationName, ...System.programArgs]);
