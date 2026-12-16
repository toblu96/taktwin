package exercise_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/softplc"
)

// idlePallets runs the pallet loading station with a PLC that does nothing.
func idlePallets(t *testing.T) *engine.Engine {
	t.Helper()
	lib := model.NewLibrary(catalog.Reference, catalog.Base)
	bundle, err := lib.Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(bundle, softplc.Idle{})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// A failed line says which step gave it, the round of a repeat it ran in, and what the names
// and functions of its expression came to as it failed, for whoever writes the exercise.
func TestAFailedLineSaysWhichStepAndWhy(t *testing.T) {
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Place: "conveyor.put", Kind: "pallet", Line: "A pallet goes on"},
		{Repeat: []string{"carton-small"}, Steps: []model.StepDef{
			{Wait: 0.1},
			{Line: "Two {kind}s are on the conveyor", Until: `count("conveyor.surface", "{kind}") == 2 && !lost`, Within: 0.2},
		}},
	}}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 {
		t.Fatalf("checks = %+v, want the place and the failed line", checks)
	}
	if c := checks[0]; !c.OK || c.Step != "1" || c.Round != "" || c.Why != "" {
		t.Errorf("first = %+v, want step 1 passed", c)
	}
	c := checks[1]
	if c.OK || c.Step != "2.2" || c.Round != "carton-small" || c.Line != "Two carton-smalls are on the conveyor" {
		t.Errorf("second = %+v, want step 2.2 of the round carton-small failed", c)
	}
	if c.Why != `count("conveyor.surface", "carton-small") = 0, lost = 0` {
		t.Errorf("why = %q", c.Why)
	}
}

// Problems name what an exercise asks of a station it does not have, where in the exercise it
// is, before a check runs: a place, a button, a transport, a kind, or an expression that does
// not compile.
func TestProblemsSayWhereAnExerciseDoesNotFitItsStation(t *testing.T) {
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading",
		Conditions: map[string]string{"ready": "in.NOPE"},
		Rules: []model.RuleDef{
			{Kind: "pallet", EndsOn: "conveyor.surface"},
			{Kind: "crate", WaitsAt: "nowhere"},
			{Kind: "carton-small"},
		},
		Steps: []model.StepDef{
			{Place: "conveyor.put", Kind: "pallet"},
			{Place: "conveyor.takeAway", Kind: "pallet"},
			{Press: "console.go"},
			{Repeat: []string{"carton-small", "carton-large"}, Steps: []model.StepDef{
				{Until: `count("{kind}") > 0`, Within: 1},
			}},
			{Until: "ready", Within: 1},
			{Take: true},
		},
	}
	got := exercise.Problems(e.Plan(), ex)
	want := []struct{ section, path, text string }{
		{"conditions", "ready", "the PLC has no input NOPE"},
		{"rules", "2", "no workpiece kind crate"},
		{"rules", "2", "no transport nowhere"},
		{"rules", "3", "either where a workpiece ends or where it waits"},
		{"steps", "2", "no place conveyor.takeAway"},
		{"steps", "3", "no button or switch console.go"},
		{"steps", "4.1", "no transport carton-small"},
		{"steps", "4.1", "no transport carton-large"},
		{"steps", "5", "the PLC has no input NOPE"},
	}
	if len(got) != len(want) {
		t.Fatalf("problems = %+v, want %d", got, len(want))
	}
	for i, w := range want {
		if g := got[i]; g.Section != w.section || g.Path != w.path || !strings.Contains(g.Text, w.text) {
			t.Errorf("problem %d = %+v, want %s %s %q", i, g, w.section, w.path, w.text)
		}
	}
	if fine := exercise.Problems(e.Plan(), &model.ExerciseDef{Steps: []model.StepDef{{Until: "!lost", Within: 1}}}); len(fine) != 0 {
		t.Errorf("a fitting exercise has problems: %+v", fine)
	}
}

