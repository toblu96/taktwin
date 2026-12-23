package simapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/st"
)

// The reference solution of an exercise: Structured Text its author keeps beside the
// project's programs, in solution/<plc>/, so that the programs can be a start for students
// while the solution stays. It is never handed out. Its check runs the exercise with it on a
// station of its own, on simulated time: it needs no connected PLC, takes seconds rather than
// as long as the station runs, and leaves the running station alone.

// SolutionCheckEvent is emitted with the CheckState of a solution's check as it goes on.
const SolutionCheckEvent = "solution:check"

const (
	programsDir = "programs/"
	// solutionDir is where a project keeps its exercise's solution, as programs/ has programs.
	solutionDir = "solution/"
)

// SolutionResult is how the last check of an exercise's solution went, in project.json. A
// project with a solution has one, with no Of before the solution was checked.
type SolutionResult struct {
	Passed bool `json:"passed,omitempty"`
	// At is when it was checked, as RFC 3339.
	At string `json:"at,omitempty"`
	// Of sums what was checked: the exercise, its station and the solution.
	Of string `json:"of,omitempty"`
}

// SolutionInfo says whether an exercise project has a solution, and what is known of it, and
// of its start.
type SolutionInfo struct {
	Has bool `json:"has"`
	// Checked says that it was checked as it is now, against the exercise and the station as
	// they are now; Passed and At are how and when.
	Checked bool   `json:"checked"`
	Passed  bool   `json:"passed"`
	At      string `json:"at,omitempty"`
	// Stale says that it was checked, but that something changed since.
	Stale bool `json:"stale"`
	// Programs says that the project has programs, which can be kept as the solution, and Same
	// that they are the solution.
	Programs bool `json:"programs"`
	Same     bool `json:"same"`
	// Start is what is known of the last check of the start.
	Start StartInfo `json:"start"`
	// PLCs are the files of each PLC's start and solution.
	PLCs []VersionFiles `json:"plcs"`
}

// StartInfo is what is known of the check of an exercise's start, as of its solution.
type StartInfo struct {
	Checked bool   `json:"checked"`
	Passed  bool   `json:"passed"`
	At      string `json:"at,omitempty"`
	Stale   bool   `json:"stale"`
}

// VersionFiles are the files of the start and the solution of one of a station's PLCs, by
// name, and those of them that differ.
type VersionFiles struct {
	PLC      string   `json:"plc"`
	Start    []string `json:"start"`
	Solution []string `json:"solution"`
	Differ   []string `json:"differ"`
}

// programSources are the files of a folder of programs, by PLC and name, without the Bits lists,
// which the app writes from the station.
func programSources(files map[string][]byte, dir string) map[string][]byte {
	out := under(files, dir)
	// Programs are kept by PLC; what is beside them, such as the solution's open items, is not one.
	maps.DeleteFunc(out, func(name string, _ []byte) bool {
		return strings.HasSuffix(name, "/"+plcprog.BitsFile) || !strings.Contains(name, "/")
	})
	return out
}

// solutionHash sums what the check of a solution depends on: the exercise and its station
// with its settings and collections, and the solution.
func solutionHash(files map[string][]byte, def ProjectDef) string {
	of := map[string][]byte{}
	for name, data := range files {
		if name == ExerciseFile || name == StationFile || strings.HasPrefix(name, solutionDir) || strings.HasPrefix(name, collectionsDir) {
			of[name] = data
		}
	}
	if len(def.Parameters) > 0 {
		// A map is always written in the order of its keys.
		of["parameters"], _ = json.Marshal(def.Parameters)
	}
	return filesHash(of)
}

func solutionInfo(files map[string][]byte, def ProjectDef) SolutionInfo {
	programs, solution := programSources(files, programsDir), programSources(files, solutionDir)
	info := SolutionInfo{Has: len(solution) > 0, Programs: len(programs) > 0, PLCs: versionFiles(programs, solution)}
	if r := def.StartCheck; r != nil && r.Of != "" {
		if r.Of == startHash(files, def) {
			info.Start = StartInfo{Checked: true, Passed: r.Passed, At: r.At}
		} else {
			info.Start.Stale = true
		}
	}
	if !info.Has {
		return info
	}
	info.Same = maps.EqualFunc(programs, solution, bytes.Equal)
	if r := def.Solution; r != nil && r.Of != "" {
		if r.Of == solutionHash(files, def) {
			info.Checked, info.Passed, info.At = true, r.Passed, r.At
		} else {
			info.Stale = true
		}
	}
	return info
}

