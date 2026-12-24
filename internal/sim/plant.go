// Package sim runs any resolved station. It knows the device and transport
// primitives but nothing about a specific station.
package sim

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// Errors returned by Place.
var (
	ErrBlocked      = errors.New("the belt must be stopped to place a workpiece")
	ErrInTheWay     = errors.New("a workpiece is still in the way there: wait until it has moved on")
	ErrNotNow       = errors.New("that cannot be done now: the station is not ready for it")
	ErrOccupied     = errors.New("there is no room for another workpiece there")
	ErrUnknownKind  = errors.New("unknown workpiece kind")
	ErrWrongFamily  = errors.New("this is set up for another kind of workpiece")
	ErrNothingThere = errors.New("there is nothing to put a workpiece on there")
)

// ErrFull is returned by Place where the transport holds as many workpieces as it takes.
// It is a kind of ErrOccupied, which errors.Is finds in it.
var ErrFull error = full{}

// full is the error of a transport that holds as many workpieces as it takes.
type full struct{}

func (full) Error() string        { return "that is full: it holds no more workpieces" }
func (full) Is(target error) bool { return target == ErrOccupied }

type part struct {
	id   int
	kind string
	seg  int
	s    float64
	// across is how far its middle is to the left of the middle of a transport with a width.
	across float64
	off    model.Point // where its base is from a gripper's tip while it holds this, in the tip's frame
	// dir is the way its length points, level and of unit length: in the station, or while a
	// gripper holds it, in the tip's frame. It matters for one with a size.
	dir model.Point
	// up is which way its top points in the frame of the tip of a gripper that holds it.
	up   model.Point
	fall *fall // set once it has left the station
	// loads are what was set onto it, such as a cap, or boxes on a pallet, and onto those in
	// turn, in the order they came, so that each comes after what it is on.
	loads []load
	// marks are what processes left on it, such as a hole or how many coins are in it.
	marks map[string]float64
	gone  bool // joined onto another one, and removed after this step
	// upsideDown is a workpiece that lies with its top down, as a cup with its opening.
	upsideDown bool
	// side is a round workpiece that lies on its side, its axis level along dir, from its
	// base to its top, and its position under its middle (K12).
	side bool
	// data are the words written to the RFID tag it carries, nil while none is.
	data []float64
}

// load is a workpiece that was set onto another one, or onto one of its loads, and goes
// along with it: its id, kind and marks, where its base is from the base of the workpiece at
// the bottom, along that one's heading, to its left and up, the way it points in that frame,
// which of the loads before it it is on, or -1 for the workpiece itself, and how it holds on
// there.
type load struct {
	id    int
	kind  string
	off   model.Point
	dir   model.Point
	on    int
	bond  bond
	marks map[string]float64
	// up is which way its top points in the frame of the workpiece at the bottom, for one
	// that leans, or zero for one that stands straight.
	up model.Point
	// upsideDown is a load that lies with its top down.
	upsideDown bool
	// proud is how far it still stands out of its seat until a press pushes it home, in mm.
	proud float64
	// data are the words written to its RFID tag.
	data []float64
}

// bond is how a load holds on to what it is on (ADR 0003, K22).
type bond uint8

const (
	// rests: a tool lifts it off again, as a box off a pallet or a cap that is only put on.
	rests bond = iota
	// pressed: fixed, it goes along for good, as a cap pressed on or screwed on.
	pressed
	// jammed: set down too far off its place, it sits tilted on the rim and goes along, until
	// a tool lifts it off.
	jammed
	// inside: put into the cavity of a cup-shaped body, it lies on the floor or on what is in
	// there already, as a coin.
	inside
	// lies: set onto a body the wrong way round, onto its closed bottom or its side or itself
	// upside down, it lies flat on top and goes along, until a tool lifts it off. A process
	// does not fix it.
	lies
)

// jamTilt is how far a jammed load leans.
const jamTilt = 12 * math.Pi / 180

// work is how far a process is with the workpiece under it.
type work struct {
	id    int // the workpiece, or 0
	timer float64
	done  bool
}

// fall is a workpiece on its way to the floor.
type fall struct {
	at, velocity model.Point
	dir          model.Point // horizontal, the way it tips over
	tumbled      float64     // radians
	// over is one that tipped over an edge it was set down on, which lands in the pose it
	// turned nearest to: upright, on its side or upside down (K12).
	over bool
}

const (
	gravity = 9810.0 // mm/s²
	floorZ  = 0.0
	// Tipping over a belt's end roller throws a workpiece outwards, past the edge of the
	// plate a few mm further on, which a fall straight down would land on.
	tipSpeed   = 260.0 // mm/s
	tumbleRate = 7.0   // radians/s
)

