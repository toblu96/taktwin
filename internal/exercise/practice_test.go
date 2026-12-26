package exercise_test

import (
	"testing"

	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
)

// The example program of the practice stand runs a carton to the end of the belt on Start, asks
// for it to be taken away, and is then ready for the next.
func TestTheExampleProgramRunsACartonAlongTheBelt(t *testing.T) {
	e, ex, _ := withProgram(t, "first-program", "programs/practice-stand/cabinet")
	ex.Rules = []model.RuleDef{{Kind: "carton-large", WaitsAt: "belt.surface"}}
	step := func(line, until string) model.StepDef { return model.StepDef{Line: line, Until: until, Within: 15} }
	ex.Steps = []model.StepDef{
		{Place: "belt.put", Kind: "carton-large"},
		step("With a carton at the start, the Start lamp asks for Start", "in.B1 && out.P1"),
		{Press: "console.start"},
		step("The belt runs", "out.M1"),
		step("The carton is at the end, and the green light asks for it to be taken", "in.B2 && out.P3 && !out.M1"),
		{Take: true},
		step("The stand is ready for the next", "step == 0 && !out.P3 && lost == 0"),
	}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !exercise.Passed(checks) {
		t.Fatalf("%+v", checks[len(checks)-1])
	}
}
