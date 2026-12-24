// Package model loads stations and modules from JSON files and resolves them
// into a Plan, the fully numeric description used by the simulation and the 3D
// view. See catalog/README.md for the file format.
package model

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/version"
	"github.com/toblu96/taktwin/st"
)

// FormatVersion is the format of part files this build writes, and the newest it reads.
// Modules, workpiece sets and stations have their own: ModuleFormat, WorkpieceFormat and
// StationFormat.
const FormatVersion = 3

// ModuleFormat is the newest format of module files this build reads, which one with help of its
// own or a detent is in. Any other module stays in format 3, for older apps to read.
const ModuleFormat = 4

// WorkpieceFormat is the newest format of workpiece sets this build reads, which one with a
// tight kind, or one that only a press pushes home, is in. Any other stays in format 3.
const WorkpieceFormat = 4

// StationFormat is the format of station files this build writes, and the newest it reads.
const StationFormat = 7

// OldestFormat and OldestStationFormat are the oldest formats this build still reads. Each
// newer format only adds to the one before, so this build reads an older file as it is, and
// an older app refuses a newer one rather than misread what it does not know.
const (
	OldestFormat        = 2
	OldestStationFormat = 5
)

// checkFormat tells whether this build reads a file of the format got, of those from oldest
// to newest, and why not.
func checkFormat(what string, got, oldest, newest int) error {
	switch {
	case got > newest:
		return fmt.Errorf("%s is of format %d, from a newer version of Taktwin: this one, %s, reads up to %d", what, got, version.Version, newest)
	case got < oldest:
		return fmt.Errorf("%s: format %d is not supported, this version reads %d to %d", what, got, oldest, newest)
	}
	return nil
}

// Vec3 is a point or direction in a model file.
type Vec3 [3]Num

