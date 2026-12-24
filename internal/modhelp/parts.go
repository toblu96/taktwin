package modhelp

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// device is something that a program moves or switches: where it is, or 0 without a place, and
// the signals it follows.
type device struct {
	name     string
	position int
	signals  []Signal
	depends  map[int]bool
	own      map[int]bool // states that say how it stands

	cylinder *model.CylinderPlan
	axis     *model.AxisPlan
	belt     *model.SegmentPlan
	gripper  *model.GripperPlan // whose jaws the cylinder moves, or that holds by itself
}

// parts sorts the module's signals to what they move or watch, and tells of each.
func (m *maker) parts() ([]Part, []string) {
	parts := []Part{}
	left := slices.Clone(m.all)
	take := func(pick func(Signal) bool) []Signal {
		var got []Signal
		left = slices.DeleteFunc(left, func(s Signal) bool {
			if pick(s) {
				got = append(got, s)
				return true
			}
			return false
		})
		return got
	}
	for _, d := range m.devices() {
		signals := take(func(s Signal) bool {
			if slices.ContainsFunc(d.signals, func(o Signal) bool { return o.State == s.State }) {
				return true
			}
			return !s.Output && m.follows(s.State, d.own)
		})
		if len(signals) == 0 {
			continue
		}
		p := m.device(d, signals)
		p.Signals = signals
		parts = append(parts, p)
	}
	watched, ok := m.sensors(take)
	// What else the PLC switches comes before what it only reads.
	if p, more := m.others(take); more && slices.ContainsFunc(p.Signals, func(s Signal) bool { return s.Output }) {
		parts = append(parts, p)
	} else if more {
		if ok {
			parts, ok = append(parts, watched), false
		}
		parts = append(parts, p)
	}
	if ok {
		parts = append(parts, watched)
	}
	for i := range parts {
		p := &parts[i]
		// Two of a kind, such as two cylinders without a name, are told apart by a number.
		n := 0
		for j := range parts[:i] {
			if parts[j].Name == p.Name || strings.HasPrefix(parts[j].Name, p.Name+" ") {
				n++
			}
		}
		if n > 0 {
			p.Name = fmt.Sprintf("%s %d", p.Name, n+1)
		}
		if p.Text == nil {
			p.Text = []string{}
		}
		if p.Notes == nil {
			p.Notes = []string{}
		}
	}
	return parts, m.also()
}

// plainly start the sentences that tell a student nothing new: what a signal's own text says, how
// the module is wired inside, and what is so of every machine.
var plainly = []string{"Position sensor:", "Logic ", "Motor controller:", "Button ", "Solid:", "A surface to put"}

// also are the sentences on what the module has that no part told of.
func (m *maker) also() []string {
	out := []string{}
	for _, line := range m.root.Behaviour {
		plain := slices.ContainsFunc(plainly, func(p string) bool { return strings.HasPrefix(line, p) })
		if !m.used[line] && !plain {
			out = append(out, line)
		}
	}
	return out
}

// devices are what the module moves by its signals, those that follow the same signals once,
// by the one the others follow.
func (m *maker) devices() []*device {
	var all []*device
	add := func(d *device, program bool, inputs ...int) {
		d.depends, _ = m.reach(inputs...)
		if len(d.signals) == 0 || program {
			return
		}
		all = append(all, d)
	}
	for i := range m.plan.Axes {
		a := &m.plan.Axes[i]
		d := &device{name: a.Name, position: a.Position, axis: a, own: set(a.Position, a.Value, a.Start, a.End, a.Moving, a.Done, a.Ready, a.Homed, a.Error)}
		var program bool
		d.signals, program = m.outputs(a.Position)
		add(d, program, a.Position)
	}
	for i := range m.plan.Cylinders {
		c := &m.plan.Cylinders[i]
		d := &device{name: c.Name, position: c.Position, cylinder: c, own: set(c.Position)}
		for k := range m.plan.Grippers {
			if g := &m.plan.Grippers[k]; g.Position == c.Position {
				d.gripper = g
				d.own[g.Holding] = true
			}
		}
		var program bool
		d.signals, program = m.outputs(c.Position)
		add(d, program, c.Position)
	}
	for i := range m.plan.Segments {
		s := &m.plan.Segments[i]
		if s.Drive < 0 && s.Reverse < 0 {
			continue
		}
		d := &device{name: s.Name, position: s.Travel, belt: s, own: set(s.Travel)}
		var program bool
		d.signals, program = m.outputs(s.Travel)
		add(d, program, s.Travel)
	}
	for i := range m.plan.Grippers {
		g := &m.plan.Grippers[i]
		if g.Hold < 0 {
			continue
		}
		d := &device{name: g.Name, position: -1, gripper: g, own: set(g.Holding)}
		var program bool
		d.signals, program = m.outputs(g.Hold)
		add(d, program, g.Hold)
	}
	var out []*device
	for _, d := range all {
		helps := slices.ContainsFunc(all, func(o *device) bool {
			// A stop that only comes into another cylinder's way is part of that one.
			return o != d && d.position >= 0 && o.depends[d.position] && len(o.signals) > len(d.signals)
		})
		same := slices.IndexFunc(out, func(o *device) bool {
			return slices.EqualFunc(o.signals, d.signals, func(a, b Signal) bool { return a.State == b.State })
		})
		switch {
		case helps:
			m.tells(d)
		case same >= 0:
			m.tells(d)
			for s := range d.own {
				out[same].own[s] = true
			}
		default:
			out = append(out, d)
		}
	}
	first := func(d *device) int {
		return slices.IndexFunc(m.all, func(s Signal) bool { return s.State == d.signals[0].State })
	}
	slices.SortStableFunc(out, func(a, b *device) int { return cmp.Compare(first(a), first(b)) })
	return out
}

