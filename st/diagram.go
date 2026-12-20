package st

import "strings"

// Diagram is a timing diagram: how a function block's outputs follow its inputs over time,
// recorded by running the block itself on inputs that change at set times.
type Diagram struct {
	// Span is how long it shows, in milliseconds.
	Span int64 `json:"span"`
	// Cycle is the PLC cycle it was run with, in milliseconds.
	Cycle int64 `json:"cycle"`
	Rows  []Row `json:"rows"`
	// Marks are drawn with the rows: spans of time, a strip, cycle ticks or a note.
	Marks []Mark `json:"marks,omitempty"`
	// Caption says what to look at.
	Caption string `json:"caption"`
}

// Row is one input or output in a timing diagram.
type Row struct {
	Pin string `json:"pin"`
	// Dir is "in" or "out".
	Dir string `json:"dir"`
	// Kind is "bool", "time" for a time that runs up, or "count" for a number in steps.
	Kind string `json:"kind"`
	// Max is the value the top of the row stands for, for a time or a count.
	Max int64 `json:"max,omitempty"`
	// Line is a value marked with a dashed line, such as PT, and LineAt where it is.
	Line   string `json:"line,omitempty"`
	LineAt int64  `json:"lineAt,omitempty"`
	// Points are where the value changes: it holds from each point to the next, or for a time
	// runs straight from one to the next.
	Points []Point `json:"points"`
}

// Point is a value at a time, in milliseconds.
type Point struct {
	T int64 `json:"t"`
	V int64 `json:"v"`
}

// Mark is drawn with the rows of a diagram.
type Mark struct {
	// Kind is "span" for a bracket under the rows from From to To with Label, "band" for a strip
	// over all rows, "ticks" for a tick on the time line every cycle, and "note" for Label at From
	// with a dashed line.
	Kind  string `json:"kind"`
	From  int64  `json:"from,omitempty"`
	To    int64  `json:"to,omitempty"`
	Label string `json:"label,omitempty"`
}

// script is how a timing diagram is made: the inputs a block is given and when they change.
type script struct {
	fb    string
	span  int64
	cycle int64
	// set are the inputs that stay the same, such as PT.
	set map[string]int64
	// at is when a BOOL input turns on and off: pin: on, off, on, off …
	at map[string][]int64
	// show are the rows, in order: a time row's or count row's Line is named after the colon,
	// as in ET:PT.
	show    []string
	marks   []Mark
	caption string
}

// diagrams are the scripts of the blocks whose help has a timing diagram.
var diagrams = map[string]script{
	"TON": {fb: "TON", span: 9000, cycle: 50, set: map[string]int64{"PT": 2000},
		at:      map[string][]int64{"IN": {1000, 5000, 6500, 7500}},
		show:    []string{"IN", "Q", "ET:PT"},
		marks:   []Mark{{Kind: "span", From: 1000, To: 3000, Label: "PT"}},
		caption: "Here PT is 2 s. The second time, IN is on for less than PT, so Q stays off and ET goes back to 0.",
	},
	"TOF": {fb: "TOF", span: 10000, cycle: 50, set: map[string]int64{"PT": 2000},
		at:      map[string][]int64{"IN": {1000, 3000, 6000, 7000}},
		show:    []string{"IN", "Q", "ET:PT"},
		marks:   []Mark{{Kind: "span", From: 3000, To: 5000, Label: "PT"}, {Kind: "span", From: 7000, To: 9000, Label: "PT"}},
		caption: "Here PT is 2 s. ET counts while IN is off, and stays at PT until IN is on again.",
	},
	"TP": {fb: "TP", span: 10000, cycle: 50, set: map[string]int64{"PT": 2000},
		at:      map[string][]int64{"IN": {1000, 2000, 5000, 8500}},
		show:    []string{"IN", "Q", "ET:PT"},
		marks:   []Mark{{Kind: "span", From: 1000, To: 3000, Label: "PT"}, {Kind: "span", From: 5000, To: 7000, Label: "PT"}},
		caption: "Here PT is 2 s. A short IN still gives the whole pulse, and a long one does not make it longer.",
	},
	"R_TRIG": {fb: "R_TRIG", span: 2000, cycle: 100,
		at:      map[string][]int64{"CLK": {600, 1400}},
		show:    []string{"CLK", "Q"},
		marks:   []Mark{{Kind: "ticks"}, {Kind: "span", From: 600, To: 700, Label: "one cycle"}},
		caption: "Each tick on the time line is a cycle of the PLC's task. Q is on in the first cycle that sees CLK on.",
	},
	"F_TRIG": {fb: "F_TRIG", span: 2000, cycle: 100,
		at:      map[string][]int64{"CLK": {600, 1400}},
		show:    []string{"CLK", "Q"},
		marks:   []Mark{{Kind: "ticks"}, {Kind: "span", From: 1400, To: 1500, Label: "one cycle"}},
		caption: "Each tick on the time line is a cycle of the PLC's task. Q is on in the first cycle that sees CLK off.",
	},
	"CTU": {fb: "CTU", span: 9000, cycle: 50, set: map[string]int64{"PV": 3},
		at:      map[string][]int64{"CU": {1000, 1400, 2000, 2400, 3000, 3400, 4000, 4400}, "RESET": {6500, 7000}},
		show:    []string{"CU", "RESET", "CV:PV", "Q"},
		caption: "Here PV is 3. CV goes on counting past PV, and RESET sets it back to 0.",
	},
	"CTD": {fb: "CTD", span: 9000, cycle: 50, set: map[string]int64{"PV": 3},
		at:      map[string][]int64{"CD": {2500, 2900, 3500, 3900, 4500, 4900}, "LOAD": {1000, 1400, 7000, 7400}},
		show:    []string{"CD", "LOAD", "CV:PV", "Q"},
		caption: "Here PV is 3. Q is on at the start too, as CV starts at 0, until LOAD sets it to PV.",
	},
	"CTUD": {fb: "CTUD", span: 9000, cycle: 50, set: map[string]int64{"PV": 2},
		at:      map[string][]int64{"CU": {1000, 1400, 2000, 2400, 3000, 3400}, "CD": {5000, 5400, 6000, 6400, 7000, 7400}},
		show:    []string{"CU", "CD", "CV:PV", "QU", "QD"},
		caption: "Here PV is 2. QU is on while CV is at PV or above, QD while it is at 0 or below.",
	},
	"SR": {fb: "SR", span: 9000, cycle: 50,
		at:      map[string][]int64{"SET1": {1000, 3000, 5000, 6000}, "RESET": {2500, 4000}},
		show:    []string{"SET1", "RESET", "Q1"},
		marks:   []Mark{{Kind: "band", From: 2500, To: 3000}},
		caption: "In the shaded strip SET1 and RESET are both on, and Q1 stays on: set wins.",
	},
	"RS": {fb: "RS", span: 9000, cycle: 50,
		at:      map[string][]int64{"SET": {1000, 3000, 5000, 6000}, "RESET1": {2500, 4000}},
		show:    []string{"SET", "RESET1", "Q1"},
		marks:   []Mark{{Kind: "band", From: 2500, To: 3000}},
		caption: "In the shaded strip SET and RESET1 are both on, and Q1 goes off: reset wins.",
	},
	"BLINK": {fb: "BLINK", span: 9000, cycle: 50, set: map[string]int64{"TIMELOW": 1500, "TIMEHIGH": 1000},
		at:   map[string][]int64{"ENABLE": {1000, 5600}},
		show: []string{"ENABLE", "OUT"},
		marks: []Mark{
			{Kind: "span", From: 1000, To: 2500, Label: "TIMELOW"}, {Kind: "span", From: 2500, To: 3500, Label: "TIMEHIGH"},
			{Kind: "note", From: 5600, Label: "keeps its value"},
		},
		caption: "Here TIMELOW is 1.5 s and TIMEHIGH 1 s. When ENABLE goes off, OUT stays as it is.",
	},
}