// ParameterDef declares a module parameter. One with a Label is a setting that people can
// change, of a Kind: build for how the module is put together, such as the number on a slide
// or the angle of a sensor, or physics for how it behaves, such as the speed of a belt.
// Description says in a sentence or two what it does. A setting that is a number keeps
// between Min and Max, in steps of Step, or takes one of Options. One without a Label is the
// module's own business, and not offered to people.
type ParameterDef struct {
	ID          string    `json:"id"`
	Default     Num       `json:"default"`
	Label       string    `json:"label,omitempty"`
	Unit        string    `json:"unit,omitempty"`
	Kind        string    `json:"kind,omitempty"`
	Description string    `json:"description,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	Step        float64   `json:"step,omitempty"`
	Options     []float64 `json:"options,omitempty"`
	// Names says what each of Options is, such as Round and Square for a body's shape.
	Names []string `json:"names,omitempty"`
}

// Allows reports whether a value is within the parameter's limits, and if not, why.
func (p *ParameterDef) Allows(v float64) error {
	switch {
	case len(p.Options) > 0 && !slices.Contains(p.Options, v):
		return fmt.Errorf("%s is one of %v, not %g", cmp.Or(p.Label, p.ID), p.Options, v)
	case p.Min != nil && v < *p.Min-1e-9, p.Max != nil && v > *p.Max+1e-9:
		return fmt.Errorf("%s is between %g and %g %s, not %g", cmp.Or(p.Label, p.ID), deref(p.Min), deref(p.Max), p.Unit, v)
	}
	return nil
}

func deref(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// Kinds of settings.
const (
	KindBuild   = "build"
	KindPhysics = "physics"
)

// NeedDef is how many modules of a kind a module needs on it, or among its parts, to work,
// such as the motor controller of a conveyor. A station without them still loads, and the
// station checks say what is missing, and Why it matters.
type NeedDef struct {
	Module string `json:"module"`
	Min    int    `json:"min,omitempty"`
	Why    string `json:"why,omitempty"`
}

// GeometryDef uses the names and parameters of three.js geometries where one
// exists. From and To on a CylinderGeometry, and SectorGeometry, are extensions.
// ExtrudeGeometry takes its Shape as Points and Holes, and extrudes along +z.
type GeometryDef struct {
	Type           string `json:"type"`
	Width          Num    `json:"width"`
	Height         Num    `json:"height"`
	Depth          Num    `json:"depth"`
	Radius         Num    `json:"radius"`
	RadialSegments Num    `json:"radialSegments"`
	From           Vec3   `json:"from"`
	To             Vec3   `json:"to"`
	Center         [2]Num `json:"center"`

	Points [][2]Num   `json:"points,omitempty"`
	Holes  [][][2]Num `json:"holes,omitempty"`

	Inner      Num `json:"inner"`
	Outer      Num `json:"outer"`
	Start      Num `json:"start"`
	End        Num `json:"end"`
	InnerStart Num `json:"innerStart"`
}

// LabelDef draws text on a node, on a plate if it has a Background.
type LabelDef struct {
	Text       string `json:"text"`
	Size       Num    `json:"size"`
	Color      string `json:"color,omitempty"`
	Background string `json:"background,omitempty"`
}

// RepeatDef places copies of a node along a step.
type RepeatDef struct {
	Count Num  `json:"count"`
	Step  Vec3 `json:"step"`
}

// NodeDef is one element of a module's 3D model, shaped like a three.js Object3D.
// Rotation is in degrees. Logic refers to nodes by Name and never to their shape,
// so a node can be refined without touching the module's behaviour.
type NodeDef struct {
	Name     string       `json:"name,omitempty"`
	When     Num          `json:"when"`
	Position Vec3         `json:"position"`
	Rotation Vec3         `json:"rotation"`
	Geometry *GeometryDef `json:"geometry,omitempty"`
	Material string       `json:"material,omitempty"`
	Label    *LabelDef    `json:"label,omitempty"`
	Belt     string       `json:"belt,omitempty"` // transport a belt surface follows
	Part     string       `json:"part,omitempty"` // shared part drawn at this node
	NoPick   bool         `json:"noPick,omitempty"`
	Repeat   *RepeatDef   `json:"repeat,omitempty"`
	Children []NodeDef    `json:"children,omitempty"`
}

// PartDef is a shared 3D part, such as a connector, that modules draw with the
// Part field of a node. Improving a part improves every module that uses it. A
// node in a part with the material "inherit" takes the material of that node.
type PartDef struct {
	Format int       `json:"format"`
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Model  []NodeDef `json:"model"`

	collection string
}

// Collection is the collection the part comes from, "" for the user's own.
func (p *PartDef) Collection() string { return p.collection }

// JointDef moves a node with a state. The state's range 0..1 maps to Range, in
// degrees for a revolute joint and mm for a prismatic one.
type JointDef struct {
	Node   string `json:"node"`
	Type   string `json:"type"` // revolute, prismatic or path
	Axis   Vec3   `json:"axis"`
	Origin Vec3   `json:"origin"`
	Range  [2]Num `json:"range"`
	Driver string `json:"driver"`
	When   Num    `json:"when"`
	// Path is the way a path joint moves its node, as a carriage on a curved track or a
	// vehicle on its route: lines and arcs end to end, in the node's own frame, Range in mm
	// along them. The node moves as far as the point that far along is from the start, and
	// turns about its z axis as the path turns.
	Path []PathDef `json:"path,omitempty"`
}

// DeviceDef is one working part of a module. Type selects which fields apply: cylinder,
// reedSwitch, axis, motorController, encoder, sensor, distanceSensor, lightGrid, scale,
// codeReader, rfid, gripper, pusher, solid, fixture, process, source, sink, vehicle, point,
// button, key, lamp, logic, safetyRelay, program or plc.
type DeviceDef struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	When Num    `json:"when"`

	// cylinder: moves Stroke mm at Speed mm/s, back at RetractSpeed, as its throttles set them,
	// or also at Speed without one. Valve is monostable (one coil, the cylinder returns to Rest
	// as it drops), bistable (two coils, it stays where the last one drove it), or a 5/3-way
	// valve with two coils that in its middle position, with neither on, holds the cylinder
	// where it is (closedCentre) or lets it go free (exhaustCentre).
	Valve        string `json:"valve,omitempty"`
	Rest         string `json:"rest,omitempty"` // retracted or extended
	Stroke       Num    `json:"stroke"`
	Speed        Num    `json:"speed"`
	RetractSpeed Num    `json:"retractSpeed"`
	// Air names a state, such as a pin, that says whether the cylinder has compressed air. A
	// cylinder without it, or one let go free, has no force: it does not move, and jaws it
	// drives let go of what they hold.
	Air string `json:"air,omitempty"`
	// Limited is a cylinder whose force a pressure regulator turns down, or an axis with a
	// force limit: it stops on what it presses on, and that is no collision.
	Limited Num `json:"limited"`
	// Stop names a state that, while on, holds the cylinder at StopAt mm on its way out, as a
	// stop cylinder that comes out into its path gives a lifting axis a middle position.
	Stop   string `json:"stop,omitempty"`
	StopAt Num    `json:"stopAt"`

	// axis: a motor that moves Stroke mm or degrees at Speed per second, forward while its
	// forward input is on and backward while backward is, and stops wherever both are off or
	// on. Forward and Backward instead make it follow states, such as a motor controller's
	// forward. Wrap makes it turn on endlessly, as a turntable, instead of stopping at its ends.
	Forward  string `json:"forward,omitempty"`
	Backward string `json:"backward,omitempty"`
	Wrap     bool   `json:"wrap,omitempty"`
	// Factor names a state that scales an axis's speed while it follows its inputs, as a
	// motor controller's factor slows it to creep speed.
	Factor string `json:"factor,omitempty"`
	// Ramp is how many seconds an axis or a transport takes to get up to its speed, and to
	// stop from it: an axis driving to a target brakes in time to stop there.
	Ramp Num `json:"ramp"`
	// Detent pulls an axis that has stopped onto the nearest of its detent positions, as a
	// spring detent or a tapered index bolt centres a dial.
	Detent *DetentDef `json:"detent,omitempty"`
	// Targets make it a positioning axis, as a motor controller with taught records: while
	// its input go comes on, it drives to the target that its inputs record0, record1 and
	// record2 select, counted in binary, in mm (or degrees) from its start. Its state done is
	// on once it is there, and off while it moves.
	Targets []Num `json:"targets,omitempty"`
	// Enable gives a positioning axis's controller an input enable, without which it does
	// not move, and the states ready (enabled), homed and error, as a stepper motor's
	// controller reports them.
	Enable bool `json:"enable,omitempty"`
	// Setpoint makes it a positioning axis that drives to the value of its input setpoint,
	// in mm (or degrees) from its start, as its input go comes on, as a drive with a numeric
	// setpoint. Its state done is on once it is there.
	Setpoint bool `json:"setpoint,omitempty"`

	// program: a controller of the module's own, as a machine's built-in control, written in
	// Structured Text: the file Source in the module's folder, running its PROGRAM named
	// Program (the first one without) every Cycle seconds (0.01 without) on the simulation's
	// clock. Its VAR_INPUT variables are inputs of the device that pins can drive, and its
	// VAR_OUTPUT variables states that pins can read, by their names, as controller.busy.
	// Reads gives variables the values of states of the module, such as "x.value", or of the
	// station, by a name starting with / that the station passes in its texts, such as
	// "/{belt}.surface.count", which keeps its initial value where the station names none; a
	// transport's count is how many workpieces are on it, and its
	// before is on while another transport takes them over at its start. Writes
	// sets states of the module to variables, such as the input "x.setpoint", each by the
	// variable's name; a name ending in [a..b] binds the elements of an array, with {} in the
	// state standing for the index. A BOOL is 0 or 1 and a TIME counts seconds.
	Source  string            `json:"source,omitempty"`
	Program string            `json:"program,omitempty"`
	Cycle   Num               `json:"cycle"`
	Reads   map[string]string `json:"reads,omitempty"`
	Writes  map[string]string `json:"writes,omitempty"`
	// compiled is the program, read with the module, and inputs and outputs the names of its
	// VAR_INPUT and VAR_OUTPUT variables.
	compiled        *st.Program
	pou             string
	inputs, outputs []string

	// reedSwitch
	Cylinder string `json:"cylinder,omitempty"`
	At       string `json:"at,omitempty"` // retracted or extended

	// sensor
	Origin    Vec3 `json:"origin"`
	Direction Vec3 `json:"direction"`
	Reach     Num  `json:"reach"`
	// Detect is what the sensor reacts to: metal (inductive, within Reach scaled by the
	// metal), reflection (the first surface its ray meets reflects at least Threshold
	// percent of the light), beam (less than Threshold percent of the light gets through all
	// its beam crosses), capacitive (any material within Reach, a body by its outline and,
	// through a wall it is not tuned to, what was filled into it, of a relative permittivity
	// of at least Threshold) or colour (the colour of the first surface its ray meets matches
	// one of Colours, within Tolerance percent).
	Detect    string `json:"detect,omitempty"`
	Threshold Num    `json:"threshold"`
	OffDelay  Num    `json:"offDelay"`
	// lightGrid: Beams through-beams from Origin along Direction, each Reach long, Pitch apart,
	// as a curtain of light. Each is broken while less than Threshold percent of the light gets
	// through it, 50 without it, and its states beam1 and on say so, count how many are and
	// highest the number of the highest one, 0 for none, as a grid that measures heights.
	Beams Num  `json:"beams"`
	Pitch Vec3 `json:"pitch"`
	// scale: weighs all that Transport, one of its module's, carries, with what stands on it
	// and what was filled into it, by their masses: mass in g, value 0 to 10 V up to Max g,
	// and detected from Threshold g on, or with anything on it without one.
	Transport string `json:"transport,omitempty"`
	Max       Num    `json:"max"`
	// encoder: counts how far Transport, one of its module's, or the axis Axis has moved, one
	// count each Resolution mm (or degrees): count, up forward and down backward, and the two
	// tracks a and b, a quarter of a count apart, as an incremental encoder gives them. Its
	// input reset sets the count to 0.
	Axis       string `json:"axis,omitempty"`
	Resolution Num    `json:"resolution"`
	// codeReader: reads along a ray from Origin along Direction, within Reach, the first
	// workpiece it meets, as a vision sensor or a barcode reader does: its value is the kind's
	// code, or with Gives "id" the workpiece's own id, and detected is on while it reads one.
	//
	// rfid: reads and writes the tag of the nearest workpiece along its ray within Reach,
	// through anything in front of it. present is on while a tag is there, and tag is its
	// workpiece's id. data is the word at address of the tag, and as write comes on it writes
	// store there. A real reader's protocol is a program device that drives these.
	Gives string `json:"gives,omitempty"`
	// Colours are the colours a colour sensor is taught, as "#rrggbb", up to eight. Its states
	// colour1 to colour8 say which one it sees, and value its number, 0 for none. Tolerance is
	// how far, in percent of the whole range, a colour may be off and still match, 10 without
	// it.
	Colours   []string `json:"colours,omitempty"`
	Tolerance Num      `json:"tolerance"`
	// Mirror folds the beam at the end of Reach, so one sensor watches two places.
	Mirror *MirrorDef `json:"mirror,omitempty"`
	// distanceSensor: looks from its origin along Direction, straight down without one, over
	// Min to Reach mm, and sees Surface mm away when nothing is nearer. It measures to the
	// first surface it meets, of a workpiece or a machine part. Threshold is the distance it
	// switches at, and its analogue value is 0 to 10 V across that range. Cone, in degrees,
	// makes it an ultrasonic sensor that measures to the nearest surface within that cone.
	Min     Num `json:"min"`
	Surface Num `json:"surface"`
	Cone    Num `json:"cone"`

	// gripper: Cylinder opens its jaws, and what they close on at the node Tip is held. Without
	// one it is a suction cup or a magnet, which holds while its input on is, or State instead:
	// what its tip touches from above, within Reach mm, and with Detect "metal" only metal.
	// Cup makes it a suction cup with a lip of that diameter in mm at its tip: coming down, it
	// stops on what it touches, and it holds whatever its whole lip lies flat on, of any kind,
	// if it lifts all that the lip lies on. BuildUp is how many seconds its vacuum, or its
	// magnet, takes to hold once it is on and touches: only then does it hold, and say so.
	Tip     string `json:"tip,omitempty"`
	Cup     Num    `json:"cup"`
	BuildUp Num    `json:"buildUp"`
	Fault   string `json:"fault,omitempty"` // label of a fault that keeps it low

	// button, key and lamp: the node that is pressed or lit. solid and point: the node it
	// moves with.
	Node string `json:"node,omitempty"`

	// point: a place that the module declares, where the bottom of a workpiece is in the
	// middle when the module does what Kind says to it: stop (stops it), pick (picks it up),
	// setDown (sets it down), sense (senses it), work (works on it) or handOn (hands it on
	// to another module, such as a plate that steers workpieces off a belt onto a slide). Its
	// Origin is in the coordinates of its node. The builder shows it, labelled by Label or by
	// its kind, and lines modules up with it: a point that hands workpieces on must lie over
	// another module's transport, and moving that transport to fit puts its middle under the
	// point. One on a moving node counts at each end of its joints.
	Kind string `json:"kind,omitempty"`

	// solid: a box that workpieces cannot enter, and that cannot move into them. Its node
	// may only turn about the vertical. Moving into a workpiece is a collision, named by
	// Label, or without one by the module it belongs to. A workpiece running into it just
	// stops.
	//
	// fixture: while its input on is, it holds each workpiece whose middle is in its box where
	// it is, whatever the transport under it does, as a clamp. Its state holding says whether
	// it holds one.
	Box   *BoxDef `json:"box,omitempty"`
	Label string  `json:"label,omitempty"`
	// Reflectivity is the percentage of light a solid sends back to a diffuse sensor, none
	// without it, and Metal makes an inductive sensor see it. A solid blocks every beam.
	Reflectivity Num  `json:"reflectivity"`
	Metal        bool `json:"metal,omitempty"`
	// Shoves makes it push a workpiece along its transport instead of stopping, as the belt
	// just slips under it, so it can return between two workpieces in a queue. On a
	// transport with a width it pushes it straight out of the face it meets, also across
	// and off a side.
	Shoves bool `json:"shoves,omitempty"`
	// Steers is the steepest angle in degrees, to the way a workpiece on a transport with a
	// width moves, at which its faces still steer the workpiece aside rather than stop it:
	// SteerAngle without it. A smooth plate that turns workpieces off a belt steers at a
	// steeper angle than a rough one.
	Steers Num `json:"steers"`
	// Outline is its shape seen from above, for a part that a box fits badly. Workpieces then
	// meet that shape, between the heights of Box, which still counts for everything else.
	Outline [][2]Num `json:"outline,omitempty"`

	// process: works on the workpiece under Origin, within Reach mm below it, while its input
	// on is: after Time seconds, it sets the workpiece's Mark to Amount (1 without one), or
	// with Adds adds Amount to it, as each cycle of a filler adds to what is in it. It works on
	// each workpiece once until it leaves, and its states are busy and done. With Fixes it
	// also fixes what only rests on that workpiece, as a press or a screwdriver does, and then
	// needs no mark. With Rate it instead adds that much to the mark each second for as long
	// as it is on, as a valve fills while it is open, and is busy while it does.
	Mark   string `json:"mark,omitempty"`
	Fixes  bool   `json:"fixes,omitempty"`
	Amount Num    `json:"amount"`
	Adds   bool   `json:"adds,omitempty"`
	Time   Num    `json:"time"`
	Rate   Num    `json:"rate"`
	// Becomes changes the kind of the workpiece it works on, as a press makes a cap of a blank.
	// It keeps its marks, what is set onto it and its tag. {kind} in it stands for the kind
	// the workpiece is, as in "{kind}-marked", so that one laser marks each kind its own way;
	// a kind for which the set has no such kind stays as it is, as one marked again. With Word it also writes Amount
	// into that word of the workpiece's RFID tag, counted from 0, as a station that logs what
	// it did to each workpiece.
	Becomes string `json:"becomes,omitempty"`
	Word    Num    `json:"word"`

	// source: puts a new workpiece with its base at Origin, on the node Node, as its input put
	// comes on, and with Every each that many seconds, the first at once: onto the transport
	// there, or else it falls from there, as a part a feeder drops into a cup. It waits for
	// room, and its state waiting is on while it does. Kinds are what it puts, in turn, or
	// with Pick "random" picked at random, the same each run. Direction is the way a workpiece
	// with a size points its length, along the transport without one. Gap is the room in mm it
	// waits for between a new workpiece and the others, so that stops can part them. With Max
	// it puts that many and is empty. Its states count how many it has put.
	//
	// sink: takes away every workpiece whose middle comes into its Box, on the node Node, as
	// it rests there or falls through it, with all that is on it and in it, as the end of a
	// line or a bin. count is how many it took, and value the code of the kind of the last.
	Kinds []string `json:"kinds,omitempty"`
	Pick  string   `json:"pick,omitempty"`
	Every Num      `json:"every"`
	Gap   Num      `json:"gap"`

	// vehicle: drives the module it belongs to along the track it is placed on, forward while
	// its input forward is on and back while backward is, at Speed mm/s, taking Ramp seconds
	// to get up to speed and to stop, and onto the next track at the end of one. Its states
	// track (the number of the track it is on, from 1, in the order of its module's sites) and
	// value (how far along that track it is, in mm) say where it is, and moving whether it
	// moves.

	// sensor: Has makes it see only workpieces with that mark, or with a joined part of that
	// family or kind, as a probe that checks for a hole or a cap.
	Has string `json:"has,omitempty"`

	// safetyRelay: the station's safety circuit. It opens while Reset holds, such as an
	// emergency stop being pressed, and only closes again while Set holds and Reset does not,
	// such as a reset button pressed after the emergency stop is released. Its state ok is on
	// while it is closed. While any safety relay is open, the PLC's outputs that pass through
	// a switched connector are off, and positioning axes stop and forget their target.
	//
	// logic: a state worked out from others, as a relay circuit or a module's own small
	// controller would. Expr is an expression over states of the module and its parts, written
	// with dots, and its parameters, such as "gate.extended && !stop.detected": true is 1, and a
	// state counts as true from 0.5. With Set and Reset instead, it turns on when Set holds and
	// off when Reset does, Reset winning. OnDelay and OffDelay hold off a change for that many
	// seconds. Its states are on and value, and Drives sets an input of a device of the module,
	// such as a valve's, to it, unless a pin of the PLC drives that.
	Expr    string `json:"expr,omitempty"`
	Set     string `json:"set,omitempty"`
	Reset   string `json:"reset,omitempty"`
	OnDelay Num    `json:"onDelay"`
	Drives  string `json:"drives,omitempty"`

	// pusher: Cylinder pushes the lowest workpiece of the From transport along the To
	// transport, and leaves it on what lies below at the end of its stroke. Without From, it
	// takes along whatever workpiece stands at the start of To as it starts moving, as an
	// ejector does from the nest of a turntable.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`

	// lamp: lit by State, by a pin that drives its "on" input, or always when it
	// shows that the station has power. Glow is the diameter in mm of the halo
	// around it while lit.
	State    string  `json:"state,omitempty"`
	AlwaysOn bool    `json:"alwaysOn,omitempty"`
	On       string  `json:"on,omitempty"`
	Off      string  `json:"off,omitempty"`
	Opacity  float64 `json:"opacity,omitempty"`
	Glow     Num     `json:"glow"`
}

