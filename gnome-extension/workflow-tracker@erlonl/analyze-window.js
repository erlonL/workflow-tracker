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

// WebKitGTK shows the timeline. It is optional: without the typelib the
// window has no Timeline page and works as before. The import is synchronous
// on purpose: a top-level await would run app.run() inside a promise job, and
// no other promise (every await below) would resume until the app quits.
let WebKit = null;
try {
    imports.gi.versions.WebKit = '6.0';
    WebKit = imports.gi.WebKit;
} catch (e) {
    WebKit = null;
}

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

// Injected into the timeline page (spec 004). A click on a session branch
// posts the session ID; wtMark() draws which sessions are ticked, analyzed or
// too short, so the page and the list agree. The record ID of a session is
// s-<tool>-<session id>.
const TIMELINE_SCRIPT = `
(() => {
    const css = document.createElement('style');
    css.textContent = [
        '.sess[data-id^="s-"],.run[data-session]{cursor:pointer}',
        '.sess.wt-done,.run.wt-done{stroke:#26a269}',
        '.sess.wt-short,.run.wt-short{opacity:.35}',
        '.sess.wt-picked,.run.wt-picked{stroke:#3584e4;opacity:1}',
        '.sess.wt-picked{stroke-width:3.5}',
    ].join('');
    document.head.appendChild(css);
    const sel = '.sess[data-id^="s-"],.run[data-session]';
    document.addEventListener('click', e => {
        const el = e.target.closest(sel);
        if (!el)
            return;
        const m = /^s-[^-]+-(.+)$/.exec(el.dataset.id || el.dataset.session);
        if (m)
            window.webkit.messageHandlers.session.postMessage(m[1]);
    });
    window.wtMark = state => {
        for (const el of document.querySelectorAll(sel)) {
            el.classList.remove('wt-picked', 'wt-done', 'wt-short');
            for (const t of el.querySelectorAll('title.wt'))
                t.remove();
        }
        for (const cls of ['done', 'short', 'picked']) {
            for (const id of state[cls]) {
                for (const el of document.querySelectorAll(sel)) {
                    if (!(el.dataset.id || el.dataset.session).endsWith('-' + id))
                        continue;
                    el.classList.add('wt-' + cls);
                    if (cls !== 'picked' && state.tips[id]) {
                        const t = document.createElementNS('http://www.w3.org/2000/svg', 'title');
                        t.setAttribute('class', 'wt');
                        t.textContent = state.tips[id];
                        el.appendChild(t);
                    }
                }
            }
        }
    };
})();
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
        this._tlWeek = null; // week (date key) the timeline page shows
        this._tlSerial = 0;
        this._tlUri = null;
        this._tlReady = false; // the page finished loading and has wtMark

        this._window = new Adw.ApplicationWindow({
            application: app,
            title: 'Analyze',
            default_width: 560,
            default_height: 760,
        });
        const toolbar = new Adw.ToolbarView();
        const header = new Adw.HeaderBar();
        toolbar.add_top_bar(header);

        this._banner = new Adw.Banner({revealed: false});
        this._banner.connect('button-clicked', () => {
            if (this._doneReport)
                openReport(this._doneReport);
        });
        toolbar.add_top_bar(this._banner);

        // The week selector is shared by both pages, so it sits above the stack.
        this._weekBar = this._buildWeekBar();
        toolbar.add_top_bar(this._weekBar);

        this._form = new Gtk.Box({orientation: Gtk.Orientation.VERTICAL, spacing: 18});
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
        const sessionsPage = new Gtk.ScrolledWindow({
            hscrollbar_policy: Gtk.PolicyType.NEVER,
            vexpand: true,
            child: page,
        });
        if (WebKit) {
            this._pages = new Adw.ViewStack();
            this._pages.add_titled_with_icon(sessionsPage, 'sessions', 'Sessions', 'view-list-symbolic');
            this._pages.add_titled_with_icon(this._buildTimelinePage(), 'timeline', 'Timeline', 'document-properties-symbolic');
            header.set_title_widget(new Adw.ViewSwitcher({
                stack: this._pages, policy: Adw.ViewSwitcherPolicy.WIDE,
            }));
            this._pages.connect('notify::visible-child-name', () => this._ensureTimeline());
            toolbar.set_content(this._pages);
        } else {
            toolbar.set_content(sessionsPage);
        }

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
        bar.margin_top = 6;
        bar.margin_bottom = 6;
        bar.margin_start = 18;
        bar.margin_end = 18;
        return bar;
    }

    _moveWeek(days) {
        this._weekStart = addDays(this._weekStart, days);
        this._load();
    }

    _setBusy(busy) {
        this._form.sensitive = !busy;
        this._weekBar.sensitive = !busy;
    }

    // The Timeline page: the CLI draws the week (spec 004) into a file and a
    // WebView shows it. The window draws nothing itself.
    _buildTimelinePage() {
        const content = new WebKit.UserContentManager();
        content.add_script(new WebKit.UserScript(
            TIMELINE_SCRIPT, WebKit.UserContentInjectedFrames.TOP_FRAME,
            WebKit.UserScriptInjectionTime.END, null, null));
        content.register_script_message_handler('session', null);
        content.connect('script-message-received::session', (_m, value) => this._timelineClick(value.to_string()));

        this._web = new WebKit.WebView({
            user_content_manager: content,
            settings: new WebKit.Settings({
                enable_javascript: true,
                allow_file_access_from_file_urls: false,
                allow_universal_access_from_file_urls: false,
            }),
            vexpand: true,
        });
        // Only the loaded file may show. A link out opens in the browser.
        this._web.connect('decide-policy', (_w, decision, type) => {
            if (type !== WebKit.PolicyDecisionType.NAVIGATION_ACTION &&
                type !== WebKit.PolicyDecisionType.NEW_WINDOW_ACTION)
                return false;
            const uri = decision.get_navigation_action().get_request().get_uri() ?? '';
            if (type === WebKit.PolicyDecisionType.NAVIGATION_ACTION &&
                uri.split('#')[0] === this._tlUri)
                return false;
            decision.ignore();
            if (/^https?:\/\//.test(uri))
                Gio.AppInfo.launch_default_for_uri(uri, null);
            return true;
        });
        this._web.connect('load-changed', (_w, event) => {
            if (event === WebKit.LoadEvent.FINISHED) {
                this._tlReady = true;
                this._syncTimeline();
            }
        });

        const retry = new Gtk.Button({label: 'Retry', halign: Gtk.Align.CENTER, css_classes: ['pill']});
        retry.connect('clicked', () => {
            this._tlWeek = null;
            this._ensureTimeline();
        });
        this._tlError = new Adw.StatusPage({
            icon_name: 'dialog-warning-symbolic',
            title: 'Could not draw the timeline',
            child: retry,
        });
        this._tlStack = new Gtk.Stack();
        this._tlStack.add_named(new Gtk.Spinner({spinning: true, halign: Gtk.Align.CENTER, valign: Gtk.Align.CENTER, width_request: 32, height_request: 32}), 'loading');
        this._tlStack.add_named(this._web, 'view');
        this._tlStack.add_named(this._tlError, 'error');
        return this._tlStack;
    }

    // Draw the timeline of the week shown, once per week, when its page is open.
    async _ensureTimeline() {
        if (!WebKit || this._pages.visible_child_name !== 'timeline')
            return;
        const key = dateKey(this._weekStart);
        if (this._tlWeek === key)
            return;
        this._tlWeek = key;
        const serial = ++this._tlSerial;
        this._tlReady = false;
        this._tlStack.visible_child_name = 'loading';
        const out = dataPath('timelines', 'analyze-window.html');
        try {
            const proc = Gio.Subprocess.new([
                binary(), 'timeline',
                '--since', key, '--until', dateKey(addDays(this._weekStart, 7)),
                '--out', out,
            ], Gio.SubprocessFlags.STDOUT_SILENCE | Gio.SubprocessFlags.STDERR_PIPE);
            const [, err] = await proc.communicate_utf8_async(null, null);
            if (serial !== this._tlSerial)
                return;
            if (!proc.get_successful())
                throw new Error((err ?? '').trim() || 'timeline failed');
            this._tlUri = Gio.File.new_for_path(out).get_uri();
            this._tlStack.visible_child_name = 'view';
            this._web.load_uri(this._tlUri);
        } catch (e) {
            if (serial !== this._tlSerial)
                return;
            this._tlWeek = null;
            this._tlError.description = GLib.markup_escape_text(e.message, -1);
            this._tlStack.visible_child_name = 'error';
        }
    }

    // A click on a session branch ticks or unticks its row. It does nothing
    // while an analysis runs, like the rest of the form.
    _timelineClick(id) {
        if (this._running)
            return;
        const check = this._checks.get(id);
        if (check)
            check.active = !check.active;
    }

    // Tell the page which sessions are ticked, analyzed or too short.
    _syncTimeline() {
        if (!WebKit || !this._tlReady)
            return;
        const state = {picked: [], done: [], short: [], tips: {}};
        for (const s of this._sessions) {
            if (this._checks.get(s.id)?.active)
                state.picked.push(s.id);
            if (s.covered_by)
                state.done.push(s.id);
            else if (!s.valid)
                state.short.push(s.id);
            if (this._tip(s))
                state.tips[s.id] = this._tip(s);
        }
        this._web.evaluate_javascript(
            `window.wtMark && window.wtMark(${JSON.stringify(state)})`,
            -1, null, null, null, (w, res) => {
                try {
                    w.evaluate_javascript_finish(res);
                } catch (e) {
                    console.warn(`workflow-tracker: timeline mark failed: ${e.message}`);
                }
            });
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
        this._ensureTimeline();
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
                    this._syncTimeline();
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
        this._syncTimeline();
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
        this._setBusy(true);
        let proc;
        try {
            proc = Gio.Subprocess.new(this._argv(ids),
                Gio.SubprocessFlags.STDERR_PIPE | Gio.SubprocessFlags.STDOUT_SILENCE);
        } catch (e) {
            this._setBusy(false);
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
        this._setBusy(false);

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
