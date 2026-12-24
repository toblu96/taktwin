// Package modhelp works out the help of a module: what its outputs do together, how it
// behaves over time and what is good to know about it. It is found by running the module on its
// own, as it is set, and watching what moves and which of its signals change, so it fits a
// module of any collection and cannot be out of date. What cannot be seen that way, such as
// what a code means, the module's author can add in its file. That is checked, and the
// examples in it are run, so it holds as well.
package modhelp

import (
	"cmp"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
)

// Help is what there is to say about one module. In its texts, {W.down} stands for the signal
// at that pin, which has another name in the wiring, in a program and on the module itself.
type Help struct {
	// Parts are what the module is made up of to a program, such as the axes of a gantry.
	Parts []Part `json:"parts"`
	// Also are sentences about what no signal has to do with, such as a slide.
	Also []string `json:"also"`
	// Problems are the mistakes in what the module's author wrote, for the author to see.
	Problems []Problem `json:"problems"`
}

// Problem is a mistake in the help of a module's file: what is left out for it, and why.
type Problem struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	// Example is the example that does not work, "" for any other mistake.
	Example string `json:"example"`
	// Settings is set where the module has other settings than its own, which its example is not
	// for: that is no mistake of the author's.
	Settings bool `json:"settings"`
}

// Fits is the help where the module has the settings it comes with, and otherwise the help with
// each example that does not work there said to be not for these settings.
func (h *Help) Fits(own bool) *Help {
	if own || len(h.Problems) == 0 {
		return h
	}
	out := *h
	out.Problems = slices.Clone(h.Problems)
	for i := range out.Problems {
		if p := &out.Problems[i]; p.Example != "" {
			p.Title, p.Settings = p.Example+" is not for these settings", true
		}
	}
	return &out
}

// Part is something a program moves or reads by a few signals.
type Part struct {
	Name string `json:"name"`
	// Text says what it is, with its strokes and speeds.
	Text []string `json:"text"`
	// Table is what its signals do together, nil where there is nothing to say.
	Table *Table `json:"table"`
	// Diagram is how it moves, recorded, or nil.
	Diagram *Diagram `json:"diagram"`
	Signals []Signal `json:"signals"`
	Notes   []string `json:"notes"`
	// Code is an example in Structured Text, "" without one.
	Code string `json:"code"`
	// Tables and Examples are what the module's author wrote, which stand in the place of Table,
	// and of Diagram and Code.
	Tables   []Table   `json:"tables"`
	Examples []Example `json:"examples"`
}

// Signal is a pin of the module, named by its connector and pin, as W.down.
type Signal struct {
	Pin      string `json:"pin"`
	Function string `json:"function"`
	Output   bool   `json:"output"` // the PLC switches it
	Analog   bool   `json:"analog"`
	// Note says more, such as what a sensor sees, "" with nothing to add.
	Note  string `json:"note"`
	State int    `json:"-"`
}

// Table is a row for each combination of the signals Pins, with what it does under Title.
type Table struct {
	// Name is the heading of one that the module's author wrote, "" for any other.
	Name  string   `json:"name"`
	Pins  []string `json:"pins"`
	Title string   `json:"title"`
	Rows  []Row    `json:"rows"`
}

// Row is a line of a table: a value for each of its pins, 0 or 1, a voltage, or – where it
// makes no difference, and what follows from them.
type Row struct {
	Values []string `json:"values"`
	Text   string   `json:"text"`
}

// Diagram is a timing diagram: what the module did while the steps were carried out.
type Diagram struct {
	Span float64 `json:"span"` // seconds
	Rows []Trace `json:"rows"`
	// Caption says what to look at.
	Caption string `json:"caption"`
	// Steps are what was done, so that it can be done again to watch.
	Steps []Step `json:"steps"`
	// Cuts are waits, each from one time to another, which are drawn short.
	Cuts [][2]float64 `json:"cuts"`
}

// Trace is a row of a diagram: a signal, or something measured, named by Label.
type Trace struct {
	Pin    string `json:"pin"`
	Label  string `json:"label"`
	Output bool   `json:"output"`
	// Level is a value that runs from one point to the next, instead of on and off.
	Level bool `json:"level"`
	// Points are times in seconds with the value from there on.
	Points [][2]float64 `json:"points"`
}