// PathDef is the centre line of a transport.
type PathDef struct {
	Line *struct {
		From Vec3 `json:"from"`
		To   Vec3 `json:"to"`
	} `json:"line,omitempty"`
	Arc *struct {
		Center [2]Num `json:"center"`
		Radius Num    `json:"radius"`
		Z      Num    `json:"z"`
		Start  Num    `json:"start"`
		Sweep  Num    `json:"sweep"`
	} `json:"arc,omitempty"`
}

// TransportDef is a path that carries workpieces. Drive names the state that runs
// it; without one it is gravity driven, unless Shared says a station link gives
// it the drive and speed of another transport. Reverse names the state that runs
// it backwards, and Factor a state that scales its speed.
type TransportDef struct {
	ID string `json:"id"`
	// Label is how the library names it where it offers to put a workpiece on it.
	Label   string  `json:"label,omitempty"`
	When    Num     `json:"when"`
	Path    PathDef `json:"path"`
	Drive   string  `json:"drive,omitempty"`
	Reverse string  `json:"reverse,omitempty"`
	Factor  string  `json:"factor,omitempty"`
	Shared  bool    `json:"shared,omitempty"`
	// Static is a surface that moves nothing, such as a table to put a workpiece on.
	Static bool `json:"static,omitempty"`
	// Open ends let workpieces fall off the station, such as a belt running over its roller.
	Open bool `json:"open,omitempty"`
	// Width is how wide its surface is in mm, across its path. A transport with a width
	// carries a workpiece wherever it is across it: a guide at an angle steers it across, a
	// solid that shoves pushes it across, and where its middle leaves the surface, at an
	// end or a side, the surface under it takes it over, or it falls. A surface that rises
	// under it, such as a lift, takes it over too. Without a width, a workpiece runs along
	// the middle of its path, and goes on where links lead.
	Width    Num `json:"width"`
	Speed    Num `json:"speed"`
	FreeFrom Num `json:"freeFrom"`
	// Ramp is how many seconds it takes to get up to its speed as its drive comes on, and to
	// stop as it goes off: what it carries runs on until it stops.
	Ramp Num `json:"ramp"`
	// Capture makes it a nest: a workpiece set down or dropped with its middle within that
	// many mm of the nearest point of its path goes onto it there, centred on its path, before
	// anything else under it. A nest may be a single point, its path a line from a point to
	// itself.
	Capture Num `json:"capture"`
	// HandsOver means its end has to lead onto another module's transport, as a gate's
	// exit onto a slide. Without one there, the station checks say so.
	HandsOver bool `json:"handsOver,omitempty"`
	// Node makes it ride on a node that moves, such as a lift's platform or a nest of a
	// turntable. Its path is then in the frame of that node. An arc with a width stays level
	// and turns with it about the upright, as the ring or round top of a turntable does. Where
	// a line's ends meet another transport's is worked out as it moves, so it takes
	// workpieces on and hands them over wherever it lines up.
	Node string `json:"node,omitempty"`
	// Branch makes it start on a transport of another module, wherever it is mounted, and
	// take workpieces off that one while When holds, or always without it. A shared
	// transport also runs with that one's drive.
	Branch *BranchDef `json:"branch,omitempty"`
}

