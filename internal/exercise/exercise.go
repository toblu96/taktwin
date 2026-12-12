// Package exercise runs the check of an exercise against a station: the steps and rules of
// its exercise.json, against whatever PLC runs the station, as the function check of a
// grading sheet does by hand.
package exercise

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/sim"
)

type engineWorkpiece = sim.WorkpieceView

// Check is the result of one line of the check.
type Check struct {
	Line string `json:"line"`
	OK   bool   `json:"ok"`
	// Step is the step that gave the line, by its place among the exercise's steps counted
	// from 1, as "6.2" for the second step inside the sixth, and Round the kind of the round of
	// a repeat it ran in, if it ran in one.
	Step  string `json:"step,omitempty"`
	Round string `json:"round,omitempty"`
	// Why says, of a line that failed, what each name and function its expression uses came
	// to as it failed, such as "out.P1 = 0, in.B1 = 1".
	Why string `json:"why,omitempty"`
	// Reasons say the same in words, for students: what of the station was not as the line
	// wants it, named as the station names it, such as "Start lamp (out.P1) is off".
	Reasons []string `json:"reasons,omitempty"`
	// Instances are the modules the reasons name, by id, for the station to show them.
	Instances []string `json:"instances,omitempty"`
	// Missed says what the line expected and did not get, as "It did not happen within 30 s".
	Missed string `json:"missed,omitempty"`
	// Index is the line's place among the lines Lines plans, from 0. Extra marks a line it
	// does not plan, as a workpiece that could not be put in by a step without a line of its
	// own: it stands before the planned line of its Index.
	Index int  `json:"index"`
	Extra bool `json:"extra,omitempty"`
}

// Passed reports whether every line passed.
func Passed(checks []Check) bool {
	return len(checks) > 0 && !slices.ContainsFunc(checks, func(c Check) bool { return !c.OK })
}

// placed is a workpiece the run put into the station.
type placed struct {
	kind       string
	upsideDown bool
	taken      bool
}

type runner struct {
	// about are the modules that explain named, in order, for the line it explains.
	about    []string
	ctx      context.Context
	progress func(Check)
	ex       *model.ExerciseDef
	e        *engine.Engine
	plan     *model.Plan
	realTime bool
	started  func(Timing)
	checks   []Check
	next     int // the Index of the next planned line
	placed   map[int]*placed
	families map[string]string // kind to family
	lengths  map[string]float64
	cur      engine.Snapshot
	compiled map[string]model.Expr
	using    []string // conditions being compiled, against a condition that uses itself
	// terms are the names and functions each compiled expression uses, by its source, and
	// collect where those of the expression being compiled go.
	terms   map[string][]term
	collect *[]term
}

// term is a name or function an expression uses, as it is written, and what it comes to.
type term struct {
	label string
	f     model.Expr
}

// newRunner prepares a check of an exercise against a station's plan.
func newRunner(plan *model.Plan, ex *model.ExerciseDef) *runner {
	r := &runner{
		ctx: context.Background(), ex: ex, plan: plan, placed: map[int]*placed{},
		families: map[string]string{}, lengths: map[string]float64{}, compiled: map[string]model.Expr{}, terms: map[string][]term{},
	}
	for _, k := range plan.Scene.Workpieces.Kinds {
		r.families[k.ID] = k.Family
	}
	for _, s := range plan.Segments {
		r.lengths[s.Name] = s.Length
	}
	return r
}

// Options are how a check runs. With RealTime it waits for a station that runs on its own, as
// in the app or with a PLC over OPC UA, and the engine has to be running; otherwise it
// advances the engine itself. Either way, its times are the station's: a line's limit stands
// still while the station is paused, and passes faster at a higher speed. Progress hears of each line as it
// is checked, and Context stops a run, as a line that fails.
type Options struct {
	RealTime bool
	Progress func(Check)
	// Started hears of each line that takes time as the check comes to it.
	Started func(Timing)
	Context context.Context
}

// Timing is how long the line being checked takes, for showing how far it is: it started at
// Since of the station's time, in seconds, and has Limit seconds from then, for something to
// happen or, with Holds, to keep holding.
type Timing struct {
	// Index is the line's, as Lines gives it.
	Index int     `json:"index"`
	Since float64 `json:"since"`
	Limit float64 `json:"limit"`
	Holds bool    `json:"holds,omitempty"`
}

