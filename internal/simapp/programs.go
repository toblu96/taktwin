package simapp

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/st"
)

// softPLCs are the app's soft PLCs, one for each PLC of each station that has been
// programmed or connected.
var softPLCs plcprog.Manager

// ProgramService is the frontend's programming tool for the PLCs of the station in the
// simulation: their Structured Text projects, building and downloading them into the soft
// PLC, and watching, writing and forcing its variables online. Each method takes the PLC
// by its module, the station's first for "", and those on its files the version of its
// programs, the start or, for an expert on an exercise, the solution: "" is the start.
type ProgramService struct {
	sim *Service
}

// NewProgramService returns the programming tool for the simulation's station.
func NewProgramService(sim *Service) *ProgramService { return &ProgramService{sim: sim} }

// ProgramProject is a PLC's project as the editor opens it.
type ProgramProject struct {
	// Project is the name of the project the program is in, which SaveFile takes.
	Project string         `json:"project"`
	Station string         `json:"station"`
	PLC     string         `json:"plc"`
	Title   string         `json:"title"`
	Files   []plcprog.File `json:"files"`
	Meta    plcprog.Meta   `json:"meta"`
	Status  ProgramStatus  `json:"status"`
	Folder  string         `json:"folder"`
	// Example lists the files of the example program the station's collection has for this
	// PLC, if it has one, and if it may be loaded: not by students in an exercise, which it
	// would solve.
	Example []string `json:"example"`
	// Version is the version of the programs opened, the start or the solution, and Versions
	// says that the project has both, as an exercise has for an expert.
	Version  string `json:"version"`
	Versions bool   `json:"versions"`
	// Other says that the other version has a program, which the editor compares this one with.
	// A solution is made only when it is opened, so the start of an exercise without one has none.
	Other bool `json:"other"`
	// UsesIO says that the program has the I/O list; one made before it has the Bits list, and
	// can be moved onto it with UseIOList.
	UsesIO bool `json:"usesIO"`
}

// ProgramPLC is a PLC of the station, as the program editor lists it: its module, its name,
// and how the project means it to connect, such as "soft" for the app's soft PLC, whose
// program the editor writes.
type ProgramPLC struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mode string `json:"mode"`
}

// ProgramStation is the station whose programs the editor shows, with its PLCs in order.
type ProgramStation struct {
	Name string       `json:"name"`
	PLCs []ProgramPLC `json:"plcs"`
}

// Station lists the PLCs of the open station for the program editor, the first first.
func (p *ProgramService) Station() (ProgramStation, error) {
	s := p.sim
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return ProgramStation{}, errNoProject
	}
	out := ProgramStation{Name: s.bundle.Station.Name, PLCs: []ProgramPLC{}}
	for _, id := range s.engine.Plan().PLCs {
		mode := PLCNone
		if c, ok := s.proj.def.PLCs[s.plcKey(id)]; ok && c.Mode != "" {
			mode = c.Mode
		}
		out.PLCs = append(out.PLCs, ProgramPLC{ID: id, Name: s.plcName(id), Mode: mode})
	}
	return out, nil
}

// ProgramStatus is the soft PLC's state, whether the simulation is connected to it, and the
// project the simulation works in: an editor open on another project's program reloads.
type ProgramStatus struct {
	plcprog.Status
	Connected bool   `json:"connected"`
	Station   string `json:"station"`
	Project   string `json:"project"`
	// Version is the version of the programs the soft PLC has loaded, the start or the solution.
	Version string `json:"version"`
}

// BuildResult is what building a project says.
type BuildResult struct {
	OK          bool            `json:"ok"`
	Diagnostics []st.Diagnostic `json:"diagnostics"`
}

