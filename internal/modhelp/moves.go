package modhelp

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// longest is how long a move is watched at most.
const longest = 20 * time.Second

// mostSignals is how many signals a table combines at most: with more, it says nothing at a
// glance any more.
const mostSignals = 3

// words are how a thing that moves is spoken of.
type words struct {
	title       string // what the table says it does
	there, back string // the two ways it goes
	stops       string // both ways off, it stays where it is
	stays       string // it goes on to where it was sent last
	unit        string // of its position
	scale       float64
}

// result is what one combination of signals makes a thing do, sent there and called back.
type result struct {
	bits []bool
	// way is 1 as it goes there, -1 back, 0 where it stops, and 2 where it goes on as it did.
	way int
	// end is how far it gets, from 0 to 1, and speed how fast a belt runs, in mm/s.
	end, speed float64
}

func (m *maker) speak(d *device) words {
	w := words{title: "Goes", there: "out", back: "back", stops: "nowhere: it stops where it is", stays: "where it was sent last", unit: "%", scale: 100}
	if d.belt != nil {
		return words{title: "Runs", there: "on", back: "back", stops: "not at all", unit: "mm/s", scale: 1}
	}
	if motion, ok := m.plan.Motion(d.position); ok {
		w.unit, w.scale = "mm", motion.Stroke
		switch {
		case motion.Turns:
			w.title, w.unit = "Turns", "°"
			w.there = fmt.Sprintf("by %s°", number(motion.Stroke))
			if d.axis != nil && d.axis.Wrap {
				w.there, w.scale = "on", d.axis.Stroke
				w.stops = "not at all"
			}
		case motion.Way.Z > 0.7:
			w.there, w.back = "up", "down"
		case motion.Way.Z < -0.7:
			w.there, w.back = "down", "up"
		}
	}
	if d.gripper != nil {
		// The cylinder of a gripper opens its jaws as it goes out.
		w.title, w.there, w.back = "Gripper", "opens, and lets go", "closes, and holds"
	}
	return w
}

// moves tells of a cylinder, a motor or a belt: it tries every combination of its signals,
// and records how it goes there and back.
func (m *maker) moves(d *device, signals []Signal) Part {
	p := Part{Text: m.tells(d)}
	if len(d.signals) > mostSignals {
		return p
	}
	w := m.speak(d)
	results := m.tryAll(d)
	if results == nil {
		return p
	}
	p.Table = table(d, w, results)
	p.Diagram = m.recordMoves(d, signals, w, results)
	m.moveNotes(&p, d, signals, results)
	return p
}

// tryAll finds what each combination of the signals does, or nil where none moves it.
func (m *maker) tryAll(d *device) []result {
	n := len(d.signals)
	var combos [][]bool
	for c := range 1 << n {
		bits := make([]bool, n)
		for i := range n {
			bits[i] = c>>(n-1-i)&1 == 1
		}
		combos = append(combos, bits)
	}
	endless := d.belt != nil || d.axis != nil && d.axis.Wrap
	// What sends it off from rest, first, to have it on its way.
	m.rest()
	start := m.value(d.position)
	var away []bool
	for _, bits := range combos[1:] {
		m.rest()
		m.set(d.signals, bits)
		if m.passes(d.position, m.little(d), 1500*time.Millisecond) {
			away = bits
			break
		}
	}
	if away == nil {
		return nil
	}
	// onItsWay leaves it a third of its way from where it rests, going away from there.
	onItsWay := func() bool {
		m.rest()
		m.set(d.signals, away)
		if endless {
			m.wait(500 * time.Millisecond)
			return true
		}
		return m.passes(d.position, 0.3, longest)
	}
	if !onItsWay() {
		return nil
	}
	// back is what brings it back from there, and leaves it on its way back.
	var back []bool
	if !endless {
		for _, bits := range combos {
			if slices.Equal(bits, away) || !onItsWay() {
				continue
			}
			m.passes(d.position, 0.3, longest)
			from := m.value(d.position)
			m.set(d.signals, bits)
			m.wait(200 * time.Millisecond)
			if (m.value(d.position)-from)*(start-from) > 0 && math.Abs(m.value(d.position)-from) > 0.01 {
				back = bits
				break
			}
		}
	}
	turnedBack := func() {
		onItsWay()
		m.passes(d.position, 0.4, longest)
		m.set(d.signals, back)
		m.passes(d.position, 0.1, longest)
	}
	try := func(bits []bool) (way int, end, speed float64) {
		from := m.value(d.position)
		m.set(d.signals, bits)
		if endless {
			ramp := 0.0
			if d.belt != nil {
				ramp = d.belt.Ramp
			} else {
				ramp = d.axis.Ramp
			}
			m.wait(time.Duration((2*ramp + 0.2) * float64(time.Second)))
			a := m.value(d.position)
			m.wait(200 * time.Millisecond)
			by := gone(m.value(d.position)-a, turn(d))
			return sign(by, m.little(d)/20), 0, math.Abs(by) / 0.2
		}
		end, _ = m.settle(d.position, longest)
		return sign(end-from, 0.02), end, 0
	}
	var out []result
	for _, bits := range combos {
		onItsWay()
		r := result{bits: bits}
		r.way, r.end, r.speed = try(bits)
		if back != nil && r.way != 0 {
			turnedBack()
			if way, end, _ := try(bits); way == -r.way && way != 0 && math.Abs(end-r.end) > 0.5 {
				r.way = 2
			}
		}
		out = append(out, r)
	}
	return out
}

