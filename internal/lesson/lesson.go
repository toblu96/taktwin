// Package lesson tells whether a step of a lesson is done. It looks at what the machine does
// wherever it can: the student's program runs on a station of its own, as fast as the computer
// can, so that the student's station is left alone. Only where nothing can be seen yet does it
// look into the program, and it never compares texts. What it says when a step is not done comes
// from the compiler and from general rules, for any block and any signal.
package lesson

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/st"
)

// Verdict is whether a step is done, and otherwise what is missing, in a sentence or two.
type Verdict struct {
	OK  bool   `json:"ok"`
	Say string `json:"say"`
}

// Judge tells whether a program does what a step waits for: proj is the student's, with some of
// its files as given in texts, such as those being typed. ran says that the program was run, for
// a step that waits for it. A check runs only then too, unless look is set, which asks what would
// be missing. A step that waits for the student's own station is not for Judge.
func Judge(lib *model.Library, exerciseID string, step int, proj *plcprog.Project, texts map[string]string, ran, look bool) (Verdict, error) {
	bundle, ex, err := lib.LoadExercise(exerciseID)
	if err != nil {
		return Verdict{}, err
	}
	if step < 0 || step >= len(ex.Lesson) {
		return Verdict{}, fmt.Errorf("the lesson has no step %d", step+1)
	}
	goal := ex.Lesson[step].Until
	prog, diags, err := proj.BuildWith(texts)
	if err != nil {
		return Verdict{}, err
	}
	if prog == nil {
		for _, d := range diags {
			if d.Severity == st.SevError {
				return Verdict{Say: fmt.Sprintf("Line %d: %s.", d.Pos.Line, strings.TrimSuffix(d.Msg, "."))}, nil
			}
		}
		return Verdict{Say: "The program has a mistake."}, nil
	}
	sources, err := all(proj, texts)
	if err != nil {
		return Verdict{}, err
	}
	x := read(sources)
	for _, g := range []struct {
		block string
		calls bool
	}{{goal.Uses, false}, {goal.Calls, true}} {
		if g.block != "" {
			if why := x.uses(g.block, g.calls); why != "" {
				return Verdict{Say: why}, nil
			}
		}
	}
	if (goal.Runs || len(goal.Check) > 0) && !ran && !look {
		return Verdict{Say: "It has not run yet: press Run."}, nil
	}
	if len(goal.Check) == 0 {
		if goal.Runs && !ran {
			return Verdict{Say: "It has not run yet: press Run."}, nil
		}
		return Verdict{OK: true}, nil
	}
	return run(bundle, ex, goal, prog, proj, x)
}

