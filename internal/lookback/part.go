package lookback

import (
	"fmt"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/st"
)

// Output is an output of a PLC that goes to a part of the station, by its address.
type Output struct {
	PLC string
	At  string
}

// Part goes back from a part of the station that did not move, to the outputs that switch it and
// where the program does: what is measured or written there, and nothing about what is missing.
type Part struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	// At is where the program switches it, if it does.
	At *Place `json:"at,omitempty"`
}

// Part tells about a part from the outputs that go to it.
func (r *Recorder) Part(outputs []Output) Part {
	from := r.Last().From
	r.mu.Lock()
	defer r.mu.Unlock()
	type seen struct {
		name, text, where string
		was               bool
		at                *Place
	}
	var all []seen
	for _, o := range outputs {
		i := slices.IndexFunc(r.plcs, func(p *plcRecord) bool { return p.ID == o.PLC })
		if i < 0 {
			continue
		}
		p := r.plcs[i]
		k := p.signal(o.At)
		if k < 0 {
			continue
		}
		s := p.Signals[k]
		x := seen{name: strings.SplitN(p.label(k), " (", 2)[0]}
		if p.chart != nil {
			x.at, x.where = p.switched(o.At, x.name)
		}
		if s.Description != "" {
			x.text = s.Description + ". "
		}
		if s.Type != "BOOL" {
			// Of a value it only says where the program sets it.
			x.was = true
			all = append(all, x)
			continue
		}
		on := p.on(k)
		x.was = on || slices.ContainsFunc(p.changes, func(c change) bool { return c.signal == k && c.at.Seconds() >= from })
		switch {
		case on:
			x.text += "It was on when the line failed."
		case x.was:
			x.text += "It was on in the last steps, and off again when the line failed."
		default:
			x.text += strings.TrimSpace("It stayed off in the last steps. " + x.where)
		}
		all = append(all, x)
	}
	switch len(all) {
	case 0:
		return Part{Title: "No output goes to it", Text: "The program can’t switch this one itself. Which part moves it? Click that one."}
	case 1:
		return Part{Title: all[0].name + " switches it", Text: strings.TrimSpace(all[0].text), At: all[0].at}
	}
	// Of several, those that did not come on are what to look at.
	var off, never []string
	for _, x := range all {
		if !x.was {
			off = append(off, x.name)
			if x.at == nil && x.where != "" {
				never = append(never, x.where)
			}
		}
	}
	out := Part{Title: fmt.Sprintf("%d outputs switch it", len(all)), Text: "All of them were on in the last steps."}
	if len(off) == len(all) {
		out.Text = "All of them stayed off in the last steps."
	} else if len(off) > 0 && len(off) <= 5 {
		out.Text = fmt.Sprintf("In the last steps, %s stayed off.", list(off))
	} else if len(off) > 0 {
		out.Text = fmt.Sprintf("In the last steps, %d of them stayed off.", len(off))
	}
	if len(never) == 1 {
		out.Text += " " + never[0]
	}
	return out
}

// switched finds where the program switches an output on, and says so, or that it does not by its
// name.
func (p *plcRecord) switched(at, name string) (*Place, string) {
	var places []Place
	seen := map[string]bool{}
	var follow func(key string)
	follow = func(key string) {
		if seen[key] {
			return
		}
		seen[key] = true
		for _, s := range p.chart.sets[key] {
			if l, ok := s.value.(*st.Literal); ok && strings.EqualFold(l.Text, "FALSE") {
				continue
			}
			if s.from != "" && len(p.chart.sets[s.from]) > 0 {
				follow(s.from)
				continue
			}
			places = append(places, Place{PLC: p.ID, File: s.pos.File, Line: s.pos.Line})
		}
	}
	follow(strings.ToUpper(at))
	for k, a := range p.chart.at {
		if strings.EqualFold(a, at) {
			follow(k)
		}
	}
	if len(places) == 0 {
		return nil, fmt.Sprintf("Nothing in your program switches %s on.", name)
	}
	slices.SortFunc(places, func(a, b Place) int {
		if a.File != b.File {
			return strings.Compare(a.File, b.File)
		}
		return a.Line - b.Line
	})
	var steps []string
	for _, x := range places {
		for _, c := range p.chart.chains {
			for _, s := range c.steps {
				if s.file == x.File && s.line <= x.Line && x.Line <= s.end && !slices.Contains(steps, s.number) {
					steps = append(steps, s.number)
				}
			}
		}
	}
	first := &places[0]
	switch {
	case len(steps) == 1:
		return first, "Your program switches it on in step " + steps[0] + "."
	case len(steps) > 1 && len(steps) <= 4:
		return first, "Your program switches it on in the steps " + list(steps) + "."
	case len(places) == 1:
		return first, fmt.Sprintf("Your program switches it on in line %d of %s.", first.Line, first.File)
	}
	return first, fmt.Sprintf("Your program switches it on in %d places.", len(places))
}

// switches says whether the lines of a step set an output, by its address.
func (c *chart) switches(s *step, at string) bool {
	for k, sets := range c.sets {
		if strings.EqualFold(c.address(k), at) && slices.ContainsFunc(sets, func(x set) bool { return x.pos.File == s.file && s.line <= x.pos.Line && x.pos.Line <= s.end }) {
			return true
		}
	}
	return false
}
