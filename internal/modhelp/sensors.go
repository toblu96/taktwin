package modhelp

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/model"
)

// sensor is a device that watches something: the states it sets, and how to try it out.
type sensor struct {
	name string
	sets map[int]bool
	test *model.SceneTest
}

// sensors tells of everything that watches: what each reacts to, tried with every kind of
// workpiece there is.
func (m *maker) sensors(take func(func(Signal) bool) []Signal) (Part, bool) {
	var all []sensor
	for i := range m.plan.Sensors {
		s := &m.plan.Sensors[i]
		one := sensor{name: s.Name, sets: set(append([]int{s.Detected, s.Free}, s.Matches...)...)}
		for _, in := range m.plan.Scene.Instances {
			for k := range in.Tests {
				if in.Tests[k].Place == s.Name+".test" {
					one.test = &in.Tests[k]
				}
			}
		}
		all = append(all, one)
	}
	for i := range m.plan.Distances {
		x := &m.plan.Distances[i]
		all = append(all, sensor{name: x.Name, sets: set(x.Detected, x.Value)})
	}
	for i := range m.plan.LightGrids {
		x := &m.plan.LightGrids[i]
		all = append(all, sensor{name: x.Name, sets: set(append([]int{x.Count, x.Highest, x.Detected, x.Free}, x.Broken...)...)})
	}
	for i := range m.plan.Scales {
		x := &m.plan.Scales[i]
		all = append(all, sensor{name: x.Name, sets: set(x.Value, x.Mass, x.Detected)})
	}
	for i := range m.plan.Readers {
		x := &m.plan.Readers[i]
		all = append(all, sensor{name: x.Name, sets: set(x.Value, x.Detected)})
	}
	watches := func(s Signal) int {
		if s.Output {
			return -1
		}
		seen, _ := m.reach(s.State)
		return slices.IndexFunc(all, func(x sensor) bool {
			for state := range x.sets {
				if seen[state] {
					return true
				}
			}
			return false
		})
	}
	signals := take(func(s Signal) bool { return watches(s) >= 0 })
	if len(signals) == 0 {
		return Part{}, false
	}
	p := Part{Name: "Sensors", Signals: signals}
	var used []sensor
	mine := map[string][]Signal{}
	for _, s := range signals {
		x := all[watches(s)]
		if mine[x.name] == nil {
			used = append(used, x)
		}
		mine[x.name] = append(mine[x.name], s)
	}
	if len(used) == 1 {
		x := used[0]
		p.Name = "Sensor"
		p.Text = m.about(m.plan.Devices, x.name)
		if x.test != nil {
			m.trySensor(&p, x, signals)
		}
		return p, true
	}
	for _, x := range used {
		var seen map[string]string
		if x.test != nil {
			_, seen = m.readings(x, mine[x.name])
		}
		how := strings.Join(m.about(m.plan.Devices, x.name), " ")
		for _, s := range mine[x.name] {
			i := slices.IndexFunc(p.Signals, func(o Signal) bool { return o.State == s.State })
			p.Signals[i].Note = strings.TrimSpace(seen[s.Pin] + " " + how)
			how = ""
		}
	}
	return p, true
}

// nothing is how a table calls that no workpiece is there.
const nothing = "nothing"

// reading is what a sensor's signals say with a kind of workpiece in front of it, "" for none.
type reading struct {
	kind, label string
	values      []string
}

