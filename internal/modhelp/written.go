package modhelp

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/model"
)

// longestWait is how long a step of an example waits for what it asks for, and longestExample
// how long the whole of one may take.
const (
	longestWait    = time.Minute
	longestExample = 3 * time.Minute
)

// A wait in which nothing changes for longer than cutFrom seconds is cut short in the diagram,
// so that what happens around it can be read. keep is what stays of it at either end.
const (
	cutFrom = 2.5
	keep    = 0.5
)

// Example is a use of the module that its author wrote down, with what it did as it was run.
type Example struct {
	Name    string  `json:"name"`
	Diagram Diagram `json:"diagram"`
	// Code is the same in Structured Text, step by step.
	Code string `json:"code"`
}

// wrong is a mistake in something that a module's author wrote.
type wrong string

func (w wrong) Error() string { return string(w) }

func wrongf(format string, args ...any) error { return wrong(fmt.Sprintf(format, args...)) }

// written adds what the module's author wrote to the parts whose signals it is about, in the
// place of what was worked out there, and lists the mistakes in it.
func (m *maker) written(h *Help) {
	def := m.plan.Help(m.root.ID)
	if def == nil {
		return
	}
	for _, p := range def.Problems() {
		h.Problems = append(h.Problems, Problem{Title: p.Title, Text: p.Text})
	}
	left := func(title string, err error) {
		h.Problems = append(h.Problems, Problem{Title: title, Text: err.Error()})
	}
	first := -1 // the page of the first thing written, for the notes that name no signal
	on := func(signals []Signal) *Part {
		i, most := h.about(signals)
		if 2*most <= len(signals) || h.several(signals) {
			i = h.together(signals)
		}
		if first < 0 {
			first = i
		}
		return &h.Parts[i]
	}
	for i, t := range def.Tables {
		made, signals, err := m.table(t)
		if err != nil {
			left(spoken("table", t.Title, i)+" is left out", err)
			continue
		}
		p := on(signals)
		p.Table = nil
		p.Tables = append(p.Tables, *made)
	}
	for i, x := range def.Examples {
		made, signals, err := m.example(i, x)
		if err != nil {
			name := spoken("example", x.Name, i)
			h.Problems = append(h.Problems, Problem{Title: name + " does not work", Text: err.Error(), Example: name})
			continue
		}
		p := on(signals)
		p.Diagram, p.Code = nil, ""
		p.Examples = append(p.Examples, *made)
	}
	for i, n := range def.Notes {
		text, signals, err := m.text(n)
		switch {
		case err != nil:
			left(fmt.Sprintf("Note %d is left out", i+1), err)
		case len(signals) > 0:
			at, _ := h.about(signals)
			p := &h.Parts[at]
			p.Notes = append(p.Notes, text)
		case len(h.Parts) == 0:
			h.Also = append(h.Also, text)
		default:
			p := &h.Parts[max(first, 0)]
			p.Notes = append(p.Notes, text)
		}
	}
	h.togetherFirst()
}

// spoken is how a table or an example is spoken of: by its title, or else its number.
func spoken(what, title string, i int) string {
	if title == "" {
		return fmt.Sprintf("%s %d", capital(what), i+1)
	}
	return fmt.Sprintf("The %s “%s”", what, title)
}

// all is the name of the page for what is about several parts of a module at once.
const all = "Together"

// together is the page for what is about several parts at once, with the signals it uses.
func (h *Help) together(signals []Signal) int {
	i := slices.IndexFunc(h.Parts, func(p Part) bool { return p.Name == all })
	if i < 0 {
		i = len(h.Parts)
		h.Parts = append(h.Parts, Part{Name: all, Text: []string{}, Notes: []string{}, Signals: []Signal{}})
	}
	p := &h.Parts[i]
	for _, s := range signals {
		if !slices.ContainsFunc(p.Signals, func(o Signal) bool { return o.State == s.State }) {
			p.Signals = append(p.Signals, s)
		}
	}
	return i
}

