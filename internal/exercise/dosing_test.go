package exercise_test

import (
	"testing"

	"github.com/toblu96/taktwin/internal/exercise"
)

const dosingProgram = "programs/dosing-line/cabinet"

// The example program of the dosing line fills the three cups that wait at the separator by
// weight, doses three tablets into each, lids them and takes them off at the end of the belt.
func TestTheExampleProgramFillsCups(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "fill-cups", dosingProgram)) {
		t.Fatal("the example does not fill the cups")
	}
}

// With a red lid between white ones in the magazine, the example program steers the cup that
// gets it off at the gate, the tipper empties it and sets it back onto the infeed, and it goes
// round again, so all three are taken off at the end.
func TestTheExampleProgramSortsOutCups(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "sort-out-cups", dosingProgram)) {
		t.Fatal("the example does not sort out the cup with the red lid")
	}
}

// With too few tablets in the tube for two cups, the example program sends the cup that runs
// short round again, and doses it in full once the tube is filled.
func TestTheExampleProgramDosesAShortCupAgain(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "dose-again", dosingProgram)) {
		t.Fatal("the example does not dose the short cup again")
	}
}
