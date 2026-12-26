package lookback

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/st"
)

const (
	// shown is how many steps are shown of a program with one chain, and shownOfMany of one with
	// several. In two of three programs with one mistake, it was in the last five.
	shown       = 6
	shownOfMany = 10
	// atOnce is how long a step takes that is over at once, as is a condition that held already.
	atOnce = 100 * time.Millisecond
	// aDelay is how long after its condition held a step has to go on for it to be said.
	aDelay = 150 * time.Millisecond
	// trailOf is how many of the last steps are looked at for one that goes round in a loop, and
	// rounds how often a condition has to have held at once in them.
	trailOf = 12
	rounds  = 3
)

// Steps are the last steps of a check that failed, the oldest first.
type Steps struct {
	// From and To are the moments of the station's time, in seconds, that can be looked at.
	From float64 `json:"from"`
	To   float64 `json:"to"`
	// Signals says that no program with steps was recorded, as with a PLC outside the app: the
	// moments are then those at which signals changed.
	Signals bool     `json:"signals"`
	Moments []Moment `json:"moments"`
	// Hint is set where the program's text or its trail shows a mistake for certain.
	Hint *Hint `json:"hint,omitempty"`
}

// Moment is one step the program was in, or a moment at which signals changed.
type Moment struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
	// Number is the step's, and Name what its author called it in the program.
	Number string `json:"number"`
	Name   string `json:"name"`
	// Chain names the chain, and PLC the PLC, where there are several to tell apart.
	Chain string `json:"chain,omitempty"`
	PLC   string `json:"plc,omitempty"`
	// Open says that the program was still in the step when the line failed.
	Open bool `json:"open"`
	// Facts are what was measured of the step, a sentence each.
	Facts []string `json:"facts"`
	// Code are the step's lines in the program, from Line on, and Marks those that say when it
	// goes on.
	At    *Place   `json:"at,omitempty"`
	Code  []string `json:"code"`
	Marks []int    `json:"marks"`

	// rests says that the chain has been in its first step from the start.
	rests bool
}