// readings holds every kind of workpiece in front of a sensor. on says for each signal, by its
// pin, for which kinds it comes on or goes off, "" where there is nothing to say.
func (m *maker) readings(x sensor, signals []Signal) (all []reading, on map[string]string) {
	read := func() []string {
		s := m.e.States()
		out := make([]string, len(signals))
		for i, x := range signals {
			if x.Analog {
				out[i] = number(math.Round(s[x.State]*10)/10) + " V"
			} else {
				out[i] = bit(s[x.State] >= 0.5)
			}
		}
		return out
	}
	m.rest()
	m.wait(300 * time.Millisecond)
	none := reading{label: nothing, values: read()}
	all = append(all, none)
	kinds := m.plan.Scene.Workpieces.Kinds
	for _, k := range kinds {
		if x.test.Kinds != nil && !slices.Contains(x.test.Kinds, k.ID) {
			continue
		}
		m.rest()
		if m.e.RunAction(x.test.Place, map[string]string{"kind": k.ID}) != nil {
			continue
		}
		m.wait(300 * time.Millisecond)
		values := read()
		if k.Onto != nil && slices.Equal(values, none.values) {
			// A lid or a cap is seen on top of something, not on its own.
			continue
		}
		all = append(all, reading{kind: k.ID, label: strings.ToLower(k.Label), values: values})
	}
	on = map[string]string{}
	for i, s := range signals {
		if s.Analog {
			continue
		}
		var yes, no []string
		for _, r := range all[1:] {
			if r.values[i] != none.values[i] {
				yes = append(yes, r.label)
			} else {
				no = append(no, r.label)
			}
		}
		text := some(yes, no)
		if text == "" {
			continue
		}
		if none.values[i] == "1" {
			on[s.Pin] = "Off for " + text + "."
		} else {
			on[s.Pin] = "On for " + text + "."
		}
	}
	return all, on
}

// some names the kinds that do something, by those that do not where that is shorter.
func some(yes, no []string) string {
	switch {
	case len(yes) == 0:
		return ""
	case len(no) == 0:
		return "any workpiece"
	case len(no) < len(yes) && len(no) <= 3:
		return "any workpiece but " + list(no, "and")
	}
	return list(yes, "or")
}

func list(words []string, last string) string {
	if n := len(words); n > 5 {
		return strings.Join(words[:4], ", ") + fmt.Sprintf(" %s %d others", last, n-4)
	} else if n > 1 {
		return strings.Join(words[:n-1], ", ") + " " + last + " " + words[n-1]
	}
	return strings.Join(words, "")
}

// trySensor makes the table of a single sensor, and records a workpiece that comes and goes.
func (m *maker) trySensor(p *Part, x sensor, signals []Signal) {
	all, _ := m.readings(x, signals)
	t := &Table{Pins: []string{}, Title: "In front of it"}
	for _, s := range signals {
		t.Pins = append(t.Pins, s.Pin)
	}
	groups := map[string]int{}
	var labels [][]string
	seen := ""
	for _, r := range all {
		key := strings.Join(r.values, "|")
		i, ok := groups[key]
		if !ok {
			i = len(t.Rows)
			groups[key] = i
			t.Rows = append(t.Rows, Row{Values: r.values})
			labels = append(labels, nil)
			if seen == "" && r.kind != "" {
				seen = r.kind
			}
		}
		labels[i] = append(labels[i], r.label)
	}
	for i := range t.Rows {
		t.Rows[i].Text = list(labels[i], "or")
		if len(labels[i]) == len(all)-1 && len(all) > 2 && labels[i][0] != nothing {
			t.Rows[i].Text = "any workpiece"
		}
	}
	p.Table = t
	if seen == "" {
		return
	}
	id := m.root.ID
	m.begin(states(signals))
	m.wait(500 * time.Millisecond)
	act := func(action, kind string) {
		at := m.record.now()
		var args map[string]string
		if kind != "" {
			args = map[string]string{"kind": kind}
		}
		_ = m.e.RunAction(action, args)
		m.record.steps = append(m.record.steps, Step{At: at, Set: map[string]bool{}, Action: strings.TrimPrefix(action, id), Kind: kind})
	}
	act(x.test.Place, seen)
	from := m.record.now()
	m.wait(1200 * time.Millisecond)
	act(x.test.Clear, "")
	to := m.record.now()
	m.wait(1300 * time.Millisecond)
	rec := m.end()
	g := &Diagram{Span: rec.now(), Steps: rec.steps, Rows: []Trace{
		{Label: "workpiece", Output: true, Points: [][2]float64{{0, 0}, {from, 1}, {to, 0}}},
	}}
	for i, s := range signals {
		if s.Analog && rec.moves(i) || !s.Analog && rec.changes(i) > 0 {
			g.Rows = append(g.Rows, rec.row(i, Trace{Pin: s.Pin, Level: s.Analog}, 1))
		}
	}
	label := seen
	for _, r := range all {
		if r.kind == seen {
			label = r.label
		}
	}
	g.Caption = fmt.Sprintf("A workpiece (%s) comes, and goes again.", label)
	p.Diagram = g
}