type segment struct {
	*model.SegmentPlan
	up model.Point
	// takenBack is whether another transport takes workpieces over at its start, as it runs
	// back: by a link, or for one with a width, by the surface under its open start.
	takenBack bool
}

// Plant is the state of a running station. It is not safe for concurrent use.
type Plant struct {
	plan     *model.Plan
	segments []segment
	v        []float64 // state values, indexed like plan.States
	parts    []part
	nextID   int
	hold     []float64 // remaining off-delay per sensor
	rides    []int     // segments that ride on moving nodes
	rideYaw  []float64 // which way the node of each of rides faced, NaN before it is known
	sensors  []model.SensorPlan
	dists    []model.DistancePlan  // the plan's, moved along where they ride on nodes
	grids    []model.LightGridPlan // the same for light grids
	readers  []model.ReaderPlan    // and for code and RFID readers
	writing  []bool                // whether each reader's write was on in the last step
	works    []work                // per process
	feeds    []feed                // per source
	vacuum   []float64             // per gripper, how long it has touched what it is to hold
	drives   []float64             // how fast each vehicle drives, from -1 back to 1 forward, as it ramps
	taken    map[string]int        // workpieces the sinks took away, by kind
	goals    []float64             // where each positioning axis is driving to, or NaN
	goes     []bool                // whether each axis's go input was on in the last step
	waits    []float64             // how long each logic device has wanted to change
	plcOut   map[int]bool
	failed   []bool // sensor fault per sensor
	forced   map[int]float64
	tips     []model.Point    // where each gripper's tip is
	frames   []frame          // the axes of each gripper's tip, as its joints turn it
	carrier  []int            // per segment, the gripper whose workpiece it carries, or -1
	moves    map[int]moved    // what each cylinder's position moves
	limited  map[int]bool     // positions of cylinders and axes that stop on what they press on
	stopped  bool             // the last travel stopped short on what it met
	boxes    []box            // where the solids are while the sensors look, or nil while things move
	bounds   [][2]model.Point // the axis-aligned boxes around those
	free     map[int]bool     // positions of cylinders without force, by their valve or without air
	runs     []float64        // how fast each transport runs, from -1 back to 1 forward, as it ramps
	speeds   []float64        // the same for each axis
	counted  []float64        // how far each encoder has moved since its reset
	last     []float64        // where what each encoder counts was in the last step
	tracks   []int8           // where in a pulse each fast counter's tracks were, -1 before the first step
	near     [][]int          // obstacles each solid can reach
	nearTip  [][]int          // obstacles a workpiece in each gripper can reach
	stalled  map[int]int      // cylinder position that a workpiece stopped this step, to the workpiece
	hit      []string         // what moved into a workpiece
	everHit  []string         // everything that ran into something since the reset
	cut      bool             // a safety relay is open: the switched outputs are off
	programs []program        // per program device
	struck   []struck         // every fixed part something ran into, for the station checks
	fell     int              // workpieces lost off the station since this was last acknowledged
	before   []float64        // room for the gaps of a move

	// What the contact checks keep between calls, to skip what lies far apart.
	hulls    [][2]model.Point     // each solid's box in its own frame, widened to take in its outline
	solidAt  [][2]model.Point     // the axis-aligned box round each solid's hull, as pairs last worked them out
	solidBy  [][]int              // the states each solid's place depends on
	solidWas [][]float64          // their values when solidAt was worked out, or nil before
	spans    []span               // each workpiece's span, as pairs last worked them out
	sideMemo map[reachKey]float64 // sideReach of pairs of upright workpieces, as it was worked out

	kinds    map[string]model.WorkpieceKind
	shapes   map[string]profile // the outline of each round kind that has one
	turnedTo map[string]profile // the same, turned over
	radii    map[string]float64 // the radius of each round kind, the widest of its outline
	cavities map[string]cavity  // the inside of each cup-shaped kind
	radius   float64
	height   float64
	reach    float64             // the radius around the largest kind of workpiece
	lying    float64             // how far the largest round kind reaches from its middle on its side
	wide     bool                // some transport has a width
	hits     []hit               // room for what a sensor's ray meets
	nearRay  []int               // room for the workpieces near a ray
	cone     []model.Point       // room for the rays of an ultrasonic sensor's cone
	was      map[int]model.Point // where each workpiece was when the sensors last looked, by id
	grid     grid                // the workpieces by where they are
	span     float64             // how far apart two workpieces that touch are at most, over the floor
	tall     float64             // the height of the tallest kind
}

