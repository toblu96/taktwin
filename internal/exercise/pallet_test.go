package exercise_test

import (
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/plcio"
)

const palletProgram = "programs/pallet-loading/cabinet"

// blind hides some of the station's inputs from the PLC, as sensors that no longer switch.
type blind struct {
	*clocked
	hidden plcio.Image
}

func (b *blind) Scan(in plcio.Image) plcio.Image {
	for i := range in {
		in[i] &^= b.hidden[i]
	}
	return b.clocked.Scan(in)
}

// palletLine is the pallet loading station with its example program, and what its tests do
// to it.
type palletLine struct {
	*testing.T
	*engine.Engine
	plc *blind
}

// newPalletLine has two pallets in the magazine, and its program running.
func newPalletLine(t *testing.T) *palletLine {
	t.Helper()
	e, _, soft := withProgram(t, "load-a-pallet", palletProgram)
	l := &palletLine{T: t, Engine: e, plc: &blind{clocked: soft}}
	e.SetController(l.plc)
	for range 2 {
		l.do("magazine.fill", "pallet")
		e.Advance(time.Second)
	}
	return l
}

func (l *palletLine) do(action, kind string) {
	l.Helper()
	if err := l.RunAction(action, map[string]string{"kind": kind}); err != nil {
		l.Fatal(err)
	}
}

// set switches a control of the console.
func (l *palletLine) set(control string, on bool) {
	l.Helper()
	if err := l.SetControl("console."+control, on); err != nil {
		l.Fatal(err)
	}
}

func (l *palletLine) press(button string) {
	l.Helper()
	l.set(button, true)
	l.Advance(300 * time.Millisecond)
	l.set(button, false)
	l.Advance(300 * time.Millisecond)
}

// step is the step the program's chain is in.
func (l *palletLine) step() int { return int(l.plc.Step().Number) }

// out is whether an output is on.
func (l *palletLine) out(name string) bool {
	l.Helper()
	a, ok := l.Plan().PLCOutput(name)
	if !ok {
		l.Fatalf("no output %s", name)
	}
	return l.Snapshot().Outputs.Get(a)
}

// flashes is whether an output goes on and off within two seconds.
func (l *palletLine) flashes(name string) bool {
	l.Helper()
	on, off := false, false
	for range 20 {
		l.Advance(100 * time.Millisecond)
		if l.out(name) {
			on = true
		} else {
			off = true
		}
	}
	return on && off
}

// until lets the station run until something holds, and puts cartons onto the belt whenever
// it is free, when feed is set.
func (l *palletLine) until(what string, within time.Duration, feed bool, holds func() bool) {
	l.Helper()
	for end := l.Now() + within; !holds(); {
		if l.Now() >= end {
			l.Fatalf("%s: not within %v; step %d, hits %v, workpieces %+v", what, within, l.step(), l.Snapshot().Hits, l.Snapshot().Workpieces)
		}
		if feed && l.step() == 100 && !l.occupied("cartons.surface") {
			l.do("cartons.put", "carton-large")
		}
		l.Advance(100 * time.Millisecond)
	}
}

func (l *palletLine) occupied(transport string) bool {
	for _, w := range l.Snapshot().Workpieces {
		if w.On == transport {
			return true
		}
	}
	return false
}

// takeOff takes the workpieces on a transport away by hand.
func (l *palletLine) takeOff(transport string) {
	l.Helper()
	for _, w := range l.Snapshot().Workpieces {
		if w.On == transport {
			if err := l.TakeWorkpiece(w.ID); err != nil {
				l.Fatal(err)
			}
		}
	}
	l.Advance(500 * time.Millisecond)
}

// stopAndReset presses the emergency stop, releases it and presses Reset, and gives the
// pusher the time to go back.
func (l *palletLine) stopAndReset() {
	l.Helper()
	l.set("estop", true)
	l.Advance(time.Second)
	if !l.out("P4") || !l.out("P2") || l.out("P1") {
		l.Error("without power, the amber light and the reset lamp are on, and the start lamp is off")
	}
	l.set("estop", false)
	l.press("reset")
	l.Advance(5 * time.Second)
}

// ready checks that the station waits in its first step for Start, with its start lamp on.
func (l *palletLine) ready() {
	l.Helper()
	if l.step() != 10 || !l.out("P1") {
		l.Fatalf("the station is not ready: step %d, start lamp %v", l.step(), l.out("P1"))
	}
}

// loadsAPallet presses Start and checks that a pallet with eight cartons arrives at the end.
func (l *palletLine) loadsAPallet() {
	l.Helper()
	l.ready()
	l.press("start")
	l.until("a full pallet at the end", 5*time.Minute, true, func() bool { return l.step() == 10 })
	for _, w := range l.Snapshot().Workpieces {
		if w.On == "conveyor.surface" && len(w.Loads) == 8 {
			return
		}
	}
	l.Fatalf("no full pallet at the end: %+v", l.Snapshot().Workpieces)
}

