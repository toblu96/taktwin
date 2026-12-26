// Package engine couples a plant to a PLC with a deterministic fixed-step clock.
// It has no UI dependency, so tests and the CLI drive the same code as the
// desktop app.
package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/sim"
)

// TickStep is the fixed simulation step.
const TickStep = 2 * time.Millisecond

// Slice is how often Run advances the station on the wall clock, a few steps at a time.
const Slice = 4 * time.Millisecond

// maxFrame caps how much time Run catches up after a stall, and maxStep how much of it at once,
// so that a computer that cannot keep up still shows the station moving. A PLC with a clock of
// its own would see what is caught up as a jump, so with one no more than maxStep is.
const (
	maxFrame = 250 * time.Millisecond
	maxStep  = 40 * time.Millisecond
)

// Snapshot is one complete state of the simulation.
type Snapshot struct {
	Time   float64 `json:"time"`
	Paused bool    `json:"paused"`
	Speed  float64 `json:"speed"`
	// SpeedHeld is set while the speed is held at 1×, as during a check with a PLC outside the
	// app.
	SpeedHeld bool `json:"speedHeld"`
	// Reaches is how many times as fast as real time the station runs while the computer cannot
	// keep up with the speed set, and 0 while it can.
	Reaches    float64             `json:"reaches"`
	Plc        string              `json:"plc"`
	Step       *plcio.StepInfo     `json:"step"`
	Inputs     plcio.Image         `json:"inputs"`
	Outputs    plcio.Image         `json:"outputs"`
	States     []float64           `json:"states"`
	Workpieces []sim.WorkpieceView `json:"workpieces"`
	Bins       [][]string          `json:"bins"`
	Parameters map[string]float64  `json:"parameters"`
	Faults     []string            `json:"faults"`
	// Collisions says what is moving into a workpiece right now, and Hits everything that ran
	// into something since the station was reset.
	Collisions []string `json:"collisions"`
	Hits       []string `json:"hits"`
	// FellOff counts workpieces lost off the station until someone acknowledges it.
	FellOff int `json:"fellOff"`
	// Analog are the values of the PLC's analogue inputs and outputs on the wire, such as in
	// volts, by address.
	Analog map[string]float64 `json:"analog"`
	// Link is set while the PLC is reached over a connection.
	Link *plcio.LinkInfo `json:"link"`
	// IOTest is set while the outputs of every PLC are switched by hand instead of by their
	// programs.
	IOTest bool `json:"ioTest"`
	// PLCs are all the station's PLCs, the first one first, whose state the fields above
	// repeat.
	PLCs []PLCView `json:"plcs"`
}

// PLCView is the state of one of the station's PLCs.
type PLCView struct {
	ID      string             `json:"id"`
	Plc     string             `json:"plc"`
	Step    *plcio.StepInfo    `json:"step"`
	Inputs  plcio.Image        `json:"inputs"`
	Outputs plcio.Image        `json:"outputs"`
	Analog  map[string]float64 `json:"analog"`
	Link    *plcio.LinkInfo    `json:"link"`
	// OwnTime is set for a PLC that keeps its own time, as one outside the app: it does not run
	// faster with the station at a higher speed, nor slow down with it on a slow computer.
	OwnTime bool `json:"ownTime"`
}

// plcRun is one PLC of the station and its program.
type plcRun struct {
	id       string
	ctl      plcio.Controller
	out      plcio.Image
	nextScan time.Duration
	testOut  plcio.Image
	// ownTime is set for a PLC with a clock of its own that does not follow the station.
	ownTime bool
}

// idle is the program of a PLC that none has been given: all its outputs stay off.
type idle struct{}

func (idle) Name() string                 { return "No PLC" }
func (idle) Cycle() time.Duration         { return 10 * time.Millisecond }
func (idle) Scan(plcio.Image) plcio.Image { return plcio.Image{} }
func (idle) Reset()                       {}

