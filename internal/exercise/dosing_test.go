package exercise_test

import (
	"testing"
	"time"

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

// When a machine down the line waits, for tablets in the doser's tube or for lids in the
// magazine, the cups queue up before it, and the example program lets no cup go into a queue
// with no room for it, where the stop behind it would close onto it.
func TestTheExampleProgramLetsCupsGoOnlyWhereThereIsRoom(t *testing.T) {
	for _, starve := range []string{"doser", "placer"} {
		t.Run(starve, func(t *testing.T) {
			e, _, _ := withProgram(t, "fill-cups", dosingProgram)
			if starve != "placer" {
				for range 10 {
					if err := e.RunAction("placer.fill", map[string]string{"kind": "lid-white"}); err != nil {
						t.Fatal(err)
					}
					e.Advance(300 * time.Millisecond)
				}
			}
			if starve != "doser" {
				for range 30 {
					if err := e.RunAction("doser.fill", map[string]string{"kind": "tablet"}); err != nil {
						t.Fatal(err)
					}
					e.Advance(100 * time.Millisecond)
				}
			}
			if err := e.RunAction("infeed.put", map[string]string{"kind": "cup"}); err != nil {
				t.Fatal(err)
			}
			if err := e.SetControl("console.start", true); err != nil {
				t.Fatal(err)
			}
			e.Advance(500 * time.Millisecond)
			_ = e.SetControl("console.start", false)
			// Cups until the infeed belt has no room for another.
			for range 12 {
				e.Advance(4 * time.Second)
				if err := e.RunAction("infeed.put", map[string]string{"kind": "cup"}); err != nil {
					break
				}
			}
			for range 120 {
				e.Advance(time.Second)
				if hits := e.Snapshot().Hits; len(hits) > 0 {
					t.Fatalf("at %.0f s: %v", e.Snapshot().Time, hits)
				}
			}
		})
	}
}