// versionFiles are the source files of each PLC's start and solution, by name, and those
// that differ, one being missing among them.
func versionFiles(start, solution map[string][]byte) []VersionFiles {
	start, solution = withIOList(start), withIOList(solution)
	plcs := map[string]*VersionFiles{}
	add := func(files map[string][]byte, list func(*VersionFiles) *[]string) {
		for name := range files {
			plc, file, _ := strings.Cut(name, "/")
			if file == plcprog.MetaFile {
				continue
			}
			v := plcs[plc]
			if v == nil {
				v = &VersionFiles{PLC: plc, Start: []string{}, Solution: []string{}, Differ: []string{}}
				plcs[plc] = v
			}
			*list(v) = append(*list(v), file)
		}
	}
	add(start, func(v *VersionFiles) *[]string { return &v.Start })
	add(solution, func(v *VersionFiles) *[]string { return &v.Solution })
	out := []VersionFiles{}
	for _, plc := range slices.Sorted(maps.Keys(plcs)) {
		v := plcs[plc]
		slices.Sort(v.Start)
		slices.Sort(v.Solution)
		for _, name := range slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(v.Start), v.Solution...)))) {
			if a, b := start[plc+"/"+name], solution[plc+"/"+name]; a == nil || b == nil || !bytes.Equal(a, b) {
				v.Differ = append(v.Differ, name)
			}
		}
		out = append(out, *v)
	}
	return out
}

// withIOList adds the I/O list of each program that has one to its files, by PLC and name, as
// the names it gives, so that the start and the solution differ in it when they name an
// address differently.
func withIOList(files map[string][]byte) map[string][]byte {
	out := maps.Clone(files)
	for name, data := range files {
		plc, file, _ := strings.Cut(name, "/")
		var m plcprog.Meta
		if file == plcprog.MetaFile && json.Unmarshal(data, &m) == nil && m.IO != nil {
			// A map is always written in the order of its keys.
			out[plc+"/"+plcprog.IOFile], _ = json.Marshal(m.IO)
		}
	}
	return out
}

// startHash sums what the check of an exercise's start depends on, as solutionHash does for
// its solution: the exercise, the station students get, and the programs.
func startHash(files map[string][]byte, def ProjectDef) string {
	of := map[string][]byte{}
	for name, data := range startFiles(files, def) {
		if name == ExerciseFile || name == StationFile || strings.HasPrefix(name, programsDir) || strings.HasPrefix(name, collectionsDir) {
			of[name] = data
		}
	}
	if len(def.Parameters) > 0 {
		of["parameters"], _ = json.Marshal(def.Parameters)
	}
	return filesHash(of)
}

// startFiles are a project's files with the station as students get it: the items its
// exercise opens as they start, which the original keeps.
func startFiles(files map[string][]byte, def ProjectDef) map[string][]byte {
	start, ok := files[originalDir+StationFile]
	if !ok {
		return files
	}
	ex, err := projectLibrary(mapReader(files), def).Exercise(def.Base.Exercise)
	if err != nil || ex.Unlocks.Empty() {
		return files
	}
	out := maps.Clone(files)
	out[StationFile] = start
	return out
}

// Solution says what is known of the solution of a project, by its file: the open one or any
// other.
func (s *Service) Solution(file string) (SolutionInfo, error) {
	files, err := s.projectFiles(file)
	if err != nil {
		return SolutionInfo{}, err
	}
	def, err := parseProject(files[ProjectFile])
	if err != nil {
		return SolutionInfo{}, err
	}
	return solutionInfo(files, def), nil
}

// exerciseFiles are the files of the open project, which an expert has on an exercise, under
// s.mu.
func (s *Service) exerciseFiles() (map[string][]byte, error) {
	if err := expertOnly(); err != nil {
		return nil, err
	}
	switch {
	case s.proj.dir() == "":
		return nil, errNoProject
	case s.proj.def.Base.Exercise == "":
		return nil, errNoExercise
	}
	return readTree(s.proj.dir())
}

