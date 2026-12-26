package simapp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/lookback"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcprog"
)

// record starts recording a check for the mentor, who goes through its last steps when a line
// fails. Switched off, in the settings or by the exercise, nothing is recorded. It gives a
// function that ends the recording.
func (s *Service) record(e *engine.Engine, ex *model.ExerciseDef) func() {
	var r *lookback.Recorder
	var softs []*plcprog.Soft
	if (SettingsService{}).Mentor() && !ex.NoMentor {
		var plcs []lookback.PLC
		plan := e.Plan()
		s.mu.Lock()
		for _, id := range plan.PLCs {
			p := lookback.PLC{ID: id, Name: s.plcName(id), Signals: plcprog.Signals(signalTable(plan.Scene, id))}
			var soft *plcprog.Soft
			if s.plcs[s.plcKey(id)].Mode == PLCSoft {
				soft = softPLCs.Get(s.proj.key(), id)
				p.Sources, p.Cycle = soft.Sources(), soft.Cycle()
			}
			plcs, softs = append(plcs, p), append(softs, soft)
		}
		s.mu.Unlock()
		r = lookback.New(plcs)
		for k, soft := range softs {
			if soft != nil {
				soft.Watch(r.Watcher(k))
			}
		}
		e.Record(r)
	}
	s.check.mu.Lock()
	s.check.recorder = r
	s.check.mu.Unlock()
	return func() {
		if r == nil {
			return
		}
		e.Record(nil)
		for _, soft := range softs {
			if soft != nil {
				soft.Watch(nil)
			}
		}
		r.End(e.Snapshot())
	}
}

// forget drops the recording, as the station it is of is no longer in the simulation.
func (c *checking) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recorder, c.state.Recorded = nil, false
}

// recorder is the recording of the last check that failed, which there is not while one runs.
func (s *Service) recorder() (*lookback.Recorder, error) {
	s.check.mu.Lock()
	defer s.check.mu.Unlock()
	if s.check.recorder == nil || !s.check.state.Recorded {
		return nil, errors.New("no failed check is recorded")
	}
	return s.check.recorder, nil
}

// LastSteps are the last steps of the check that failed, before its line did.
func (s *Service) LastSteps() (lookback.Steps, error) {
	r, err := s.recorder()
	if err != nil {
		return lookback.Steps{}, err
	}
	return r.Last(), nil
}

// LastMoment is the station as it was at a moment of that check, in seconds of its time.
func (s *Service) LastMoment(t float64) (engine.Snapshot, error) {
	r, err := s.recorder()
	if err != nil {
		return engine.Snapshot{}, err
	}
	snap, ok := r.At(t)
	if !ok {
		return engine.Snapshot{}, errors.New("the station was not recorded")
	}
	return snap, nil
}

// LastPart goes back from a module of the station, by its id, to the outputs that switch it, how
// they were in the last steps, and where the program switches them.
func (s *Service) LastPart(module string) (lookback.Part, error) {
	r, err := s.recorder()
	if err != nil {
		return lookback.Part{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return lookback.Part{}, errNoProject
	}
	plan := s.engine.Plan()
	var outputs []lookback.Output
	seen := map[lookback.Output]bool{}
	for _, m := range plan.Scene.Instances {
		if m.ID != module && m.Parent != module && m.SelectAs != module {
			continue
		}
		for _, c := range m.Connectors {
			for _, p := range c.Pins {
				// A terminal's pin names the module it passes on as its Source.
				if !p.Output || p.Address == "" || p.Source != "" || p.Function == "" {
					continue
				}
				o := lookback.Output{PLC: p.PLC, At: p.Address}
				if o.PLC == "" && len(plan.PLCs) > 0 {
					o.PLC = plan.PLCs[0]
				}
				if !seen[o] {
					seen[o] = true
					outputs = append(outputs, o)
				}
			}
		}
	}
	return r.Part(outputs), nil
}

// tries are how the checks of an exercise went since its project was opened, for the mentor to
// say something else when the same line fails again.
type tries struct {
	project, exercise string
	// line failed last, fails times in a row with something changed in between, and with is what
	// the station and its programs were then. failed says that any check has failed.
	line, fails int
	with        string
	failed      bool
}

// setup says what a check runs with: the programs the soft PLCs have loaded, the station and
// its settings. It is "" with a PLC outside the app, whose program is not known.
func (s *Service) setup() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%p %v", s.bundle, s.engine.Snapshot().Parameters)
	for _, id := range s.engine.Plan().PLCs {
		if s.plcs[s.plcKey(id)].Mode != PLCSoft {
			return ""
		}
		sum := softPLCs.Get(s.proj.key(), id).Sum()
		if sum == "" {
			return ""
		}
		b.WriteString(" " + sum)
	}
	return b.String()
}

// count notes how a check went that ran to its end, in its state and for the next. Under c.mu.
func (c *checking) count(project, with string) {
	if c.clock.project == project && c.clock.exercise == c.state.Exercise {
		c.clock.checked(time.Now(), c.state)
	}
	t := &c.tries
	if t.project != project || t.exercise != c.state.Exercise {
		*t = tries{project: project, exercise: c.state.Exercise}
	}
	if passed(c.state) {
		c.state.FailedBefore = t.failed
		*t = tries{project: project, exercise: c.state.Exercise}
		return
	}
	if len(c.state.Lines) == 0 {
		return
	}
	line := c.state.Lines[len(c.state.Lines)-1].Index
	switch {
	case !t.failed || line != t.line:
		t.fails = 1
	case with != "" && with == t.with:
		c.state.Unchanged = true
	default:
		t.fails++
	}
	t.failed, t.line, t.with = true, line, with
	c.state.Fails = t.fails
	// The third time, the mentor sends to someone else, so the clock has nothing to add.
	if t.fails == 3 {
		c.clock.said = 2
	}
}
