package transcripts

import (
	"strings"
	"time"
)

// FocusGap is the longest silence between focus lines that is not a gap in
// capture. It matches the bundle's focus rule.
const FocusGap = 10 * time.Minute

// FocusPoint is one focus event: Kind is start, focus, heartbeat or stop; App
// is empty when no app ID was recorded.
type FocusPoint struct {
	At   time.Time
	Kind string
	App  string
}

// FocusInterval is a stretch with one app in focus.
type FocusInterval struct {
	Start, End time.Time
	App        string
}

// FocusIntervals builds the app intervals inside [from, to] from points in
// time order. A point before from sets the app in effect when the window
// opens. An interval ends at the next focus change, at a stop, or at the
// last sign of life (focus or heartbeat) when the next point arrives more
// than FocusGap later. Intervals with no app are not returned.
func FocusIntervals(points []FocusPoint, from, to time.Time) []FocusInterval {
	var out []FocusInterval
	var app string
	var start, last time.Time
	open := false
	closeAt := func(end time.Time) {
		if open && app != "" {
			s, e := start, end
			if s.Before(from) {
				s = from
			}
			if e.After(to) {
				e = to
			}
			if e.After(s) {
				out = append(out, FocusInterval{Start: s, End: e, App: app})
			}
		}
		open = false
	}
	begin := func(p FocusPoint) {
		app, start, last, open = p.App, p.At, p.At, true
	}
	for _, p := range points {
		if open && p.At.Sub(last) > FocusGap {
			closeAt(last)
		}
		switch p.Kind {
		case "stop":
			closeAt(p.At)
		case "start":
			closeAt(p.At)
			begin(p)
		case "focus":
			closeAt(p.At)
			begin(p)
		case "heartbeat":
			switch {
			case open && p.App == app:
				last = p.At
			case open:
				closeAt(p.At)
				begin(p)
			default:
				begin(p)
			}
		}
	}
	if open {
		if to.Sub(last) > FocusGap {
			closeAt(last)
		} else {
			closeAt(to)
		}
	}
	return out
}

// AssignLanes sets Event.Lane to the app in focus at each event's start.
func AssignLanes(events []Event, focus []FocusInterval) {
	for i := range events {
		for _, f := range focus {
			if !events[i].Start.Before(f.Start) && events[i].Start.Before(f.End) {
				events[i].Lane = strings.TrimSuffix(f.App, ".desktop")
				break
			}
		}
	}
}
