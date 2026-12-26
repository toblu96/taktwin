package exercise

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
)

// Problem is something in an exercise that does not fit its station, found before a check
// runs, for whoever writes the exercise to fix: a name the station lacks, or an expression
// that does not compile.
type Problem struct {
	// Section is where it is: "steps", "rules", "conditions" or "unlocks".
	Section string `json:"section"`
	// Path is the step, as Check.Step has it, the rule, counted from 1, the condition's name,
	// or the key of an item open to students, as pin:belt/io.T.I2.
	Path string `json:"path"`
	Text string `json:"text"`
}

// Problems lists what in an exercise does not fit a station's plan, in the order of the
// exercise: its conditions, rules and steps. A step inside a repeat is looked at in each of
// its rounds, and a problem said once.
func Problems(plan *model.Plan, ex *model.ExerciseDef) []Problem {
	r := newRunner(plan, ex)
	out := []Problem{}
	add := func(section, path, text string) {
		p := Problem{Section: section, Path: path, Text: text}
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(ex.Conditions)) {
		if _, err := model.CompileExpr(ex.Conditions[name], model.ExprEnv{Name: r.name, Call: r.call}); err != nil {
			add("conditions", name, plain(ex.Conditions[name], err))
		}
	}
	for i, rule := range ex.Rules {
		path := strconv.Itoa(i + 1)
		if rule.Kind != "" {
			if _, ok := r.families[rule.Kind]; !ok {
				add("rules", path, fmt.Sprintf("the station has no workpiece kind %s", rule.Kind))
			}
		}
		if rule.Family != "" && !slices.Contains(slices.Collect(maps.Values(r.families)), rule.Family) {
			add("rules", path, fmt.Sprintf("the station has no workpieces of the family %s", rule.Family))
		}
		if j := slices.IndexFunc(ex.Rules[:i], func(before model.RuleDef) bool { return covers(before, rule, r.families) }); j >= 0 {
			add("rules", path, fmt.Sprintf("rule %d already takes every workpiece this one would: the first rule a workpiece fits is the one it follows", j+1))
		}
		switch {
		case (rule.EndsOn == "") == (rule.WaitsAt == ""):
			add("rules", path, "a rule says either where a workpiece ends or where it waits")
		case !r.transport(rule.EndsOn + rule.WaitsAt):
			add("rules", path, fmt.Sprintf("the station has no transport %s", rule.EndsOn+rule.WaitsAt))
		}
	}
	if !usesRules(ex) {
		for i := range ex.Rules {
			add("rules", strconv.Itoa(i+1), "no step uses the rules: a Check line with rules() tests them, and Take away takes what waits where they say")
		}
	}
	r.problems(ex.Steps, nil, "", add)
	return out
}

// usesRules says whether the exercise reads its rules anywhere: in a line with rules(), itself
// or through a condition, in Take away, or in {place} inside a repeat. Rules that nothing reads
// change nothing in a check.
func usesRules(ex *model.ExerciseDef) bool {
	for _, c := range ex.Conditions {
		if strings.Contains(c, "rules(") {
			return true
		}
	}
	var walk func(steps []model.StepDef) bool
	walk = func(steps []model.StepDef) bool {
		for _, s := range steps {
			if s.Take || strings.Contains(s.Until+s.Holds, "rules(") || strings.Contains(s.Line+s.Place+s.Kind+s.Until+s.Holds, "{place}") || walk(s.Steps) {
				return true
			}
		}
		return false
	}
	return walk(ex.Steps)
}

// covers says whether every workpiece that fits rule b also fits rule a, as when a names no
// kind, family or side at all. families gives each kind its family.
func covers(a, b model.RuleDef, families map[string]string) bool {
	kind := a.Kind == "" || a.Kind == b.Kind
	family := a.Family == "" || a.Family == b.Family || b.Kind != "" && families[b.Kind] == a.Family
	side := a.UpsideDown == nil || b.UpsideDown != nil && *a.UpsideDown == *b.UpsideDown
	return kind && family && side
}

// transport says whether the station has a transport of that name.
func (r *runner) transport(name string) bool {
	_, ok := r.lengths[name]
	return ok
}

// problems adds what in steps does not fit the station, in a round of a repeat or none.
func (r *runner) problems(steps []model.StepDef, round map[string]string, within string, add func(section, path, text string)) {
	for i, s := range steps {
		at := stepPath(within, i)
		kind := func(k string) {
			if _, ok := r.families[k]; k != "" && !ok {
				add("steps", at, fmt.Sprintf("the station has no workpiece kind %s", k))
			}
		}
		switch {
		case len(s.Repeat) > 0:
			for _, k := range s.Repeat {
				kind(k)
				r.problems(s.Steps, r.round(k), at, add)
			}
		case s.Place != "":
			if a, ok := r.plan.Actions[fill(s.Place, round)]; !ok || a.Type != "placeWorkpiece" {
				add("steps", at, fmt.Sprintf("the station has no place %s to put workpieces in", fill(s.Place, round)))
			}
			kind(fill(s.Kind, round))
		case s.Press != "" || s.Set != "":
			name := s.Press + s.Set
			if _, ok := r.plan.Controls[name]; !ok {
				add("steps", at, fmt.Sprintf("the station has no button or switch %s", name))
			}
		case s.Until != "" || s.Holds != "":
			src := fill(s.Until+s.Holds, round)
			if _, err := r.compile(src); err != nil {
				add("steps", at, plain(src, err))
			}
		}
	}
}

// plain is what is wrong with an expression, without the expression itself, which the row it
// is about shows: "the PLC has no input B9" rather than in "in.B9": the PLC has no input B9.
func plain(src string, err error) string {
	return strings.TrimPrefix(err.Error(), fmt.Sprintf("in %q: ", src))
}

// Value is what an expression comes to, or why it cannot be worked out.
type Value struct {
	Value float64 `json:"value"`
	Error string  `json:"error,omitempty"`
}

// Watch gives a function that tells whether an expression holds in a snapshot of a station.
func Watch(plan *model.Plan, ex *model.ExerciseDef, src string) (func(engine.Snapshot) bool, error) {
	r := newRunner(plan, ex)
	f, err := r.compile(src)
	if err != nil {
		return nil, err
	}
	return r.cond(f), nil
}

// Evaluate works expressions out on a station as it is now, with an exercise's conditions and
// rules, as a check would at this moment. Outside a check no workpiece was put in by one, so
// rules() takes every workpiece on the station as put in.
func Evaluate(e *engine.Engine, ex *model.ExerciseDef, exprs []string) []Value {
	r := newRunner(e.Plan(), ex)
	r.e, r.cur = e, e.Snapshot()
	for _, w := range r.cur.Workpieces {
		r.placed[w.ID] = &placed{kind: w.Kind, upsideDown: w.UpsideDown}
	}
	out := make([]Value, len(exprs))
	for i, src := range exprs {
		f, err := r.compile(src)
		if err != nil {
			out[i].Error = err.Error()
			continue
		}
		out[i].Value = f(nil)
	}
	return out
}