// KeepSolution keeps the open project's programs, as they are saved, as the solution of its
// exercise, in place of the one it had.
func (s *Service) KeepSolution() (SolutionInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	files, err := s.exerciseFiles()
	if err != nil {
		return SolutionInfo{}, err
	}
	programs := programSources(files, programsDir)
	if len(programs) == 0 {
		return SolutionInfo{}, errors.New("the project has no program yet: write the solution with Program first, then keep it")
	}
	if err := replaceUnder(s.proj.dir(), solutionDir, programs); err != nil {
		return SolutionInfo{}, err
	}
	if err := s.keepSolutionOpen(); err != nil {
		return SolutionInfo{}, err
	}
	// Keeping what is kept already keeps its result.
	if s.proj.def.Solution == nil {
		s.proj.def.Solution = &SolutionResult{}
	}
	return s.savedSolution()
}

// KeepSolutionOpen keeps the items the open project's exercise opens to students as they are
// now in the station as its solution's, leaving its programs as they are.
func (s *Service) KeepSolutionOpen() (SolutionInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.exerciseFiles(); err != nil {
		return SolutionInfo{}, err
	}
	if s.proj.def.Solution == nil {
		return SolutionInfo{}, errNoSolution
	}
	if err := s.keepSolutionOpen(); err != nil {
		return SolutionInfo{}, err
	}
	return s.savedSolution()
}

// DropSolution removes the solution of the open project's exercise.
func (s *Service) DropSolution() (SolutionInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.exerciseFiles(); err != nil {
		return SolutionInfo{}, err
	}
	if err := os.RemoveAll(filepath.Join(s.proj.dir(), filepath.FromSlash(solutionDir))); err != nil {
		return SolutionInfo{}, err
	}
	s.proj.def.Solution = nil
	return s.savedSolution()
}

// savedSolution writes the open project's project.json and says what is known of its solution
// then, under s.mu.
func (s *Service) savedSolution() (SolutionInfo, error) {
	if err := s.saveProject(); err != nil {
		return SolutionInfo{}, err
	}
	files, err := readTree(s.proj.dir())
	if err != nil {
		return SolutionInfo{}, err
	}
	return solutionInfo(files, s.proj.def), nil
}

// UseSolution puts the solution into the open project's programs, in place of what they were,
// to run it on the station or to go on writing it. A soft PLC that has a program loaded gets
// the solution's, and runs on if it ran.
func (s *Service) UseSolution() (SolutionInfo, error) {
	info, rebuilt, err := s.useSolution()
	if err != nil || !rebuilt {
		return info, err
	}
	// The solution's open items changed the station, which loads again.
	if _, err := s.ReloadStation(); err != nil {
		return SolutionInfo{}, err
	}
	return info, nil
}

// useSolution puts the solution into the open project, as UseSolution does, and says whether
// it changed the items its exercise opens of the station.
func (s *Service) useSolution() (SolutionInfo, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	files, err := s.exerciseFiles()
	if err != nil {
		return SolutionInfo{}, false, err
	}
	solution := programSources(files, solutionDir)
	if len(solution) == 0 {
		return SolutionInfo{}, false, errNoSolution
	}
	dir := filepath.Join(s.proj.dir(), filepath.FromSlash(programsDir))
	if err := replaceUnder(s.proj.dir(), programsDir, solution); err != nil {
		return SolutionInfo{}, false, err
	}
	if s.engine != nil {
		scene := s.engine.Plan().Scene
		for _, id := range plcIDs(scene) {
			if len(under(solution, id+"/")) == 0 {
				continue
			}
			// Building also writes its Bits list. One that does not build is there to go on
			// writing, and the soft PLC keeps what it has, as after any change not downloaded.
			prog, proj, err := buildProgram(filepath.Join(dir, id), scene, id)
			soft := softPLCs.Get(s.proj.key(), id)
			status := soft.Status()
			if err != nil || !status.Loaded {
				continue
			}
			if err := soft.Load(proj, prog); err != nil {
				return SolutionInfo{}, false, err
			}
			setLoadedVersion(s.proj.key(), id, VersionStart)
			if status.State == string(st.Running) {
				if err := soft.Start(); err != nil {
					return SolutionInfo{}, false, err
				}
			}
		}
	}
	rebuilt, err := s.useSolutionOpen()
	if err != nil {
		return SolutionInfo{}, false, err
	}
	info, err := s.savedSolution()
	return info, rebuilt, err
}