// Run checks a station that runs in the engine against an exercise, from where it is now. It
// stops at the first line that fails, as later lines would only repeat that. An error is an
// exercise that does not fit the station, such as one naming a state it does not have.
func Run(e *engine.Engine, ex *model.ExerciseDef, opts Options) ([]Check, error) {
	r := newRunner(e.Plan(), ex)
	r.ctx, r.progress, r.e, r.realTime = cmp.Or(opts.Context, context.Background()), opts.Progress, e, opts.RealTime
	r.started = opts.Started
	// Every expression is compiled before anything runs, so that a mistake in the exercise
	// shows at once and not half way through.
	if err := r.compileAll(ex.Steps, nil); err != nil {
		return nil, fmt.Errorf("exercise %s: %w", ex.ID, err)
	}
	r.steps(ex.Steps, nil, "")
	return r.checks, nil
}

// Lines are the lines a check of an exercise goes through, in order, before it runs: those of
// its steps, a repeat's once for each round, with {kind} and {place} filled in. A check that
// runs gives the same lines with their results, in the same order and with the same Index.
func Lines(plan *model.Plan, ex *model.ExerciseDef) []Check {
	r := newRunner(plan, ex)
	out := []Check{}
	var walk func(steps []model.StepDef, round map[string]string, within string)
	walk = func(steps []model.StepDef, round map[string]string, within string) {
		for i, s := range steps {
			at := stepPath(within, i)
			switch {
			case len(s.Repeat) > 0:
				for _, kind := range s.Repeat {
					walk(s.Steps, r.round(kind), at)
				}
			case s.Place != "" && s.Line != "", s.Until != "", s.Holds != "":
				src := fill(cmpOr(s.Until, s.Holds), round)
				out = append(out, Check{Line: cmpOr(fill(s.Line, round), src), Step: at, Round: round["kind"], Index: len(out)})
			}
		}
	}
	walk(ex.Steps, nil, "")
	return out
}

func (r *runner) compileAll(steps []model.StepDef, round map[string]string) error {
	for _, s := range steps {
		if len(s.Repeat) > 0 {
			for _, kind := range s.Repeat {
				if err := r.compileAll(s.Steps, r.round(kind)); err != nil {
					return err
				}
			}
			continue
		}
		for _, src := range []string{s.Until, s.Holds} {
			if src == "" {
				continue
			}
			if _, err := r.compile(fill(src, round)); err != nil {
				return err
			}
		}
	}
	return nil
}

// round is what {kind} and {place} stand for in a round of a repeat.
func (r *runner) round(kind string) map[string]string {
	out := map[string]string{"kind": kind}
	if rule := r.rule(kind, false); rule != nil {
		out["place"] = rule.Place
	}
	return out
}

