package exercise_test

import (
	"testing"

	"github.com/toblu96/taktwin/internal/exercise"
)

const fillingProgram = "programs/filling-line/cabinet"

// The example program of the filling line fills the three cups that wait at the separator by
// weight, lids them and takes them off at the end of the belt.
func TestTheExampleProgramFillsCups(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "fill-cups", fillingProgram)) {
		t.Fatal("the example does not fill the cups")
	}
}

// With a red lid between two white ones in the magazine, the example program steers the cup
// that gets it off onto the reject lane, and takes the two others off at the end.
func TestTheExampleProgramSortsOutCups(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "sort-out-cups", fillingProgram)) {
		t.Fatal("the example does not sort out the cup with the red lid")
	}
}
