package simapp

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/lesson"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// LessonSeenEvent says that the station does what the step of the open lesson waits for.
const LessonSeenEvent = "lesson:seen"

// lessonFile is the one file a lesson's program is in.
const lessonFile = "PLC_PRG.st"

// LessonProgress is how far a project on a lesson is: the step it is at, from 0, and how many
// steps are done.
type LessonProgress struct {
	At   int `json:"at"`
	Done int `json:"done"`
}

// LessonInfo is a lesson as a project can be made of it.
type LessonInfo struct {
	ExerciseInfo
	Steps int `json:"steps"`
}

// LessonView is a step of a lesson as its panel shows it.
type LessonView struct {
	Title string                `json:"title"`
	Why   string                `json:"why"`
	Ask   *model.LessonQuestion `json:"ask,omitempty"`
	Do    string                `json:"do"`
	Show  string                `json:"show,omitempty"`
	Done  string                `json:"done"`
	Alone bool                  `json:"alone,omitempty"`
	// Sees says that it waits for the station, and Writes that it waits for the program's text
	// alone, so that it can be done while someone types.
	Sees   bool `json:"sees"`
	Writes bool `json:"writes"`
	// Drives says that what it waits for needs the program to run, as a light does.
	Drives bool `json:"drives"`
	// Solves says that there is a solution to look at.
	Solves bool `json:"solves"`
	// Block is the function block it is about, for its help.
	Block string `json:"block,omitempty"`
}

// LessonState is the lesson of the open project and how far it is.
type LessonState struct {
	Name  string       `json:"name"`
	Steps []LessonView `json:"steps"`
	LessonProgress
}

// LessonService runs the lesson of the open project.
type LessonService struct {
	sim      *Service
	programs *ProgramService
}

// NewLessonService returns the lessons for the simulation's station.
func NewLessonService(sim *Service, programs *ProgramService) *LessonService {
	return &LessonService{sim: sim, programs: programs}
}

// Lessons lists every lesson of the library, to start a project from.
func (l *LessonService) Lessons() []LessonInfo {
	lib := Library()
	order := map[string]int{}
	out := []LessonInfo{}
	for _, id := range lib.Exercises() {
		if ex, err := lib.Exercise(id); err == nil && len(ex.Lesson) > 0 {
			order[id] = ex.Order
			out = append(out, LessonInfo{ExerciseInfo: exerciseInfo(lib, ex), Steps: len(ex.Lesson)})
		}
	}
	slices.SortStableFunc(out, func(a, b LessonInfo) int { return order[a.ID] - order[b.ID] })
	return out
}

var errNoLesson = errors.New("the open project is not on a lesson")

// open gives the lesson of the open project, with the project's key.
func (l *LessonService) open() (*model.ExerciseDef, LessonProgress, string, error) {
	l.sim.mu.Lock()
	id, key, at := l.sim.exercise, l.sim.proj.key(), l.sim.proj.def.Lesson
	l.sim.mu.Unlock()
	if id == "" || key == "" {
		return nil, LessonProgress{}, "", errNoLesson
	}
	ex, err := l.sim.library().Exercise(id)
	if err != nil {
		return nil, LessonProgress{}, "", err
	}
	if len(ex.Lesson) == 0 {
		return nil, LessonProgress{}, "", errNoLesson
	}
	var p LessonProgress
	if at != nil {
		p = *at
	}
	p.Done = min(max(p.Done, 0), len(ex.Lesson))
	p.At = min(max(p.At, 0), p.Done, len(ex.Lesson)-1)
	return ex, p, key, nil
}

// keep writes how far the lesson is into its project, while that is still open.
func (l *LessonService) keep(key string, p LessonProgress) error {
	l.sim.mu.Lock()
	defer l.sim.mu.Unlock()
	if l.sim.proj.key() != key {
		return errNoLesson
	}
	l.sim.proj.def.Lesson = &p
	return l.sim.saveProject()
}

// State gives the open project's lesson, and has the station watched where its step waits for it.
func (l *LessonService) State() (LessonState, error) {
	ex, p, _, err := l.open()
	if err != nil {
		return LessonState{}, err
	}
	st := LessonState{Name: ex.Name, LessonProgress: p, Steps: []LessonView{}}
	for i, s := range ex.Lesson {
		before, _ := l.sim.library().LessonProgram(ex.ID, i)
		after, _ := l.sim.library().LessonProgram(ex.ID, i+1)
		g := s.Until
		block := cmpOr(g.Uses, g.Calls)
		for k := i; block == "" && k > 0; k-- {
			block = cmpOr(ex.Lesson[k-1].Until.Calls, ex.Lesson[k-1].Until.Uses)
		}
		st.Steps = append(st.Steps, LessonView{
			Title: s.Title, Why: s.Why, Ask: s.Ask, Do: s.Do, Show: s.Show, Done: s.Done, Alone: s.Alone, Block: block,
			Sees: g.Sees != "", Drives: driven.MatchString(g.Sees), Writes: g.Sees == "" && !g.Runs && len(g.Check) == 0, Solves: after != "" && after != before,
		})
	}
	return st, l.watch(ex, p)
}

// watch has the station say when it does what the step waits for, or has nobody listen.
func (l *LessonService) watch(ex *model.ExerciseDef, p LessonProgress) error {
	l.sim.mu.Lock()
	e := l.sim.engine
	l.sim.mu.Unlock()
	if e == nil {
		return errNoProject
	}
	sees := ex.Lesson[p.At].Until.Sees
	if sees == "" || p.Done > p.At {
		e.Record(nil)
		return nil
	}
	holds, err := exercise.Watch(e.Plan(), ex, sees)
	if err != nil {
		return err
	}
	step := p.At
	e.Record(&seer{holds: holds, seen: func() {
		if v, err := l.pass(step); err != nil || !v {
			return
		}
		if app := application.Get(); app != nil {
			app.Event.Emit(LessonSeenEvent, step)
		}
	}})
	return nil
}