// turn is the round that a turntable's position goes, or 0.
func turn(d *device) float64 {
	if d.axis != nil && d.axis.Wrap {
		return 1
	}
	return 0
}

// little is a distance that shows that a thing moves: a hundredth of its way, or a few mm.
func (m *maker) little(d *device) float64 {
	if d.belt != nil {
		return 3
	}
	return 0.005
}

func sign(v, slack float64) int {
	switch {
	case v > slack:
		return 1
	case v < -slack:
		return -1
	}
	return 0
}

// say puts a result into words.
func (w words) say(d *device, r result, fastest float64) string {
	switch r.way {
	case 0:
		return w.stops
	case 2:
		return w.stays
	}
	text := w.there
	if r.way < 0 {
		text = w.back
	}
	if d.belt != nil {
		return fmt.Sprintf("%s, at %s mm/s", text, number(math.Round(r.speed)))
	}
	if d.axis != nil && d.axis.Wrap && fastest > 0 {
		return fmt.Sprintf("%s, at %s °/s", text, number(math.Round(r.speed*w.scale)))
	}
	if r.end > 0.02 && r.end < 0.98 {
		return fmt.Sprintf("%s, as far as %s %s", text, number(math.Round(r.end*w.scale)), w.unit)
	}
	return text
}

// table is what each combination does. Two rows that differ in one signal and do the same are
// one, with – for that signal.
func table(d *device, w words, results []result) *Table {
	t := &Table{Pins: []string{}, Title: w.title}
	for _, s := range d.signals {
		t.Pins = append(t.Pins, s.Pin)
	}
	fastest := 0.0
	for _, r := range results {
		fastest = max(fastest, r.speed)
	}
	for _, r := range results {
		row := Row{Text: w.say(d, r, fastest)}
		for _, on := range r.bits {
			row.Values = append(row.Values, bit(on))
		}
		t.Rows = append(t.Rows, row)
	}
	t.join()
	return t
}