// run records the diagram: it calls the block once every cycle with the script's inputs, as a
// task would, and keeps where each row changes.
func (s script) run() *Diagram {
	var p *POU
	for _, fb := range standardFBs() {
		if fb.Name == s.fb {
			p = fb
		}
	}
	if p == nil {
		return nil
	}
	vals := make([]Value, len(p.Vars))
	for name, v := range s.set {
		vals[p.byName[name].Slot].I = v
	}
	d := &Diagram{Span: s.span, Cycle: s.cycle, Marks: s.marks, Caption: s.caption}
	for _, sh := range s.show {
		name, line, _ := strings.Cut(sh, ":")
		v := p.byName[name]
		r := Row{Pin: v.Name, Dir: "in", Kind: "bool"}
		if v.Kind == VarOutput {
			r.Dir = "out"
		}
		switch v.Type.Kind {
		case KTime:
			r.Kind = "time"
		case KBool:
		default:
			r.Kind = "count"
		}
		if line != "" {
			r.Line, r.LineAt = line, s.set[line]
		}
		d.Rows = append(d.Rows, r)
	}
	rt := &Runtime{}
	agg := &Agg{Elems: vals}
	for t := int64(0); t <= s.span; t += s.cycle {
		for name, times := range s.at {
			on := false
			for _, at := range times {
				if at <= t {
					on = !on
				}
			}
			vals[p.byName[name].Slot].I = b2i(on)
		}
		rt.nowMs = t
		p.native(rt, agg)
		for i := range d.Rows {
			r := &d.Rows[i]
			r.Points = appendPoint(r.Points, Point{T: t, V: vals[p.byName[r.Pin].Slot].I}, r.Kind == "time")
			r.Max = max(r.Max, r.LineAt, vals[p.byName[r.Pin].Slot].I)
		}
	}
	return d
}

// appendPoint adds a value to a row's points, leaving out those that say nothing new: a value
// that holds, or for a time one on a straight line between its neighbours.
func appendPoint(ps []Point, p Point, ramps bool) []Point {
	n := len(ps)
	if !ramps {
		if n > 0 && ps[n-1].V == p.V {
			return ps
		}
		return append(ps, p)
	}
	if n >= 2 {
		a, b := ps[n-2], ps[n-1]
		if (b.V-a.V)*(p.T-b.T) == (p.V-b.V)*(b.T-a.T) {
			ps[n-1] = p
			return ps
		}
	}
	return append(ps, p)
}
