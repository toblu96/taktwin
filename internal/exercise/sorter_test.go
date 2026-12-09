package exercise_test

import (
	"testing"

	"github.com/toblu96/taktwin/internal/exercise"
)

// The example program of the parcel sorting station tracks each parcel by the encoder from
// where it comes in, and sorts it by the code the scanner reads: A, B and C each to their
// own place, and a parcel with a torn label to the reject chute.
func TestTheExampleProgramSortsParcels(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "sort-parcels", "programs/parcel-sorting/cabinet")) {
		t.Fatal("the example does not sort the parcels")
	}
}