// BranchDef is when a transport takes workpieces off the one it starts on.
type BranchDef struct {
	When string `json:"when,omitempty"`
}

// PinDef describes one pin of a connector. Pins named I<n> carry signals to the
// PLC and pins named Q<n> carry signals from it.
type PinDef struct {
	Analog   bool   `json:"analog,omitempty"` // carries a value instead of on or off
	Pin      string `json:"pin"`
	Function string `json:"function,omitempty"`
	Drives   string `json:"drives,omitempty"` // device input this pin controls
	Reads    string `json:"reads,omitempty"`  // state this pin reports
	Invert   bool   `json:"invert,omitempty"`
	Constant *bool  `json:"constant,omitempty"`
	Spare    bool   `json:"spare,omitempty"`
	// Symbol is the name the PLC program gives the signal of this pin by default, such as B1,
	// where the station names none.
	Symbol string `json:"symbol,omitempty"`
	// When leaves the pin out where it is false, as of a part a module may come without.
	When Num `json:"when"`
}

// PLCModuleDef is what a PLC module says about its image, apart from any protocol.
type PLCModuleDef struct {
	// AddressFormat is how the PLC shows the addresses of its image, such as I0.3 or E0.3
	// for %IX0.3. Without it, the templates of Addresses show them, or else they are shown
	// as they are.
	AddressFormat *plcio.Format `json:"addressFormat,omitempty"`
	// Image is how many bytes of inputs and of outputs the PLC has, up to 64 each; 16 each
	// without it, for 8 bytes of bits and 4 analogue words.
	Image *ImageDef `json:"image,omitempty"`
	// Analog places the analogue channels in the image. Without it, channel n is the word at
	// byte 8 + 2n of its direction, an INT of 0 to 27648 for 0 to 10 V.
	Analog *AnalogLayoutDef `json:"analog,omitempty"`
}

// ImageDef is the size of a PLC's image, in bytes.
type ImageDef struct {
	Inputs  int `json:"inputs"`
	Outputs int `json:"outputs"`
}