// After an emergency stop in the middle of a run, the start lamp and a flashing amber light
// ask for Start, which takes the gantry home and runs the pallet to the end of the conveyor.
// There it has to be taken away, as it is not full, and then the station loads the next one.
func TestThePalletLineCarriesOnAfterAnEmergencyStop(t *testing.T) {
	for name, at := range map[string]int{
		"with the pallet between the sensors": 40,
		"with the mast down":                  140,
		"with a carton in the air":            190,
		"over the pallet":                     210,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l := newPalletLine(t)
			l.press("start")
			l.until("the step to stop in", 2*time.Minute, true, func() bool { return l.step() == at })
			l.Advance(700 * time.Millisecond)
			if l.step() != at {
				t.Fatalf("the stop comes in step %d, not %d", l.step(), at)
			}
			l.stopAndReset()
			l.ready()
			if !l.flashes("P4") {
				t.Error("the amber light does not flash for the run that was cut short")
			}

			l.press("start")
			if l.step() == 10 {
				t.Fatal("Start does nothing though its lamp is on")
			}
			l.until("the conveyor clear", time.Minute, false, func() bool { return l.step() == 10 })
			if l.out("P1") || !l.out("P4") || l.flashes("P4") {
				t.Error("while the pallet waits to be taken away, the start lamp is on or the amber light is not")
			}
			l.press("start")
			if l.step() != 10 {
				t.Error("Start does something though its lamp is off")
			}

			l.do("conveyor.takeAway", "")
			l.do("cartons.empty", "")
			l.Advance(time.Second)
			l.loadsAPallet()
			if hits := l.Snapshot().Hits; len(hits) > 0 {
				t.Errorf("hits: %v", hits)
			}
		})
	}
}

// An emergency stop while the magazine pushes a pallet out leaves it between the magazine and
// the conveyor, where the sensors may not see it. The station then pushes no other one into
// it, but asks for it to be taken away, which Reset confirms.
func TestThePalletLineAsksForAPalletHalfOutOfTheMagazine(t *testing.T) {
	for _, after := range []time.Duration{time.Second, 3 * time.Second} {
		t.Run(after.String(), func(t *testing.T) {
			t.Parallel()
			l := newPalletLine(t)
			l.press("start")
			l.until("the push", 5*time.Second, false, func() bool { return l.step() == 20 })
			l.Advance(after)
			l.stopAndReset()
			l.ready()
			l.press("start")
			l.until("asking for the pallet", 20*time.Second, false, func() bool { return l.step() == 650 })
			if !l.flashes("P4") || l.out("P1") {
				t.Error("the amber light does not flash, or the start lamp is on")
			}
			l.takeOff("magazine.chute")
			if !l.out("P2") {
				t.Error("the reset lamp does not ask for Reset")
			}
			l.press("reset")
			l.do("magazine.fill", "pallet")
			l.Advance(time.Second)
			l.loadsAPallet()
			if hits := l.Snapshot().Hits; len(hits) > 0 {
				t.Errorf("hits: %v", hits)
			}
		})
	}
}

// When the sensor at the stop does not see the pallet, the conveyor does not run against the
// stop for good: after its time limit the step is a fault, which stops the motors and flashes
// the amber light, and once the sensor works again, Reset lets the run go on from there.
func TestThePalletLineStopsWhenASensorFails(t *testing.T) {
	l := newPalletLine(t)
	b2, ok := l.Plan().PLCInput("B2")
	if !ok {
		t.Fatal("no input B2")
	}
	l.plc.hidden.Set(b2, true)
	l.press("start")
	l.until("the run to the stop", 20*time.Second, false, func() bool { return l.step() == 40 })
	if !l.out("M1") {
		t.Fatal("the conveyor does not run")
	}
	l.until("the conveyor stopped", 35*time.Second, false, func() bool { return !l.out("M1") })
	if l.step() != 40 || !l.out("P2") || l.out("P1") || l.out("P3") || !l.flashes("P4") {
		t.Errorf("the fault does not show: step %d, reset lamp %v, start lamp %v, green light %v", l.step(), l.out("P2"), l.out("P1"), l.out("P3"))
	}

	l.plc.hidden.Set(b2, false)
	l.Advance(5 * time.Second)
	if l.step() != 40 || l.out("M1") {
		t.Error("the station goes on by itself, before Reset")
	}
	l.press("reset")
	if l.out("P2") {
		t.Error("the reset lamp is still on after Reset")
	}
	l.until("a full pallet at the end", 5*time.Minute, true, func() bool { return l.step() == 10 })
	if hits := l.Snapshot().Hits; len(hits) > 0 {
		t.Errorf("hits: %v", hits)
	}
}

// Waiting for pallets and cartons is no fault: the amber light asks for them, the belt stops
// when none has come for a while, and the run goes on by itself once there is one.
func TestThePalletLineWaitsForPalletsAndCartons(t *testing.T) {
	l := newPalletLine(t)
	l.do("magazine.empty", "")
	l.Advance(time.Second)
	l.ready()
	l.press("start")
	l.Advance(time.Minute)
	if l.step() != 15 || !l.out("P4") || l.out("P2") {
		t.Fatalf("the station does not ask for a pallet: step %d", l.step())
	}
	l.do("magazine.fill", "pallet")
	l.Advance(time.Second)
	l.do("magazine.fill", "pallet")
	l.until("waiting for a carton", time.Minute, false, func() bool { return l.step() == 100 })
	if !l.out("M2") || l.out("P4") {
		t.Error("the belt does not run at first, or the amber light is on already")
	}
	l.Advance(time.Minute)
	if l.step() != 100 || l.out("M2") || !l.out("P4") || l.out("P2") {
		t.Errorf("the belt does not stop and ask for a carton: step %d", l.step())
	}
	l.do("cartons.put", "carton-large")
	l.until("the carton at the pick place", 20*time.Second, false, func() bool { return l.step() > 100 })
	if l.out("P4") {
		t.Error("the amber light still asks for a carton")
	}
}
