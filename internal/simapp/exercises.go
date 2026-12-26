package simapp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/lookback"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// CheckEvent is emitted with the CheckState each time a line of a running check is done.
const CheckEvent = "sim:check"

// ExerciseInfo is an exercise and the station it is on.
type ExerciseInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Station     string `json:"station"`
	StationName string `json:"stationName"`
	// Collection is the collection it comes from, "" for the user's own.
	Collection string `json:"collection,omitempty"`
	// Changes says how the exercise sets the station up, one line each, and Open whether the
	// station in the simulation is set up so. One without changes is always open.
	Changes []string `json:"changes"`
	Open    bool     `json:"open"`
}

// CheckState is how far the check of an exercise is.
type CheckState struct {
	Exercise string `json:"exercise"`
	Running  bool   `json:"running"`
	// Planned are the lines the check goes through, as Lines gives them, and Lines those it
	// has been through, with their results.
	Planned []exercise.Check `json:"planned"`
	Lines   []exercise.Check `json:"lines"`
	// Current is the line being checked and how long it has, for a line that takes time.
	Current *exercise.Timing `json:"current,omitempty"`
	Error   string           `json:"error"`
	// Stopped says that the check was stopped before its end, so it says nothing about the
	// program: it neither passed nor failed.
	Stopped bool `json:"stopped,omitempty"`
	// Note says that the check ran with the teacher's own exercise and station, and why.
	Note string `json:"note,omitempty"`
	// Paused says that the check paused the station where its line failed, for it to be
	// looked at as it was.
	Paused bool `json:"paused,omitempty"`
	// Version is the version of an exercise's programs that a check of them ran with, the
	// start or the solution; a check of the PLC as it is connected has none.
	Version string `json:"version,omitempty"`
	// Recorded says that the line that failed can be looked back at (LastSteps). Fails is how
	// many times in a row the same line has failed, each time with something changed, Unchanged
	// says that nothing was since the last time, and FailedBefore that a check that passed had
	// failed before.
	Recorded     bool `json:"recorded,omitempty"`
	Fails        int  `json:"fails,omitempty"`
	Unchanged    bool `json:"unchanged,omitempty"`
	FailedBefore bool `json:"failedBefore,omitempty"`
}

// checking is the check that runs, if any.
type checking struct {
	mu    sync.Mutex
	state CheckState
	stop  context.CancelFunc
	// recorder has the last check of the station, if it was recorded.
	recorder *lookback.Recorder
	tries    tries
	// clock is how long someone has worked on the exercise without getting any further.
	clock clock
}

// Exercises lists the exercises of the station in the simulation.
func (s *Service) Exercises() []ExerciseInfo {
	s.mu.Lock()
	if s.bundle == nil {
		s.mu.Unlock()
		return []ExerciseInfo{}
	}
	station, open := s.bundle.Station.ID, s.exercise
	s.mu.Unlock()
	out := []ExerciseInfo{}
	for _, ex := range exercises(s.library()) {
		if ex.Station == station {
			ex.Open = len(ex.Changes) == 0 || open == ex.ID
			out = append(out, ex)
		}
	}
	return out
}

// AllExercises lists every exercise of the library, to start a project from. The lessons are apart,
// as LessonService.Lessons.
func (s *Service) AllExercises() []ExerciseInfo { return exercises(Library()) }

func exercises(lib *model.Library) []ExerciseInfo {
	out := []ExerciseInfo{}
	for _, id := range lib.Exercises() {
		if ex, err := lib.Exercise(id); err == nil && len(ex.Lesson) == 0 {
			out = append(out, exerciseInfo(lib, ex))
		}
	}
	return out
}

func exerciseInfo(lib *model.Library, ex *model.ExerciseDef) ExerciseInfo {
	return ExerciseInfo{ID: ex.ID, Name: ex.Name, Description: ex.Description, Station: ex.Station, StationName: cmpOr(lib.StationName(ex.Station), ex.Station),
		Collection: lib.ExerciseCollection(ex.ID), Changes: describeChanges(ex.Changes)}
}

// describeChanges says what an exercise changes on its station, one line each.
func describeChanges(c *model.StationChanges) []string {
	out := []string{}
	if c == nil {
		return out
	}
	refs := slices.Sorted(maps.Keys(c.Params))
	for _, ref := range refs {
		keys := slices.Sorted(maps.Keys(c.Params[ref]))
		for _, k := range keys {
			out = append(out, fmt.Sprintf("%s: %s = %s", ref, k, c.Params[ref][k].Source()))
		}
	}
	for _, p := range c.Pins {
		out = append(out, fmt.Sprintf("%s: %s and %s swapped", p.Terminal, p.From, p.To))
	}
	if c.Docks != nil {
		out = append(out, "Buttons of the dock")
	}
	return out
}