// project opens a version of the program of a PLC of the simulation's station, in the project
// the simulation works in, writing its Bits list from the station's I/O table. The solution is
// made from the start the first time. It gives the project's key, the station and the PLC.
func (p *ProgramService) project(plc, version string) (*plcprog.Project, string, string, string, error) {
	p.sim.mu.Lock()
	station, id, err := p.sim.plcOf(plc)
	if err != nil {
		p.sim.mu.Unlock()
		return nil, "", "", "", err
	}
	folder, err := p.sim.versionFolder(version)
	if err == nil && version == VersionSolution {
		err = p.sim.seedSolution(id)
	}
	if err != nil {
		p.sim.mu.Unlock()
		return nil, "", "", "", err
	}
	scene := p.sim.engine.Plan().Scene
	key, dir := p.sim.proj.key(), p.sim.proj.dir()
	p.sim.mu.Unlock()
	proj, err := plcprog.Open(filepath.Join(dir, folder, id), plcprog.Signals(signalTable(scene, id)))
	if err == nil && proj.Created {
		err = p.formatFollows(key)
	}
	return proj, key, station, id, err
}

// formatFollows writes the project.json of the project the simulation works in anew, after its
// programs changed in a way that changes the project's format, such as a program that is on the
// I/O list now, while it is still the project of the key.
func (p *ProgramService) formatFollows(key string) error {
	p.sim.mu.Lock()
	defer p.sim.mu.Unlock()
	if p.sim.proj.key() != key {
		return nil
	}
	return p.sim.saveProject()
}

// Open opens a version of the program of a PLC, making it from the template the first time.
func (p *ProgramService) Open(plc, version string) (ProgramProject, error) {
	proj, key, station, id, err := p.project(plc, version)
	if err != nil {
		return ProgramProject{}, err
	}
	files, err := proj.Files()
	if err != nil {
		return ProgramProject{}, err
	}
	p.sim.mu.Lock()
	name := station
	if p.sim.bundle != nil {
		name = p.sim.bundle.Station.Name
	}
	versions, student := p.sim.versions(), p.sim.proj.def.Base.Exercise != "" && expertOnly() != nil
	other := versions && p.sim.hasVersion(otherVersion(version), id)
	p.sim.mu.Unlock()
	names := []string{}
	if !student {
		example, _ := p.sim.library().Folder(exampleDir(station, id))
		names = append(names, slices.DeleteFunc(slices.Sorted(maps.Keys(example)), func(n string) bool { return n == plcprog.MetaFile })...)
	}
	if version == "" {
		version = VersionStart
	}
	return ProgramProject{Project: key, Station: station, PLC: id, Title: fmt.Sprintf("%s – %s", name, id), Files: files, Meta: proj.Meta,
		Status: p.status(key, station, id, plc), Folder: proj.Dir, Example: names, Version: version, Versions: versions, Other: other, UsesIO: proj.UsesIO()}, nil
}

// exampleDir is where a collection keeps the example program for a PLC of a station.
func exampleDir(station, plc string) string { return path.Join("programs", station, plc) }

// LoadExample puts the example program of the station's collection in place of a version of
// the program of a PLC: all its files and its task. An example without a task was written for
// the template before the I/O list, which it gets around it. It gives the files it wrote. A
// student in an exercise has none, as it would solve it.
func (p *ProgramService) LoadExample(plc, version string) ([]string, error) {
	p.sim.mu.Lock()
	student := p.sim.proj.def.Base.Exercise != "" && expertOnly() != nil
	p.sim.mu.Unlock()
	if student {
		return nil, errors.New("an exercise has no example program to load")
	}
	proj, key, station, id, err := p.project(plc, version)
	if err != nil {
		return nil, err
	}
	files, err := p.sim.library().Folder(exampleDir(station, id))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("the station has no example program for %s", id)
	}
	if err := proj.Replace(files); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(n string) bool { return n == plcprog.MetaFile }), p.formatFollows(key)
}

// IOList gives the rows of the I/O list of a version of a PLC's program: every input and output
// of the PLC, by its address, with the name the program gives it and what the station has wired
// there. A program made before the I/O list has none.
func (p *ProgramService) IOList(plc, version string) ([]plcprog.Channel, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return nil, err
	}
	if !proj.UsesIO() {
		return []plcprog.Channel{}, nil
	}
	return proj.Channels(), nil
}