func set(states ...int) map[int]bool {
	out := map[int]bool{}
	for _, s := range states {
		if s >= 0 {
			out[s] = true
		}
	}
	return out
}

// device tells of one thing that moves.
func (m *maker) device(d *device, signals []Signal) Part {
	switch {
	case d.axis != nil && len(d.axis.Targets) > 0:
		p := m.positions(d, signals)
		p.Name = m.name(d.name, signals, "Axis")
		return p
	case d.position < 0:
		return m.holds(d, signals)
	}
	p := m.moves(d, signals)
	fallback := "Cylinder"
	switch {
	case d.axis != nil:
		fallback = "Axis"
	case d.belt != nil:
		fallback = "Belt"
	case d.gripper != nil:
		fallback = "Gripper"
	}
	p.Name = m.name(d.name, signals, fallback)
	return p
}

// holds tells of a suction cup or a magnet, which only shows what it does on a workpiece.
func (m *maker) holds(d *device, signals []Signal) Part {
	on := d.signals[0]
	p := Part{Name: m.name(d.name, signals, "Suction"), Text: m.tells(d)}
	if len(d.signals) == 1 {
		p.Table = &Table{Pins: []string{on.Pin}, Title: "Does", Rows: []Row{
			{Values: []string{"0"}, Text: "lets go of what it holds"},
			{Values: []string{"1"}, Text: "holds what it touches"},
		}}
	}
	if d.gripper.BuildUp > 0 {
		p.Notes = append(p.Notes, fmt.Sprintf("It takes %s s until it holds.", number(d.gripper.BuildUp)))
	}
	if i := slices.IndexFunc(signals, func(s Signal) bool { return !s.Output && !s.Analog }); i >= 0 {
		p.Notes = append(p.Notes, fmt.Sprintf("{%s} comes on only once it holds something, so wait for it before you lift.", signals[i].Pin))
		p.Code = fmt.Sprintf("{%s} := TRUE;\nIF {%s} THEN\n\tstep := step + 10;\nEND_IF", on.Pin, signals[i].Pin)
	} else {
		p.Notes = append(p.Notes, "No signal says that it holds something.")
	}
	return p
}

// others are the signals of everything else: valves, lasers, lamps and buttons, and those of a
// controller of the module's own.
func (m *maker) others(take func(func(Signal) bool) []Signal) (Part, bool) {
	p := Part{Name: "More", Signals: take(func(Signal) bool { return true })}
	if len(p.Signals) == 0 {
		return p, false
	}
	seen, _ := m.reach(states(p.Signals)...)
	var names []string
	tell := func(name string, state int) {
		if state < 0 {
			return
		}
		back, _ := m.reach(state)
		if !seen[state] && !slices.ContainsFunc(p.Signals, func(s Signal) bool { return back[s.State] }) {
			return
		}
		for _, line := range m.about(m.plan.Devices, name) {
			if !slices.Contains(p.Text, line) {
				p.Text = append(p.Text, line)
			}
		}
		if label := m.name(name, nil, ""); !slices.Contains(names, label) {
			names = append(names, label)
		}
	}
	for _, x := range m.plan.Processes {
		tell(x.Name, x.On)
	}
	for _, x := range m.plan.Fixtures {
		tell(x.Name, x.On)
	}
	for _, x := range m.plan.Sources {
		tell(x.Name, x.Put)
	}
	for _, x := range m.plan.Vehicles {
		tell(x.Name, x.Forward)
	}
	for _, x := range m.plan.Programs {
		for _, v := range x.In {
			if slices.ContainsFunc(p.Signals, func(s Signal) bool { return s.State == v.State }) {
				tell(x.Name, v.State)
			}
		}
	}
	if len(names) == 1 && names[0] != "" {
		p.Name = names[0]
	}
	return p, true
}

func states(signals []Signal) []int {
	out := make([]int, len(signals))
	for i, s := range signals {
		out[i] = s.State
	}
	return out
}