func fill(s string, round map[string]string) string {
	for k, v := range round {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

// steps runs steps and reports whether all passed. within is the path of the step they are
// inside of, "" for the exercise's own.
func (r *runner) steps(steps []model.StepDef, round map[string]string, within string) bool {
	for i, s := range steps {
		if !r.step(s, round, stepPath(within, i)) {
			return false
		}
	}
	return true
}

// stepPath is the path of the i-th step inside the step at within, as Check.Step has it.
func stepPath(within string, i int) string {
	if within == "" {
		return strconv.Itoa(i + 1)
	}
	return within + "." + strconv.Itoa(i+1)
}

func (r *runner) step(s model.StepDef, round map[string]string, at string) bool {
	if r.ctx.Err() != nil {
		return false
	}
	line := fill(s.Line, round)
	c := Check{Step: at, Round: round["kind"]}
	switch {
	case len(s.Repeat) > 0:
		for _, kind := range s.Repeat {
			if !r.steps(s.Steps, r.round(kind), at) {
				return false
			}
		}
	case s.Place != "":
		return r.put(fill(s.Place, round), fill(s.Kind, round), s.UpsideDown, line, c)
	case s.Press != "":
		_ = r.e.SetControl(s.Press, true)
		r.advance(100 * time.Millisecond)
		_ = r.e.SetControl(s.Press, false)
		r.advance(100 * time.Millisecond)
	case s.Set != "":
		_ = r.e.SetControl(s.Set, s.On)
		r.advance(100 * time.Millisecond)
	case s.Wait > 0:
		r.advance(seconds(s.Wait))
	case s.Take:
		r.take()
	case s.Until != "":
		src := fill(s.Until, round)
		f, _ := r.compile(src)
		r.start(s.Within, false)
		c.Line, c.OK = cmpOr(line, src), r.until(r.cond(f), seconds(s.Within))
		c.Missed = fmt.Sprintf("It did not happen within %s s", number(s.Within))
		return r.record(c, src)
	case s.Holds != "":
		src := fill(s.Holds, round)
		f, _ := r.compile(src)
		r.start(s.For, true)
		c.Line, c.OK = cmpOr(line, src), r.holds(r.cond(f), seconds(s.For))
		c.Missed = fmt.Sprintf("It did not keep holding for %s s", number(s.For))
		return r.record(c, src)
	}
	return true
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// start says that the next line is being checked from now on, and how long it has.
func (r *runner) start(limit float64, holds bool) {
	if r.started != nil && r.ctx.Err() == nil {
		r.started(Timing{Index: r.next, Since: r.e.Now().Seconds(), Limit: limit, Holds: holds})
	}
}

// record keeps a line as checked. Of one that failed, not stopped, it says why, from what the
// expression src used came to in the last snapshot it was tried on.
func (r *runner) record(c Check, src string) bool {
	stopped := r.ctx.Err() != nil
	c.OK = c.OK && !stopped
	if !c.OK && !stopped && src != "" {
		r.about = nil
		c.Why, c.Reasons = r.why(src), r.explain(src)
		c.Instances = r.about
	} else {
		c.Missed = ""
	}
	c.Index = r.next
	if !c.Extra {
		r.next++
	}
	r.checks = append(r.checks, c)
	if r.progress != nil {
		r.progress(c)
	}
	return c.OK
}

// why says what each name and function an expression uses comes to now.
func (r *runner) why(src string) string {
	parts := make([]string, 0, len(r.terms[src]))
	for _, t := range r.terms[src] {
		parts = append(parts, t.label+" = "+number(t.f(nil)))
	}
	return strings.Join(parts, ", ")
}

// number writes a value as people read it, to three decimals at most.
func number(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

func (r *runner) cond(f model.Expr) func(engine.Snapshot) bool {
	return func(s engine.Snapshot) bool {
		r.cur = s
		return f(nil) >= 0.5
	}
}

// put places a workpiece with an action, and remembers it.
func (r *runner) put(action, kind string, upsideDown bool, line string, c Check) bool {
	before := map[int]bool{}
	for _, w := range r.e.Snapshot().Workpieces {
		before[w.ID] = true
	}
	args := map[string]string{"kind": kind}
	if upsideDown {
		args["upsideDown"] = "true"
	}
	if err := r.e.RunAction(action, args); err != nil {
		c.Line, c.Extra = fmt.Sprintf("%s: %v", cmpOr(line, "Place "+kind), err), line == ""
		return r.record(c, "")
	}
	for _, w := range r.e.Snapshot().Workpieces {
		if !before[w.ID] {
			r.placed[w.ID] = &placed{kind: kind, upsideDown: upsideDown}
		}
	}
	if line != "" {
		c.Line, c.OK = line, true
		return r.record(c, "")
	}
	return true
}

// take takes away by hand what waits where its rule wants it.
func (r *runner) take() {
	for _, w := range r.e.Snapshot().Workpieces {
		p := r.placed[w.ID]
		if p == nil || p.taken {
			continue
		}
		if rule := r.rule(p.kind, p.upsideDown); rule != nil && rule.WaitsAt != "" && r.waits(w, rule) {
			if r.e.TakeWorkpiece(w.ID) == nil {
				p.taken = true
			}
		}
	}
}

// rule is the first rule a workpiece matches, or nil.
func (r *runner) rule(kind string, upsideDown bool) *model.RuleDef {
	for i := range r.ex.Rules {
		rule := &r.ex.Rules[i]
		if (rule.Kind == "" || rule.Kind == kind) && (rule.Family == "" || rule.Family == r.families[kind]) &&
			(rule.UpsideDown == nil || *rule.UpsideDown == upsideDown) {
			return rule
		}
	}
	return nil
}

// waits reports whether a workpiece waits where a rule wants it: At mm along the transport,
// or without At at its end: where an end stop holds it, up to a workpiece and a half short of
// it, as where the belt stops once the sensor at its end sees a low cap.
func (r *runner) waits(w engineWorkpiece, rule *model.RuleDef) bool {
	if w.On != rule.WaitsAt {
		return false
	}
	if rule.At != nil {
		return math.Abs(w.S-*rule.At) <= 1
	}
	// At its end: within one and a half workpieces of it, by their length where they have one.
	along := r.plan.Scene.Workpieces.Diameter
	for _, k := range r.plan.Scene.Workpieces.Kinds {
		if k.ID == w.Kind && len(k.Size) == 2 {
			along = k.Size[0]
		}
	}
	return w.S >= r.lengths[rule.WaitsAt]-1.5*along-1
}

// rulesHold reports whether every workpiece placed so far is where its rule wants it: those
// to take by hand waiting or taken, and the others on where they end.
func (r *runner) rulesHold() bool {
	for id, p := range r.placed {
		if p.taken {
			continue
		}
		rule := r.rule(p.kind, p.upsideDown)
		if rule == nil {
			continue
		}
		i := slices.IndexFunc(r.cur.Workpieces, func(w engineWorkpiece) bool { return w.ID == id })
		if i < 0 {
			return false // lost
		}
		w := r.cur.Workpieces[i]
		if rule.WaitsAt != "" && !r.waits(w, rule) || rule.EndsOn != "" && w.On != rule.EndsOn {
			return false
		}
	}
	return true
}

// atOnce is how much of the station's time a check that advances the engine itself runs before
// it looks again whether it was stopped.
const atOnce = time.Second

// until and advance take the station's time. On a station that runs on its own they wait for
// it to have run that long, so a paused station holds them, rather than the wall clock.
func (r *runner) until(cond func(engine.Snapshot) bool, timeout time.Duration) bool {
	if !r.realTime {
		for ; timeout > atOnce && r.ctx.Err() == nil; timeout -= atOnce {
			if r.e.AdvanceUntil(cond, atOnce) {
				return true
			}
		}
		return r.ctx.Err() == nil && r.e.AdvanceUntil(cond, timeout)
	}
	deadline := r.e.Now() + timeout
	for r.ctx.Err() == nil {
		s := r.e.Snapshot()
		if cond(s) {
			return true
		}
		if seconds(s.Time) >= deadline {
			return false
		}
		r.sleep()
	}
	return cond(r.e.Snapshot())
}

// holds reports whether a condition holds all through a time.
func (r *runner) holds(cond func(engine.Snapshot) bool, d time.Duration) bool {
	const step = 20 * time.Millisecond
	for left := d; ; left -= step {
		if !cond(r.e.Snapshot()) {
			return false
		}
		if left <= 0 {
			return true
		}
		r.advance(min(step, left))
	}
}

func (r *runner) advance(d time.Duration) {
	if !r.realTime {
		for ; d > atOnce && r.ctx.Err() == nil; d -= atOnce {
			r.e.Advance(atOnce)
		}
		if r.ctx.Err() == nil {
			r.e.Advance(d)
		}
		return
	}
	for end := r.e.Now() + d; r.e.Now() < end && r.ctx.Err() == nil; {
		r.sleep()
	}
}

// sleep waits a little on a station that runs on its own, for it to move on.
func (r *runner) sleep() {
	select {
	case <-time.After(2 * time.Millisecond):
	case <-r.ctx.Done():
	}
}

// compile compiles an expression against the current snapshot, and keeps the names and
// functions it uses.
func (r *runner) compile(src string) (model.Expr, error) {
	if f, ok := r.compiled[src]; ok {
		return f, nil
	}
	var terms []term
	outer := r.collect
	r.collect = &terms
	f, err := model.CompileExpr(src, model.ExprEnv{Name: r.name, Call: r.call})
	r.collect = outer
	if err != nil {
		return nil, err
	}
	r.compiled[src], r.terms[src] = f, terms
	return f, nil
}

// use keeps a name or function as one the expression being compiled uses, once.
func (r *runner) use(label string, f model.Expr, err error) (model.Expr, error) {
	if err == nil && r.collect != nil && !slices.ContainsFunc(*r.collect, func(t term) bool { return t.label == label }) {
		*r.collect = append(*r.collect, term{label, f})
	}
	return f, err
}

func (r *runner) name(name string) (model.Expr, error) {
	f, err := r.lookup(name)
	return r.use(name, f, err)
}

func (r *runner) call(fn string, args []any) (model.Expr, error) {
	f, err := r.function(fn, args)
	parts := make([]string, len(args))
	for i, a := range args {
		if s, ok := a.(string); ok {
			parts[i] = strconv.Quote(s)
		} else {
			parts[i] = fmt.Sprint(a)
		}
	}
	return r.use(fn+"("+strings.Join(parts, ", ")+")", f, err)
}

func (r *runner) lookup(name string) (model.Expr, error) {
	switch name {
	case "step":
		return func([]float64) float64 {
			if r.cur.Step == nil {
				return -1
			}
			return float64(r.cur.Step.Number)
		}, nil
	case "lost":
		return func([]float64) float64 { return float64(r.cur.FellOff) }, nil
	case "hits":
		return func([]float64) float64 { return float64(len(r.cur.Hits)) }, nil
	}
	if src, ok := r.ex.Conditions[name]; ok {
		if slices.Contains(r.using, name) {
			return nil, fmt.Errorf("condition %s uses itself", name)
		}
		r.using = append(r.using, name)
		defer func() { r.using = r.using[:len(r.using)-1] }()
		f, err := model.CompileExpr(src, model.ExprEnv{Name: r.name, Call: r.call})
		if err != nil {
			return nil, fmt.Errorf("condition %s: %w", name, err)
		}
		return f, nil
	}
	if signal, ok := strings.CutPrefix(name, "out."); ok {
		addr, ok := r.plan.PLCOutput(signal)
		if !ok {
			return nil, fmt.Errorf("the PLC has no output %s", signal)
		}
		return func([]float64) float64 { return flag(r.cur.Outputs.Get(addr)) }, nil
	}
	if signal, ok := strings.CutPrefix(name, "in."); ok {
		addr, ok := r.plan.PLCInput(signal)
		if !ok {
			return nil, fmt.Errorf("the PLC has no input %s", signal)
		}
		return func([]float64) float64 { return flag(r.cur.Inputs.Get(addr)) }, nil
	}
	if i := r.plan.State(name); i >= 0 {
		return func([]float64) float64 { return r.cur.States[i] }, nil
	}
	return nil, fmt.Errorf("the station has no state, signal or condition %s", name)
}

func (r *runner) function(fn string, args []any) (model.Expr, error) {
	text := func(i int) (string, bool) {
		if i >= len(args) {
			return "", false
		}
		s, ok := args[i].(string)
		return s, ok
	}
	number := func(i int) (float64, bool) {
		if i >= len(args) {
			return 0, false
		}
		v, ok := args[i].(float64)
		return v, ok
	}
	switch fn {
	case "rules":
		if len(args) != 0 {
			return nil, errors.New("rules() takes nothing")
		}
		return func([]float64) float64 { return flag(r.rulesHold()) }, nil
	case "count":
		transport, ok := text(0)
		kind, hasKind := text(1)
		if !ok || len(args) > 2 || len(args) == 2 && !hasKind {
			return nil, errors.New(`count takes a transport and maybe a kind, as count("slide1.slide", "red")`)
		}
		if _, known := r.lengths[transport]; !known {
			return nil, fmt.Errorf("the station has no transport %s", transport)
		}
		return func([]float64) float64 {
			n := 0
			for _, w := range r.cur.Workpieces {
				if w.On == transport && (!hasKind || w.Kind == kind) {
					n++
				}
			}
			return float64(n)
		}, nil
	case "loads":
		transport, ok := text(0)
		kind, hasKind := text(1)
		if !ok || len(args) > 2 || len(args) == 2 && !hasKind {
			return nil, errors.New(`loads takes a transport and maybe a kind, as loads("conveyor.surface", "carton-large")`)
		}
		if _, known := r.lengths[transport]; !known {
			return nil, fmt.Errorf("the station has no transport %s", transport)
		}
		return func([]float64) float64 {
			n := 0
			for _, w := range r.cur.Workpieces {
				if w.On != transport {
					continue
				}
				for _, l := range w.Loads {
					if !hasKind || l.Kind == kind {
						n++
					}
				}
			}
			return float64(n)
		}, nil
	case "at":
		transport, ok := text(0)
		at, ok2 := number(1)
		tolerance, given := number(2)
		if !ok || !ok2 || len(args) > 3 || len(args) == 3 && !given {
			return nil, errors.New(`at takes a transport, mm along it and maybe a tolerance, as at("conveyor.surface", 65)`)
		}
		if _, known := r.lengths[transport]; !known {
			return nil, fmt.Errorf("the station has no transport %s", transport)
		}
		if !given {
			tolerance = 1
		}
		return func([]float64) float64 {
			return flag(slices.ContainsFunc(r.cur.Workpieces, func(w engineWorkpiece) bool {
				return w.On == transport && math.Abs(w.S-at) <= tolerance
			}))
		}, nil
	}
	return nil, fmt.Errorf("unknown function %s", fn)
}

func flag(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