// Place is a line of a PLC's program.
type Place struct {
	PLC  string `json:"plc"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// Hint says where to look, in a case that is certain.
type Hint struct {
	Text string `json:"text"`
	At   Place  `json:"at"`
}

// Last gives the last steps before the end of the recording.
func (r *Recorder) Last() Steps {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := Steps{Moments: []Moment{}, To: r.now.Seconds(), Signals: true}
	several := 0
	for _, p := range r.plcs {
		if len(p.trail) > 0 {
			several++
			out.Signals = false
		}
	}
	for _, p := range r.plcs {
		if !out.Signals && len(p.trail) == 0 {
			continue
		}
		name := ""
		if len(r.plcs) > 1 {
			name = p.Name
		}
		if out.Signals {
			out.Moments = append(out.Moments, p.moments(r.now, name)...)
		} else {
			out.Moments = append(out.Moments, p.steps(r.now, name)...)
			if out.Hint == nil {
				out.Hint = p.hint()
			}
		}
	}
	slices.SortStableFunc(out.Moments, func(a, b Moment) int {
		switch {
		case a.From < b.From:
			return -1
		case a.From > b.From:
			return 1
		}
		return 0
	})
	if several > 1 || out.Signals {
		out.Moments = cut(out.Moments, shownOfMany)
	}
	if len(out.Moments) > 0 {
		out.From = out.Moments[0].From
	}
	if len(r.frames) > 0 {
		out.From = max(out.From, r.frames[0].Time)
	}
	return out
}

// cut keeps the last n moments, and each step a program is still in, but for a chain that has not
// left its first one.
func cut(list []Moment, n int) []Moment {
	extra := len(list) - n
	return slices.DeleteFunc(list, func(m Moment) bool {
		if extra > 0 && (!m.Open || m.rests) {
			extra--
			return true
		}
		return false
	})
}

// steps are the last steps of a PLC's chains.
func (p *plcRecord) steps(now time.Duration, name string) []Moment {
	chains := map[int]bool{}
	for _, e := range p.trail {
		chains[e.chain] = true
	}
	list := []Moment{}
	for _, e := range p.trail {
		c := p.chart.chains[e.chain]
		if e.open {
			e.to = now
		}
		m := Moment{From: e.from.Seconds(), To: e.to.Seconds(), Number: e.value, PLC: name, Open: e.open, rests: e.open && e.first, Code: []string{}, Marks: []int{}}
		if len(chains) > 1 {
			m.Chain = c.name
		}
		var s *step
		if e.step >= 0 {
			s = &c.steps[e.step]
			m.Name = s.name
			m.At = &Place{PLC: p.ID, File: s.file, Line: s.line}
			if lines := p.chart.lines[s.file]; s.end <= len(lines) {
				m.Code = dedent(lines[s.line-1 : s.end])
			}
			for _, w := range s.ways {
				if len(w.conds) > 0 && !slices.Contains(m.Marks, w.line) {
					m.Marks = append(m.Marks, w.line)
				}
			}
		}
		slices.Sort(m.Marks)
		m.Facts = p.facts(e, s, len(chains) == 1)
		list = append(list, m)
	}
	if len(chains) > 1 {
		return cut(list, shownOfMany)
	}
	return cut(list, shown)
}

// dedent takes the indent all lines share off them, with tabs as three spaces.
func dedent(lines []string) []string {
	out := []string{}
	for _, l := range lines {
		l = strings.TrimRight(l, " \t\r")
		indent := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		out = append(out, strings.ReplaceAll(indent, "\t", "   ")+l[len(indent):])
	}
	least := -1
	for _, l := range out {
		if n := len(l) - len(strings.TrimLeft(l, " ")); l != "" && (least < 0 || n < least) {
			least = n
		}
	}
	for i, l := range out {
		out[i] = l[min(len(l), max(0, least)):]
	}
	return out
}

// moments are the last moments at which signals changed, for a PLC whose steps are not known.
func (p *plcRecord) moments(now time.Duration, name string) []Moment {
	list := []Moment{}
	for _, c := range p.changes {
		text := fmt.Sprintf("%s %s", p.label(c.signal), went(c.on))
		if n := len(list); n > 0 && list[n-1].From == c.at.Seconds() {
			list[n-1].Name += ", " + text
			continue
		}
		if n := len(list); n > 0 {
			list[n-1].To = c.at.Seconds()
		}
		list = append(list, Moment{From: c.at.Seconds(), To: now.Seconds(), Name: text, PLC: name, Facts: []string{}, Code: []string{}, Marks: []int{}})
	}
	if n := len(list); n > 0 {
		list[n-1].Open = true
	}
	return cut(list, shownOfMany)
}

func went(on bool) string {
	if on {
		return "came on"
	}
	return "went off"
}

// label names a signal as the station does, as B10 (Pallet clamped).
func (p *plcRecord) label(i int) string { return Label(p.Signals[i]) }

// Label names a signal as the station does, as B10 (Pallet clamped), and one that is not wired by
// its variable or its address.
func Label(s plcprog.Signal) string {
	name := s.Name
	for _, n := range []string{s.Variable, s.Address} {
		if name == "" {
			name = n
		}
	}
	if s.Description != "" {
		return fmt.Sprintf("%s (%s)", name, s.Description)
	}
	return name
}

// signal finds the signal at an address, -1 for none.
func (p *plcRecord) signal(at string) int {
	return slices.IndexFunc(p.Signals, func(s plcprog.Signal) bool { return at != "" && strings.EqualFold(at, s.Place()) })
}

func (p *plcRecord) on(i int) bool {
	s := p.Signals[i]
	image := p.out
	if s.Input {
		image = p.in
	}
	return image.Get(plcio.Addr{Byte: uint8(s.Byte), Bit: uint8(s.Bit)})
}

// need is a part of a condition: an input that has to be on or off, or anything else, as text.
type need struct {
	signal int
	want   bool
	text   string
}

// needs takes a condition apart into what it needs. Of an OR any part would do, so it is text.
func (p *plcRecord) needs(scope string, e st.Expr, want bool) []need {
	switch e := e.(type) {
	case *st.ParenExpr:
		return p.needs(scope, e.X, want)
	case *st.UnaryExpr:
		if e.Op == "NOT" {
			return p.needs(scope, e.X, !want)
		}
	case *st.BinaryExpr:
		if e.Op == "AND" && want || e.Op == "OR" && !want {
			return append(p.needs(scope, e.X, want), p.needs(scope, e.Y, want)...)
		}
	default:
		if i := p.signal(p.chart.address(p.chart.key(scope, e))); i >= 0 && p.Signals[i].Type == "BOOL" {
			return []need{{signal: i, want: want}}
		}
	}
	text := exprText(e)
	if !want {
		text = "NOT " + text
	}
	return []need{{signal: -1, text: text}}
}

func (p *plcRecord) all(w way) []need {
	var out []need
	for _, c := range w.conds {
		out = append(out, p.needs(w.scope, c, true)...)
	}
	return out
}

// facts say what a step did and what it went on for, or what it still waits for. alone says that
// the program has no other chain, so that the outputs that changed meanwhile are its own.
func (p *plcRecord) facts(e entry, s *step, alone bool) []string {
	out := []string{}
	took := e.to - e.from
	switch {
	case s == nil:
		out = append(out, "The program has no lines for this step.")
	case e.open && e.went != nil:
		out = append(out, "Its condition held, so it was about to go on.")
	case e.open && len(s.ways) == 0:
		out = append(out, "Nothing in this step leads on to another.")
	case e.open && !p.chart.chains[e.chain].shared:
		out = append(out, p.waits(e, s)...)
	case e.open:
		out = append(out, "It was still in it.")
	case took < atOnce:
		out = append(out, "It was over at once.")
	case e.went != nil:
		out = append(out, p.reason(e)...)
	}
	if s == nil || !alone || took < atOnce {
		return out
	}
	// Of the outputs that came on meanwhile those its own lines switch, not a lamp that flashes.
	var on []string
	any := false
	for _, c := range p.changes {
		if p.Signals[c.signal].Input || !c.on || c.at < e.from || c.at >= e.to {
			continue
		}
		any = true
		if l := p.label(c.signal); !slices.Contains(on, l) && p.chart.switches(s, p.Signals[c.signal].Place()) {
			on = append(on, l)
		}
	}
	switch {
	case len(on) > 3:
		out = append(out, fmt.Sprintf("It switched %d outputs on.", len(on)))
	case len(on) > 0:
		out = append(out, fmt.Sprintf("It switched %s on.", list(on)))
	case e.open && !any:
		out = append(out, "No output came on in this step.")
	}
	return out
}

func list(parts []string) string {
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// waits says what a step still waits for: of several ways on, the one that lacks the least.
func (p *plcRecord) waits(e entry, s *step) []string {
	var missing, others []need
	for _, w := range s.ways {
		var m, o []need
		for _, n := range p.all(w) {
			if n.signal < 0 {
				o = append(o, n)
			} else if p.on(n.signal) != n.want {
				m = append(m, n)
			}
		}
		if missing == nil && others == nil || len(m) < len(missing) {
			missing, others = m, o
		}
	}
	if len(missing) == 0 && len(others) > 0 {
		return []string{"It was still waiting for: " + texts(others) + "."}
	}
	out := []string{"It was still waiting."}
	for _, n := range missing {
		changed := slices.ContainsFunc(p.changes, func(c change) bool { return c.signal == n.signal && c.at >= e.from })
		switch {
		case n.want && !changed:
			out = append(out, p.label(n.signal)+" never came on.")
		case n.want:
			out = append(out, p.label(n.signal)+" was off again.")
		case !changed:
			out = append(out, p.label(n.signal)+" never went off.")
		default:
			out = append(out, p.label(n.signal)+" was on again.")
		}
	}
	return out
}

func texts(needs []need) string {
	var out []string
	for _, n := range needs {
		out = append(out, n.text)
	}
	return strings.Join(out, ", ")
}

// reason says what let a step go on: the last of the inputs it waited for that changed.
func (p *plcRecord) reason(e entry) []string {
	needs := p.all(*e.went)
	if len(needs) == 0 {
		if e.to-e.when > aDelay {
			return []string{fmt.Sprintf("It goes on by itself, after %.1f s.", (e.to - e.when).Seconds())}
		}
		return []string{"It goes on by itself."}
	}
	var last *change
	inputs := []need{}
	for _, n := range needs {
		if n.signal < 0 {
			continue
		}
		inputs = append(inputs, n)
		for i, c := range p.changes {
			if c.signal == n.signal && c.on == n.want && c.at > e.from && c.at <= e.when && (last == nil || c.at >= last.at) {
				last = &p.changes[i]
			}
		}
	}
	out := []string{}
	switch {
	case last != nil:
		out = append(out, fmt.Sprintf("It went on when %s %s.", p.label(last.signal), went(last.on)))
	case len(inputs) == 1 && len(needs) == 1 && e.when-e.from < atOnce:
		state := "off"
		if inputs[0].want {
			state = "on"
		}
		out = append(out, fmt.Sprintf("%s was %s already.", p.label(inputs[0].signal), state))
	case len(inputs) < len(needs):
		out = append(out, "It went on with: "+texts(slices.DeleteFunc(needs, func(n need) bool { return n.signal >= 0 }))+".")
	default:
		out = append(out, "All it waits for was so already.")
	}
	if d := e.to - e.when; d > aDelay {
		out = append(out, fmt.Sprintf("The program went on %.1f s after that.", d.Seconds()))
	}
	return out
}

// hint finds one of the two mistakes that show for certain: steps going round and round, as their
// conditions hold at once, or a step nothing in the program leads to. In a trial with 140 broken
// programs that failed, the two spoke up in 53, and 51 times it was the mistake.
func (p *plcRecord) hint() *Hint {
	if p.chart == nil {
		return nil
	}
	for _, c := range p.chart.chains {
		if alone := p.chart.lonely(c); len(alone) > 0 {
			s := alone[0]
			if len(alone) > 1 {
				var n []string
				for _, s := range alone {
					n = append(n, s.number)
				}
				return &Hint{Text: fmt.Sprintf("Nothing in your program leads to the steps %s.", list(n)), At: Place{p.ID, s.file, s.line}}
			}
			return &Hint{Text: fmt.Sprintf("Nothing in your program leads to step %s.", s.number), At: Place{p.ID, s.file, s.line}}
		}
	}
	count, where := map[st.Pos]int{}, map[st.Pos]entry{}
	for _, e := range p.trail[max(0, len(p.trail)-trailOf):] {
		// Two cycles: the one that enters the step, and the first that runs it.
		if e.went != nil && len(e.went.conds) > 0 && e.when-e.from <= 2*p.Cycle {
			count[e.went.at]++
			where[e.went.at] = e
		}
	}
	most := 0
	for _, n := range count {
		most = max(most, n)
	}
	if most < rounds {
		return nil
	}
	var round []step
	for _, at := range slices.SortedFunc(maps.Keys(count), func(a, b st.Pos) int { return a.Line - b.Line }) {
		if e := where[at]; count[at] >= most-1 {
			round = append(round, p.chart.chains[e.chain].steps[e.step])
		}
	}
	at := Place{p.ID, round[0].file, round[0].line}
	if len(round) == 1 {
		return &Hint{Text: fmt.Sprintf("The program came round to step %s again and again, and it was over at once each time.", round[0].number), At: at}
	}
	var n []string
	for _, s := range round {
		n = append(n, s.number)
	}
	return &Hint{Text: fmt.Sprintf("The program went round and round. The steps %s were over at once each time.", list(n)), At: at}
}