// New returns a plant in its power-on state.
func New(plan *model.Plan) *Plant {
	p := &Plant{
		plan:     plan,
		v:        make([]float64, len(plan.States)),
		hold:     make([]float64, len(plan.Sensors)),
		waits:    make([]float64, len(plan.Logic)),
		works:    make([]work, len(plan.Processes)),
		feeds:    make([]feed, len(plan.Sources)),
		vacuum:   make([]float64, len(plan.Grippers)),
		drives:   make([]float64, len(plan.Vehicles)),
		taken:    map[string]int{},
		goals:    make([]float64, len(plan.Axes)),
		goes:     make([]bool, len(plan.Axes)),
		speeds:   make([]float64, len(plan.Axes)),
		free:     map[int]bool{},
		plcOut:   map[int]bool{},
		failed:   make([]bool, len(plan.Sensors)),
		forced:   map[int]float64{},
		was:      map[int]model.Point{},
		tips:     make([]model.Point, len(plan.Grippers)),
		frames:   make([]frame, len(plan.Grippers)),
		moves:    map[int]moved{},
		stalled:  map[int]int{},
		kinds:    map[string]model.WorkpieceKind{},
		shapes:   map[string]profile{},
		turnedTo: map[string]profile{},
		radii:    map[string]float64{},
		cavities: map[string]cavity{},
		radius:   plan.Scene.Workpieces.Diameter / 2,
		height:   plan.Scene.Workpieces.Height,
	}
	p.segments = make([]segment, len(plan.Segments))
	p.takeSegments(plan)
	p.reach = p.radius
	for _, k := range plan.Scene.Workpieces.Kinds {
		p.kinds[k.ID] = k
		if len(k.Size) == 2 {
			p.reach = math.Max(p.reach, math.Hypot(k.Size[0], k.Size[1])/2)
			continue
		}
		p.shapeKind(k)
		p.reach = math.Max(p.reach, p.radiusOf(k.ID))
		// On its side, a round one reaches half its height along its axis.
		p.lying = math.Max(p.lying, math.Hypot(p.radiusOf(k.ID), p.kindHeight(k.ID)/2))
	}
	for _, k := range plan.Scene.Workpieces.Kinds {
		p.tall = math.Max(p.tall, p.kindHeight(k.ID))
	}
	// Two workpieces that touch, side by side or one on the other, are at most this far apart.
	p.span = 2*math.Max(p.reach, p.lying) + p.tall
	p.grid = newGrid(math.Max(p.span/6, 60))
	p.carrier = make([]int, len(plan.Segments))
	for i := range p.carrier {
		p.carrier[i] = -1
	}
	for i := range plan.Grippers {
		p.carrier[plan.Grippers[i].Segment] = i
	}
	for _, o := range plan.PLCOut {
		p.plcOut[o.State] = true
	}
	for _, o := range plan.PLCAnalogOut {
		p.plcOut[o.State] = true
	}
	p.index()
	p.Reset()
	for i := range p.segments {
		s := &p.segments[i]
		back := tangent(s.SegmentPlan, 0)
		s.takenBack = s.Prev >= 0 || s.Open && s.Width > 0 && p.offEnd(i, s.From, model.Point{X: -back.X, Y: -back.Y, Z: -back.Z}).Onto != ""
	}
	return p
}

// moved is what a cylinder takes along.
type moved struct {
	solids, grippers, pushers []int
}

