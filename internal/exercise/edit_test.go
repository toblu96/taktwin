package exercise_test

import (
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
