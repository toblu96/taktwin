package exercise_test

import (
	"context"
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
)

// running runs a station on its own, as the app does, until the test ends.
func running(t *testing.T, e *engine.Engine) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.Run(ctx, 33*time.Millisecond, func(engine.Snapshot) {})
	}()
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