// AnalogLayoutDef places a PLC's analogue inputs and outputs in its image.
type AnalogLayoutDef struct {
	Inputs  []AnalogDef `json:"inputs,omitempty"`
	Outputs []AnalogDef `json:"outputs,omitempty"`
}

// AnalogDef is one analogue channel of a PLC: where it is in the image and how its value
// appears there.
type AnalogDef struct {
	// Pin is the PLC's pin of the channel, such as UE1 for an input or UA1 for an output.
	Pin string `json:"pin"`
	// Address is where it is in the image: a word as %IW8 for an INT, or a double word as
	// %ID8 for a REAL.
	Address string `json:"address"`
	// Type is INT, the raw value in a word, or REAL, the value itself in a double word.
	Type string `json:"type,omitempty"`
	// Range is that of the value on the wire, [0, 10] without it.
	Range *[2]float64 `json:"range,omitempty"`
	// Unit is that of Range, V without it.
	Unit string `json:"unit,omitempty"`
	// Raw is the range of the INT that stands for Range, [0, 27648] without it.
	Raw *[2]float64 `json:"raw,omitempty"`
}

// ConnectorDef is a physical connector. Type names an entry of connectors.json,
// which gives its standard pins. Byte marks a PLC connector: its pins are the
// bits of that image byte. Internal hides a connector that only repeats the
// signals of another one from the module's pin tables.
type ConnectorDef struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	When Num    `json:"when"`
	Byte *int   `json:"byte,omitempty"`
	// Analog makes the connector's UE pins the PLC's analogue inputs and its UA pins its
	// analogue outputs: UE1 and UA1 are channel 0. The PLC module's plc.analog places them in
	// the image.
	Analog bool `json:"analog,omitempty"`
	// AnalogIn is the older name of Analog.
	AnalogIn bool     `json:"analogIn,omitempty"`
	Internal bool     `json:"internal,omitempty"`
	Pins     []PinDef `json:"pins,omitempty"`
	// Prefer is the connector that the builder cables it to first, on a module that has one
	// of that name and type, as a stand's console goes to the PLC's socket for it.
	Prefer string `json:"prefer,omitempty"`
	// Switched feeds the outputs that pass through it from the station's safety circuit, as
	// the actuator supply of an I/O block: while a safety relay is open, they are off.
	Switched bool `json:"switched,omitempty"`
}

// BridgeDef connects two connectors of a module inside it. Digital pin n of A
// joins pin n+Offset of B, for each direction. With Pins it joins only those
// pins instead, from A's names to B's, which is how analogue signals are routed.
type BridgeDef struct {
	A      string            `json:"a"`
	B      string            `json:"b"`
	Offset int               `json:"offset,omitempty"`
	Pins   map[string]string `json:"pins,omitempty"`
}

// TerminalDef is the fixed electrical interface of a module.
type TerminalDef struct {
	Connectors []ConnectorDef `json:"connectors,omitempty"`
	Bridges    []BridgeDef    `json:"bridges,omitempty"`
}

// ActionDef is a function of the model that people can trigger. Type is
// clearTransport or placeWorkpiece.
type ActionDef struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	// Label is how a button for it reads. A placeWorkpiece gets a button for each kind of
	// workpiece it takes instead.
	Label string `json:"label,omitempty"`
	// Dock offers it in every station the builder adds the module to: a placeWorkpiece as a
	// place to put workpieces in, as a magazine's fill, and a clearTransport as a button at
	// the bottom, as emptying a feeder's track.
	Dock      bool   `json:"dock,omitempty"`
	Transport string `json:"transport"`
	At        Num    `json:"at"`
	BlockedBy string `json:"blockedBy,omitempty"`
	When      Num    `json:"when"`
	// Family limits a placeWorkpiece to the kinds of that family, as a magazine set up for
	// caps takes nothing else.
	Family string `json:"family,omitempty"`
	// Over, instead of a transport, puts the workpiece onto whatever transport passes under
	// that point of the module, or takes away what stands there, as the nest of a turntable
	// that is at its loading place.
	Over Vec3 `json:"over"`
	// Heading is the way a placed workpiece with a size points its length, in the module's
	// coordinates, as a pallet put into a magazine. Without it, it points along the transport.
	Heading Vec3 `json:"heading"`
	// Capacity is how many workpieces a placeWorkpiece's transport holds, as a magazine's
	// stack. A place for it then shows how full it is, and it takes no more once
	// the transport holds that many.
	Capacity Num `json:"capacity"`
}

// WidgetDef is a control shown when a module is clicked, or in a station dock.
// Type is push, switch, lamp, value, fill, button or group.
type WidgetDef struct {
	Type string `json:"type"`
	When Num    `json:"when,omitzero"`
	Show string `json:"show,omitempty"` // popup (default) or panel, on modules

	Label  string   `json:"label,omitempty"`
	Tag    string   `json:"tag,omitempty"`
	Tone   string   `json:"tone,omitempty"`
	Labels []string `json:"labels,omitempty"`

	Device string `json:"device,omitempty"` // push and switch
	State  string `json:"state,omitempty"`  // lamp, and the lamp of a push

	Action       string            `json:"action,omitempty"` // button
	Args         map[string]string `json:"args,omitempty"`
	Swatch       string            `json:"swatch,omitempty"`
	DisabledWhen string            `json:"disabledWhen,omitempty"`

	Transport string `json:"transport,omitempty"` // fill
	Capacity  Num    `json:"capacity,omitzero"`
	Expects   string `json:"expects,omitempty"`

	Widgets []WidgetDef `json:"widgets,omitempty"` // group
}

// ModuleDef is the content of module.json.
// MirrorDef is what a beam does at a mirror: it turns by Angle degrees about the
// module's vertical and runs on for Reach mm.
type MirrorDef struct {
	When  Num `json:"when"`
	Angle Num `json:"angle"`
	Reach Num `json:"reach"`
}

// BoxDef is a box between two corners.
type BoxDef struct {
	From Vec3 `json:"from"`
	To   Vec3 `json:"to"`
}