// Step is something done at a time: signals switched, or an action of the module run, such as
// to put a workpiece in front of a sensor, named without the module's id.
type Step struct {
	At     float64         `json:"at"`
	Set    map[string]bool `json:"set"`
	Action string          `json:"action"`
	Kind   string          `json:"kind"`
	Say    string          `json:"say"` // what the step does, "" for none
}

// Make works out the help of the module that a bundle holds on its own, as Library.Preview
// and Bundle.Alone make one.
func Make(b *model.Bundle) (*Help, error) {
	e, err := engine.NewPreview(b)
	if err != nil {
		return nil, err
	}
	m := &maker{runner: runner{e: e}, plan: e.Plan()}
	m.root = m.plan.Scene.Instances[0]
	for _, in := range m.plan.Scene.Instances {
		if in.Parent == "" {
			m.root = in
		}
	}
	h := &Help{Parts: []Part{}, Also: []string{}, Problems: []Problem{}}
	if m.root.IsPLC {
		return h, nil
	}
	m.signals()
	m.trace()
	h.Parts, h.Also = m.parts()
	m.written(h)
	return h, nil
}

// maker works out the help of one module.
type maker struct {
	runner
	plan *model.Plan
	root model.SceneInstance
	all  []Signal
	// from are the states that a state follows from inside the module, and program those that a
	// controller of the module's own sets.
	from    map[int][]int
	program map[int]bool
	used    map[string]bool // the sentences some part tells
	// moving are the positions of what can be seen to move.
	moving map[int]bool
}

// signals lists what the module's pins are for, each net once: at the wires of the module
// where it has them, as they carry its own names, and else at its first connector.
func (m *maker) signals() {
	connectors := slices.Clone(m.root.Connectors)
	slices.SortStableFunc(connectors, func(a, b model.SceneConnector) int {
		return cmp.Compare(wires(a.Type), wires(b.Type))
	})
	seen := map[int]bool{}
	for _, c := range connectors {
		for _, p := range c.Pins {
			if p.Function == "" || p.Spare || seen[p.State] {
				continue
			}
			seen[p.State] = true
			m.all = append(m.all, Signal{Pin: c.ID + "." + p.Pin, Function: p.Function, Output: p.Output, Analog: p.Analog, State: p.State})
		}
	}
}

func wires(kind string) int {
	if kind == "wires" {
		return 0
	}
	return 1
}

// trace notes what follows from what inside the module: a motor from its controller, a logic
// device from what it reads, a position switch from its cylinder.
func (m *maker) trace() {
	m.from, m.program, m.used, m.moving = map[int][]int{}, map[int]bool{}, map[string]bool{}, map[int]bool{}
	link := func(to, from []int) {
		for _, t := range to {
			for _, f := range from {
				if t >= 0 && f >= 0 && t != f {
					m.from[t] = append(m.from[t], f)
				}
			}
		}
	}
	p := m.plan
	for _, l := range p.Logic {
		link([]int{l.On, l.Value, l.Drives}, l.Reads)
	}
	for _, c := range p.Motors {
		link([]int{c.Forward, c.Backward, c.Running}, []int{c.Clockwise, c.Counterclockwise})
		link([]int{c.Factor}, []int{c.Creep})
	}
	for _, c := range p.Copies {
		link([]int{c.To}, []int{c.From})
	}
	for _, c := range p.Cylinders {
		link([]int{c.Position}, []int{c.Extend, c.Retract, c.Stop})
		link([]int{c.Extended, c.Retracted, c.Commanded, c.Midway, c.Pressing}, []int{c.Position})
		_, m.moving[c.Position] = p.Motion(c.Position)
	}
	for _, a := range p.Axes {
		link([]int{a.Position}, append([]int{a.Forward, a.Backward, a.Factor, a.Go, a.Setpoint, a.Enable}, a.Records...))
		link([]int{a.Value, a.Start, a.End, a.Moving, a.Done, a.Ready, a.Homed, a.Error}, []int{a.Position})
		_, m.moving[a.Position] = p.Motion(a.Position)
	}
	for _, s := range p.Segments {
		link([]int{s.Travel}, []int{s.Drive, s.Reverse, s.Factor})
	}
	for _, x := range p.Encoders {
		of := -1
		if x.Segment >= 0 {
			of = p.Segments[x.Segment].Travel
		} else if x.Axis >= 0 {
			of = p.Axes[x.Axis].Position
		}
		link([]int{x.Count, x.A, x.B}, []int{of, x.Reset})
	}
	for _, f := range p.Fixtures {
		link([]int{f.Holding}, []int{f.On})
	}
	for _, g := range p.Grippers {
		link([]int{g.Holding}, []int{g.Hold, g.Position})
	}
	for _, x := range p.Processes {
		link([]int{x.Busy, x.Done}, []int{x.On})
	}
	for _, x := range p.Vehicles {
		link([]int{x.Moving, x.Value, x.Track}, []int{x.Forward, x.Backward, x.Branch})
	}
	for _, x := range p.Programs {
		var in, out []int
		for _, v := range x.In {
			in = append(in, v.State)
		}
		for _, v := range x.Out {
			out = append(out, v.State)
			m.program[v.State] = true
		}
		link(out, in)
	}
}