var errNoSolution = errors.New("the project has no solution: keep its programs as one first")

// plcIDs are the modules of a station's PLCs, under which their programs are kept.
func plcIDs(scene model.Scene) []string {
	var ids []string
	for _, p := range scene.PLCs {
		ids = append(ids, p.Module)
	}
	if len(ids) == 0 {
		ids = []string{scene.PLC.Module}
	}
	return ids
}

// buildProgram compiles the program of a PLC in a folder for a station. A program that does
// not build gives an error that goes on from its name, with the first thing wrong with it.
func buildProgram(dir string, scene model.Scene, id string) (*st.Program, *plcprog.Project, error) {
	proj, err := plcprog.Open(dir, plcprog.Signals(signalTable(scene, id)))
	if err != nil {
		return nil, nil, fmt.Errorf("cannot be read: %w", err)
	}
	prog, diags, err := proj.Build()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot be read: %w", err)
	}
	if prog == nil {
		why := ""
		if i := slices.IndexFunc(diags, func(d st.Diagnostic) bool { return d.Severity == st.SevError }); i >= 0 {
			why = fmt.Sprintf(": %s, line %d: %s", diags[i].Pos.File, diags[i].Pos.Line, diags[i].Msg)
		}
		return nil, nil, fmt.Errorf("does not build%s", why)
	}
	return prog, proj, nil
}

// scanned is a soft PLC whose timers run on the simulation's time: each scan is one cycle of
// its task after the last.
type scanned struct {
	*plcprog.Soft
	scans int64
	cycle time.Duration
}

func (c *scanned) Scan(in plcio.Image) plcio.Image {
	c.scans++
	return c.Soft.Scan(in)
}

// versionStation sets up the station of a project's exercise on an engine of its own, with
// its settings, and with a version of the exercise's programs on the soft PLCs, running: the
// solution, with the items the exercise opens as the solution has them, or the start, with
// them as students get them. work is a folder to build the programs in.
func versionStation(files map[string][]byte, def ProjectDef, work, version string) (*engine.Engine, *model.ExerciseDef, []*scanned, error) {
	dir, name, missing := solutionDir, "The solution", errNoSolution
	if version == VersionStart {
		dir, name, missing = programsDir, "The start", errors.New("the project has no program yet: write it with Program first")
	}
	solution := programSources(files, dir)
	if len(solution) == 0 {
		return nil, nil, nil, missing
	}
	var err error
	if version == VersionStart {
		files = startFiles(files, def)
	} else if files, err = solvedStation(files, def); err != nil {
		return nil, nil, nil, err
	}
	bundle, ex, err := projectLibrary(mapReader(files), def).LoadExercise(def.Base.Exercise)
	if err != nil {
		return nil, nil, nil, err
	}
	// How the station is built is not looked into here, which takes a while and shows nowhere.
	e, err := engine.NewPreview(bundle)
	if err != nil {
		return nil, nil, nil, err
	}
	for id, v := range def.Parameters {
		_ = e.SetParameter(id, v)
	}
	if err := writeTree(work, solution); err != nil {
		return nil, nil, nil, err
	}
	scene := e.Plan().Scene
	var softs []*scanned
	for _, id := range plcIDs(scene) {
		if len(under(solution, id+"/")) == 0 {
			continue
		}
		prog, proj, err := buildProgram(filepath.Join(work, id), scene, id)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s %w", strings.ToLower(name[:1])+name[1:], err)
		}
		soft := &scanned{Soft: plcprog.NewSoft(name), cycle: prog.Cycle()}
		soft.UseClock(func() time.Duration { return time.Duration(soft.scans) * soft.cycle })
		if err := soft.Download(prog, proj.Meta.Step); err != nil {
			return nil, nil, nil, err
		}
		if err := soft.Start(); err != nil {
			return nil, nil, nil, err
		}
		if err := e.SetControllerFor(id, soft); err != nil {
			return nil, nil, nil, err
		}
		softs = append(softs, soft)
	}
	if len(softs) == 0 {
		return nil, nil, nil, fmt.Errorf("%s is for no PLC the station has", strings.ToLower(name))
	}
	return e, ex, softs, nil
}

// CheckSolution checks the exercise of a project, by its file, with its solution, and gives
// how it went once it is done; SolutionCheckEvent says how far it is. The open project keeps
// the result.
func (s *Service) CheckSolution(file string) (CheckState, error) {
	return s.checkVersion(file, VersionSolution)
}