// SetIO names the input or output at an address, as %IX0.0, in the I/O list of a version of a
// PLC's program, or takes its name away with "", after which the program reads it by its address.
func (p *ProgramService) SetIO(plc, version, at, name string) error {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return err
	}
	return proj.SetIO(at, name)
}

// UseIOList moves a version of a PLC's program made before the I/O list onto it: the names
// IO_Mapping gives the Bits list become the I/O list's, and IO_Mapping and the Bits list go.
func (p *ProgramService) UseIOList(plc, version string) error {
	proj, key, _, _, err := p.project(plc, version)
	if err != nil {
		return err
	}
	if err := proj.UseIOList(); err != nil {
		return err
	}
	return p.formatFollows(key)
}

// ReadFile gives a source file.
func (p *ProgramService) ReadFile(plc, version, name string) (string, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return "", err
	}
	return proj.Read(name)
}

// SaveFile saves a source file of the program of a PLC, by the key of its project and the
// PLC, as ProgramProject names them: the file goes back to the project it was opened from,
// while that project is open.
func (p *ProgramService) SaveFile(project, plc, version, name, src string) error {
	p.sim.mu.Lock()
	open, dir := p.sim.proj.key(), p.sim.proj.dir()
	folder, err := p.sim.versionFolder(version)
	p.sim.mu.Unlock()
	if err != nil {
		return err
	}
	if project == "" || project != open || !folderName(plc) {
		return fmt.Errorf("the program for %q is not of the open project: it was closed", plc)
	}
	proj := &plcprog.Project{Dir: filepath.Join(dir, folder, plc)}
	return proj.Write(name, src)
}

