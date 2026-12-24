package engine

import (
	"math"
	"time"
)

// Settle is how long a module stands before something is recorded or played: what it needs to
// come to rest after going back to its start.
const Settle = 100 * time.Millisecond

// Cue is what is done to a module at a time, in seconds from the start: a workpiece put on by an
// action, and signals held on or off.
type Cue struct {
	At     float64  `json:"at"`
	Action string   `json:"action,omitempty"`
	Kind   string   `json:"kind,omitempty"`
	Set    []CuePin `json:"set,omitempty"`
}

// CuePin is a signal and whether it is on.
type CuePin struct {
	State int  `json:"state"`
	On    bool `json:"on"`
}

// Play puts everything back to its start and does what the cues say, in their order, each in the
// very step of the simulation its time falls in. So a module does again exactly what it did as
// the cues were recorded, however fast the computer is: sent from outside, a signal comes some
// hundredths of a second late, which is too late for a gripper that lifts as soon as it holds. It
// gives the time at which it starts, in seconds.
func (e *Engine) Play(cues []Cue) float64 {
	e.Reset()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.advance(Settle, 1)
	e.cues, e.cuesFrom = cues, e.now
	return e.now.Seconds()
}

// StopPlaying leaves out the cues that are still to come, and switches off what they switched.
func (e *Engine) StopPlaying() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for state := range e.cued {
		_ = e.plant.SetPin(state, false)
	}
	e.cues, e.cued = nil, nil
}

// cue does what is due by now, under e.mu. One that is refused was refused when it was recorded
// too, or the module has been changed by hand since, so the rest goes on.
func (e *Engine) cue() {
	for len(e.cues) > 0 && e.cuesFrom+time.Duration(math.Round(e.cues[0].At*1000))*time.Millisecond <= e.now {
		c := e.cues[0]
		e.cues = e.cues[1:]
		if c.Action != "" {
			_ = e.plant.RunAction(c.Action, map[string]string{"kind": c.Kind})
		}
		for _, pin := range c.Set {
			if e.plant.SetPin(pin.State, pin.On) == nil {
				if e.cued == nil {
					e.cued = map[int]bool{}
				}
				e.cued[pin.State] = true
			}
		}
	}
}