// CheckStart checks the exercise of a project, by its file, with its start, the programs
// students get, as CheckSolution does with the solution: for its author, to see where a
// student starts from.
func (s *Service) CheckStart(file string) (CheckState, error) {
	return s.checkVersion(file, VersionStart)
}

func (s *Service) checkVersion(file, version string) (CheckState, error) {
	files, err := s.projectFiles(file)
	if err != nil {
		return CheckState{}, err
	}
	def, err := parseProject(files[ProjectFile])
	if err != nil {
		return CheckState{}, err
	}
	if def.Base.Exercise == "" {
		return CheckState{}, errNoExercise
	}
	c := &s.solution
	c.mu.Lock()
	if c.state.Running {
		c.mu.Unlock()
		return CheckState{}, errors.New("a solution is being checked already")
	}
	run, stop := context.WithCancel(s.ctx)
	defer stop()
	c.state, c.stop = CheckState{Exercise: def.Base.Exercise, Running: true, Version: version}, stop
	c.mu.Unlock()
	s.emitSolution()

	err = s.runVersion(run, files, def, version)
	c.mu.Lock()
	stopped := run.Err() != nil
	c.state.Running, c.state.Current, c.state.Stopped = false, nil, stopped
	if err != nil {
		c.state.Error = sentence(err.Error())
	}
	st := c.read()
	c.mu.Unlock()
	// A check that was stopped says nothing about the solution.
	if !stopped {
		r := SolutionResult{Passed: passed(st), At: time.Now().UTC().Format(time.RFC3339), Of: solutionHash(files, def)}
		if version == VersionStart {
			r.Of = startHash(files, def)
		}
		s.keepVersionCheck(file, version, r)
	}
	s.emitSolution()
	return st, nil
}

// runVersion runs the check of a version of the programs, keeping its lines as they come.
func (s *Service) runVersion(ctx context.Context, files map[string][]byte, def ProjectDef, version string) error {
	work, err := os.MkdirTemp("", "taktwin-solution-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	e, ex, softs, err := versionStation(files, def, work, version)
	if err != nil {
		return err
	}
	defer e.Close()
	c := &s.solution
	c.mu.Lock()
	c.state.Planned = exercise.Lines(e.Plan(), ex)
	lines := len(c.state.Planned)
	c.mu.Unlock()
	if lines == 0 {
		return errors.New("the exercise has no lines to check yet: write its steps first")
	}
	s.emitSolution()
	if _, err := exercise.Run(e, ex, exercise.Options{Context: ctx, Progress: func(l exercise.Check) {
		c.mu.Lock()
		// A run that is stopped gives the line it was on as not passed.
		if ctx.Err() == nil {
			c.state.Lines = append(c.state.Lines, l)
		}
		c.mu.Unlock()
		s.emitSolution()
	}}); err != nil {
		return err
	}
	for _, soft := range softs {
		if err := soft.Status().Error; err != nil {
			name := "the solution"
			if version == VersionStart {
				name = "the start"
			}
			return fmt.Errorf("%s stopped with an error: %s, line %d: %s", name, err.Pos.File, err.Pos.Line, err.Msg)
		}
	}
	return nil
}

// keepVersionCheck keeps how the check of a version of the programs went in the project, if
// it is open.
func (s *Service) keepVersionCheck(file, version string, r SolutionResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if open := s.proj.key(); open == "" || !sameFile(open, file) {
		return
	}
	switch {
	case version == VersionStart:
		s.proj.def.StartCheck = &r
	case s.proj.def.Solution != nil:
		s.proj.def.Solution = &r
	default:
		return
	}
	_ = s.saveProject()
}

// SolutionCheck gives how far the check of a solution is, or how the last one went.
func (s *Service) SolutionCheck() CheckState {
	s.solution.mu.Lock()
	defer s.solution.mu.Unlock()
	return s.solution.read()
}

// StopSolutionCheck stops the check of a solution.
func (s *Service) StopSolutionCheck() { s.solution.halt() }

func (s *Service) emitSolution() {
	if app := application.Get(); app != nil {
		app.Event.Emit(SolutionCheckEvent, s.SolutionCheck())
	}
}

// sentence starts a message with a capital letter, to stand on its own.
func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