// Recorder hears what the station does as it runs: each scan of a PLC, by its place, and each step
// of the station, with a way to take a snapshot of it. It is called while the engine is locked, so
// it must not call it.
type Recorder interface {
	Scanned(plc int, at time.Duration, in, out plcio.Image)
	Moved(at time.Duration, snapshot func() Snapshot)
}

// Engine owns the simulation. All methods are safe for concurrent use. A station with
// several PLCs, as a line of stations, runs a program on each; the methods without a PLC
// act on the first one.
type Engine struct {
	mu     sync.Mutex
	bundle *model.Bundle
	plan   *model.Plan
	plant  *sim.Plant
	plcs   []*plcRun
	params map[string]float64
	// now is the station's time, which the speed makes run faster than the wall clock. The PLCs
	// are scanned on it, so a program does the same at every speed; one that keeps its own time
	// only gets its inputs and gives its outputs as often.
	now    time.Duration
	paused bool
	speed  float64
	// checking is set while a check moves the station on, with AdvanceChecking, instead of Run,
	// which then only adds to budget how far it may go and says so on granted. held keeps the
	// speed at 1× meanwhile, for a PLC that keeps its own time.
	checking bool
	held     bool
	budget   time.Duration
	granted  chan struct{}
	// asking is set while the check waits for the station to move on, and pace is how well the
	// station keeps up with the speed set.
	asking bool
	pace   pace
	// recorder hears what happens, if one is set.
	recorder Recorder
	// cues are still to be played, from cuesFrom on, and cued the signals they have switched.
	cues     []Cue
	cuesFrom time.Duration
	cued     map[int]bool
	// ioTest is set while the outputs of every PLC are switched by hand.
	ioTest bool
	// check finds what is wrong with how the station is built.
	check func(*model.Plan) []model.SceneCheck
}

// New returns an engine for a loaded station and a controller.
func New(bundle *model.Bundle, ctl plcio.Controller) (*Engine, error) {
	return start(bundle, ctl, sim.Check)
}

// NewPreview returns an engine for a station only looked at, as in the library. It checks
// only how the station is laid out, without running each PLC output, which takes a while
// for a large station, as nothing shows what that finds.
func NewPreview(bundle *model.Bundle) (*Engine, error) {
	return start(bundle, idle{}, sim.CheckLayout)
}

func start(bundle *model.Bundle, ctl plcio.Controller, check func(*model.Plan) []model.SceneCheck) (*Engine, error) {
	params := map[string]float64{}
	for _, p := range bundle.Station.Parameters {
		params[p.ID] = p.Default
	}
	plan, err := resolve(bundle, params, check)
	if err != nil {
		return nil, err
	}
	e := &Engine{bundle: bundle, plan: plan, plant: sim.New(plan), params: params, speed: 1, check: check, granted: make(chan struct{}, 1)}
	ids := plan.PLCs
	if len(ids) == 0 {
		ids = []string{""}
	}
	for k, id := range ids {
		run := &plcRun{id: id, ctl: idle{}}
		if k == 0 {
			run.set(ctl)
		}
		e.plcs = append(e.plcs, run)
	}
	return e, nil
}

// set gives the PLC a program, which follows the station if it can: it then scans in step with
// it, so that the same program does the same on a slow computer as on a fast one.
func (r *plcRun) set(ctl plcio.Controller) {
	r.ctl, r.ownTime = ctl, !follow(ctl, true)
}

// ownTime reports whether any PLC keeps its own time.
func (e *Engine) ownTime() bool {
	return slices.ContainsFunc(e.plcs, func(r *plcRun) bool { return r.ownTime })
}

// plc finds a PLC of the station by its module, the first one for "".
func (e *Engine) plc(id string) (*plcRun, error) {
	if id == "" {
		return e.plcs[0], nil
	}
	for _, run := range e.plcs {
		if run.id == id {
			return run, nil
		}
	}
	return nil, fmt.Errorf("the station has no PLC %s", id)
}