type ModuleDef struct {
	Level string `json:"-"`               // module or accessory, from the folder it was found in
	Group string `json:"group,omitempty"` // where the library lists an accessory, such as Sensors

	// Role is what a module is to the builder beyond something to screw on, one of the Role
	// constants. Without one, it is just that.
	Role string `json:"role,omitempty"`
	// Addresses is how the program of a module of the plc role names the variables of its
	// image, which it needs: inputs, outputs and analogue inputs, with {byte}, {bit} (or
	// {bit:2} for two digits) and {channel}, and the variable list they are in, as a PLC
	// offers them over OPC UA. Older station files name the PLC's signals by these names.
	Addresses *plcio.Naming `json:"addresses,omitempty"`
	// PLC describes the image of a module of the plc role apart from any protocol.
	PLC *PLCModuleDef `json:"plc,omitempty"`
	// Floor is the size of a module of the station role on the floor.
	Floor *FloorDef `json:"floor,omitempty"`

	Format      int    `json:"format"`
	ID          string `json:"id"`
	Version     int    `json:"version"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Workpieces names the workpiece set the module is tried out with on its own, where it
	// handles kinds its collection's set does not have.
	Workpieces string `json:"workpieces,omitempty"`
	// Help is what its author adds to the help that the app works out by itself, for which the
	// module is in format 4.
	Help       *HelpDef       `json:"help,omitempty"`
	Parameters []ParameterDef `json:"parameters,omitempty"`
	Model      []NodeDef      `json:"model,omitempty"`
	Joints     []JointDef     `json:"joints,omitempty"`
	Devices    []DeviceDef    `json:"devices,omitempty"`
	Transport  []TransportDef `json:"transport,omitempty"`
	Terminal   TerminalDef    `json:"terminal"`
	Actions    []ActionDef    `json:"actions,omitempty"`
	Controls   []WidgetDef    `json:"controls,omitempty"`

	// A module can contain other modules, which stay separately clickable. Its
	// wires and cables join them; references name a contained module or the
	// module's own connector, such as "io.X1" or "X1".
	Modules []InstanceDef `json:"modules,omitempty"`
	Wires   []WireDef     `json:"wires,omitempty"`
	Cables  []CableDef    `json:"cables,omitempty"`
	// Links join the module's own transports and those of what it contains.
	Links []LinkDef `json:"links,omitempty"`

	// Sites are where other modules can be screwed on, and Mounts where this one can be
	// screwed down, the way the real hardware is put together.
	Sites  []SiteDef  `json:"sites,omitempty"`
	Mounts []MountDef `json:"mounts,omitempty"`

	// CutsRails makes the module cut a gap into every rail it stands in, as a slide does into
	// the rail along a belt so that workpieces can roll onto it.
	CutsRails bool `json:"cutsRails,omitempty"`
	// CutBox is where a rail is in the way of a module that cuts rails, as a box in its own
	// coordinates. A gap runs across its x axis, and leaves pieces with length, capStart
	// and capEnd set, so that every piece has both its end caps.
	CutBox *BoxDef `json:"cutBox,omitempty"`

	// Needs are the parts it does not work without, even where they can be taken off.
	Needs []NeedDef `json:"needs,omitempty"`

	// collection is the collection the module comes from, "" for the user's own, and ref the
	// reference that names it there.
	collection, ref string
	// file is the file it was read from inside its collection, such as
	// modules/belt-conveyor/module.json, which errors about it name.
	file string
}

// Roles of modules.
const (
	// RoleStation is what a station stands on, such as a base plate or a frame on wheels. It
	// stands on the floor, beside others, and what is screwed onto it belongs to that station.
	RoleStation = "station"
	// RolePLC is a station's PLC. A station has one, which the builder cables to every console,
	// interface and terminal with a socket of its kind.
	RolePLC = "plc"
	// RoleConsole is the operator panel of a station, with its buttons and lamps, such as the
	// control console at the front of a stand. The builder cables it to the PLC.
	RoleConsole = "console"
	// RoleInterface passes a PLC's signals on to terminals, such as a fieldbus coupler: the builder
	// cables what fits the PLC to it, and its other sockets to the nearest free one of the same
	// type.
	RoleInterface = "interface"
	// RoleTerminal is where devices are wired to, such as an I/O block: its connectors that are
	// not internal take the wires of an accessory put onto a module.
	RoleTerminal = "terminal"
)

// Roles lists the roles a module can have.
var Roles = []string{RoleStation, RolePLC, RoleConsole, RoleInterface, RoleTerminal}

// FloorDef is how a module of the station role stands on the floor: Width along x and Depth
// along y from its corner. Beside are the settings of one that is put beside it.
type FloorDef struct {
	Width  Num                        `json:"width"`
	Depth  Num                        `json:"depth"`
	Beside map[string]json.RawMessage `json:"beside,omitempty"`
}

// SiteDef is a straight place on a module that others are screwed to, such as a T-slot of
// a plate or the groove of a guide rail. A position on it counts in mm from From along
// Dir, within Range. Repeat makes parallel copies, one per slot. A module on it faces
// along Dir, with its y axis to the left of Dir, turned further by Turn.
type SiteDef struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	From   Vec3       `json:"from"`
	Dir    Vec3       `json:"dir"`
	Range  [2]Num     `json:"range"`
	Repeat *RepeatDef `json:"repeat,omitempty"`
	Turn   Num        `json:"turn"`
	When   Num        `json:"when"`
	// Rail is the contained rail whose groove this is: where that rail is cut, so is the site,
	// and the rail's own sites are left to this one.
	Rail string `json:"rail,omitempty"`
	// Up is where a module's z axis points on the site, by default up. With its x axis along
	// the site, its y axis runs into the face it is screwed to, as on the T-slot at the side
	// of a profile. A site that runs up, such as a T-slot of an upright profile, needs one.
	Up Vec3 `json:"up"`
	// Node makes the site move with that node, as the plate of a carriage: a module screwed
	// onto it rides along, with all it has. The site is still given in the module's own frame,
	// where the node is at rest.
	Node string `json:"node,omitempty"`
	// Path makes the site a track over the floor, of lines and arcs, as a tape that vehicles
	// follow, instead of a straight line from From: a module stands on it at a distance along
	// it, x along the way it runs there. A vehicle that drives on it goes on at its end onto the
	// track Next, another site of the same module, or onto Branch instead while its input
	// branch is on, and stops at the end of one without.
	Path   []PathDef `json:"path,omitempty"`
	Next   string    `json:"next,omitempty"`
	Branch string    `json:"branch,omitempty"`
}

// MountDef is how a module is screwed onto a site of Type: At is the point of the module
// that sits on the site, and every one of Screws has to find a site of the same type
// on the same module. Turn is how the module faces on the site. With Head, each screw
// is drawn as the shared plate-screw part, its head that high above the site.
type MountDef struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	At     Vec3   `json:"at"`
	Screws []Vec3 `json:"screws,omitempty"`
	Head   Num    `json:"head"`
	Turn   Num    `json:"turn"`
	// RotateX stands the module up first, as a I/O block on its bracket at the side of a belt,
	// and RotateY then, as a profile stands on its end.
	RotateX Num `json:"rotateX"`
	RotateY Num `json:"rotateY"`
	When    Num `json:"when"`
	// Span names a parameter that is set to how far the site lies from the nearest other site
	// of the same type alongside it, unless a station sets it, as the distance between the
	// heads of a through-beam sensor is that between the rails of a belt or a slide.
	Span string `json:"span,omitempty"`
	// Runs limits it to sites that run level, such as the side of a belt's profile, or
	// upright, such as a column, as a I/O block hangs on a bracket from the one and is screwed
	// flat onto the other.
	Runs string `json:"runs,omitempty"`
}

// Fits reports whether the mount fits a site that runs along dir, by its Runs.
func (m *MountDef) Fits(dir Point) bool {
	upright := math.Abs(dir.Z) > 0.7*length(dir)
	return m.Runs == "" || m.Runs == "upright" && upright || m.Runs == "level" && !upright
}

// ScrewPart is the part drawn for each screw of a mount with a Head.
const ScrewPart = "plate-screw"

// PlaceDef puts an instance onto a site of a module placed before it: On is that
// module and site, such as "stand/plate.slots", Slot picks one of a site's repeats,
// At is the position along it in mm and Turn a further turn in steps of 90 degrees.
// Mount picks the module's mount, by default the first that fits the site.
type PlaceDef struct {
	On    string `json:"on"`
	Slot  int    `json:"slot,omitempty"`
	At    Num    `json:"at"`
	Turn  Num    `json:"turn"`
	Mount string `json:"mount,omitempty"`
}

// StationParameterDef is a setting of a station that users can change. Kind and Description
// are as for a module's.
type StationParameterDef struct {
	ID          string    `json:"id"`
	Label       string    `json:"label"`
	Unit        string    `json:"unit,omitempty"`
	Kind        string    `json:"kind,omitempty"`
	Description string    `json:"description,omitempty"`
	Options     []float64 `json:"options,omitempty"`
	Names       []string  `json:"names,omitempty"`
	Default     float64   `json:"default"`
	Min         float64   `json:"min"`
	Max         float64   `json:"max"`
	Step        float64   `json:"step,omitempty"`
	Module      string    `json:"module,omitempty"` // instance it is shown on

	// Only set when previewing a single module: a parameter without a label is for
	// whoever builds a station with it, and a flag is on or off.
	Advanced bool `json:"-"`
	Boolean  bool `json:"-"`
}

// InstanceDef places a module in a station.
type InstanceDef struct {
	ID       string            `json:"id"`
	Module   string            `json:"module"`
	Name     string            `json:"name,omitempty"`
	When     Num               `json:"when"`
	At       Vec3              `json:"at"`
	RotateX  Num               `json:"rotateX"`
	RotateY  Num               `json:"rotateY"`
	RotateZ  Num               `json:"rotateZ"`
	Params   map[string]Num    `json:"params,omitempty"`
	Texts    map[string]string `json:"texts,omitempty"`    // used as {name} in text fields
	SelectAs string            `json:"selectAs,omitempty"` // clicks select this instance instead
	// MountedOn is a moving node of the module around it that this one rides on, as a switch
	// on a cylinder that moves. At stays in that module's coordinates, at rest.
	MountedOn string `json:"mountedOn,omitempty"`
	// Place screws the instance onto a site instead of putting it at At.
	Place *PlaceDef `json:"place,omitempty"`
	// Optional marks a module that another one contains, such as a conveyor's sensor, as one
	// that a station may leave out.
	Optional bool `json:"optional,omitempty"`
	// Cut lets modules that cut rails cut a gap into this contained rail. A module that cuts
	// rails cannot stand in a rail without it.
	Cut bool `json:"cut,omitempty"`
	// Parts changes the modules this one contains, by their ids: where one is placed, its
	// settings, or that it is left out.
	Parts map[string]PartChange `json:"parts,omitempty"`
	// Rewire moves what the module's own wires join at one pin onto another, by references
	// inside the module, such as {"io.T.Q0": "io.T.Q3"} to run a conveyor forward from output
	// 3 of its I/O block. Moving two pins onto each other swaps them.
	Rewire map[string]string `json:"rewire,omitempty"`
}

// PartChange changes a module that another one contains. Place puts it elsewhere on the sites
// of the module around it (".rear"), and Params change its settings, both evaluated as the
// module around it sees them. Removed leaves an optional one out, with its wires.
type PartChange struct {
	Place   *PlaceDef      `json:"place,omitempty"`
	Params  map[string]Num `json:"params,omitempty"`
	Removed bool           `json:"removed,omitempty"`
}

// LinkDef moves workpieces between transports. Type is continue (at the end),
// branch (at a distance, while When holds or always without it, as for a fixed
// guide) or shareDrive (run with the
// drive and speed of To).
type LinkDef struct {
	Type      string `json:"type"`
	Transport string `json:"transport"`
	At        Num    `json:"at"`
	To        string `json:"to,omitempty"`
	When      string `json:"when,omitempty"`
	If        Num    `json:"if"` // leaves the link out when false, for a module's optional parts
}

// CableDef joins two connectors of the same type pin by pin.
type CableDef struct {
	From string `json:"from"`
	To   string `json:"to"`
	When Num    `json:"when"`
}

// WireDef joins two pins.
type WireDef struct {
	From string `json:"from"`
	To   string `json:"to"`
	When Num    `json:"when"`
}

// DockDef places station-wide widgets. Place is bottom or side.
type DockDef struct {
	Place   string      `json:"place"`
	Widgets []WidgetDef `json:"widgets"`
}

// PlacingDef is a place where people put workpieces by hand while the station runs: a
// placeWorkpiece action, with a button for each workpiece it offers. Label names the place,
// and Empty is a clearTransport action for a button that empties it, as a magazine's.
type PlacingDef struct {
	Action string     `json:"action"`
	Label  string     `json:"label,omitempty"`
	Offer  []OfferDef `json:"offer"`
	Empty  string     `json:"empty,omitempty"`
}

// OfferDef is a workpiece a place offers: a kind, and whether it goes in upside down, as a
// housing with its opening down.
type OfferDef struct {
	Kind       string `json:"kind"`
	UpsideDown bool   `json:"upsideDown,omitempty"`
}

// PLCSignalDef names a bit of the PLC image for display.
type PLCSignalDef struct {
	Address     string `json:"address"`
	Name        string `json:"name"`
	Variable    string `json:"variable,omitempty"`
	Description string `json:"description,omitempty"`
}

// PLCCounterDef is a fast counter of a PLC. In each step of the simulation it counts the
// pulses on an input of the PLC, and the program reads the count, a DINT, from a double word
// of the inputs. With two tracks a quarter of a pulse apart, as an incremental encoder gives
// them, it counts each edge of both, four counts a pulse: up while A is ahead of B, and down
// while B is ahead of A. With A alone it counts up at each rising edge of A. Its name and
// variable come from the signal at its address, as for any other signal.
type PLCCounterDef struct {
	// Address is where the PLC reads the count: a double word of the inputs, such as %ID12.
	Address string `json:"address"`
	// A is the input it counts, such as %IX0.5, and B the second track, if there is one.
	A string `json:"a"`
	B string `json:"b,omitempty"`
}

// StationDef is the content of station.json.
type StationDef struct {
	Format      int    `json:"format"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Workpieces  string `json:"workpieces"`
	// Collection is the collection whose modules, parts and materials the station names by
	// their plain ids, such as the one it was copied from. Left out, it is the first one with
	// a station of its id. A module of another collection that has one of the same id is
	// named collection:module.
	Collection string                `json:"collection,omitempty"`
	Parameters []StationParameterDef `json:"parameters,omitempty"`
	Modules    []InstanceDef         `json:"modules"`
	Links      []LinkDef             `json:"links,omitempty"`
	Cables     []CableDef            `json:"cables,omitempty"`
	Wires      []WireDef             `json:"wires,omitempty"`
	Actions    []ActionDef           `json:"actions,omitempty"`
	// Placing are the places where people put workpieces by hand, in the order they are
	// shown. They come before the docks' widgets, at the bottom.
	Placing []PlacingDef  `json:"placing,omitempty"`
	Docks   []DockDef     `json:"docks,omitempty"`
	PLC     StationPLCDef `json:"plc"`
	// PLCs are the PLCs besides the first one, of a line of stations on stands side by
	// side, each running its own: the modules its connectors reach, and its I/O table.
	PLCs []StationPLCDef `json:"plcs,omitempty"`
}

