package plcprog

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/toblu96/taktwin/internal/opcsim"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/st"
)

// Soft is a soft PLC inside the app: it runs a compiled Structured Text program on its
// task's cycle, and serves its inputs and outputs over OPC UA, as a PLC outside the app does.
// Connected to a station it is scanned in step with it, so that a slow computer slows both
// down together, and on its own it runs on the wall clock. A programming tool downloads,
// starts, watches and forces it.
type Soft struct {
	mu     sync.Mutex
	name   string
	prog   *st.Program
	rt     *st.Runtime
	step   string
	start  time.Time
	cycle  time.Duration
	server *opcsim.Server
	ctx    context.Context
	// space is how the server names the nodes of the image.
	space opcsim.Space
	// clock gives the time for the timers; nil is the wall clock since the start.
	clock func() time.Duration
	// following is set while the station runs the program, scan by scan, instead of the
	// server: at is the PLC's time then, and out what the last scan gave, for the server.
	following bool
	at        time.Duration
	out       plcio.Image
	// loaded is when the program was downloaded, and sum what it was built from.
	loaded time.Time
	sum    string
	// texts are the sources it was built from, by file, and watcher hears of each cycle the
	// station runs.
	texts   map[string]string
	watcher Watcher
}

// Watcher hears what the program does while the station runs it, cycle by cycle: each statement
// that ran, then the end of the cycle, with a way to read the program's variables. It is called
// while the PLC is locked, so it must not call it.
type Watcher interface {
	Ran(at st.Pos)
	Cycled(read func(path string) (string, error))
}

// Watch has a watcher hear of the program's cycles from now on, or none.
func (s *Soft) Watch(w Watcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.watcher = w
}

// Sources are the texts of the program that is loaded, by file, whatever the project's files say
// by now. A program loaded without a project has none.
func (s *Soft) Sources() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.texts)
}

// Sum says what the program that is loaded was built from, "" for none.
func (s *Soft) Sum() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sum
}

// NewSoft makes a soft PLC without a program, named as the simulation shows it.
func NewSoft(name string) *Soft {
	return &Soft{name: name, start: time.Now(), cycle: 20 * time.Millisecond}
}

// Name implements plcio.Controller.
func (s *Soft) Name() string { return s.name }

// Cycle implements plcio.Controller.
func (s *Soft) Cycle() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cycle
}

// UseClock makes the timers run on a clock of the caller's, such as the simulation's time
// when it drives the PLC itself instead of over OPC UA.
func (s *Soft) UseClock(clock func() time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clock = clock
}

func (s *Soft) now() time.Duration {
	if s.clock != nil {
		return s.clock()
	}
	if s.following {
		return s.at
	}
	return time.Since(s.start)
}

// Scan implements plcio.Controller: one cycle of the program. While the PLC follows the
// station, which scans it through its link, this gives what it last put out and runs nothing.
func (s *Soft) Scan(in plcio.Image) plcio.Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.following {
		return s.out
	}
	return s.scan(in)
}

// scan runs one cycle of the program, under s.mu.
func (s *Soft) scan(in plcio.Image) plcio.Image {
	var out plcio.Image
	if s.rt == nil {
		return out
	}
	copy(out[:], s.rt.Scan(in[:], s.now()))
	return out
}

// follow lets the station run the program, or hands it back to the server and the wall clock.
// The PLC's time goes on from where it is both ways, so that no timer jumps.
func (s *Soft) follow(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if on == s.following {
		return
	}
	if on {
		s.at, s.out = s.now(), plcio.Image{}
	} else {
		s.start = time.Now().Add(-s.at)
	}
	s.following = on
}

// scanFollowing runs one cycle for the station, a cycle of the PLC's time after the last.
func (s *Soft) scanFollowing(in plcio.Image) plcio.Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.at += s.cycle
	if s.watcher == nil || s.rt == nil {
		s.out = s.scan(in)
		return s.out
	}
	s.rt.Trace = s.watcher.Ran
	s.out = s.scan(in)
	s.rt.Trace = nil
	s.watcher.Cycled(s.rt.Read)
	return s.out
}