// index works out what each cylinder moves and which obstacles that can ever reach, as
// nearly all of a station stays out of range of the few parts that move.
func (p *Plant) index() {
	clear(p.moves)
	p.limited = map[int]bool{}
	for _, c := range p.plan.Cylinders {
		if c.Limited {
			p.limited[c.Position] = true
		}
	}
	for _, a := range p.plan.Axes {
		if a.Limited {
			p.limited[a.Position] = true
		}
	}
	for s := range p.plan.Solids {
		for _, state := range jointsOf(&p.plan.Solids[s].Chain) {
			m := p.moves[state]
			m.solids = append(m.solids, s)
			p.moves[state] = m
		}
	}
	for g := range p.plan.Grippers {
		for _, state := range jointsOf(&p.plan.Grippers[g].Tip) {
			m := p.moves[state]
			m.grippers = append(m.grippers, g)
			p.moves[state] = m
		}
	}
	for i := range p.plan.Pushers {
		state := p.plan.Pushers[i].Position
		m := p.moves[state]
		m.pushers = append(m.pushers, i)
		p.moves[state] = m
	}
	p.near = make([][]int, len(p.plan.Solids))
	p.hulls = make([][2]model.Point, len(p.plan.Solids))
	p.solidAt = make([][2]model.Point, len(p.plan.Solids))
	p.sideMemo = map[reachKey]float64{}
	p.solidBy, p.solidWas = nil, nil
	for s := range p.plan.Solids {
		solid := &p.plan.Solids[s]
		lo, hi := solid.Min, solid.Max
		for _, q := range solid.Outline {
			lo.X, lo.Y = min(lo.X, q.X), min(lo.Y, q.Y)
			hi.X, hi.Y = max(hi.X, q.X), max(hi.Y, q.Y)
		}
		p.hulls[s] = [2]model.Point{lo, hi}
		by := []int{}
		for _, l := range solid.Chain.Joints() {
			by = append(by, l.State)
			if l.Route != nil {
				by = append(by, l.Track)
			}
		}
		p.solidBy = append(p.solidBy, by)
		p.solidWas = append(p.solidWas, nil)
		corners := []model.Point{}
		for _, x := range []float64{solid.Min.X, solid.Max.X} {
			for _, y := range []float64{solid.Min.Y, solid.Max.Y} {
				for _, z := range []float64{solid.Min.Z, solid.Max.Z} {
					corners = append(corners, model.Point{X: x, Y: y, Z: z})
				}
			}
		}
		p.near[s] = p.reachable(&solid.Chain, corners, 1, solid.Carrier)
	}
	p.nearTip = make([][]int, len(p.plan.Grippers))
	for g := range p.plan.Grippers {
		grip := &p.plan.Grippers[g]
		pad := 2*p.reach + grip.Reach + p.height
		p.nearTip[g] = p.reachable(&grip.Tip, []model.Point{{}}, pad, grip.Carrier)
	}
}

// jointsOf lists the states that move a chain, also by what it rides on.
func jointsOf(c *model.Chain) []int {
	var states []int
	for _, l := range c.Joints() {
		if !slices.Contains(states, l.State) {
			states = append(states, l.State)
		}
	}
	return states
}