// PLCs lists the station's PLCs by their module, the first one first.
func (e *Engine) PLCs() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]string, len(e.plcs))
	for k, run := range e.plcs {
		out[k] = run.id
	}
	return out
}

// resolve evaluates the station and checks how it is built.
func resolve(bundle *model.Bundle, params map[string]float64, check func(*model.Plan) []model.SceneCheck) (*model.Plan, error) {
	plan, err := bundle.Resolve(params)
	if err != nil {
		return nil, err
	}
	plan.Scene.Checks = check(plan)
	return plan, nil
}

// Scene returns the station description for the frontend.
func (e *Engine) Scene() model.Scene {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plan.Scene
}

// Plan returns the resolved station, for looking up states and addresses.
func (e *Engine) Plan() *model.Plan {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plan
}

// Advance runs the simulation for d of simulated time, ignoring pause and speed: the PLCs
// run for as long.
func (e *Engine) Advance(d time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.advance(d)
}

// advance runs the station and its PLCs for d of its time.
func (e *Engine) advance(d time.Duration) {
	outs := make([]plcio.Image, len(e.plcs))
	for end := e.now + d; e.now+TickStep <= end; e.now += TickStep {
		e.cue()
		for k, run := range e.plcs {
			if e.ioTest {
				run.out = run.testOut
			} else if e.now >= run.nextScan {
				in := e.plant.InputsOf(k)
				run.out = run.ctl.Scan(in)
				run.nextScan += run.ctl.Cycle()
				if e.recorder != nil {
					e.recorder.Scanned(k, e.now, in, run.out)
				}
			}
			outs[k] = run.out
		}
		e.plant.StepAll(TickStep.Seconds(), outs)
		if e.recorder != nil {
			e.recorder.Moved(e.now, e.snapshot)
		}
	}
}

// Record has a recorder hear what the station does from now on, or none.
func (e *Engine) Record(r Recorder) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.recorder = r
}

// AdvanceUntil runs until cond holds or timeout passes, and reports whether cond
// was met. It must not call Engine methods other than through the snapshot.
func (e *Engine) AdvanceUntil(cond func(Snapshot) bool, timeout time.Duration) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for end := e.now + timeout; e.now < end; {
		if cond(e.snapshot()) {
			return true
		}
		e.advance(10 * TickStep)
	}
	return cond(e.snapshot())
}

// Now is the station's time: how long it has run since it was reset, which stands still while
// it is paused and runs faster at a higher speed.
func (e *Engine) Now() time.Duration {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.now
}

// States are the values of all states, as in a Snapshot, for looking at them step by step.
func (e *Engine) States() []float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.States()
}

// Snapshot returns the current state.
func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshot()
}

func (e *Engine) snapshot() Snapshot {
	first := e.plcs[0]
	s := Snapshot{
		Time:       e.now.Seconds(),
		Paused:     e.paused,
		Speed:      e.speed,
		SpeedHeld:  e.held,
		Reaches:    e.pace.reaches,
		Plc:        first.ctl.Name(),
		Inputs:     e.plant.Inputs(),
		Outputs:    first.out,
		States:     e.plant.States(),
		Workpieces: e.plant.Workpieces(),
		Bins:       e.plant.Bins(),
		Parameters: e.params,
		Faults:     e.plant.Faults(),
		Collisions: e.plant.Collisions(),
		Hits:       e.plant.Hits(),
		FellOff:    e.plant.FellOff(),
		Analog:     e.plant.Analog(),
		IOTest:     e.ioTest,
	}
	for k, run := range e.plcs {
		view := PLCView{ID: run.id, Plc: run.ctl.Name(), Inputs: e.plant.InputsOf(k), Outputs: run.out, Analog: e.plant.AnalogOf(k), OwnTime: run.ownTime}
		if r, ok := run.ctl.(plcio.StepReporter); ok && !e.ioTest {
			if step := r.Step(); step.Label != "" || step.Number != 0 {
				view.Step = &step
			}
		}
		if r, ok := run.ctl.(plcio.LinkReporter); ok {
			link := r.Link()
			view.Link = &link
		}
		s.PLCs = append(s.PLCs, view)
	}
	s.Step, s.Link = s.PLCs[0].Step, s.PLCs[0].Link
	return s
}