// folderName tells whether a station or module id is one folder's name, and no way out of
// the programs folder.
func folderName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, `/\`) && filepath.Base(s) == s
}

// AddFile makes a new file of a kind: PROGRAM, FUNCTION_BLOCK, FUNCTION, GVL or TYPE. It
// gives the file's name.
func (p *ProgramService) AddFile(plc, version, name, kind string) (string, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return "", err
	}
	return proj.Add(name, kind)
}

// RemoveFile deletes a file.
func (p *ProgramService) RemoveFile(plc, version, name string) error {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return err
	}
	return proj.Remove(name)
}

// RenameFile renames a file and the POU in it, and the task's use of it. It gives the new
// file's name.
func (p *ProgramService) RenameFile(plc, version, name, to string) (string, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return "", err
	}
	return proj.Rename(name, to)
}

// DuplicateFile copies a file under another name, the POU in it named as the file. It gives the
// new file's name.
func (p *ProgramService) DuplicateFile(plc, version, name, to string) (string, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return "", err
	}
	return proj.Duplicate(name, to)
}

// NewFileText is what a new file of a kind starts with, to show before it is made.
func (p *ProgramService) NewFileText(name, kind string) (string, error) {
	return plcprog.NewFileText(name, kind)
}

// SetTask changes the task: its programs, interval and step variable.
func (p *ProgramService) SetTask(plc, version string, meta plcprog.Meta) error {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return err
	}
	return proj.SetMeta(meta)
}

// Build compiles the project as saved, and says what is wrong with it.
func (p *ProgramService) Build(plc, version string) (BuildResult, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return BuildResult{}, err
	}
	prog, diags, err := proj.Build()
	if err != nil {
		return BuildResult{}, err
	}
	if diags == nil {
		diags = []st.Diagnostic{}
	}
	return BuildResult{OK: prog != nil, Diagnostics: diags}, nil
}

// Check compiles the project with the files being typed as they are now, by name, without
// saving them, and says what is wrong: the editor underlines it while typing.
func (p *ProgramService) Check(plc, version string, texts map[string]string) (BuildResult, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return BuildResult{}, err
	}
	prog, diags, err := proj.BuildWith(texts)
	if err != nil {
		return BuildResult{}, err
	}
	if diags == nil {
		diags = []st.Diagnostic{}
	}
	return BuildResult{OK: prog != nil, Diagnostics: diags}, nil
}

// Format lays out a source file as CODESYS's Format Document does. A file with a syntax
// error stays as it is, and the error says why.
func (p *ProgramService) Format(name, src string) (string, error) { return st.Format(name, src) }

// FixResult is a source file with its mistakes mended, and how many were.
type FixResult struct {
	Text  string `json:"text"`
	Fixed int    `json:"fixed"`
}

// FixAll mends the mistakes of a source file that the compiler knows how to mend, such as a
// ; or a THEN missing at the end of a line. The others stay for the programmer.
func (p *ProgramService) FixAll(name, src string) FixResult {
	text, n := st.FixAll(name, src)
	return FixResult{Text: text, Fixed: n}
}

// Library describes the function blocks and functions the soft PLC brings, for the program
// editor's help, completion and hover.
func (p *ProgramService) Library() []st.Entry { return st.Library() }

// Download builds the project and loads it into the soft PLC, stopped with every variable
// at its initial value, as a login with download does.
func (p *ProgramService) Download(plc, version string) (BuildResult, error) {
	proj, key, _, id, err := p.project(plc, version)
	if err != nil {
		return BuildResult{}, err
	}
	prog, diags, err := proj.Build()
	if err != nil {
		return BuildResult{}, err
	}
	if diags == nil {
		diags = []st.Diagnostic{}
	}
	if prog == nil {
		return BuildResult{Diagnostics: diags}, nil
	}
	soft := softPLCs.Get(key, id)
	p.sim.mu.Lock()
	space := p.sim.space(plc, id)
	p.sim.mu.Unlock()
	soft.SetSpace(space)
	if err := soft.Serve(p.sim.ctx); err != nil {
		return BuildResult{}, err
	}
	if err := soft.Load(proj, prog); err != nil {
		return BuildResult{}, err
	}
	setLoadedVersion(key, id, version)
	return BuildResult{OK: true, Diagnostics: diags}, nil
}

// Run builds a version of a PLC's program, loads it into the soft PLC and runs it, with the
// simulation connected to it: Run in simulation, which tries the start or the solution of an
// exercise on the station.
func (p *ProgramService) Run(plc, version string) (BuildResult, error) {
	r, err := p.Download(plc, version)
	if err != nil || !r.OK {
		return r, err
	}
	now, err := p.Status(plc)
	if err != nil {
		return r, err
	}
	if !now.Connected {
		if err := p.Connect(plc); err != nil {
			return r, err
		}
	}
	if now, err = p.Status(plc); err != nil || now.State == string(st.Running) {
		return r, err
	}
	return r, p.Start(plc)
}

// RunLatest runs a version of a PLC's program as it is saved, with the simulation connected to
// it: the programming tool's Run, one step from any state. It loads the program again only when
// it has to: when none is loaded, another version is, the files or the task have changed since,
// or the program stopped on an error. Otherwise what runs goes on with its variables, or starts
// again from where it was held. Loaded says whether it was loaded, with every variable at its
// start value.
func (p *ProgramService) RunLatest(plc, version string) (RunResult, error) {
	changed, err := p.Changed(plc, version)
	if err != nil {
		return RunResult{}, err
	}
	s, err := p.soft(plc)
	if err != nil {
		return RunResult{}, err
	}
	out := RunResult{OK: true, Diagnostics: []st.Diagnostic{}}
	if status := s.Status(); changed || !status.Loaded || status.State == string(st.Failed) {
		r, err := p.Download(plc, version)
		if err != nil || !r.OK {
			return RunResult{Diagnostics: r.Diagnostics}, err
		}
		out = RunResult{OK: true, Diagnostics: r.Diagnostics, Loaded: true}
	}
	now, err := p.Status(plc)
	if err != nil {
		return out, err
	}
	if !now.Connected {
		if err := p.Connect(plc); err != nil {
			return out, err
		}
	}
	if s.Status().State == string(st.Running) {
		return out, nil
	}
	return out, p.Start(plc)
}

// RunResult is what Run in the programming tool did: whether the program built, with what its
// building said, and whether it was loaded anew.
type RunResult struct {
	OK          bool            `json:"ok"`
	Diagnostics []st.Diagnostic `json:"diagnostics"`
	Loaded      bool            `json:"loaded"`
}

// Changed says whether a version of a PLC's program differs from what its soft PLC has
// loaded: its files or its task have changed since, or the other version is loaded. With
// nothing loaded, nothing has changed.
func (p *ProgramService) Changed(plc, version string) (bool, error) {
	proj, key, _, id, err := p.project(plc, version)
	if err != nil {
		return false, err
	}
	soft := softPLCs.Get(key, id)
	if !soft.Status().Loaded {
		return false, nil
	}
	if version == "" {
		version = VersionStart
	}
	if loadedVersion(key, id) != version {
		return true, nil
	}
	same, err := soft.Loaded(proj)
	return !same, err
}

func (p *ProgramService) soft(plc string) (*plcprog.Soft, error) {
	p.sim.mu.Lock()
	_, id, err := p.sim.plcOf(plc)
	key := p.sim.proj.key()
	p.sim.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return softPLCs.Get(key, id), nil
}

// Start runs the program.
func (p *ProgramService) Start(plc string) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	return s.Start()
}

// Stop holds the program.
func (p *ProgramService) Stop(plc string) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	s.Stop()
	return nil
}

// Reset resets the program's variables, cold or keeping RETAIN ones, and stops it.
func (p *ProgramService) Reset(plc string, cold bool) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	s.ResetProgram(cold)
	return nil
}

// Status reports the soft PLC's state.
func (p *ProgramService) Status(plc string) (ProgramStatus, error) {
	p.sim.mu.Lock()
	station, id, err := p.sim.plcOf(plc)
	key := p.sim.proj.key()
	p.sim.mu.Unlock()
	if err != nil {
		return ProgramStatus{}, err
	}
	return p.status(key, station, id, plc), nil
}

func (p *ProgramService) status(key, station, id, plc string) ProgramStatus {
	st := ProgramStatus{Status: softPLCs.Get(key, id).Status(), Connected: p.sim.PLCFor(plc).Mode == PLCSoft, Station: station, Project: key}
	if st.Loaded {
		st.Version = loadedVersion(key, id)
	}
	return st
}

// Variables lists the program's variables with their values, online.
func (p *ProgramService) Variables(plc string) ([]st.WatchVar, error) {
	s, err := p.soft(plc)
	if err != nil {
		return nil, err
	}
	return s.Variables(), nil
}

// Write sets a variable once, to a value written as a literal.
func (p *ProgramService) Write(plc, path, value string) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	return s.Write(path, value)
}

// Force holds a variable at a value until it is released.
func (p *ProgramService) Force(plc, path, value string) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	return s.Force(path, value)
}

// Release lets a forced variable go; "" lets all go.
func (p *ProgramService) Release(plc, path string) error {
	s, err := p.soft(plc)
	if err != nil {
		return err
	}
	s.Release(path)
	return nil
}

// Connect connects the simulation to the soft PLC of a PLC, over OPC UA.
func (p *ProgramService) Connect(plc string) error {
	return p.sim.SetPLCFor(plc, PLCConfig{Mode: PLCSoft})
}

// OpenWindow opens the programming tool of a PLC in a window of its own, to have it beside
// the simulation.
func (p *ProgramService) OpenWindow(plc, version string) error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("there is no app to open a window in")
	}
	proj, err := p.Open(plc, version)
	if err != nil {
		return err
	}
	q := url.Values{"ide": {proj.PLC}, "station": {proj.Station}, "version": {proj.Version}}
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "PLC " + proj.Title,
		Width:            1280,
		Height:           820,
		MinWidth:         900,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(11, 31, 34),
		URL:              "/?" + q.Encode(),
	})
	return nil
}
