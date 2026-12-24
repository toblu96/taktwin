package modhelp

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// positions tells of an axis that drives to fixed positions, each with a number that its
// record signals give in binary, as its go signal comes on.
func (m *maker) positions(d *device, signals []Signal) Part {
	a := d.axis
	p := Part{Text: m.tells(d)}
	by := func(state int) *Signal {
		if state < 0 {
			return nil
		}
		for i := range d.signals {
			if d.signals[i].State == state {
				return &d.signals[i]
			}
		}
		// Or through a logic device in between.
		seen, _ := m.reach(state)
		for i := range d.signals {
			if seen[d.signals[i].State] {
				return &d.signals[i]
			}
		}
		return nil
	}
	watched := func(state int) *Signal {
		i := slices.IndexFunc(signals, func(s Signal) bool {
			seen, _ := m.reach(s.State)
			return !s.Output && seen[state]
		})
		if state < 0 || i < 0 {
			return nil
		}
		return &signals[i]
	}
	// The highest bit first, as numbers are written.
	var bits []Signal
	for i := len(a.Records) - 1; i >= 0; i-- {
		s := by(a.Records[i])
		if s == nil {
			return p
		}
		bits = append(bits, *s)
	}
	start, enable, done := by(a.Go), by(a.Enable), watched(a.Done)
	if start == nil || len(bits) == 0 || a.Enable >= 0 && enable == nil {
		return p
	}
	unit := "mm"
	if motion, ok := m.plan.Motion(a.Position); ok && motion.Turns {
		unit = "°"
	}
	t := &Table{Pins: []string{}, Title: "Goes to"}
	for _, s := range bits {
		t.Pins = append(t.Pins, s.Pin)
	}
	binary := func(n int) []bool {
		out := make([]bool, len(bits))
		for i := range bits {
			out[i] = n>>(len(bits)-1-i)&1 == 1
		}
		return out
	}
	written := func(n int) []string {
		out := make([]string, len(bits))
		for i, on := range binary(n) {
			out[i] = bit(on)
		}
		return out
	}
	for n := range 1 << len(bits) {
		row := Row{Values: written(n), Text: "nowhere: it stands still"}
		if n < len(a.Targets) {
			row.Text = fmt.Sprintf("%d · %s %s", n, number(a.Targets[n]), unit)
		}
		t.Rows = append(t.Rows, row)
	}
	p.Table = t

	p.Notes = append(p.Notes, fmt.Sprintf("It reads the bits only as {%s} comes on.", start.Pin))
	if enable != nil {
		p.Notes = append(p.Notes, fmt.Sprintf("It moves only while {%s} is on. Off is a pause: with it on again, it goes on to its position.", enable.Pin))
	} else {
		p.Notes = append(p.Notes, fmt.Sprintf("It finishes its way, even if {%s} goes off.", start.Pin))
	}
	if done != nil {
		p.Notes = append(p.Notes, fmt.Sprintf("Just after {%s}, {%s} is still on. Wait a moment before you ask for it.", start.Pin, done.Pin))
		if len(a.Targets) < 1<<len(bits) {
			p.Notes = append(p.Notes, fmt.Sprintf("%s is no position here, but {%s} stays on.", strings.Join(written(len(a.Targets)), " "), done.Pin))
		}
	}

	// The position furthest from where it rests, and then one that is none or another one. The
	// first has no bit to set, so it is the example only where it is the one way to go.
	rest := m.restWay(d) * a.Stroke
	first := 0
	for i, at := range a.Targets {
		if i > 0 && math.Abs(at-rest) >= 1 && (first == 0 || math.Abs(at-rest) > math.Abs(a.Targets[first]-rest)+0.5) {
			first = i
		}
	}
	if math.Abs(a.Targets[first]-rest) < 1 {
		p.Notes = append(p.Notes, "All its positions are where it stands, so here it does not move.")
		return p
	}
	second := len(a.Targets)
	if second == 1<<len(bits) {
		second = first
		for i, at := range a.Targets {
			if math.Abs(at-a.Targets[first]) > 1 && math.Abs(at-rest) > 1 {
				second = i
				break
			}
		}
	}
	watch := append(states(signals), a.Position)
	pause := 400 * time.Millisecond
	m.begin(watch)
	m.wait(pause)
	if enable != nil {
		m.set([]Signal{*enable}, []bool{true})
		m.wait(pause)
	}
	drive := func(n int) {
		m.set(bits, binary(n))
		m.wait(pause)
		m.set([]Signal{*start}, []bool{true})
		m.settle(a.Position, longest)
		m.wait(pause)
		m.set([]Signal{*start}, []bool{false})
		m.wait(pause)
	}
	drive(first)
	if second != first {
		drive(second)
	}
	rec := m.end()
	g := &Diagram{Span: rec.now(), Rows: []Trace{}, Steps: rec.steps}
	row := func(s *Signal) {
		if i := slices.IndexFunc(signals, func(o Signal) bool { return s != nil && o.State == s.State }); i >= 0 {
			g.Rows = append(g.Rows, rec.row(i, Trace{Pin: s.Pin, Output: s.Output}, 1))
		}
	}
	row(enable)
	for i := range bits {
		row(&bits[i])
	}
	row(start)
	row(done)
	g.Rows = append(g.Rows, rec.row(len(watch)-1, Trace{Label: unit, Level: true}, a.Stroke))
	g.Caption = fmt.Sprintf("%s drives to position %d.", strings.Join(written(first), " "), first)
	switch {
	case second >= len(a.Targets):
		g.Caption += fmt.Sprintf(" %s is no position: it stands still.", strings.Join(written(second), " "))
	case second != first:
		g.Caption += fmt.Sprintf(" Then %s drives to position %d.", strings.Join(written(second), " "), second)
	}
	p.Diagram = g

	var code strings.Builder
	fmt.Fprintf(&code, "(* position %d is %s *)\n", first, strings.Join(written(first), " "))
	for i, on := range binary(first) {
		fmt.Fprintf(&code, "{%s} := %s;\n", bits[i].Pin, map[bool]string{true: "TRUE", false: "FALSE"}[on])
	}
	fmt.Fprintf(&code, "\n(* one step later *)\n{%s} := TRUE;\n", start.Pin)
	if done != nil {
		fmt.Fprintf(&code, "\n(* 200 ms later *)\nIF {%s} THEN\n\tstep := step + 10;\nEND_IF", done.Pin)
	}
	p.Code = strings.TrimRight(code.String(), "\n")
	return p
}