// togetherFirst puts the page for several parts at once before those of the single parts, as the
// first page is the one that opens: how the whole module works comes before its pieces.
func (h *Help) togetherFirst() {
	if i := slices.IndexFunc(h.Parts, func(p Part) bool { return p.Name == all }); i > 0 {
		p := h.Parts[i]
		h.Parts = slices.Insert(slices.Delete(h.Parts, i, i+1), 0, p)
	}
}

// about is the part that has the most of some signals, and how many.
func (h *Help) about(signals []Signal) (best, most int) {
	for i, p := range h.Parts {
		n := 0
		for _, s := range signals {
			if slices.ContainsFunc(p.Signals, func(o Signal) bool { return o.State == s.State }) {
				n++
			}
		}
		if n > most {
			best, most = i, n
		}
	}
	return best, most
}

// several reports whether the outputs among some signals belong to more than one part, so that no
// part has all of them: switching them is about the module as a whole.
func (h *Help) several(signals []Signal) bool {
	var outputs []Signal
	for _, s := range signals {
		if _, found := h.about([]Signal{s}); s.Output && found > 0 {
			outputs = append(outputs, s)
		}
	}
	return !slices.ContainsFunc(h.Parts, func(p Part) bool {
		if p.Name == all {
			return false
		}
		return !slices.ContainsFunc(outputs, func(s Signal) bool {
			return !slices.ContainsFunc(p.Signals, func(o Signal) bool { return o.State == s.State })
		})
	})
}