// Rules that no step reads are a problem, as they change nothing in a check, and a step that
// reads them, in any of the ways it can, makes them fine.
func TestRulesThatNoStepUsesAreAProblem(t *testing.T) {
	e := idlePallets(t)
	rules := []model.RuleDef{{Kind: "pallet", EndsOn: "conveyor.surface"}, {Kind: "carton-large", EndsOn: "conveyor.surface"}}
	unused := exercise.Problems(e.Plan(), &model.ExerciseDef{Rules: rules, Steps: []model.StepDef{{Until: "!lost", Within: 1}}})
	if len(unused) != 2 {
		t.Fatalf("unused rules gave %+v", unused)
	}
	for i, p := range unused {
		if p.Section != "rules" || p.Path != strconv.Itoa(i+1) || !strings.Contains(p.Text, "no step uses the rules") {
			t.Errorf("unused rule %d gave %+v", i+1, p)
		}
	}
	for name, ex := range map[string]*model.ExerciseDef{
		"a line":      {Rules: rules, Steps: []model.StepDef{{Until: "rules()", Within: 1}}},
		"a condition": {Rules: rules, Conditions: map[string]string{"placed": "rules() && !lost"}, Steps: []model.StepDef{{Until: "placed", Within: 1}}},
		"take away":   {Rules: rules, Steps: []model.StepDef{{Take: true}}},
		"a place":     {Rules: rules, Steps: []model.StepDef{{Repeat: []string{"pallet"}, Steps: []model.StepDef{{Line: "It waits at {place}", Until: "!lost", Within: 1}}}}},
	} {
		if got := exercise.Problems(e.Plan(), ex); len(got) != 0 {
			t.Errorf("rules used in %s gave %+v", name, got)
		}
	}
}

// A rule after one that takes every workpiece it would is a problem, as no workpiece ever
// follows it: the first rule a workpiece fits is the one it follows. One that takes fewer, or
// others, is fine.
func TestARuleThatAnEarlierOneCoversIsAProblem(t *testing.T) {
	e := idlePallets(t)
	upsideDown := true
	kind := e.Plan().Scene.Workpieces.Kinds[0]
	for _, c := range []struct {
		name    string
		before  model.RuleDef
		after   model.RuleDef
		covered bool
	}{
		{"any after any", model.RuleDef{}, model.RuleDef{}, true},
		{"a kind after any", model.RuleDef{}, model.RuleDef{Kind: kind.ID}, true},
		{"a kind after its family", model.RuleDef{Family: kind.Family}, model.RuleDef{Kind: kind.ID}, true},
		{"upside down after either side", model.RuleDef{Kind: kind.ID}, model.RuleDef{Kind: kind.ID, UpsideDown: &upsideDown}, true},
		{"any after a kind", model.RuleDef{Kind: kind.ID}, model.RuleDef{}, false},
		{"either side after upside down", model.RuleDef{UpsideDown: &upsideDown}, model.RuleDef{}, false},
		{"another kind", model.RuleDef{Kind: kind.ID}, model.RuleDef{Kind: "other"}, false},
	} {
		c.before.EndsOn, c.after.EndsOn = "conveyor.surface", "conveyor.surface"
		ex := &model.ExerciseDef{Rules: []model.RuleDef{c.before, c.after}, Steps: []model.StepDef{{Until: "rules()", Within: 1}}}
		covered := slices.ContainsFunc(exercise.Problems(e.Plan(), ex), func(p exercise.Problem) bool {
			return p.Path == "2" && strings.Contains(p.Text, "rule 1 already takes every workpiece")
		})
		if covered != c.covered {
			t.Errorf("%s: covered = %v", c.name, covered)
		}
	}
}

// An expression is worked out on the running station as it is now, with the exercise's
// conditions, for whoever writes it to see what it comes to.
func TestAnExpressionIsEvaluatedOnTheRunningStation(t *testing.T) {
	e := idlePallets(t)
	if err := e.RunAction("conveyor.put", map[string]string{"kind": "pallet"}); err != nil {
		t.Fatal(err)
	}
	ex := &model.ExerciseDef{
		Conditions: map[string]string{"pallets": `count("conveyor.surface", "pallet")`},
		Rules:      []model.RuleDef{{Kind: "pallet", EndsOn: "cartons.surface"}},
	}
	got := exercise.Evaluate(e, ex, []string{"pallets * 2", "lost", "rules()", "in.NOPE"})
	if got[0].Value != 2 || got[0].Error != "" {
		t.Errorf("pallets * 2 = %+v, want 2", got[0])
	}
	if got[1].Value != 0 {
		t.Errorf("lost = %+v, want 0", got[1])
	}
	if got[2].Value != 0 {
		t.Errorf("rules() = %+v, want 0: the pallet is not where its rule wants it", got[2])
	}
	if !strings.Contains(got[3].Error, "no input NOPE") {
		t.Errorf("in.NOPE = %+v, want an error", got[3])
	}
}