// driven matches what only a running program can bring about: an output, or the step it is in.
var driven = regexp.MustCompile(`\bout\.|\bstep\b`)

// seer looks at the station every few steps, and says once that a condition holds.
type seer struct {
	holds func(engine.Snapshot) bool
	seen  func()
	last  time.Duration
	done  atomic.Bool
}

func (s *seer) Scanned(int, time.Duration, plcio.Image, plcio.Image) {}

// Moved is called with the engine locked, so what comes of it goes its own way.
func (s *seer) Moved(at time.Duration, snapshot func() engine.Snapshot) {
	if s.done.Load() || at >= s.last && at-s.last < 10*time.Millisecond {
		return
	}
	s.last = at
	if s.holds(snapshot()) && s.done.CompareAndSwap(false, true) {
		go s.seen()
	}
}

// pass notes that a step is done, if the lesson is still at it.
func (l *LessonService) pass(step int) (bool, error) {
	_, p, key, err := l.open()
	if err != nil || p.At != step {
		return false, err
	}
	p.Done = max(p.Done, step+1)
	return true, l.keep(key, p)
}

// Judge tells whether the program does what the step waits for, with the text of the program as
// it is being typed, or as it is saved with "". ran says that it was just run, and look asks what
// is missing without a run.
func (l *LessonService) Judge(text string, ran, look bool) (lesson.Verdict, error) {
	ex, p, _, err := l.open()
	if err != nil {
		return lesson.Verdict{}, err
	}
	if ex.Lesson[p.At].Until.Sees != "" {
		return lesson.Verdict{Say: "It waits for the station."}, nil
	}
	proj, _, _, _, err := l.programs.project("", "")
	if err != nil {
		return lesson.Verdict{}, err
	}
	texts := map[string]string{}
	if text != "" {
		texts[lessonFile] = text
	}
	v, err := lesson.Judge(l.sim.library(), ex.ID, p.At, proj, texts, ran, look)
	if err == nil && v.OK && !look {
		_, err = l.pass(p.At)
	}
	return v, err
}

// GoTo goes to a step: one that is done, or the first that is not. The program stays as it is.
func (l *LessonService) GoTo(step int) (LessonState, error) {
	ex, p, key, err := l.open()
	if err != nil {
		return LessonState{}, err
	}
	if step < 0 || step > p.Done || step >= len(ex.Lesson) {
		return LessonState{}, fmt.Errorf("step %d is not open yet", step+1)
	}
	p.At = step
	if err := l.keep(key, p); err != nil {
		return LessonState{}, err
	}
	return l.State()
}

// Skip lets a step count as done: the app may be wrong, and a lesson never locks anyone in.
func (l *LessonService) Skip() (LessonState, error) {
	_, p, _, err := l.open()
	if err != nil {
		return LessonState{}, err
	}
	if _, err := l.pass(p.At); err != nil {
		return LessonState{}, err
	}
	return l.State()
}

// StartStep puts back the program the step begins with.
func (l *LessonService) StartStep() error {
	ex, p, _, err := l.open()
	if err != nil {
		return err
	}
	return l.write(ex.ID, p.At)
}

// write puts the program after a step in place of the project's.
func (l *LessonService) write(id string, step int) error {
	src, err := l.sim.library().LessonProgram(id, step)
	if err != nil {
		return err
	}
	proj, _, _, _, err := l.programs.project("", "")
	if err != nil {
		return err
	}
	return proj.Write(lessonFile, src)
}

// Solution gives the lines that the step adds to the program or changes in it. Of a step to be
// done alone there is none before it is done.
func (l *LessonService) Solution() ([]string, error) {
	ex, p, _, err := l.open()
	if err != nil {
		return nil, err
	}
	if ex.Lesson[p.At].Alone && p.Done <= p.At {
		return nil, errors.New("this step is to be done without the solution")
	}
	lib := l.sim.library()
	before, err := lib.LessonProgram(ex.ID, p.At)
	if err != nil {
		return nil, err
	}
	after, err := lib.LessonProgram(ex.ID, p.At+1)
	if err != nil {
		return nil, err
	}
	return added(before, after), nil
}

// added are the lines of a text that another does not have, without the indentation they share.
func added(before, after string) []string {
	had := strings.Split(before, "\n")
	out := []string{}
	for _, line := range strings.Split(after, "\n") {
		if i := slices.Index(had, line); i >= 0 {
			had = slices.Delete(had, i, i+1)
		} else if strings.TrimSpace(line) != "" {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// startLesson writes the program a lesson begins with into the open project, made for it.
func (s *Service) startLesson(id string) error {
	src, err := s.library().LessonProgram(id, 0)
	if err != nil {
		return err
	}
	s.mu.Lock()
	scene, dir := s.engine.Plan().Scene, s.proj.dir()
	plc := plcIDs(scene)[0]
	s.mu.Unlock()
	proj, err := plcprog.Open(filepath.Join(dir, programsDir, plc), plcprog.Signals(signalTable(scene, plc)))
	if err != nil {
		return err
	}
	if err := proj.Write(lessonFile, src); err != nil {
		return err
	}
	// The template's step is that of its step chain. The program of a lesson may have none.
	if _, name, _ := strings.Cut(proj.Meta.Step, "."); !strings.Contains(src, name) {
		meta := proj.Meta
		meta.Step = ""
		if err := proj.SetMeta(meta); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proj.def.Lesson = &LessonProgress{}
	return s.saveProject()
}