// StationPLCDef is a PLC of a station: the PLC module, such as the rack on a stand, and the
// names of its signals by address. Program is a built-in program, of the first PLC only.
type StationPLCDef struct {
	Program string         `json:"program,omitempty"`
	Module  string         `json:"module,omitempty"`
	Signals []PLCSignalDef `json:"signals,omitempty"`
	// Counters are the PLC's fast counters, which count the pulses on its inputs however
	// seldom its program scans, as a PLC's high-speed counters do. Since station format 7.
	Counters []PLCCounterDef `json:"counters,omitempty"`
	// Maps were address maps for PLC programs written for another wiring. They are read and
	// left out: such a program's mapping is the connection of a project, of the kind CODESYS.
	Maps json.RawMessage `json:"maps,omitempty"`
}

// WorkpieceKind is one variant of a workpiece set.
type WorkpieceKind struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Material Material `json:"material"`
	Metal    bool     `json:"metal,omitempty"`
	// Inductive is the share of an inductive sensor's range at which it sees a metal one: 1
	// for steel, its default, about 0.4 for aluminium and 0.3 for copper.
	Inductive float64 `json:"inductive,omitempty"`
	// Dielectric is its relative permittivity, which a capacitive sensor is tuned to: about 2
	// to 4 for plastics, wood and cardboard, its default 3, and 80 for water. Metal counts as
	// more than any.
	Dielectric float64 `json:"dielectric,omitempty"`
	// Mass is how heavy one is, in g, for a scale.
	Mass float64 `json:"mass,omitempty"`
	// Code is the number a code reader gives for it, as a barcode on it or what a vision
	// sensor tells it by, 0 for none. Tag is how many words of data the RFID tag it carries
	// holds, 0 for none.
	Code int `json:"code,omitempty"`
	Tag  int `json:"tag,omitempty"`
	// Reflectivity is the percentage of light it sends back to an optical sensor,
	// and Transparency the percentage it lets through a beam.
	Reflectivity float64 `json:"reflectivity,omitempty"`
	// Height overrides the set's height, for a set that differs in height.
	Height       float64 `json:"height,omitempty"`
	Transparency float64 `json:"transparency,omitempty"`
	// Family tells apart what is not interchangeable in one set, such as bodies and lids.
	Family string `json:"family,omitempty"`
	// Points overrides the set's profile. Height is then the height of that profile.
	Points [][2]float64 `json:"points,omitempty"`
	// Onto lets it join a workpiece of another family that it is set down or dropped onto,
	// as a lid onto a body.
	Onto *OntoDef `json:"onto,omitempty"`
	// Tight is how far short of home, in mm, a press leaves a part that it pushes into this
	// one, as a housing whose bore is too tight: the part stays standing proud by that much.
	Tight float64 `json:"tight,omitempty"`
	// Size makes it a rectangular block of that length and width in mm, as a pallet or a
	// cardboard box, instead of round with the set's diameter. Its length points along its
	// heading, which is the transport's where it is put on one.
	Size []float64 `json:"size,omitempty"`
	// Model is how it looks, as nodes of parts like a module's, drawn from the middle of its
	// base. A kind with a size and no model is a plain block of its material.
	Model []NodeDef `json:"model,omitempty"`
}