// Reset implements plcio.Controller: a cold reset, after which a program that ran runs on,
// as when the station restarts.
func (s *Soft) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return
	}
	state, _ := s.rt.State()
	s.rt.ResetCold()
	if state != st.Stopped {
		_ = s.rt.Start()
	}
}

// Step implements plcio.StepReporter, from the variable the project names as its step.
func (s *Soft) Step() plcio.StepInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil || s.step == "" {
		return plcio.StepInfo{}
	}
	v, err := s.rt.Read(s.step)
	if err != nil {
		return plcio.StepInfo{}
	}
	var n int
	if _, err := fmt.Sscan(v, &n); err != nil || n < 0 || n > 65535 {
		return plcio.StepInfo{Label: v}
	}
	return plcio.StepInfo{Number: uint16(n), Label: s.step}
}

// Download loads a compiled program, stopped and with every variable at its initial value,
// as a programming tool's login with download does. The step is the path of the variable
// that holds the sequence's step, or empty.
func (s *Soft) Download(prog *st.Program, step string) error {
	return s.download(prog, step, "", nil)
}

// Load downloads the program a project's last Build gave, keeping what it was built from, so
// that Loaded can tell whether the project has changed since.
func (s *Soft) Load(p *Project, prog *st.Program) error {
	return s.download(prog, p.Meta.Step, p.built, p.texts)
}

// Loaded says whether the soft PLC has the program that the project builds now: it has one, and
// it was loaded from the project's sources and task as they are saved.
func (s *Soft) Loaded(p *Project) (bool, error) {
	s.mu.Lock()
	sum := s.sum
	has := s.rt != nil
	s.mu.Unlock()
	if !has || sum == "" {
		return false, nil
	}
	now, err := p.Sum()
	return now == sum, err
}

func (s *Soft) download(prog *st.Program, step, sum string, texts map[string]string) error {
	s.mu.Lock()
	s.prog, s.rt, s.step, s.loaded, s.sum, s.texts = prog, st.NewRuntime(prog), step, time.Now(), sum, texts
	restart := s.server != nil && prog.Cycle() != s.cycle
	s.cycle = prog.Cycle()
	ctx := s.ctx
	s.mu.Unlock()
	// The OPC UA server scans on the task's interval, so a new interval needs a new server.
	if restart {
		s.mu.Lock()
		old := s.server
		s.server = nil
		s.mu.Unlock()
		old.Close()
		return s.Serve(ctx)
	}
	return nil
}

// SetSpace says how the OPC UA server names the nodes of the image. A running server starts
// again with new names.
func (s *Soft) SetSpace(sp opcsim.Space) {
	s.mu.Lock()
	changed := sp.PLC != s.space.PLC || !maps.Equal(sp.Labels, s.space.Labels) || !slices.Equal(sp.Addresses, s.space.Addresses)
	s.space = sp
	srv, ctx := s.server, s.ctx
	if changed {
		s.server = nil
	}
	s.mu.Unlock()
	if changed && srv != nil {
		srv.Close()
		_ = s.Serve(ctx)
	}
}

// Serve starts the OPC UA server, if it does not run yet.
func (s *Soft) Serve(ctx context.Context) error {
	s.mu.Lock()
	if s.server != nil {
		s.mu.Unlock()
		return nil
	}
	s.ctx = ctx
	space := s.space
	s.mu.Unlock()
	srv, err := opcsim.StartOnFreePort(ctx, s, space)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.server = srv
	s.mu.Unlock()
	return nil
}

// Endpoint is where the OPC UA server is reached, or empty while it does not run.
func (s *Soft) Endpoint() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.server == nil {
		return ""
	}
	return s.server.Endpoint()
}

// Close stops the OPC UA server.
func (s *Soft) Close() {
	s.mu.Lock()
	srv := s.server
	s.server = nil
	s.mu.Unlock()
	if srv != nil {
		srv.Close()
	}
}

var errNoProgram = errors.New("the PLC has no program yet: build it and download it first")

// Start runs the program.
func (s *Soft) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return errNoProgram
	}
	return s.rt.Start()
}

// Stop holds the program.
func (s *Soft) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt != nil {
		s.rt.Stop()
	}
}

