package exercise_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
)

// running runs a station for a check on the wall clock, as the app does, until the test ends.
func running(t *testing.T, e *engine.Engine) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.Run(ctx, 33*time.Millisecond, func(engine.Snapshot) {})
	}()
	e.BeginCheck()
	t.Cleanup(func() {
		cancel()
		<-done
	})
}

// A line's time limit is the station's time, so a station that is paused while it is checked,
// to look at it, does not fail the line: the limit runs on once the station does.
func TestAPausedStationHoldsALinesTimeLimit(t *testing.T) {
	e := idlePallets(t)
	e.SetPaused(true)
	running(t, e)
	time.AfterFunc(400*time.Millisecond, func() { e.SetPaused(false) })
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Line: "The start lamp asks for Start", Until: "out.P1", Within: 0.2},
	}}
	start := time.Now()
	checks, err := exercise.Run(e, ex, exercise.Options{RealTime: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 1 || checks[0].OK {
		t.Fatalf("checks = %+v, want the line failed", checks)
	}
	if took := time.Since(start); took < 550*time.Millisecond {
		t.Errorf("the line failed after %v, while the station was paused for 400 ms of it", took)
	}
	if now := e.Now(); now < 200*time.Millisecond {
		t.Errorf("the line failed at %v of the station's time, before its limit of 0.2 s", now)
	}
}

// At twice the speed, a wait of a second of the station's time takes half a second.
func TestAWaitTakesTheStationsTime(t *testing.T) {
	e := idlePallets(t)
	e.SetSpeed(2)
	running(t, e)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Wait: 1},
		{Line: "Nothing is lost", Until: "!lost", Within: 0.1},
	}}
	start := time.Now()
	checks, err := exercise.Run(e, ex, exercise.Options{RealTime: true})
	if err != nil {
		t.Fatal(err)
	}
	took := time.Since(start)
	if len(checks) == 0 || !checks[len(checks)-1].OK {
		t.Fatalf("checks = %+v", checks)
	}
	if took < 450*time.Millisecond || took > 800*time.Millisecond {
		t.Errorf("a wait of 1 s at 2× took %v, want about 500 ms", took)
	}
	if now := e.Now(); now < time.Second {
		t.Errorf("the wait ended at %v of the station's time", now)
	}
}

// A line that takes time says when it starts, by the station's time, and how long it has, so
// that whoever watches the check sees how far it is. Steps that are no line say nothing.
func TestALineSaysHowLongItHas(t *testing.T) {
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Wait: 0.5},
		{Line: "Nothing is lost", Until: "!lost", Within: 3},
		{Line: "Nothing gets lost", Holds: "!lost", For: 2},
		{Line: "The start lamp asks for Start", Until: "out.P1", Within: 1.5},
	}}
	var got []exercise.Timing
	checks, err := exercise.Run(e, ex, exercise.Options{Started: func(s exercise.Timing) { got = append(got, s) }})
	if err != nil {
		t.Fatal(err)
	}
	want := []exercise.Timing{{Index: 0, Since: 0.5, Limit: 3}, {Index: 1, Since: 0.5, Limit: 2, Holds: true}, {Index: 2, Since: 2.5, Limit: 1.5}}
	if !slices.Equal(got, want) {
		t.Errorf("timings %+v, want %+v", got, want)
	}
	// The last line had its whole limit, though the check looks every second whether it was stopped.
	if n := len(checks); n != 3 || checks[n-1].OK || e.Now() != 4*time.Second {
		t.Errorf("%+v at %v, want the last line failed at 4 s", checks, e.Now())
	}
}

// A check in simulated time stops soon after it is told to, also in the middle of a line.
func TestACheckInSimulatedTimeStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	e := idlePallets(t)
	ex := &model.ExerciseDef{ID: "try", Station: "pallet-loading", Steps: []model.StepDef{
		{Line: "The start lamp asks for Start", Until: "out.P1", Within: 1e6},
	}}
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	if _, err := exercise.Run(e, ex, exercise.Options{Context: ctx}); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("it stopped after %v", took)
	}
}