// Run advances in real time and calls emit once per frame until ctx ends. It advances in
// slices much shorter than a frame, so that a PLC that runs on the wall clock, behind a link,
// sees the station move in small steps: advanced a whole frame at once, the station would
// jump by a frame's worth between two looks of the PLC, and a PLC counting an encoder's
// edges could miss one. Where the computer cannot keep up, the station runs slower than the
// speed set, which the snapshot says, rather than in jumps.
func (e *Engine) Run(ctx context.Context, frame time.Duration, emit func(Snapshot)) {
	ticker := time.NewTicker(Slice)
	defer ticker.Stop()
	last, shown := time.Now(), time.Time{}
	var debt time.Duration
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// The clock's time, not the tick's: under load a tick can be stamped later than
			// the next, which would make the time between them negative.
			now := time.Now()
			elapsed := now.Sub(last)
			last = now
			e.mu.Lock()
			// How far the station may go, the most it catches up, and what it does not.
			due, lost := time.Duration(float64(elapsed)*e.speed), time.Duration(0)
			most := time.Duration(float64(maxFrame) * e.speed)
			switch {
			case e.paused:
			case e.checking:
				// No more than a frame's worth is kept, so that after a stall it does not rush. What
				// the check has not asked for is not lost.
				e.budget += due
				if e.asking {
					lost = max(0, e.budget-most)
				}
				e.budget = min(e.budget, most)
				select {
				case e.granted <- struct{}{}:
				default:
				}
			default:
				step := time.Duration(float64(maxStep) * e.speed)
				if e.ownTime() {
					most = step
				}
				debt += due
				lost = max(0, debt-most)
				debt -= lost
				whole := min(debt, step)
				whole -= whole % TickStep
				e.advance(whole)
				debt -= whole
			}
			if e.paused {
				e.pace = pace{}
			} else {
				e.pace.add(elapsed, lost, e.speed)
			}
			if now.Sub(shown) < frame-Slice/2 {
				e.mu.Unlock()
				continue
			}
			shown = now
			snap := e.snapshot()
			e.mu.Unlock()
			emit(snap)
		}
	}
}

// pace finds out whether the station keeps up with the speed set, second by second.
type pace struct {
	// wall is how much of the second has passed and lost how much of the station's time was left
	// out in it; seconds counts how many in a row say otherwise than reaches does.
	wall, lost time.Duration
	seconds    int
	// reaches is as in a Snapshot.
	reaches float64
}

// add notes how much of the station's time was left out while some passed on the wall clock. It
// takes two seconds in a row to say that the station falls behind by more than a tenth, or that
// it keeps up again, so that a hiccup, as when a window opens, says nothing.
func (p *pace) add(elapsed, lost time.Duration, speed float64) {
	p.wall += elapsed
	p.lost += lost
	if p.wall < time.Second {
		return
	}
	behind := p.lost.Seconds() / p.wall.Seconds()
	p.wall, p.lost = 0, 0
	slow := p.reaches > 0
	if (behind > speed/10) == slow {
		p.seconds = 0
	} else if p.seconds++; p.seconds == 2 {
		slow, p.seconds = !slow, 0
	}
	switch {
	case !slow:
		p.reaches = 0
	case p.reaches == 0 || p.seconds == 0:
		p.reaches = max(speed/20, speed-behind)
	}
}

// SetPaused pauses or resumes Run.
func (e *Engine) SetPaused(paused bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = paused
	if paused {
		e.budget = 0
	}
}

// SetSpeed sets how many seconds of the station's time Run simulates in a real second. The PLCs
// run as much faster, their cycles and timers with them, so that a program does the same at every
// speed. One that keeps its own time does not: at a higher speed it can miss a short signal.
func (e *Engine) SetSpeed(speed float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if speed > 0 && !e.held {
		e.speed, e.pace = speed, pace{}
	}
}