// Check returns how far the check of an exercise is.
func (s *Service) Check() CheckState {
	s.check.mu.Lock()
	defer s.check.mu.Unlock()
	return s.check.read()
}

// read gives the state for others to keep, under c.mu.
func (c *checking) read() CheckState {
	st := c.state
	st.Lines = slices.Clone(st.Lines)
	if st.Lines == nil {
		st.Lines = []exercise.Check{}
	}
	if st.Planned == nil {
		st.Planned = []exercise.Check{}
	}
	return st
}

// StartCheck checks the station against an exercise, from its power-on state with the PLC
// as it is, line by line at the speed set, as someone with the grading sheet would. In expert
// mode, a teacher's check of a project on an exercise their collections have runs with their
// own exercise and its station, when the project's copies differ from them.
func (s *Service) StartCheck(id string) error {
	note, err := s.teacherCheck(id)
	if err != nil {
		return err
	}
	ex, err := s.library().Exercise(id)
	if err != nil {
		return err
	}
	if len(ex.Lesson) > 0 {
		return fmt.Errorf("%s is a lesson, which has no check", ex.Name)
	}
	s.mu.Lock()
	if s.engine == nil {
		s.mu.Unlock()
		return errNoProject
	}
	e, station, ctx, open, project := s.engine, s.bundle.Station.ID, s.ctx, s.exercise, s.proj.key()
	s.mu.Unlock()
	if err := s.awaitPLCs(5 * time.Second); err != nil {
		return err
	}
	if ex.Station != station {
		return fmt.Errorf("%s is an exercise for the %s station", ex.Name, ex.Station)
	}
	if ex.Changes != nil && open != id {
		return fmt.Errorf("%s sets the station up its own way: open it first", ex.Name)
	}
	s.check.mu.Lock()
	if s.check.state.Running {
		s.check.mu.Unlock()
		return errors.New("a check is running already")
	}
	run, stop := context.WithCancel(ctx)
	if id == open {
		s.check.clock.on(project, id)
		s.check.clock.act(time.Now())
	}
	s.check.state, s.check.stop = CheckState{Exercise: id, Running: true, Note: note, Planned: exercise.Lines(e.Plan(), ex)}, stop
	s.check.mu.Unlock()
	// From here on the check moves the station, with the soft PLCs on its time.
	e.BeginCheck()
	e.Reset()
	with, recorded := s.setup(), s.record(e, ex)
	e.SetPaused(false)
	s.emitCheck()
	go func() {
		_, err := exercise.Run(e, ex, exercise.Options{RealTime: true, Context: run, Progress: func(c exercise.Check) {
			s.check.mu.Lock()
			// A run that is stopped gives the line it was on as not passed.
			if run.Err() == nil {
				s.check.state.Lines = append(s.check.state.Lines, c)
			}
			s.check.state.Current = nil
			s.check.mu.Unlock()
			s.emitCheck()
		}, Started: func(t exercise.Timing) {
			s.check.mu.Lock()
			s.check.state.Current = &t
			s.check.mu.Unlock()
			s.emitCheck()
		}})
		s.check.mu.Lock()
		stopped := run.Err() != nil
		s.check.state.Running, s.check.state.Current, s.check.state.Stopped = false, nil, stopped
		if err != nil {
			s.check.state.Error = err.Error()
		}
		passed := passed(s.check.state)
		// A line that failed leaves the station paused as it was then, to be looked at.
		lines := s.check.state.Lines
		if !stopped && err == nil && len(lines) > 0 && !lines[len(lines)-1].OK {
			e.SetPaused(true)
			s.check.state.Paused, s.check.state.Recorded = true, s.check.recorder != nil
		}
		recorded()
		if !stopped && err == nil {
			s.check.count(project, with)
		}
		// Let go before anyone hears that the check is over and starts the next.
		e.EndCheck()
		s.check.mu.Unlock()
		// A check that was stopped says nothing about the program: the last one that ran to its
		// end stays kept beside it.
		if now := time.Now().UTC().Format(time.RFC3339); stopped {
			s.keepStopped(project, now)
		} else {
			s.keepCheck(project, LastCheck{Exercise: id, Passed: passed, At: now})
		}
		stop()
		s.emitCheck()
	}()
	return nil
}