// ResetProgram resets the variables, cold or keeping the RETAIN ones, and stops.
func (s *Soft) ResetProgram(cold bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return
	}
	if cold {
		s.rt.ResetCold()
	} else {
		s.rt.ResetWarm()
	}
}

// Status is what a programming tool shows of a PLC.
type Status struct {
	Loaded   bool             `json:"loaded"`
	State    string           `json:"state"`
	Error    *st.RuntimeError `json:"error"`
	Cycles   int64            `json:"cycles"`
	Cycle    string           `json:"cycle"`
	Endpoint string           `json:"endpoint"`
	Forced   []string         `json:"forced"`
	LoadedAt string           `json:"loadedAt"`
}

// Status reports the PLC's state.
func (s *Soft) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Status{State: "empty", Cycle: s.cycle.String(), Forced: []string{}}
	if s.server != nil {
		out.Endpoint = s.server.Endpoint()
	}
	if s.rt == nil {
		return out
	}
	state, err := s.rt.State()
	out.Loaded, out.State, out.Error, out.Cycles = true, string(state), err, s.rt.Cycles()
	out.Forced = append(out.Forced, s.rt.Forced()...)
	out.LoadedAt = s.loaded.Format(time.TimeOnly)
	return out
}

// Variables lists the program's variables with their values.
func (s *Soft) Variables() []st.WatchVar {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return []st.WatchVar{}
	}
	return s.rt.Variables()
}

// Write sets a variable once.
func (s *Soft) Write(path, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return errNoProgram
	}
	return s.rt.Write(path, value)
}

// Force holds a variable at a value.
func (s *Soft) Force(path, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt == nil {
		return errNoProgram
	}
	return s.rt.Force(path, value)
}

// Release lets a forced variable go; "" lets all go.
func (s *Soft) Release(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt != nil {
		s.rt.Release(path)
	}
}

// LinkProgram is what the simulation's OPC UA link may do with this PLC: show its step, reset
// it along with the station, and scan it in step with the station. Closing the link leaves the
// PLC running, as the programming tool owns it.
func (s *Soft) LinkProgram() interface {
	Step() (plcio.StepInfo, bool)
	Reset()
	Follow(on bool)
	Scan(in plcio.Image) plcio.Image
	Cycle() time.Duration
	Close()
} {
	return linkProgram{s}
}

type linkProgram struct{ s *Soft }

func (l linkProgram) Step() (plcio.StepInfo, bool) {
	info := l.s.Step()
	return info, info.Label != ""
}
func (l linkProgram) Reset() { l.s.Reset() }
func (l linkProgram) Close() {}

func (l linkProgram) Follow(on bool)                  { l.s.follow(on) }
func (l linkProgram) Scan(in plcio.Image) plcio.Image { return l.s.scanFollowing(in) }
func (l linkProgram) Cycle() time.Duration            { return l.s.Cycle() }

// Manager keeps the soft PLCs of the app, one for each PLC of each project.
type Manager struct {
	mu   sync.Mutex
	plcs map[string]*Soft
}

// Get gives the soft PLC for a PLC of a project, making it on first use.
func (m *Manager) Get(project, plc string) *Soft {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.plcs == nil {
		m.plcs = map[string]*Soft{}
	}
	key := project + "/" + plc
	s := m.plcs[key]
	if s == nil {
		s = NewSoft(fmt.Sprintf("Soft PLC %s (Structured Text)", plc))
		m.plcs[key] = s
	}
	return s
}

// Drop stops the soft PLCs of a project and forgets them, so that the project starts afresh
// when it is opened again.
func (m *Manager) Drop(project string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, s := range m.plcs {
		if strings.HasPrefix(key, project+"/") {
			s.Close()
			delete(m.plcs, key)
		}
	}
}

// Rename keeps the soft PLCs of a project, running, under the project's new name.
func (m *Manager) Rename(project, to string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, s := range m.plcs {
		if plc, ok := strings.CutPrefix(key, project+"/"); ok {
			delete(m.plcs, key)
			m.plcs[to+"/"+plc] = s
		}
	}
}

// Close stops every soft PLC's server.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.plcs {
		s.Close()
	}
}