// BeginCheck hands the station to a check until EndCheck: it moves on only as far as the check
// asks with AdvanceChecking, at the speed set. A PLC outside the app keeps its own time, on the
// wall clock, so with one the speed is held at 1×, or the same program could do otherwise at 5×.
func (e *Engine) BeginCheck() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.checking, e.budget = true, 0
	e.hold()
}

// EndCheck lets the station run on by itself. A speed that was held at 1× stays there until it is
// set again.
func (e *Engine) EndCheck() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.checking, e.held, e.budget = false, false, 0
}

// hold keeps the speed at 1× during a check while a PLC keeps its own time.
func (e *Engine) hold() {
	if e.held = e.ownTime(); e.held {
		e.speed = 1
	}
}

// follow makes a PLC follow the station or lets it go, and reports whether it does as asked. One
// with no clock of its own always follows.
func follow(ctl plcio.Controller, on bool) bool {
	f, ok := ctl.(plcio.Follower)
	return !ok || f.Follow(on)
}

// AdvanceChecking runs the station on for d of its time during a check, as fast as the speed
// set allows while Run runs: it waits while the station is paused, and until ctx ends at most.
func (e *Engine) AdvanceChecking(ctx context.Context, d time.Duration) {
	e.ask(true)
	defer e.ask(false)
	for d -= d % TickStep; d > 0; {
		e.mu.Lock()
		// In pieces, for others to have a look at the station in between.
		// Never less than nothing, so that the check never runs further than it asks.
		now := max(0, min(d, e.budget-e.budget%TickStep, 10*TickStep))
		e.advance(now)
		e.budget -= now
		e.mu.Unlock()
		if d -= now; now > 0 {
			continue
		}
		select {
		case <-e.granted:
		case <-ctx.Done():
			return
		}
	}
}

func (e *Engine) ask(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.asking = on
}

// SetController swaps the PLC and restarts the station with it, as nothing the old PLC
// was doing carries over. It shuts the old one down if it needs that.
func (e *Engine) SetController(ctl plcio.Controller) { _ = e.SetControllerFor("", ctl) }

// SetControllerFor gives one of the station's PLCs, by its module, another program, and
// restarts the station with it.
func (e *Engine) SetControllerFor(plc string, ctl plcio.Controller) error {
	e.mu.Lock()
	run, err := e.plc(plc)
	if err != nil {
		e.mu.Unlock()
		return err
	}
	old := run.ctl
	follow(old, false)
	run.set(ctl)
	if e.checking {
		e.hold()
	}
	e.ioTest = false
	e.plant.Reset()
	e.now = 0
	for _, r := range e.plcs {
		r.nextScan, r.out, r.testOut = 0, plcio.Image{}, plcio.Image{}
		if r != run {
			r.ctl.Reset()
		}
	}
	e.mu.Unlock()
	// Outside the lock: closing a link can take as long as its network.
	if c, ok := old.(plcio.Closer); ok {
		c.Close()
	}
	return nil
}

// SetIOTest cuts the programs of all the station's PLCs off from the I/O, or connects them
// again. While they are cut off, their outputs do nothing and they get no new inputs, and the
// outputs are switched with SetTestOutputFor. All outputs go off in both directions and the
// station stays as it is, so a workpiece can be positioned for teaching a sensor. Ending it
// restarts the programs, since their steps no longer match the station. Giving a PLC another
// program ends it as well, as the station restarts.
func (e *Engine) SetIOTest(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if on == e.ioTest {
		return
	}
	e.ioTest = on
	for _, run := range e.plcs {
		run.testOut, run.out = plcio.Image{}, plcio.Image{}
		if !on {
			run.ctl.Reset()
			run.nextScan = e.now
		}
	}
}

// SetTestOutput switches one output by hand during an I/O test. The address is as %QX0.3,
// or the name the PLC module gives the variable, such as QB0Bit03.
func (e *Engine) SetTestOutput(address string, on bool) error {
	return e.SetTestOutputFor("", address, on)
}