// OntoDef is what a workpiece kind joins: the family it goes onto, and how deep in mm it
// sinks into it.
type OntoDef struct {
	Family string  `json:"family"`
	Depth  float64 `json:"depth,omitempty"`
	// Press is how much of its depth only a press pushes it in, in mm, as a bushing with an
	// interference fit: set down, it goes in by the rest of its depth and stays standing
	// proud by this much, and a process that fixes it pushes it the rest of the way over its
	// time. Without it, it goes in all its depth at once.
	Press float64 `json:"press,omitempty"`
	// Free lets it go anywhere on top of the other one and stay where it was put, also onto
	// what was put there before, as boxes stacked on a pallet. Without it, it only goes onto
	// the middle of the other one's top, as a cap.
	Free bool `json:"free,omitempty"`
	// Bond is how it holds on there: "rests", so that a tool lifts it off again, or "fixed",
	// so that it goes along with the other one for good, as a cap pressed on. Without it, one
	// that goes anywhere on top rests and one that goes onto the middle is fixed.
	Bond string `json:"bond,omitempty"`
	// Tolerance is how far off the middle of the other one's top it may be set down and
	// still go on, in mm. Further off, but with its middle over that top, it jams there,
	// tilted. Without it, the middle half of the other one's width.
	Tolerance float64 `json:"tolerance,omitempty"`
}

// MarkDef is something a process leaves on a workpiece, such as a hole or a filling, and
// how the 3D view shows it. Fill draws it as a filling inside the workpiece that rises that
// many mm per unit, and Hole as a hole of that diameter into its top. Volume makes it a
// filling of that many cm³ per unit instead, whose level follows the shape of the inside, and
// of which what goes beyond the rim overflows.
type MarkDef struct {
	ID       string    `json:"id"`
	Label    string    `json:"label"`
	Material *Material `json:"material,omitempty"`
	Fill     float64   `json:"fill,omitempty"`
	Volume   float64   `json:"volume,omitempty"`
	Hole     float64   `json:"hole,omitempty"`
	// Dielectric is the relative permittivity of a filling, which a capacitive sensor is
	// tuned to, 3 without it, and Mass how heavy one unit is, in g, for a scale.
	Dielectric float64 `json:"dielectric,omitempty"`
	Mass       float64 `json:"mass,omitempty"`
}

// WorkpieceSet is the content of a workpieces file. Points is the profile of a
// three.js LatheGeometry.
type WorkpieceSet struct {
	Format   int             `json:"format"`
	ID       string          `json:"id"`
	Diameter float64         `json:"diameter"`
	Height   float64         `json:"height"`
	Points   [][2]float64    `json:"points"`
	Kinds    []WorkpieceKind `json:"kinds"`
	// Marks are what processes can leave on these workpieces.
	Marks []MarkDef `json:"marks,omitempty"`
}

// Material uses the names of three.js material classes and parameters.
type Material struct {
	Type      string  `json:"type"` // MeshLambertMaterial or MeshPhongMaterial
	Color     string  `json:"color"`
	Shininess int     `json:"shininess,omitempty"`
	Specular  string  `json:"specular,omitempty"`
	Opacity   float64 `json:"opacity,omitempty"`
}

// ConnectorType is one entry of connectors.json. Analog lists its analogue pins,
// of which the names starting with AQ or UA are outputs.
type ConnectorType struct {
	Label   string   `json:"label"`
	Inputs  int      `json:"inputs"`
	Outputs int      `json:"outputs"`
	Analog  []string `json:"analog,omitempty"`
	// Color is how the wiring view draws the connector and its cables, as #rrggbb.
	Color string `json:"color,omitempty"`
}

// DetentDef gives an axis detent positions: every that many degrees (or mm) from its start.
// Once its motor has stopped within catch of one, it is pulled onto it at its speed, however
// it is driven, so that where it stops does not depend on how quickly its PLC stopped it.
type DetentDef struct {
	Every Num `json:"every"`
	Catch Num `json:"catch"`
}