// reach are the states that some states follow from, themselves as well, and whether a
// controller of the module's own stands between.
func (m *maker) reach(states ...int) (seen map[int]bool, program bool) {
	seen = map[int]bool{}
	for len(states) > 0 {
		s := states[len(states)-1]
		states = states[:len(states)-1]
		if s < 0 || seen[s] {
			continue
		}
		seen[s] = true
		program = program || m.program[s]
		states = append(states, m.from[s]...)
	}
	return seen, program
}

// follows reports whether a state follows from one of own, without another thing that moves in
// between: a gripper that is all the way down is the lift's, wherever its carriage stands.
func (m *maker) follows(state int, own map[int]bool) bool {
	near := map[int]bool{state: true}
	for next := []int{state}; len(next) > 0; {
		s := next[0]
		next = next[1:]
		if own[s] {
			return true
		}
		if m.moving[s] {
			continue
		}
		for _, f := range m.from[s] {
			if !near[f] {
				near[f] = true
				next = append(next, f)
			}
		}
	}
	return false
}

// outputs are the outputs of the PLC that a state follows from. What another part that moves
// has to do with it counts only where nothing else does, as for rollers that a lift starts.
func (m *maker) outputs(state int) (out []Signal, program bool) {
	pick := func(seen map[int]bool) {
		for _, s := range m.all {
			if s.Output && !s.Analog && seen[s.State] {
				out = append(out, s)
			}
		}
	}
	near := map[int]bool{state: true}
	for next := []int{state}; len(next) > 0; {
		s := next[0]
		next = next[1:]
		program = program || m.program[s]
		for _, f := range m.from[s] {
			if !near[f] && !m.moving[f] {
				near[f] = true
				next = append(next, f)
			}
		}
	}
	pick(near)
	if len(out) == 0 {
		var seen map[int]bool
		seen, program = m.reach(state)
		pick(seen)
	}
	return out, program
}

// name is how a part is called: as the file labels its device, or else as the contained module
// it is in is, or by the words that all its signals begin with.
func (m *maker) name(device string, signals []Signal, fallback string) string {
	if label := cmp.Or(m.plan.Devices[device].Label, m.plan.Transports[device].Label); label != "" {
		return capital(strings.TrimPrefix(label, "the "))
	}
	owner := device[:strings.LastIndex(device, ".")]
	if owner != m.root.ID {
		// The one just inside the module names it best: the gripper, not its cylinder.
		child := owner
		if rest, ok := strings.CutPrefix(owner, m.root.ID+"/"); ok {
			first, _, _ := strings.Cut(rest, "/")
			child = m.root.ID + "/" + first
		}
		for _, in := range m.plan.Scene.Instances {
			if in.ID == child && in.Name != "" {
				return in.Name
			}
		}
	}
	if len(signals) > 1 {
		words := strings.Fields(signals[0].Function)
		for _, s := range signals[1:] {
			other := strings.Fields(s.Function)
			n := 0
			for n < len(words) && n < len(other) && words[n] == other[n] {
				n++
			}
			words = words[:n]
		}
		if len(words) > 0 {
			return strings.TrimRight(strings.Join(words, " "), ",:")
		}
	}
	return fallback
}

// about is the sentence on a device, or on a transport, and notes that a part tells it.
func (m *maker) about(of map[string]model.DeviceAbout, name string) []string {
	text := of[name].Text
	if text == "" {
		return nil
	}
	m.used[text] = true
	return []string{text}
}

// tells is the sentence on something that a program moves.
func (m *maker) tells(d *device) []string {
	if d.belt != nil {
		return m.about(m.plan.Transports, d.name)
	}
	return m.about(m.plan.Devices, d.name)
}