func bit(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

func (t *Table) join() {
	for again := true; again; {
		again = false
		for i := 0; i < len(t.Rows) && !again; i++ {
			for j := i + 1; j < len(t.Rows) && !again; j++ {
				a, b := t.Rows[i], t.Rows[j]
				at, differ := -1, 0
				for k := range a.Values {
					if a.Values[k] != b.Values[k] {
						at, differ = k, differ+1
					}
				}
				if a.Text != b.Text || differ != 1 {
					continue
				}
				a.Values = slices.Clone(a.Values)
				a.Values[at] = "–"
				t.Rows[i] = a
				t.Rows = slices.Delete(t.Rows, j, j+1)
				again = true
			}
		}
	}
}

// recordMoves makes the diagram: there and back again, for each way it goes there.
func (m *maker) recordMoves(d *device, signals []Signal, w words, results []result) *Diagram {
	off := make([]bool, len(d.signals))
	rest := m.restWay(d)
	pause := 400 * time.Millisecond
	watch := append(states(signals), d.position)
	m.begin(watch)
	m.wait(pause)
	limit := longest
	endless := d.belt != nil || d.axis != nil && d.axis.Wrap
	if endless {
		limit = 1500 * time.Millisecond
	}
	went := map[string]bool{}
	var there, home time.Duration
	run := func(bits []bool) time.Duration {
		m.set(d.signals, bits)
		if endless {
			m.wait(limit)
			return limit
		}
		_, took := m.settle(d.position, limit)
		m.wait(pause / 2)
		return took
	}
	var offWay int
	for _, r := range results {
		if !slices.Contains(r.bits, true) {
			offWay = r.way
		}
	}
	order := slices.Clone(results)
	slices.SortStableFunc(order, func(a, b result) int {
		if endless && a.way != b.way {
			return b.way - a.way
		}
		return -sign(math.Abs(a.end-rest)+a.speed-math.Abs(b.end-rest)-b.speed, 0.01)
	})
	for _, r := range order {
		gone := r.way == 1 || r.way == -1
		if !gone || !endless && math.Abs(r.end-rest) < 0.02 || !slices.Contains(r.bits, true) {
			continue
		}
		if text := w.say(d, r, 1); went[text] || len(went) == 3 {
			continue
		} else {
			went[text] = true
		}
		took := run(r.bits)
		if there == 0 {
			there = took
		}
		m.set(d.signals, off)
		switch {
		case endless:
			m.wait(700 * time.Millisecond)
		case offWay == 0 || offWay == 2:
			m.wait(pause)
			for _, b := range results {
				if b.way == -r.way && math.Abs(b.end-rest) < 0.02 {
					took = run(b.bits)
					m.set(d.signals, off)
					m.wait(pause)
					break
				}
			}
			if home == 0 {
				home = took
			}
		default:
			_, took = m.settle(d.position, limit)
			m.wait(pause / 2)
			if home == 0 {
				home = took
			}
		}
	}
	rec := m.end()
	g := &Diagram{Span: rec.now(), Rows: []Trace{}, Steps: rec.steps}
	measured := false
	for i, s := range signals {
		t := Trace{Pin: s.Pin, Output: s.Output, Level: s.Analog}
		n := rec.changes(i)
		switch {
		case s.Analog && rec.moves(i):
			measured = true
			g.Rows = append(g.Rows, rec.row(i, t, 1))
		case !s.Analog && n > 0 && n <= 16:
			g.Rows = append(g.Rows, rec.row(i, t, 1))
		}
	}
	last := len(watch) - 1
	switch {
	case d.belt != nil:
		g.Rows = append(g.Rows, rec.speed(last, Trace{Label: "mm/s", Level: true}, 1, 0))
	case endless:
		g.Rows = append(g.Rows, rec.speed(last, Trace{Label: "°/s", Level: true}, w.scale, 1))
	case !measured:
		g.Rows = append(g.Rows, rec.row(last, Trace{Label: w.unit, Level: true}, w.scale))
	}
	switch {
	case d.belt != nil && d.belt.Ramp > 0:
		g.Caption = fmt.Sprintf("It takes %s s to get up to speed, and to stop.", number(d.belt.Ramp))
	case endless:
		g.Caption = "It stops as soon as nothing drives it."
	case d.gripper != nil:
		first, second := "Opens", "closes"
		if rest > 0.5 {
			first, second = "Closes", "opens"
		}
		g.Caption = fmt.Sprintf("%s in %s, %s in %s.", first, seconds(there), second, seconds(home))
	default:
		first, second := w.there, w.back
		if rest > 0.5 {
			first, second = w.back, w.there
		}
		if w.unit == "°" {
			first, second = "there", "back"
		}
		g.Caption = fmt.Sprintf("%s in %s, %s again in %s.", capital(first), seconds(there), second, seconds(home))
	}
	return g
}

// restWay is where a thing stands at rest.
func (m *maker) restWay(d *device) float64 {
	m.rest()
	return m.value(d.position)
}

// moveNotes says what is good to know, and gives an example.
func (m *maker) moveNotes(p *Part, d *device, signals []Signal, results []result) {
	rest := m.restWay(d)
	off := results[0]
	single := len(d.signals) == 1
	switch {
	case d.belt != nil:
		return
	case single && off.way != 0 && off.way != 2:
		p.Notes = append(p.Notes, fmt.Sprintf("It stays there only while {%s} is on.", d.signals[0].Pin))
	case off.way == 2:
		p.Notes = append(p.Notes, "A short pulse is enough to send it all the way.")
	}
	if d.axis != nil && d.axis.Wrap {
		return
	}
	// The way away from rest, and the signal that says it is there.
	for _, r := range results {
		if r.way != 1 && r.way != -1 || math.Abs(r.end-rest) < 0.5 {
			continue
		}
		m.rest()
		before := m.e.States()
		m.set(d.signals, r.bits)
		_, took := m.settle(d.position, longest)
		m.wait(200 * time.Millisecond)
		after := m.e.States()
		var code strings.Builder
		for i, s := range d.signals {
			fmt.Fprintf(&code, "{%s} := %s;\n", s.Pin, strings.ToUpper(strconv.FormatBool(r.bits[i])))
		}
		i := slices.IndexFunc(signals, func(s Signal) bool {
			return !s.Output && !s.Analog && before[s.State] < 0.5 && after[s.State] >= 0.5
		})
		// One that stays off waits for more than the way, such as a workpiece between the jaws.
		waits := slices.IndexFunc(signals, func(s Signal) bool {
			return !s.Output && !s.Analog && before[s.State] < 0.5 && after[s.State] < 0.5
		})
		if i < 0 && waits >= 0 {
			i = waits
			p.Notes = append(p.Notes, fmt.Sprintf("Without a workpiece, {%s} does not come on.", signals[i].Pin))
		}
		if i >= 0 {
			fmt.Fprintf(&code, "IF {%s} THEN\n\tstep := step + 10;\nEND_IF", signals[i].Pin)
		} else {
			on := d.signals[slices.Index(r.bits, true)].Pin
			fmt.Fprintf(&code, "timer(IN := {%s}, PT := T#%dms);\nIF timer.Q THEN\n\tstep := step + 10;\nEND_IF", on, roundUp(took))
			p.Notes = append(p.Notes, fmt.Sprintf("No signal says that it is there, so give it %s.", seconds(took)))
		}
		p.Code = code.String()
		return
	}
}

// roundUp is a time for a timer, a bit more than the move takes, in milliseconds.
func roundUp(d time.Duration) int { return int(math.Ceil(d.Seconds()*10+0.5)) * 100 }

func seconds(d time.Duration) string { return number(math.Round(d.Seconds()*100)/100) + " s" }

func number(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