// SetTestOutputFor switches one output of one of the station's PLCs by hand.
func (e *Engine) SetTestOutputFor(plc, address string, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	run, err := e.plc(plc)
	if err != nil {
		return err
	}
	k := slices.Index(e.plcs, run)
	if k >= len(e.plan.Naming) {
		return errors.New("the station has no PLC")
	}
	at, err := e.plan.Address(k, address)
	if err != nil {
		return err
	}
	if at.Input {
		return fmt.Errorf("%s is an input, and comes from the station", address)
	}
	a, ok := at.InImage()
	if !ok || !slices.ContainsFunc(e.plan.PLCOut, func(o model.PLCBitPlan) bool { return o.PLC == k && o.Addr == a }) {
		return fmt.Errorf("%s is no output bit of the PLC's connectors", address)
	}
	if !e.ioTest {
		return errors.New("outputs can only be switched by hand during an I/O test")
	}
	run.testOut.Set(a, on)
	return nil
}

// SetTestAnalogFor sets an analogue output of one of the station's PLCs by hand, to a value
// on the wire such as volts.
func (e *Engine) SetTestAnalogFor(plc, address string, value float64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	run, err := e.plc(plc)
	if err != nil {
		return err
	}
	k := slices.Index(e.plcs, run)
	at, err := e.plan.Address(k, address)
	if err != nil {
		return err
	}
	x, ok := e.plan.AnalogAt(k, at)
	if !ok || at.Input {
		return fmt.Errorf("%s is no analogue output of the PLC", address)
	}
	if !e.ioTest {
		return errors.New("outputs can only be set by hand during an I/O test")
	}
	x.Scaling.Write(&run.testOut, x.Address, value)
	return nil
}

// ClearTestOutputs switches the outputs of all the station's PLCs off during an I/O test.
func (e *Engine) ClearTestOutputs() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, run := range e.plcs {
		run.testOut = plcio.Image{}
	}
}

// Close shuts down the PLCs that need that.
func (e *Engine) Close() {
	e.mu.Lock()
	var ctls []plcio.Controller
	for _, run := range e.plcs {
		ctls = append(ctls, run.ctl)
	}
	e.mu.Unlock()
	for _, ctl := range ctls {
		if c, ok := ctl.(plcio.Closer); ok {
			c.Close()
		}
	}
}

// AcknowledgeFellOff clears the count of workpieces lost off the station.
func (e *Engine) AcknowledgeFellOff() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.plant.AcknowledgeFellOff()
}

// Reset restarts the plant and the PLC. Pause, speed, parameters and faults are kept.
func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.plant.Reset()
	e.now = 0
	e.cues, e.cued = nil, nil
	for _, run := range e.plcs {
		run.ctl.Reset()
		run.nextScan, run.out, run.testOut = 0, plcio.Image{}, plcio.Image{}
	}
}

// RunAction triggers a function of a module or the station.
func (e *Engine) RunAction(name string, args map[string]string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.RunAction(name, args)
}

// TakeWorkpiece takes a workpiece away by hand, by its id.
func (e *Engine) TakeWorkpiece(id int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.Take(id)
}

// SetControl presses or releases a control.
func (e *Engine) SetControl(name string, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.SetControl(name, on)
}

// SetPin holds a signal on or off, to try out a module without a PLC.
func (e *Engine) SetPin(state int, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.SetPin(state, on)
}

// SetFault enables or clears a fault.
func (e *Engine) SetFault(name string, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.plant.SetFault(name, on)
}

// SetParameter changes a station parameter while the station runs.
func (e *Engine) SetParameter(id string, value float64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	values := make(map[string]float64, len(e.params))
	for k, v := range e.params {
		values[k] = v
	}
	values[id] = value
	plan, err := resolve(e.bundle, values, e.check)
	if err != nil {
		return err
	}
	e.params, e.plan = values, plan
	e.plant.ApplyPlan(plan)
	return nil
}