// reachable lists the obstacles of other modules within pad of where a chain can take some
// points, trying each of its joints at several positions.
func (p *Plant) reachable(c *model.Chain, points []model.Point, pad float64, root string) []int {
	states := append([]float64(nil), p.v...)
	lo := model.Point{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	hi := model.Point{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}
	joints := jointsOf(c)
	var try func(j int)
	try = func(j int) {
		if j < len(joints) {
			for _, f := range []float64{0, 0.25, 0.5, 0.75, 1} {
				states[joints[j]] = f
				try(j + 1)
			}
			return
		}
		for _, point := range points {
			q := c.Apply(point, states)
			lo = model.Point{X: min(lo.X, q.X), Y: min(lo.Y, q.Y), Z: min(lo.Z, q.Z)}
			hi = model.Point{X: max(hi.X, q.X), Y: max(hi.Y, q.Y), Z: max(hi.Z, q.Z)}
		}
	}
	try(0)
	var near []int
	for o := range p.plan.Obstacles {
		ob := &p.plan.Obstacles[o]
		if ob.Root == root {
			continue
		}
		b := obstacleBox(ob)
		a, z := b.bounds()
		if a.X <= hi.X+pad && z.X >= lo.X-pad && a.Y <= hi.Y+pad && z.Y >= lo.Y-pad && a.Z <= hi.Z+pad && z.Z >= lo.Z-pad {
			near = append(near, o)
		}
	}
	return near
}

// ApplyPlan takes over parameter-dependent values from a plan resolved from the
// same bundle, without disturbing the running state.
func (p *Plant) ApplyPlan(plan *model.Plan) {
	p.plan = plan
	p.takeSegments(plan)
	clear(p.plcOut)
	for _, o := range plan.PLCOut {
		p.plcOut[o.State] = true
	}
	for _, o := range plan.PLCAnalogOut {
		p.plcOut[o.State] = true
	}
	p.index()
}

// Reset removes all workpieces and returns actuators and controls to power-on.
// Parameters and faults are kept.
func (p *Plant) Reset() {
	clear(p.forced)
	clear(p.stalled)
	p.hit = nil
	p.everHit = nil
	p.fell = 0
	p.parts = p.parts[:0]
	p.grid.stale = true
	p.nextID = 0
	clear(p.v)
	clear(p.hold)
	clear(p.waits)
	clear(p.works)
	clear(p.feeds)
	clear(p.vacuum)
	clear(p.drives)
	for k := range p.plan.Vehicles {
		vp := &p.plan.Vehicles[k]
		p.v[vp.Track], p.v[vp.Value] = float64(vp.RestTrack+1), vp.RestAt
	}
	clear(p.taken)
	clear(p.goes)
	clear(p.free)
	clear(p.speeds)
	p.runs = make([]float64, len(p.segments))
	p.counted = make([]float64, len(p.plan.Encoders))
	p.last = make([]float64, len(p.plan.Encoders))
	p.tracks = make([]int8, len(p.plan.PLCCounters))
	for i := range p.tracks {
		p.tracks[i] = -1
	}
	p.startPrograms()
	// The safety circuit is closed at power-on.
	for i := range p.plan.Safety {
		p.v[p.plan.Safety[i].OK] = 1
	}
	for i := range p.goals {
		p.goals[i] = math.NaN()
	}
	for i := range p.plan.Axes {
		if a := &p.plan.Axes[i]; a.Done >= 0 {
			p.v[a.Done] = 1
		}
	}
	for i := range p.plan.Cylinders {
		c := &p.plan.Cylinders[i]
		if c.RestOut {
			p.v[c.Position] = 1
		}
	}
	p.updateCylinders(0)
	p.updateMotors()
	p.updateAxes(0)
	p.updateEncoders()
	p.refreshRides()
	p.refreshTips()
	p.updateSensors(0)
	p.updateLogic(0)
	p.copyNets()
	// The fast counters start at 0 from where the tracks stand.
	p.updateCounters()
}

// SetControl presses or releases a button, or turns a key switch.
func (p *Plant) SetControl(name string, on bool) error {
	i, ok := p.plan.Controls[name]
	if !ok {
		return fmt.Errorf("unknown control %q", name)
	}
	p.v[i] = b2f(on)
	p.copyNets()
	return nil
}

// SetPin holds a signal on or off, to try out a module without a PLC. Reset ends it.
func (p *Plant) SetPin(state int, on bool) error {
	if state < 0 || state >= len(p.v) {
		return fmt.Errorf("no signal %d", state)
	}
	p.forced[state] = b2f(on)
	p.v[state] = b2f(on)
	p.copyNets()
	return nil
}

// SetFault enables or clears the fault of a sensor.
func (p *Plant) SetFault(name string, on bool) error {
	for i := range p.plan.Sensors {
		s := &p.plan.Sensors[i]
		if s.Name == name && s.Fault {
			p.failed[i] = on
			p.updateSensors(0)
			p.copyNets()
			return nil
		}
	}
	return fmt.Errorf("unknown fault %q", name)
}

// Faults returns the names of the active faults.
func (p *Plant) Faults() []string {
	active := []string{}
	for i, f := range p.failed {
		if f {
			active = append(active, p.plan.Sensors[i].Name)
		}
	}
	return active
}

// RunAction triggers a function of the model. A placeWorkpiece action takes the
// workpiece kind as args["kind"].
func (p *Plant) RunAction(name string, args map[string]string) error {
	a, ok := p.plan.Actions[name]
	if !ok {
		return fmt.Errorf("unknown action %q", name)
	}
	switch a.Type {
	case "clearTransport":
		if a.Over != nil {
			p.clearAt(*a.Over)
		} else {
			p.clearSegment(a.Segment)
		}
	case "placeWorkpiece":
		if err := p.place(&a, args["kind"], args["upsideDown"] == "true"); err != nil {
			return err
		}
	}
	p.updateSensors(0)
	p.copyNets()
	return nil
}

// place puts a new workpiece on a transport. As on a real station, this is
// refused while it is blocked or the position is occupied, and once the
// transport holds as many as the action says it takes.
func (p *Plant) place(a *model.ActionPlan, kind string, upsideDown bool) error {
	k, ok := p.kinds[kind]
	if !ok {
		return ErrUnknownKind
	}
	if a.Family != "" && k.Family != a.Family {
		return ErrWrongFamily
	}
	if a.BlockedBy >= 0 && p.v[a.BlockedBy] >= 0.5 {
		return p.blockedBy(a.BlockedBy)
	}
	if a.Capacity > 0 && a.Segment >= 0 && a.Over == nil {
		n := 0
		for i := range p.parts {
			if p.parts[i].seg == a.Segment {
				n++
			}
		}
		if n >= a.Capacity {
			return ErrFull
		}
	}
	w := part{kind: kind, seg: a.Segment, s: a.At, upsideDown: upsideDown}
	if at, ok := a.Kinds[kind]; ok {
		w.s = at
	}
	if a.Over != nil {
		// Into a nest there first, as what is set down there goes into it (K16).
		nested := false
		p.nests(*a.Over, a.Over.Z-40, a.Over.Z+4, func(seg int, along float64) bool {
			w.seg, w.s, nested = seg, along, true
			return true
		})
		if !nested {
			seg, s, ok := p.surfaceBelow(*a.Over, p.radius/2, -1)
			if !ok {
				return ErrNothingThere
			}
			w.seg, w.s = seg, s
		}
	}
	w.dir = level(a.Heading)
	if w.dir == (model.Point{}) {
		seg := p.segments[w.seg].SegmentPlan
		w.dir = level(model.Point{X: seg.To.X - seg.From.X, Y: seg.To.Y - seg.From.Y})
	}
	if w.dir == (model.Point{}) {
		w.dir = model.Point{X: 1}
	}
	for i := range p.parts {
		if p.parts[i].fall == nil && p.partsGap(&w, &p.parts[i]) < placeRoom {
			return ErrOccupied
		}
	}
	p.nextID++
	w.id = p.nextID
	p.parts = append(p.parts, w)
	return nil
}

// blockedBy says why an action that state blocks is refused: a belt that runs, a sensor
// that sees a workpiece, or anything else.
func (p *Plant) blockedBy(state int) error {
	for i := range p.segments {
		if p.segments[i].Drive == state {
			return ErrBlocked
		}
	}
	for _, m := range p.plan.Motors {
		if m.Running == state {
			return ErrBlocked
		}
	}
	for _, s := range p.plan.Sensors {
		if s.Detected == state || s.Free == state {
			return ErrInTheWay
		}
	}
	for _, d := range p.plan.Distances {
		if d.Detected == state {
			return ErrInTheWay
		}
	}
	return ErrNotNow
}

// clearAt takes away what stands at a point.
func (p *Plant) clearAt(at model.Point) {
	p.parts = slices.DeleteFunc(p.parts, func(w part) bool {
		if _, held := p.holder(w.seg); held || w.fall != nil {
			return false
		}
		c := p.world(&w)
		return p.footOf(&w).contains(at.X, at.Y, 0) && math.Abs(c.Z-at.Z) <= 4
	})
	p.grid.stale = true
}

func (p *Plant) clearSegment(seg int) {
	kept := p.parts[:0]
	for _, w := range p.parts {
		if w.seg != seg {
			kept = append(kept, w)
		}
	}
	p.parts = kept
	p.grid.stale = true
}

// Step advances the plant by dt seconds with the given outputs of its first PLC, and none of
// any other.
func (p *Plant) Step(dt float64, out plcio.Image) { p.StepAll(dt, []plcio.Image{out}) }

// StepAll advances the plant by dt seconds with the outputs of each of its PLCs, in the
// order of Plan.PLCs. A PLC without an image has all its outputs off.
func (p *Plant) StepAll(dt float64, outs []plcio.Image) {
	p.updateCounts()
	p.updateSafety()
	for i := range p.plan.PLCOut {
		o := &p.plan.PLCOut[i]
		on := false
		if o.PLC < len(outs) {
			on = outs[o.PLC].Get(o.Addr)
		}
		p.v[o.State] = b2f(on && !(o.Switched && p.cut))
	}
	for _, o := range p.plan.PLCAnalogOut {
		v := 0.0
		if o.PLC < len(outs) {
			v = o.Scaling.Read(outs[o.PLC], o.Address)
		}
		p.v[o.State] = v
	}
	for state, value := range p.forced {
		p.v[state] = value
	}
	p.hit = p.hit[:0]
	clear(p.stalled)
	p.grid.stale = true
	p.updateSources(dt)
	p.updatePrograms(dt)
	p.updateCylinders(dt)
	p.updateMotors()
	p.updateAxes(dt)
	p.updateVehicles(dt)
	p.refreshRides()
	p.lift()
	p.updateGrippers(dt)
	p.turnHeld()
	p.sweep()
	p.updatePushers()
	p.updateRuns(dt)
	for i := range p.segments {
		s := &p.segments[i]
		if s.Drive >= 0 || p.runs[i] < 0 {
			p.v[s.Travel] += p.runs[i] * s.speed(p) * dt
		}
	}
	// Nothing moves the solids from here on in this step: the workpieces run along their
	// transports and the sensors look. Both meet the solids where they are now, worked out
	// once for all of them.
	p.boxes, p.bounds = p.boxes[:0], p.bounds[:0]
	for s := range p.plan.Solids {
		b := solidBox(&p.plan.Solids[s], p.v)
		lo, hi := b.bounds()
		p.boxes, p.bounds = append(p.boxes, b), append(p.bounds, [2]model.Point{lo, hi})
	}
	for i := range p.parts {
		p.move(i, dt)
	}
	p.updateSinks()
	// What reaches the floor is lost.
	p.parts = slices.DeleteFunc(p.parts, func(w part) bool {
		lost := w.fall != nil && w.fall.at.Z <= floorZ && !w.gone
		if lost {
			p.fell++
		}
		return lost
	})
	p.grid.stale = true
	p.sweep()
	p.updateFixtures()
	p.updateEncoders()
	p.updateSensors(dt)
	p.boxes, p.bounds = p.boxes[:0], p.bounds[:0]
	p.updateProcesses(dt)
	p.updateLogic(dt)
	p.copyNets()
	p.updateCounters()
}

// counterCodes is where in a pulse two tracks a quarter of a pulse apart are, by A and B:
// A on alone, then both, then B alone, then neither, as they come running forward.
var counterCodes = [2][2]int8{{3, 2}, {0, 1}}

// updateCounters counts, for each fast counter of a PLC, the pulses on its inputs since the
// last step, as a PLC's high-speed counter does between two scans of its program.
func (p *Plant) updateCounters() {
	for i := range p.plan.PLCCounters {
		c := &p.plan.PLCCounters[i]
		a := p.v[c.A] >= 0.5
		if c.B < 0 {
			// One track: up at each rising edge.
			now := int8(b2f(a))
			if p.tracks[i] == 0 && now == 1 {
				p.v[c.State]++
			}
			p.tracks[i] = now
			continue
		}
		now := counterCodes[b2i(a)][b2i(p.v[c.B] >= 0.5)]
		if last := p.tracks[i]; last >= 0 {
			switch (now - last + 4) % 4 {
			case 1:
				p.v[c.State]++
			case 3:
				p.v[c.State]--
			}
		}
		p.tracks[i] = now
	}
}

// FellOff returns how many workpieces left the station without being taken off by hand,
// since this was last acknowledged. Only that and Reset clear it, as a fall is over in a moment.
func (p *Plant) FellOff() int { return p.fell }

// AcknowledgeFellOff clears FellOff.
func (p *Plant) AcknowledgeFellOff() { p.fell = 0 }

// Collisions returns what moved into a workpiece in this step.
func (p *Plant) Collisions() []string { return append([]string{}, p.hit...) }

// Hits returns everything that ran into something since the reset, each once.
func (p *Plant) Hits() []string { return append([]string{}, p.everHit...) }

// Inputs returns the input image of the first PLC for the current state.
func (p *Plant) Inputs() plcio.Image { return p.InputsOf(0) }

// InputsOf returns the input image of PLC k, in the order of Plan.PLCs: its bits, and its
// analogue inputs as the PLC module places them.
func (p *Plant) InputsOf(k int) plcio.Image {
	var in plcio.Image
	for i := range p.plan.PLCIn {
		if s := &p.plan.PLCIn[i]; s.PLC == k {
			in.Set(s.Addr, p.v[s.State] >= 0.5)
		}
	}
	for _, a := range p.plan.PLCAnalog {
		if a.PLC == k {
			a.Scaling.Write(&in, a.Address, p.v[a.State])
		}
	}
	for _, c := range p.plan.PLCCounters {
		if c.PLC == k {
			in.SetRaw(c.Address, uint32(int32(p.v[c.State])))
		}
	}
	return in
}

// Analog returns the analogue values of the first PLC (see AnalogOf).
func (p *Plant) Analog() map[string]float64 { return p.AnalogOf(0) }

// AnalogOf returns the values of the analogue inputs and outputs of PLC k, on the wire,
// such as in volts, and the counts of its fast counters, by address.
func (p *Plant) AnalogOf(k int) map[string]float64 {
	out := map[string]float64{}
	for _, list := range [][]model.PLCAnalogPlan{p.plan.PLCAnalog, p.plan.PLCAnalogOut} {
		for _, a := range list {
			if a.PLC == k {
				out[a.Address.String()] = p.v[a.State]
			}
		}
	}
	for _, c := range p.plan.PLCCounters {
		if c.PLC == k {
			out[c.Address.String()] = p.v[c.State]
		}
	}
	return out
}

// States returns a copy of all state values, indexed like Scene.States.
func (p *Plant) States() []float64 { return append([]float64(nil), p.v...) }

// WorkpieceView is a workpiece as seen by a renderer.
type WorkpieceView struct {
	ID   int         `json:"id"`
	Kind string      `json:"kind"`
	At   model.Point `json:"at"`
	Up   model.Point `json:"up"`
	// Heading is the way its length points, level, for one with a size.
	Heading model.Point `json:"heading"`
	// Loads are what was set onto it, from the bottom up, and Marks what processes left.
	Loads []LoadView         `json:"loads,omitempty"`
	Marks map[string]float64 `json:"marks,omitempty"`
	// On is the transport it is on, and S how far along it, unless it is held or falling.
	On         string  `json:"on,omitempty"`
	S          float64 `json:"s"`
	UpsideDown bool    `json:"upsideDown,omitempty"`
	Side       bool    `json:"side,omitempty"` // lying on its side, its axis Up
	// Data are the words written to its RFID tag.
	Data []float64 `json:"data,omitempty"`
}

// LoadView is a workpiece set onto another one, or onto one of its loads: its id and kind,
// where its base is from the base of the workpiece at the bottom, along that one's heading, to
// its left and up, and the way it points in that frame. On is the load it is on, or -1 for
// the workpiece itself, and Bond how it holds on there: "rests", "fixed", "jammed", "inside"
// the cavity of what it is on, or "lies" on it the wrong way round.
type LoadView struct {
	ID      int                `json:"id"`
	Kind    string             `json:"kind"`
	At      model.Point        `json:"at"`
	Heading model.Point        `json:"heading"`
	On      int                `json:"on"`
	Bond    string             `json:"bond"`
	Marks   map[string]float64 `json:"marks,omitempty"`
	// Up is which way its top points in that frame, for one that leans as it jammed or lies
	// upside down.
	Up *model.Point `json:"up,omitempty"`
	// Data are the words written to its RFID tag.
	Data []float64 `json:"data,omitempty"`
}

// String is how a bond is named in a view.
func (b bond) String() string {
	return [...]string{"rests", "fixed", "jammed", "inside", "lies"}[b]
}

// Workpieces returns all workpieces for rendering.
func (p *Plant) Workpieces() []WorkpieceView {
	out := make([]WorkpieceView, 0, len(p.parts))
	for i := range p.parts {
		w := &p.parts[i]
		up := p.upOf(w)
		if w.gone {
			continue
		}
		view := WorkpieceView{ID: w.id, Kind: w.kind, At: p.world(w), Up: up, Heading: p.headingOf(w), Marks: w.marks, UpsideDown: w.upsideDown, Side: w.side, Data: w.data}
		for _, l := range w.loads {
			lv := LoadView{ID: l.id, Kind: l.kind, At: l.off, Heading: l.dir, On: l.on, Bond: l.bond.String(), Marks: l.marks, Data: l.data}
			if l.up != (model.Point{}) {
				lv.Up = &l.up
			}
			if l.upsideDown {
				// Turned over about its middle: the base it is drawn from is on top.
				lv.At.Z += p.kindHeight(l.kind)
				lv.Up = &model.Point{Z: -1}
			}
			view.Loads = append(view.Loads, lv)
		}
		if _, held := p.holder(w.seg); !held && w.fall == nil {
			view.On, view.S = p.segments[w.seg].Name, w.s
		}
		if w.side {
			// Drawn from the middle of its base, half its height back along its axis.
			h, r := p.kindHeight(w.kind), p.radiusOf(w.kind)
			view.At = model.Point{X: view.At.X - w.dir.X*h/2, Y: view.At.Y - w.dir.Y*h/2, Z: view.At.Z + r}
		}
		if w.upsideDown {
			// Turned over about its middle: the base it is drawn from is on top.
			h := p.heightOf(w)
			view.At = model.Point{X: view.At.X + up.X*h, Y: view.At.Y + up.Y*h, Z: view.At.Z + up.Z*h}
			view.Up = model.Point{X: -up.X, Y: -up.Y, Z: -up.Z}
		}
		out = append(out, view)
	}
	return out
}

// Take takes a workpiece away by hand, by its id.
func (p *Plant) Take(id int) error {
	i := slices.IndexFunc(p.parts, func(w part) bool { return w.id == id && !w.gone })
	if i < 0 {
		return fmt.Errorf("there is no workpiece %d", id)
	}
	p.parts = slices.Delete(p.parts, i, i+1)
	p.grid.stale = true
	p.updateSensors(0)
	p.copyNets()
	return nil
}

// Bins returns the workpiece kinds on each transport that shows a fill level.
func (p *Plant) Bins() [][]string {
	out := make([][]string, len(p.plan.Bins))
	for i, seg := range p.plan.Bins {
		out[i] = []string{}
		for j := range p.parts {
			if p.parts[j].seg == seg {
				out[i] = append(out[i], p.parts[j].kind)
			}
		}
	}
	return out
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// turned returns a point turned about the vertical through the origin.
func turned(a model.Point, by float64) model.Point {
	sin, cos := math.Sincos(by)
	return model.Point{X: a.X*cos - a.Y*sin, Y: a.X*sin + a.Y*cos, Z: a.Z}
}

func dist(a, b model.Point) float64 {
	dx, dy, dz := a.X-b.X, a.Y-b.Y, a.Z-b.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// holder returns the gripper whose workpiece a segment carries, and whether there is one.
func (p *Plant) holder(seg int) (int, bool) {
	if seg < 0 || seg >= len(p.carrier) || p.carrier[seg] < 0 {
		return -1, false
	}
	return p.carrier[seg], true
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