// all gives the texts of a project's files, some as given.
func all(proj *plcprog.Project, texts map[string]string) (map[string]string, error) {
	files, err := proj.Files()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, f := range files {
		if t, ok := texts[f.Name]; ok {
			out[f.Name] = t
			continue
		}
		if out[f.Name], err = proj.Read(f.Name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// timed is a soft PLC on the simulation's time: each scan is one cycle of its task after the last.
type timed struct {
	*plcprog.Soft
	scans int64
}

func (c *timed) Scan(in plcio.Image) plcio.Image {
	c.scans++
	return c.Soft.Scan(in)
}

// run runs the program on a station of its own and checks what it does there.
func run(bundle *model.Bundle, ex *model.ExerciseDef, goal model.LessonGoal, prog *st.Program, proj *plcprog.Project, x source) (Verdict, error) {
	check := goal.Check
	e, err := engine.NewPreview(bundle)
	if err != nil {
		return Verdict{}, err
	}
	soft := &timed{Soft: plcprog.NewSoft("The lesson")}
	cycle := prog.Cycle()
	soft.UseClock(func() time.Duration { return time.Duration(soft.scans) * cycle })
	if err := soft.Download(prog, proj.Meta.Step); err != nil {
		return Verdict{}, err
	}
	if err := soft.Start(); err != nil {
		return Verdict{}, err
	}
	plan := e.Plan()
	if err := e.SetControllerFor(plan.PLCs[0], soft); err != nil {
		return Verdict{}, err
	}
	signals := plcprog.Signals(plan.Scene.PLC)
	t := &tape{ons: map[string]*span{}}
	for _, s := range signals {
		if !s.Input && (s.Type == "" || s.Type == "BOOL") {
			t.ons[s.Name] = &span{at: plcio.Addr{Byte: uint8(s.Byte), Bit: uint8(s.Bit)}}
		}
	}
	e.Record(t)
	d := *ex
	steps, from := Steps(check)
	d.Steps, d.Lesson = steps, nil
	lines, err := exercise.Run(e, &d, exercise.Options{})
	if err != nil {
		return Verdict{}, err
	}
	name := func(signal string) string {
		for _, s := range signals {
			if s.Name == signal {
				return cmpOr(proj.Meta.IO[s.Place()], cmpOr(s.Variable, s.Name))
			}
		}
		return signal
	}
	outputs := map[string]bool{}
	for s := range t.ons {
		outputs[strings.ToUpper(name(s))] = true
	}
	if exercise.Passed(lines) {
		if goal.ActionsFirst {
			if why := x.order(outputs); why != "" {
				return Verdict{Say: why}, nil
			}
		}
		return Verdict{OK: true}, nil
	}
	last := lines[len(lines)-1]
	// The checks have no rounds, so a line's step is its place, from 1.
	at, _ := strconv.Atoi(last.Step)
	if at < 1 || at > len(steps) {
		return Verdict{Say: fmt.Sprintf("“%s” did not pass.", last.Line)}, nil
	}
	about := outputsOf(steps[at-1])
	if len(about) > 0 {
		if why := x.hint(name(about[0]), outputs); why != "" {
			return Verdict{Say: why}, nil
		}
	}
	say := fmt.Sprintf("“%s” did not pass.", last.Line)
	for _, s := range about {
		say += " " + t.did(s, name(s), check[from[at-1]].Rhythm != nil)
	}
	// Where a step chain stopped is half of why. A line about the step itself needs no more.
	if now := e.Snapshot().Step; now != nil && len(x.chains) > 0 {
		say += x.at(int(now.Number), !stepName.MatchString(steps[at-1].Until+steps[at-1].Holds))
	}
	return Verdict{Say: strings.TrimSpace(say)}, nil
}

// Steps turns the check of a lesson's step into those of an exercise: a rhythm becomes a few
// times on and off, to let it begin, and then two rounds with their times. from has, for each of
// them, the place of the check it comes from.
func Steps(check []model.LessonCheck) (out []model.StepDef, from []int) {
	for i, c := range check {
		if c.Rhythm == nil {
			out, from = append(out, c.StepDef), append(from, i)
			continue
		}
		r, on := *c.Rhythm, c.Rhythm.Of
		off := "!" + on
		round := r.On + r.Off
		add := func(s model.StepDef) {
			s.Line = c.Line
			out, from = append(out, s), append(from, i)
		}
		for range 2 {
			add(model.StepDef{Until: on, Within: 2*round + 1})
			add(model.StepDef{Until: off, Within: 2*round + 1})
		}
		for range 2 {
			add(model.StepDef{Until: on, Within: r.Off + slack(r.Off)})
			add(model.StepDef{Holds: on, For: r.On - slack(r.On)})
			add(model.StepDef{Until: off, Within: 2 * slack(r.On)})
			add(model.StepDef{Holds: off, For: r.Off - slack(r.Off)})
		}
	}
	return out, from
}

// slack is how far a time may be off: a fifth of it, and not less than three cycles of a PLC.
func slack(s float64) float64 { return max(0.06, min(s/5, 0.1)) }

var stepName = regexp.MustCompile(`\bstep\b`)

var signalName = regexp.MustCompile(`\bout\.([A-Za-z_][A-Za-z0-9_]*)`)

// outputsOf are the outputs that a step looks at.
func outputsOf(s model.StepDef) []string {
	var out []string
	for _, m := range signalName.FindAllStringSubmatch(s.Until+" "+s.Holds, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// tape hears how long each output was on and off.
type tape struct{ ons map[string]*span }

type span struct {
	at   plcio.Addr
	on   bool
	from time.Duration
	// lasted are how long it was last on and off, once it was both.
	lasted map[bool]time.Duration
}

func (t *tape) Scanned(_ int, at time.Duration, _, out plcio.Image) {
	for _, s := range t.ons {
		if now := out.Get(s.at); now != s.on {
			if s.lasted == nil {
				s.lasted = map[bool]time.Duration{}
			}
			s.lasted[s.on] = at - s.from
			s.on, s.from = now, at
		}
	}
}

func (t *tape) Moved(time.Duration, func() engine.Snapshot) {}

// did says what an output did, in words: how long it was on and off where that is asked for, and
// otherwise whether it was on.
func (t *tape) did(signal, name string, rhythm bool) string {
	s := t.ons[signal]
	switch {
	case s == nil:
		return ""
	case s.lasted == nil:
		return name + " was off all the time."
	case rhythm && len(s.lasted) == 2:
		return fmt.Sprintf("%s was on for %s s and off for %s s.", name, secs(s.lasted[true]), secs(s.lasted[false]))
	case rhythm && s.on:
		return name + " came on and stayed on."
	case s.on:
		return name + " was on."
	}
	return name + " was off."
}

func secs(d time.Duration) string { return fmt.Sprintf("%.2g", d.Seconds()) }

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