// signal finds a signal by its pin, with its connector or without where only one has it.
func (m *maker) signal(name string) (Signal, error) {
	var found []Signal
	for _, s := range m.all {
		if s.Pin == name {
			return s, nil
		}
		if s.Pin[strings.LastIndex(s.Pin, ".")+1:] == name {
			found = append(found, s)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		var have []string
		for _, s := range m.all {
			have = append(have, short(s))
		}
		return Signal{}, wrongf("The module has no signal “%s”.%s", name, has(have))
	}
	return Signal{}, wrongf("The module has several signals “%s”: say %s.", name, listAll([]string{found[0].Pin, found[1].Pin}, "or"))
}

// has lists what there is instead, where that is short enough to read.
func has(names []string) string {
	if len(names) == 0 || len(names) > 16 {
		return ""
	}
	return " It has " + listAll(names, "and") + "."
}

func short(s Signal) string { return s.Pin[strings.LastIndex(s.Pin, ".")+1:] }

func listAll(words []string, last string) string {
	if n := len(words); n > 1 {
		return strings.Join(words[:n-1], ", ") + " " + last + " " + words[n-1]
	}
	return strings.Join(words, "")
}

var inBraces = regexp.MustCompile(`\{([^{}]*)\}`)

// text is a sentence with the signals it names in braces, such as {homed}, by their whole pins.
func (m *maker) text(of string) (string, []Signal, error) {
	var signals []Signal
	var err error
	text := inBraces.ReplaceAllStringFunc(of, func(part string) string {
		s, e := m.signal(part[1 : len(part)-1])
		if e != nil {
			err = cmp.Or(err, e)
			return part
		}
		signals = append(signals, s)
		return "{" + s.Pin + "}"
	})
	return text, signals, err
}

// table checks a table and puts it as one that was worked out.
func (m *maker) table(def model.HelpTableDef) (*Table, []Signal, error) {
	t := &Table{Name: def.Title, Pins: []string{}, Rows: []Row{}}
	var signals []Signal
	for _, name := range def.Signals {
		s, err := m.signal(name)
		if err != nil {
			return nil, nil, err
		}
		if s.Analog {
			return nil, nil, wrongf("%s is analogue, and has no 0 or 1.", name)
		}
		signals = append(signals, s)
		t.Pins = append(t.Pins, s.Pin)
	}
	switch {
	case def.Title == "":
		return nil, nil, wrong("It has no title.")
	case len(signals) == 0:
		return nil, nil, wrong("It names no signals.")
	case len(def.Rows) == 0:
		return nil, nil, wrong("It has no rows.")
	}
	for _, r := range def.Rows {
		if len(r.Bits) != len(signals) || strings.Trim(r.Bits, "01-") != "" {
			return nil, nil, wrongf("The row “%s” needs a 0, 1 or - for each of its %d signals.", r.Bits, len(signals))
		}
		row := Row{Values: []string{}, Text: r.Text}
		for _, c := range r.Bits {
			row.Values = append(row.Values, strings.Replace(string(c), "-", "–", 1))
		}
		t.Rows = append(t.Rows, row)
	}
	return t, signals, nil
}

// step is a step of an example, with what it names found.
type step struct {
	say        string
	action     string
	kind       string
	set, until []want
	wait       float64
}

// want is a signal and how it is switched or has to be.
type want struct {
	Signal
	on bool
}

// steps finds what the steps of an example name, by the number of the example from 0.
func (m *maker) steps(example int, def []model.HelpStepDef) ([]step, error) {
	var out []step
	for i, d := range def {
		s := step{wait: d.For}
		fail := func(err error) error { return wrongf("Step %d: %s", i+1, lower(err.Error())) }
		var err error
		if s.say, _, err = m.text(d.Say); err != nil {
			return nil, fail(err)
		}
		if d.Place != nil {
			if s.action, err = m.placed(d.Place, model.ExamplePlace(example, i)); err != nil {
				return nil, fail(err)
			}
			s.kind = d.Place.Kind
		}
		if s.kind != "" {
			kinds := m.plan.Scene.Workpieces.Kinds
			if !slices.ContainsFunc(kinds, func(k model.WorkpieceKind) bool { return k.ID == s.kind }) {
				var have []string
				for _, k := range kinds {
					have = append(have, k.ID)
				}
				return nil, fail(wrongf("There is no kind of workpiece “%s” here.%s", s.kind, strings.Replace(has(have), "It has", "There are", 1)))
			}
		}
		if s.set, err = m.wants(d.Set, true); err != nil {
			return nil, fail(err)
		}
		if s.until, err = m.wants(d.Until, false); err != nil {
			return nil, fail(err)
		}
		if d.For < 0 || d.For > longestWait.Seconds() {
			return nil, fail(wrongf("“for” is between 0 and %g seconds.", longestWait.Seconds()))
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, wrong("It has no steps.")
	}
	return out, nil
}

// lower writes a sentence on after a colon.
func lower(text string) string {
	if strings.HasPrefix(text, "The ") || strings.HasPrefix(text, "There ") {
		return "t" + text[1:]
	}
	return text
}

// wants finds the signals that a step switches, or waits for, in the order the module has them.
func (m *maker) wants(def map[string]bool, output bool) ([]want, error) {
	var out []want
	for _, name := range slices.Sorted(maps.Keys(def)) {
		on := def[name]
		s, err := m.signal(name)
		switch {
		case err != nil:
			return nil, err
		case s.Analog:
			return nil, wrongf("%s is analogue, and does not go on or off.", name)
		case output && !s.Output:
			return nil, wrongf("%s is an input of the PLC, which “set” cannot switch.", name)
		case !output && s.Output:
			return nil, wrongf("%s is an output of the PLC, so there is nothing to wait for.", name)
		}
		out = append(out, want{s, on})
	}
	at := func(w want) int { return slices.IndexFunc(m.all, func(s Signal) bool { return s.State == w.State }) }
	slices.SortFunc(out, func(a, b want) int { return cmp.Compare(at(a), at(b)) })
	return out, nil
}

// placed is the action that puts the workpiece of a step where it says, own being the one for a
// place of the step's own, or "" for one that starts out empty.
func (m *maker) placed(p *model.HelpPlaceDef, own string) (string, error) {
	switch {
	case p.At != nil && p.On != "":
		return "", wrong("It puts a workpiece either “on” something or “at” a place, not both.")
	case p.At == nil && p.Kind == "":
		return "", wrong("It does not say which kind of workpiece to put on.")
	case p.At == nil:
		return m.place(p.On)
	}
	if _, ok := m.plan.Actions[m.root.ID+own]; !ok {
		return "", wrong("The place “at” is three numbers in mm, or formulas with the module's parameters, and one of them cannot be worked out.")
	}
	if p.Kind == "" {
		return "", nil
	}
	return own, nil
}

// place is the action that puts a workpiece on a transport, or in front of a sensor, or the
// one of that id, without the module's own id.
func (m *maker) place(on string) (string, error) {
	path := m.root.ID + "." + on
	if i := strings.LastIndex(on, "."); i >= 0 {
		path = m.root.ID + "/" + strings.ReplaceAll(on[:i], ".", "/") + on[i:]
	}
	for _, name := range []string{path, path + ".test"} {
		if a, ok := m.plan.Actions[name]; ok && a.Type == "placeWorkpiece" {
			return strings.TrimPrefix(name, m.root.ID), nil
		}
	}
	var have []string
	for name, a := range m.plan.Actions {
		if id, ok := strings.CutPrefix(name, m.root.ID+"."); ok && a.Type == "placeWorkpiece" {
			have = append(have, strings.TrimSuffix(id, ".test"))
		}
	}
	slices.Sort(have)
	return "", wrongf("The module has no place “%s” for a workpiece.%s", on, has(slices.Compact(have)))
}

// example runs an example, by its number from 0, and tells what it did.
func (m *maker) example(number int, def model.HelpExampleDef) (*Example, []Signal, error) {
	if def.Name == "" {
		return nil, nil, wrong("It has no name.")
	}
	steps, err := m.steps(number, def.Steps)
	if err != nil {
		return nil, nil, err
	}
	// The diagram shows the signals that the steps name, in the order they do.
	var shown []Signal
	for _, s := range steps {
		for _, w := range slices.Concat(s.set, s.until) {
			if !slices.ContainsFunc(shown, func(o Signal) bool { return o.State == w.State }) {
				shown = append(shown, w.Signal)
			}
		}
	}
	if len(shown) == 0 {
		return nil, nil, wrong("Its steps name no signals.")
	}
	m.begin(states(shown))
	defer func() { m.record = nil }()
	for i, s := range steps {
		if s.action != "" {
			if err := m.e.RunAction(m.root.ID+s.action, map[string]string{"kind": s.kind}); err != nil {
				return nil, nil, wrongf("Step %d puts no workpiece on: %s.", i+1, err)
			}
		}
		done := Step{At: m.record.now(), Set: map[string]bool{}, Action: s.action, Kind: s.kind, Say: s.say}
		for _, w := range s.set {
			done.Set[w.Pin] = w.on
			_ = m.e.SetPin(w.State, w.on)
		}
		m.record.steps = append(m.record.steps, done)
		before := m.e.States()
		if len(s.set) > 0 || len(s.until) > 0 {
			m.wait(tick)
		}
		for t := time.Duration(0); !m.are(s.until); t += tick {
			if t >= longestWait {
				return nil, nil, wrong(m.missed(i+1, s.until, before))
			}
			m.wait(tick)
		}
		m.wait(time.Duration(s.wait * float64(time.Second)))
		if m.record.now() > longestExample.Seconds() {
			return nil, nil, wrongf("It takes longer than %g minutes.", longestExample.Minutes())
		}
	}
	took := m.record.now()
	m.wait(500 * time.Millisecond)
	rec := m.end()
	x := &Example{Name: def.Name, Code: program(steps)}
	x.Diagram = Diagram{Span: rec.now(), Steps: rec.steps, Caption: "It takes " + brief(took) + " s.", Rows: []Trace{}}
	for i, s := range shown {
		x.Diagram.Rows = append(x.Diagram.Rows, rec.row(i, Trace{Pin: s.Pin, Output: s.Output}, 1))
	}
	x.Diagram.cut()
	return x, shown, nil
}

// brief is a number of seconds as someone would say it.
func brief(t float64) string {
	if t < 10 {
		return number(math.Round(t*10) / 10)
	}
	return number(math.Round(t))
}

// are reports whether the signals are as wanted.
func (m *maker) are(until []want) bool {
	return !slices.ContainsFunc(until, func(w want) bool { return m.value(w.State) >= 0.5 != w.on })
}

// missed says what a step waited for in vain, and what came on in the meantime.
func (m *maker) missed(step int, until []want, before []float64) string {
	var on, off, instead []string
	for _, w := range until {
		switch {
		case m.value(w.State) >= 0.5 == w.on:
		case w.on:
			on = append(on, short(w.Signal))
		default:
			off = append(off, short(w.Signal))
		}
	}
	text := fmt.Sprintf("Step %d waits for ", step)
	switch {
	case len(off) == 0:
		text += listAll(on, "and") + ", which never came on."
	case len(on) == 0:
		text += listAll(off, "and") + " to go off, which never happened."
	default:
		text += listAll(on, "and") + " to come on and " + listAll(off, "and") + " to go off, which never happened."
	}
	for _, s := range m.all {
		if !s.Output && !s.Analog && before[s.State] < 0.5 && m.value(s.State) >= 0.5 && !slices.ContainsFunc(until, func(w want) bool { return w.State == s.State }) {
			instead = append(instead, short(s))
		}
	}
	if len(instead) > 0 {
		text += " " + listAll(instead, "and") + " came on instead."
	}
	return text
}

// cut finds the waits in which nothing changes for so long that they are drawn short.
func (d *Diagram) cut() {
	times := []float64{0, d.Span}
	for _, r := range d.Rows {
		for _, p := range r.Points {
			times = append(times, p[0])
		}
	}
	slices.Sort(times)
	for i := 1; i < len(times); i++ {
		if times[i]-times[i-1] > cutFrom {
			d.Cuts = append(d.Cuts, [2]float64{round(times[i-1] + keep), round(times[i] - keep)})
		}
	}
}

// program writes the steps in Structured Text, as a student would put them into a program.
func program(steps []step) string {
	var out strings.Builder
	out.WriteString("CASE step OF\n")
	n := 0
	for _, s := range steps {
		if len(s.set) == 0 && len(s.until) == 0 && s.wait == 0 {
			continue // It only puts a workpiece on.
		}
		fmt.Fprintf(&out, "\t%d:", n)
		n += 10
		if s.say != "" {
			fmt.Fprintf(&out, " (* %s *)", strings.NewReplacer("*)", ")", "(*", "(").Replace(s.say))
		}
		out.WriteString("\n")
		for _, w := range s.set {
			fmt.Fprintf(&out, "\t\t{%s} := %s;\n", w.Pin, strings.ToUpper(fmt.Sprint(w.on)))
		}
		var until []string
		for _, w := range s.until {
			if w.on {
				until = append(until, "{"+w.Pin+"}")
			} else {
				until = append(until, "NOT {"+w.Pin+"}")
			}
		}
		is := strings.Join(until, " AND ")
		switch {
		case s.wait > 0:
			fmt.Fprintf(&out, "\t\ttimer(IN := %s, PT := T#%dms);\n\t\tIF timer.Q THEN\n\t\t\ttimer(IN := FALSE);\n\t\t\tstep := %d;\n\t\tEND_IF\n", cmp.Or(is, "TRUE"), int(math.Round(s.wait*1000)), n)
		case is != "":
			fmt.Fprintf(&out, "\t\tIF %s THEN\n\t\t\tstep := %d;\n\t\tEND_IF\n", is, n)
		default:
			fmt.Fprintf(&out, "\t\tstep := %d;\n", n)
		}
	}
	out.WriteString("END_CASE")
	return out.String()
}