// awaitPLCs waits up to a while for the station's PLCs to be connected, as a check runs the
// station with them: a connection still coming up, as just after Connect or a station that
// loaded again, is waited for. It says why not.
func (s *Service) awaitPLCs(within time.Duration) error {
	deadline := time.Now().Add(within)
	for {
		s.mu.Lock()
		if s.engine == nil {
			s.mu.Unlock()
			return errNoProject
		}
		coming, err := s.unready()
		s.mu.Unlock()
		if err == nil || !coming || time.Now().After(deadline) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// unready says why the station cannot be checked yet: a PLC of it that is not connected, or
// whose connection has not come up, and whether that connection is still coming up. Under s.mu.
func (s *Service) unready() (bool, error) {
	plan := s.engine.Plan()
	for k, v := range s.engine.Snapshot().PLCs {
		id := ""
		if k < len(plan.PLCs) {
			id = plan.PLCs[k]
		}
		name := s.plcName(id)
		if name == "" {
			name = "The PLC"
		}
		switch c := s.plcs[s.plcKey(id)]; {
		case c.Mode == "" || c.Mode == PLCNone:
			return false, fmt.Errorf("%s is not connected: connect it, then check, as the check runs the station with its PLC", name)
		case v.Link != nil && v.Link.State != plcio.LinkConnected:
			coming := v.Link.State == plcio.LinkConnecting
			if v.Link.State == plcio.LinkFailed && v.Link.Detail != "" {
				return coming, fmt.Errorf("%s is not connected: %s", name, v.Link.Detail)
			}
			return coming, fmt.Errorf("%s is not connected yet: check once its connection is up", name)
		}
	}
	return false, nil
}

// passed says whether a check that ran to its end passed every line.
func passed(st CheckState) bool {
	if st.Error != "" || len(st.Lines) == 0 {
		return false
	}
	for _, l := range st.Lines {
		if !l.OK {
			return false
		}
	}
	return true
}

// keepCheck keeps how a check went in the project it ran in, if that is still open.
func (s *Service) keepCheck(project string, c LastCheck) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if project == "" || s.proj.key() != project {
		return
	}
	s.proj.def.LastCheck, s.proj.def.StoppedCheck = &c, ""
	_ = s.saveProject()
}

// keepStopped keeps when a check was stopped in the project it ran in, if that is still open.
func (s *Service) keepStopped(project, at string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if project == "" || s.proj.key() != project {
		return
	}
	s.proj.def.StoppedCheck = at
	_ = s.saveProject()
}

// CheckLines are the lines a check of an exercise goes through on the station as it runs, in
// order, before it runs, so the whole grading sheet shows from the start.
func (s *Service) CheckLines(id string) ([]exercise.Check, error) {
	ex, err := s.library().Exercise(id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return nil, errNoProject
	}
	return exercise.Lines(s.engine.Plan(), ex), nil
}

// StopCheck stops a running check.
func (s *Service) StopCheck() { s.check.halt() }

// halt stops the check that runs, if any.
func (c *checking) halt() {
	c.mu.Lock()
	stop := c.stop
	c.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (s *Service) emitCheck() {
	s.check.mu.Lock()
	st := s.check.read()
	s.check.mu.Unlock()
	if app := application.Get(); app != nil {
		app.Event.Emit(CheckEvent, st)
	}
}

// teacherCheck puts the exercise and its station as the teacher's collections have them in
// front of the open project's, in memory only, when the project is on that exercise, expert
// mode is on and the project's copies differ: a hand-in's exercise can be changed by anyone
// who opens its file, the teacher's cannot. The station loads again with its PLCs connected.
// It says what differs, "" when the project's own are used.
func (s *Service) teacherCheck(id string) (string, error) {
	s.mu.Lock()
	dir, b := s.proj.dir(), s.proj.def.Base
	s.mu.Unlock()
	if dir == "" || b.Exercise != id || !readSettings().Expert {
		return "", nil
	}
	mine := Library()
	ex, err := mine.Exercise(id)
	if err != nil {
		return "", nil
	}
	exercise, err1 := mine.ReadFile(path.Join("exercises", id, "exercise.json"))
	station, err2 := mine.ReadFile(path.Join("stations", ex.Station, "station.json"))
	if err1 != nil || err2 != nil || ex.Station != b.Station {
		return "", nil
	}
	read := dirReader(dir)
	theirs, _ := read(ExerciseFile)
	theirStation, _ := read(StationFile)
	var differs []string
	if !bytes.Equal(theirs, exercise) {
		differs = append(differs, "exercise")
	}
	if !bytes.Equal(theirStation, station) {
		differs = append(differs, "station")
	}
	if len(differs) == 0 {
		return "", nil
	}
	layer := fstest.MapFS{
		path.Join("exercises", id, "exercise.json"):      &fstest.MapFile{Data: exercise},
		path.Join("stations", b.Station, "station.json"): &fstest.MapFile{Data: station},
	}
	s.mu.Lock()
	s.proj.teacher = layer
	s.mu.Unlock()
	if _, err := s.reload(true); err != nil {
		return "", err
	}
	return fmt.Sprintf("Checked with the exercise as your collections have it: this project's %s differs from it.", strings.Join(differs, " and ")), nil
}