// The lines of a check are known before it runs, a repeat's once for each round, so the whole
// grading sheet can show from the start; a check gives the same lines with their results.
func TestTheLinesOfACheckAreKnownBeforeItRuns(t *testing.T) {
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Place: "conveyor.put", Kind: "pallet", Line: "A pallet goes on"},
		{Place: "cartons.put", Kind: "carton-small"},
		{Repeat: []string{"carton-small", "carton-small"}, Steps: []model.StepDef{
			{Wait: 0.1},
			{Line: "A {kind} is seen", Holds: "!lost", For: 0.1},
		}},
		{Until: "lost == 0", Within: 1},
	}}
	plan := exercise.Lines(e.Plan(), ex)
	want := []string{"A pallet goes on", "A carton-small is seen", "A carton-small is seen", "lost == 0"}
	if len(plan) != len(want) {
		t.Fatalf("plan = %+v", plan)
	}
	for i, l := range plan {
		if l.Line != want[i] || l.Index != i {
			t.Errorf("planned line %d = %+v, want %q", i, l, want[i])
		}
	}
	if plan[1].Step != "3.2" || plan[1].Round != "carton-small" {
		t.Errorf("a repeat's line = %+v", plan[1])
	}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != len(plan) {
		t.Fatalf("checks = %+v", checks)
	}
	for i, c := range checks {
		if c.Line != plan[i].Line || c.Step != plan[i].Step || c.Index != plan[i].Index || c.Extra {
			t.Errorf("checked %+v, planned %+v", c, plan[i])
		}
	}
}

// A workpiece that cannot be put in by a step without a line of its own fails the check with
// a line the plan does not have, standing before the planned line that would have come next.
func TestALineThatWasNotPlannedSaysWhereItStands(t *testing.T) {
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Line: "Nothing is lost", Until: "lost == 0", Within: 1},
		{Place: "nowhere.put", Kind: "pallet"},
		{Line: "Still nothing is lost", Until: "lost == 0", Within: 1},
	}}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 || !checks[0].OK || checks[1].OK || !checks[1].Extra || checks[1].Index != 1 || checks[1].Step != "2" {
		t.Fatalf("checks = %+v", checks)
	}
}

// A failed line says in words what of the station was not as it should be, named as the
// station names it: by the descriptions of the PLC's signals and the names of its modules,
// through the conditions the line uses, to the part that failed. It also names the module
// that part is of, the lamp's console or the sensor's magazine, for the station to show it.
func TestAFailedLineSaysInWordsWhatWasWrong(t *testing.T) {
	for _, c := range []struct{ until, want, module string }{
		{"out.P1 && !lost", "Start lamp (out.P1) is off", "console"},
		{"base", "Start lamp (out.P1) is off", "console"},
		{`count("conveyor.surface", "pallet") == 1`, "The number of workpieces of kind Pallet on Pallet conveyor, surface is 0, but should be 1", "conveyor"},
		{"!in.B4", "Magazine pusher back (in.B4) is on", "magazine"},
		{`at("conveyor.surface", 2400, 5)`, "No workpiece is at 2400 mm along Pallet conveyor, surface", "conveyor"},
		{"lost > 0", "The number of workpieces lost is 0, but should be more than 0", ""},
	} {
		e := idlePallets(t)
		ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading",
			Conditions: map[string]string{"base": "!out.M1 && !out.M2 && in.B4 && out.P1"},
			Steps:      []model.StepDef{{Wait: 0.5}, {Line: "A line", Until: c.until, Within: 0.1}}}
		checks, err := exercise.Run(e, ex, exercise.Options{})
		if err != nil {
			t.Fatal(err)
		}
		last := checks[len(checks)-1]
		if got := last.Reasons; len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: reasons %q, want %q", c.until, got, c.want)
		}
		if got := strings.Join(last.Instances, ","); got != c.module {
			t.Errorf("%s: modules %q, want %q", c.until, got, c.module)
		}
	}
}
