package model

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/plcio"
)

// SceneGeometry is a resolved shape. Only the fields of its Type are set.
type SceneGeometry struct {
	RadialSegments float64        `json:"radialSegments,omitempty"`
	Points         [][2]float64   `json:"points,omitempty"`
	Holes          [][][2]float64 `json:"holes,omitempty"`
	Type           string         `json:"type"`
	Width          float64        `json:"width"`
	Height         float64        `json:"height"`
	Depth          float64        `json:"depth"`
	Radius         float64        `json:"radius"`
	From           Point          `json:"from"`
	To             Point          `json:"to"`
	Center         [2]float64     `json:"center"`

	Inner      float64 `json:"inner"`
	Outer      float64 `json:"outer"`
	Start      float64 `json:"start"`
	End        float64 `json:"end"`
	InnerStart float64 `json:"innerStart"`
}

// SceneLabel is resolved text on a node.
type SceneLabel struct {
	Text       string  `json:"text"`
	Size       float64 `json:"size"`
	Color      string  `json:"color,omitempty"`
	Background string  `json:"background,omitempty"`
}

// SceneJoint is a resolved joint of a node.
type SceneJoint struct {
	Type   string  `json:"type"`
	Axis   Point   `json:"axis"`
	Origin Point   `json:"origin"`
	From   float64 `json:"from"`
	To     float64 `json:"to"`
	State  int     `json:"state"`
	// Path is the way a path joint moves its node.
	Path []PathPiece `json:"path,omitempty"`
}

// SceneLamp colours a node from a state.
type SceneLamp struct {
	State   int     `json:"state"`
	On      string  `json:"on"`
	Off     string  `json:"off"`
	Opacity float64 `json:"opacity,omitempty"`
	Glow    float64 `json:"glow,omitempty"`
}

// SceneNode is a resolved node of a module's 3D model, in the local coordinates
// of its parent. Rotation is in degrees.
type SceneNode struct {
	Name     string         `json:"name,omitempty"`
	Position Point          `json:"position"`
	Rotation Point          `json:"rotation"`
	Geometry *SceneGeometry `json:"geometry,omitempty"`
	Material string         `json:"material,omitempty"`
	Label    *SceneLabel    `json:"label,omitempty"`
	Belt     int            `json:"belt"` // state index of the travelled distance, or -1
	Press    string         `json:"press,omitempty"`
	Toggle   bool           `json:"toggle,omitempty"` // Press flips the control instead of holding it
	NoPick   bool           `json:"noPick,omitempty"`
	Joint    *SceneJoint    `json:"joint,omitempty"`
	Lamp     *SceneLamp     `json:"lamp,omitempty"`
	Children []SceneNode    `json:"children,omitempty"`
}

// SceneWidget is a resolved control. State fields are indexes into Scene.States,
// or -1. Fill is an index into Snapshot.Bins, or -1.
type SceneWidget struct {
	Type         string            `json:"type"`
	Show         string            `json:"show"`
	Label        string            `json:"label,omitempty"`
	Tag          string            `json:"tag,omitempty"`
	Tone         string            `json:"tone,omitempty"`
	Labels       []string          `json:"labels,omitempty"`
	Control      string            `json:"control,omitempty"`
	State        int               `json:"state"`
	Lamp         int               `json:"lamp"`
	Action       string            `json:"action,omitempty"`
	Args         map[string]string `json:"args,omitempty"`
	Swatch       string            `json:"swatch,omitempty"`
	DisabledWhen int               `json:"disabledWhen"`
	Fill         int               `json:"fill"`
	Capacity     int               `json:"capacity,omitempty"`
	Expects      string            `json:"expects,omitempty"`
	Widgets      []SceneWidget     `json:"widgets,omitempty"`
	// Piece is the workpiece a button puts in, for a picture of it: one of the station's
	// places, or a dock's button for a placeWorkpiece action with a kind.
	Piece *ScenePiece `json:"piece,omitempty"`
}

// ScenePiece is a workpiece as a button shows it: its kind, and whether it is upside down.
type ScenePiece struct {
	Kind       string `json:"kind"`
	UpsideDown bool   `json:"upsideDown,omitempty"`
}

// ScenePin is one connector pin with what it is connected to.
type ScenePin struct {
	Pin      string `json:"pin"`
	Output   bool   `json:"output"` // carries a signal from the PLC
	Analog   bool   `json:"analog,omitempty"`
	Function string `json:"function,omitempty"`
	Source   string `json:"source,omitempty"` // module the function belongs to
	Spare    bool   `json:"spare,omitempty"`
	Wired    bool   `json:"wired"`
	Invert   bool   `json:"invert,omitempty"`
	State    int    `json:"state"`
	PLCName  string `json:"plcName,omitempty"`
	// Address is the PLC address the pin reaches, as %IX0.3, and Shown how its PLC shows it.
	Address string `json:"address,omitempty"`
	Shown   string `json:"shown,omitempty"`
	// PLC is the PLC module that Address is of, where the station has more than one.
	PLC      string `json:"plc,omitempty"`
	Forcible bool   `json:"forcible,omitempty"` // no device sets it, so a test can
}

// SceneConnector is one physical connector of a module.
type SceneConnector struct {
	ID    string     `json:"id"`
	Type  string     `json:"type"`
	Label string     `json:"label"`
	Pins  []ScenePin `json:"pins"`
}

// SceneValue is a module parameter for display.
type SceneValue struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Unit  string  `json:"unit,omitempty"`
	Value float64 `json:"value"`
}

// SceneFault is a fault that can be enabled on a module.
type SceneFault struct {
	Name  string `json:"name"` // the sensor's device name
	Label string `json:"label"`
}

// SceneInstance is a placed module.
type SceneInstance struct {
	ID     string `json:"id"`
	Module string `json:"module"`
	// Ref names the module among those of other collections with the same id.
	Ref         string  `json:"ref"`
	Version     int     `json:"version"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	At          Point   `json:"at"`
	RotateX     float64 `json:"rotateX"`
	RotateY     float64 `json:"rotateY"`
	RotateZ     float64 `json:"rotateZ"`
	Parent      string  `json:"parent,omitempty"`
	Level       string  `json:"level"`
	// Role is what the module is to the builder, such as station for what a station stands on.
	Role      string `json:"role,omitempty"`
	SelectAs  string `json:"selectAs,omitempty"`
	MountedOn string `json:"mountedOn,omitempty"`
	// Carrier is the module whose site on the moving node MountedOn this one is screwed onto,
	// where that is not the module around it.
	Carrier string `json:"carrier,omitempty"`
	// Route is how a vehicle moves along its tracks, with all it has.
	Route      *SceneRoute      `json:"route,omitempty"`
	IsPLC      bool             `json:"isPlc"`
	Nodes      []SceneNode      `json:"nodes"`
	Controls   []SceneWidget    `json:"controls"`
	Connectors []SceneConnector `json:"connectors"`
	Values     []SceneValue     `json:"values"`
	Faults     []SceneFault     `json:"faults"`
	Behaviour  []string         `json:"behaviour"`
	Tests      []SceneTest      `json:"tests,omitempty"`
	// Alone is set where the module is looked at on its own, so that the examples in its help can
	// put their workpieces on.
	Alone bool `json:"alone,omitempty"`
}

// SceneRoute moves a vehicle from where it stands at rest, RestAt mm along the track
// RestTrack, to how far along the track it is on it is: the states Value and Track, the number
// of that track from 1.
type SceneRoute struct {
	Route     *Route  `json:"route"`
	Track     int     `json:"track"`
	Value     int     `json:"value"`
	RestTrack int     `json:"restTrack"`
	RestAt    float64 `json:"restAt"`
}

// SceneParameter is a station setting users can change.
type SceneParameter struct {
	ID          string    `json:"id"`
	Label       string    `json:"label"`
	Unit        string    `json:"unit,omitempty"`
	Kind        string    `json:"kind,omitempty"`
	Description string    `json:"description,omitempty"`
	Options     []float64 `json:"options,omitempty"`
	Names       []string  `json:"names,omitempty"`
	Value       float64   `json:"value"`
	Min         float64   `json:"min"`
	Max         float64   `json:"max"`
	Step        float64   `json:"step,omitempty"`
	Module      string    `json:"module,omitempty"`

	Advanced bool `json:"advanced,omitempty"`
	Boolean  bool `json:"boolean,omitempty"`
}

// SceneSignal is one named bit of the PLC image.
type SceneSignal struct {
	Name string `json:"name"`
	// Address is where the bit is, as %IX0.3, and Shown how the PLC shows it, as I0.3.
	Address     string `json:"address"`
	Shown       string `json:"shown"`
	Variable    string `json:"variable,omitempty"`
	Description string `json:"description,omitempty"`
	Byte        uint8  `json:"byte"`
	Bit         uint8  `json:"bit"`
}

// ScenePLC is the named PLC image.
type ScenePLC struct {
	Module string `json:"module,omitempty"`
	// Naming is how the PLC's program names the variables of its image.
	Naming  plcio.Naming  `json:"naming"`
	Inputs  []SceneSignal `json:"inputs"`
	Outputs []SceneSignal `json:"outputs"`
	Analog  []SceneAnalog `json:"analog"`
	// AnalogOutputs are the analogue outputs, as Analog the inputs.
	AnalogOutputs []SceneAnalog `json:"analogOutputs"`
	// Counters are the PLC's fast counters.
	Counters []SceneCounter `json:"counters"`
	// Channels are all the bits on the PLC's connectors, a spare one as well as one that is
	// wired, inputs first and each by its address.
	Channels []SceneChannel `json:"channels"`
}

// SceneChannel is a bit on a PLC's connector: its address, as %IX0.3, and where it is wired,
// the connector, as X1, and its pin, as I3.
type SceneChannel struct {
	Address   string `json:"address"`
	Connector string `json:"connector"`
	Pin       string `json:"pin"`
	Byte      uint8  `json:"byte"`
	Bit       uint8  `json:"bit"`
	Input     bool   `json:"input"`
}

// SceneAnalog is a named analogue input of the PLC.
type SceneAnalog struct {
	Name string `json:"name"`
	// Address is the channel's place in the image, as %IW8, and Shown how the PLC shows it.
	Address     string `json:"address"`
	Shown       string `json:"shown"`
	Description string `json:"description,omitempty"`
	Channel     int    `json:"channel"`
	// Range and Unit are those of the value on the wire, such as 0 to 10 V.
	Range [2]float64 `json:"range"`
	Unit  string     `json:"unit"`
	// Type is how the image holds it: INT, the raw value, or REAL, the value itself.
	Type string `json:"type"`
}

// SceneCounter is a fast counter of a PLC, which counts the pulses on one or two of its
// inputs, and which the PLC reads as a DINT.
type SceneCounter struct {
	Name string `json:"name"`
	// Address is where the PLC reads the count, as %ID12, and Shown how the PLC shows it.
	Address     string `json:"address"`
	Shown       string `json:"shown"`
	Variable    string `json:"variable,omitempty"`
	Description string `json:"description,omitempty"`
	Channel     int    `json:"channel"`
	// A and B are the inputs it counts, as the PLC shows them, B empty for a single track.
	A string `json:"a"`
	B string `json:"b,omitempty"`
}

// SceneDock is a group of station-wide widgets.
type SceneDock struct {
	Place   string        `json:"place"`
	Widgets []SceneWidget `json:"widgets"`
}

// Scene is everything the frontend needs to show a station. It holds no
// expressions, so the frontend never has to understand the model format.
type Scene struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	States      []string            `json:"states"`
	Materials   map[string]Material `json:"materials"`
	Workpieces  WorkpieceSet        `json:"workpieces"`
	// Models are how the workpiece kinds with a model look, by kind, drawn from the middle of
	// their base.
	Models     map[string][]SceneNode `json:"models,omitempty"`
	Instances  []SceneInstance        `json:"instances"`
	Parameters []SceneParameter       `json:"parameters"`
	PLC        ScenePLC               `json:"plc"`
	// PLCs are all the station's PLCs, the first one first, which is also PLC.
	PLCs  []ScenePLC  `json:"plcs"`
	Docks []SceneDock `json:"docks"`
	// Checks are what looks wrong with how the station is built.
	Checks []SceneCheck `json:"checks"`
}

// SceneCheck is one thing wrong with how a station is built: in words, the top-level
// modules it is about, and the spot in station coordinates where it happens, if there is one.
type SceneCheck struct {
	Text      string   `json:"text"`
	Instances []string `json:"instances"`
	At        *Point   `json:"at,omitempty"`
}

// unresolvedText matches a {name} no instance gave a value for.
var unresolvedText = regexp.MustCompile(`\{[A-Za-z0-9_]+\}`)

func (r *resolver) sceneInstance(in *instance) SceneInstance {
	s := SceneInstance{
		ID: in.def.ID, Module: in.mod.ID, Ref: in.mod.Ref(), Role: in.mod.Role, Version: in.mod.Version, Name: in.def.Name, Description: in.mod.Description,
		At: in.at, RotateX: in.rotX, RotateY: in.rotY, RotateZ: in.rotZ, Level: in.mod.Level, SelectAs: in.def.SelectAs,
		Controls: []SceneWidget{}, Connectors: []SceneConnector{}, Values: []SceneValue{}, Faults: []SceneFault{},
	}
	if s.Name == "" {
		s.Name = in.mod.Name
	}
	if in.parent != nil {
		s.Parent = in.parent.def.ID
	}
	if on := in.def.MountedOn; on != "" {
		moves := in.parent != nil && slices.ContainsFunc(in.parent.mod.Joints, func(j JointDef) bool { return j.Node == on })
		if !moves {
			r.fail("%s is mounted on %q, which is no moving node of the module around it", in.def.ID, on)
		}
		s.MountedOn = on
	}
	if in.carrier != nil {
		s.Carrier, s.MountedOn = in.carrier.def.ID, in.carrierNode
	}
	if in.route != nil {
		l := in.route.Links[0]
		s.Route = &SceneRoute{Route: l.Route, Track: l.Track, Value: l.State, RestTrack: l.RestTrack, RestAt: l.From}
	}
	for i := range in.mod.Devices {
		d := &in.mod.Devices[i]
		if !r.enabled(d.When) {
			continue
		}
		switch d.Type {
		case "plc":
			s.IsPLC = true
		case "sensor":
			if d.Fault != "" {
				s.Faults = append(s.Faults, SceneFault{Name: in.def.ID + "." + d.ID, Label: d.Fault})
			}
		}
	}
	for _, p := range in.mod.Parameters {
		if p.Label != "" {
			s.Values = append(s.Values, SceneValue{ID: p.ID, Label: p.Label, Unit: p.Unit, Value: in.vars[p.ID]})
		}
	}
	s.Behaviour = r.behaviour(in)
	s.Tests, s.Alone = r.tests[in.def.ID], r.alone
	s.Connectors = r.sceneConnectors(in)
	s.Nodes = r.nodes(in)
	s.Controls = r.widgets(in.mod.Controls, in.def.ID+".")
	return s
}

// netInfo describes a net by the pin that gives it a function.
func (r *resolver) netInfo() map[string]*pin {
	info := map[string]*pin{}
	for _, in := range r.order {
		for _, p := range in.pins {
			if p.def.Function != "" && (p.def.Reads != "" || p.def.Drives != "" || p.def.Constant != nil) {
				info[r.find(p.key)] = p
			}
		}
	}
	return info
}

// words are how a module's pin says what its net is for, given the pin that gives the net its
// function: in the module's own words where it has some, else in those of the outermost module
// that contains the device, with that module's name. So the output that lowers the cylinder in
// a handling module is "Lower the Z axis" there, and "Extend" only on the cylinder itself.
func (r *resolver) words(in *instance, root string, owner *pin) (function, source string) {
	from := owner.inst
	function = owner.def.Function
	for up := owner.inst; up != nil; up = up.parent {
		i := slices.IndexFunc(up.pins, func(p *pin) bool { return p.def.Function != "" && r.find(p.key) == root })
		if i >= 0 && up != owner.inst {
			from, function = up, up.pins[i].def.Function
		}
		if up == in {
			break
		}
	}
	if from == in {
		return function, ""
	}
	return function, cmp.Or(from.def.Name, from.mod.Name)
}

func (r *resolver) sceneConnectors(in *instance) []SceneConnector {
	info := r.netInfo()
	// The names of the signals, by PLC and address.
	byAddress := map[string]string{}
	for k, id := range r.plan.PLCs {
		def := r.bundle.Station.PLC
		if k > 0 {
			def = StationPLCDef{}
			if i := slices.IndexFunc(r.bundle.Station.PLCs, func(d StationPLCDef) bool { return d.Module == id }); i >= 0 {
				def = r.bundle.Station.PLCs[i]
			}
		}
		for _, s := range def.Signals {
			if a, err := r.plan.Address(k, s.Address); err == nil {
				byAddress[fmt.Sprint(k, a.String())] = s.Name
			}
		}
	}
	plcOf := func(root string) string {
		if len(r.plan.PLCs) < 2 {
			return ""
		}
		return r.plan.PLCs[r.netPLCOf[root]]
	}
	out := []SceneConnector{}
	for i := range in.mod.Terminal.Connectors {
		c := &in.mod.Terminal.Connectors[i]
		if in.conns[c.ID] == nil || c.Internal {
			continue
		}
		sc := SceneConnector{ID: c.ID, Type: c.Type, Label: r.bundle.Connectors[c.Type].Label, Pins: []ScenePin{}}
		for _, p := range in.pins {
			if p.conn != c {
				continue
			}
			root := r.find(p.key)
			analog := p.def.Analog || slices.Contains(r.bundle.Connectors[c.Type].Analog, p.name)
			output := p.def.Drives != "" || (p.def.Reads == "" && p.def.Constant == nil &&
				(strings.HasPrefix(p.name, "Q") || (analog && (strings.HasPrefix(p.name, "AQ") || strings.HasPrefix(p.name, "UA")))))
			sp := ScenePin{
				Pin: p.name, Output: output, Analog: analog, Function: p.def.Function, Spare: p.def.Spare, Invert: p.def.Invert, State: r.state(p.key),
				Address: r.netPLC[root], PLCName: byAddress[fmt.Sprint(r.netPLCOf[root], r.netPLC[root])],
			}
			if sp.Address != "" {
				// A pin on a PLC's net is an output where the PLC drives the net.
				if a, err := plcio.ParseAddress(sp.Address); err == nil {
					sp.Shown = r.plan.Show(r.netPLCOf[root], a)
				}
				sp.PLC = plcOf(root)
				sp.Output = r.netPLCOut[root]
			}
			if owner := info[root]; owner != nil {
				sp.Function, sp.Source = r.words(in, root, owner)
				sp.Invert = owner.def.Invert
				if sp.Address == "" && owner.def.Drives != "" {
					// Without a PLC, what the net drives says so, also from inside the module.
					sp.Output = true
				}
			}
			sp.Wired = info[root] != nil
			sp.Forcible = !analog && p.def.Constant == nil && p.def.Reads == "" && (info[root] == nil || info[root].def.Reads == "")
			sc.Pins = append(sc.Pins, sp)
		}
		out = append(out, sc)
	}
	return out
}

// nodeBindings is what the module's logic attaches to named nodes.
type nodeBindings struct {
	joints map[string]*SceneJoint
	lamps  map[string]*SceneLamp
	press  map[string]string
	toggle map[string]bool
	used   map[string]bool
}

// workpieceModels resolves the models of the workpiece kinds that have one.
func (r *resolver) workpieceModels() map[string][]SceneNode {
	var out map[string][]SceneNode
	for _, k := range r.bundle.Workpieces.Kinds {
		if len(k.Model) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]SceneNode{}
		}
		r.where = "workpiece " + k.ID
		b := nodeBindings{joints: map[string]*SceneJoint{}, lamps: map[string]*SceneLamp{}, press: map[string]string{}, toggle: map[string]bool{}, used: map[string]bool{}}
		out[k.ID] = r.resolveNodes(k.Model, &b)
	}
	return out
}

func (r *resolver) nodes(in *instance) []SceneNode {
	b := nodeBindings{joints: map[string]*SceneJoint{}, lamps: map[string]*SceneLamp{}, press: map[string]string{}, toggle: map[string]bool{}, used: map[string]bool{}}
	for i := range in.mod.Joints {
		j := &in.mod.Joints[i]
		if !r.enabled(j.When) {
			continue
		}
		if j.Type != "revolute" && j.Type != "prismatic" && j.Type != "path" {
			r.fail("joint on %s has unknown type %q", j.Node, j.Type)
			continue
		}
		b.joints[j.Node] = &SceneJoint{
			Type: j.Type, Axis: r.vec(j.Axis), Origin: r.vec(j.Origin),
			From: r.num(j.Range[0]), To: r.num(j.Range[1]), State: r.local(j.Driver),
		}
		if j.Type == "path" {
			b.joints[j.Node].Path = r.path(j)
		}
	}
	for i := range in.mod.Devices {
		d := &in.mod.Devices[i]
		if !r.enabled(d.When) || d.Node == "" {
			continue
		}
		name := in.def.ID + "." + d.ID
		switch d.Type {
		case "lamp":
			state := -1 // always lit
			if !d.AlwaysOn {
				state = r.state(name + ".on")
			}
			b.lamps[d.Node] = &SceneLamp{State: state, On: d.On, Off: d.Off, Opacity: d.Opacity, Glow: r.num(d.Glow)}
		case "button", "key":
			b.press[d.Node] = name
			b.toggle[d.Node] = d.Type == "key"
		}
	}
	nodes := r.resolveNodes(in.mod.Model, &b)
	for i := range in.mod.Mounts {
		m := &in.mod.Mounts[i]
		if !r.enabled(m.When) || !m.Head.set {
			continue
		}
		for _, s := range m.Screws {
			n := r.resolveNode(&NodeDef{Part: ScrewPart}, &b)
			n.Position = r.vec(s)
			n.Position.Z += r.num(m.Head)
			nodes = append(nodes, n)
		}
	}
	for name := range b.joints {
		if !b.used[name] {
			r.fail("joint refers to unknown node %q", name)
		}
	}
	for name := range b.lamps {
		if !b.used[name] {
			r.fail("lamp refers to unknown node %q", name)
		}
	}
	for name := range b.press {
		if !b.used[name] {
			r.fail("control refers to unknown node %q", name)
		}
	}
	return nodes
}

func (r *resolver) resolveNodes(defs []NodeDef, b *nodeBindings) []SceneNode {
	out := make([]SceneNode, 0, len(defs))
	for i := range defs {
		d := &defs[i]
		if !r.enabled(d.When) {
			continue
		}
		n := r.resolveNode(d, b)
		if d.Repeat == nil {
			out = append(out, n)
			continue
		}
		step := r.vec(d.Repeat.Step)
		for c := 0; c < int(r.num(d.Repeat.Count)); c++ {
			f := float64(c)
			out = append(out, SceneNode{Belt: -1, Position: Point{step.X * f, step.Y * f, step.Z * f}, Children: []SceneNode{n}})
		}
	}
	return out
}

func (r *resolver) resolveNode(d *NodeDef, b *nodeBindings) SceneNode {
	material := d.Material
	if material == "inherit" && r.partMaterial != "" {
		material = r.partMaterial
	}
	n := SceneNode{
		Name: d.Name, Position: r.vec(d.Position), Rotation: r.vec(d.Rotation), Material: material,
		NoPick: d.NoPick, Belt: -1,
	}
	if d.Name != "" {
		if b.used[d.Name] && (b.joints[d.Name] != nil || b.lamps[d.Name] != nil || b.press[d.Name] != "") {
			r.fail("node name %q is used twice", d.Name)
		}
		b.used[d.Name] = true
		n.Joint, n.Lamp, n.Press, n.Toggle = b.joints[d.Name], b.lamps[d.Name], b.press[d.Name], b.toggle[d.Name]
	}
	if g := d.Geometry; g != nil {
		n.Geometry = r.geometry(g)
		if n.Lamp == nil && d.Belt == "" {
			if _, ok := r.bundle.Materials[material]; !ok {
				r.fail("node %s uses unknown material %q", d.Name, material)
			}
		}
	}
	if d.Label != nil {
		n.Label = &SceneLabel{Text: r.text(d.Label.Text), Size: r.num(d.Label.Size), Color: d.Label.Color, Background: d.Label.Background}
	}
	if d.Belt != "" {
		n.Belt = r.local(d.Belt + ".travel")
	}
	n.Children = r.resolveNodes(d.Children, b)
	if d.Part != "" {
		outer := r.partMaterial
		r.partMaterial = material
		n.Children = append(n.Children, r.resolveNodes(r.bundle.Parts[d.Part].Model, b)...)
		r.partMaterial = outer
	}
	return n
}

func (r *resolver) geometry(g *GeometryDef) *SceneGeometry {
	s := &SceneGeometry{Type: g.Type}
	switch g.Type {
	case "BoxGeometry":
		s.Width, s.Height, s.Depth = r.num(g.Width), r.num(g.Height), r.num(g.Depth)
	case "PlaneGeometry":
		s.Width, s.Height = r.num(g.Width), r.num(g.Height)
	case "CylinderGeometry":
		s.From, s.To, s.Radius, s.RadialSegments = r.vec(g.From), r.vec(g.To), r.num(g.Radius), r.num(g.RadialSegments)
	case "ExtrudeGeometry":
		if len(g.Points) < 3 {
			r.fail("an ExtrudeGeometry needs at least 3 points")
		}
		s.Points, s.Depth = r.outline(g.Points), r.num(g.Depth)
		for _, hole := range g.Holes {
			s.Holes = append(s.Holes, r.outline(hole))
		}
	case "SphereGeometry":
		s.Radius = r.num(g.Radius)
	case "SectorGeometry":
		s.Center = [2]float64{r.num(g.Center[0]), r.num(g.Center[1])}
		s.Inner, s.Outer, s.Start, s.End = r.num(g.Inner), r.num(g.Outer), r.num(g.Start), r.num(g.End)
		s.InnerStart = r.numOr(g.InnerStart, s.Start)
		s.Height = r.num(g.Height)
	default:
		r.fail("unknown geometry type %q", g.Type)
	}
	return s
}

func (r *resolver) outline(points [][2]Num) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{r.num(p[0]), r.num(p[1])}
	}
	return out
}

// widgets resolves controls. prefix is "instance." on a module and empty in a
// station, whose references are already complete.
func (r *resolver) widgets(defs []WidgetDef, prefix string) []SceneWidget {
	out := make([]SceneWidget, 0, len(defs))
	onModule := prefix != ""
	state := func(name string) int {
		if onModule {
			return r.local(name)
		}
		return r.global(name)
	}
	for i := range defs {
		d := &defs[i]
		if !r.enabled(d.When) {
			continue
		}
		w := SceneWidget{
			Type: d.Type, Show: d.Show, Label: r.text(d.Label), Tag: r.text(d.Tag), Tone: d.Tone, Labels: d.Labels,
			State: -1, Lamp: -1, DisabledWhen: -1, Fill: -1, Args: d.Args, Swatch: d.Swatch,
		}
		if w.Show == "" {
			w.Show = "popup"
		}
		switch d.Type {
		case "push", "switch":
			w.Control = prefix + d.Device
			if _, ok := r.plan.Controls[w.Control]; !ok {
				r.fail("widget refers to unknown control %q", w.Control)
				continue
			}
			w.State = r.plan.Controls[w.Control]
			if d.Type == "push" && d.State != "" {
				w.Lamp = state(d.State)
			}
		case "lamp", "value":
			w.State = state(d.State)
		case "button":
			w.Action = prefix + d.Action
			if _, ok := r.plan.Actions[w.Action]; !ok {
				r.fail("widget refers to unknown action %q", w.Action)
				continue
			}
			if d.DisabledWhen != "" {
				w.DisabledWhen = state(d.DisabledWhen)
			}
			if a := r.plan.Actions[w.Action]; a.Type == "placeWorkpiece" && r.isKind(d.Args["kind"]) {
				w.Piece = &ScenePiece{Kind: d.Args["kind"], UpsideDown: d.Args["upsideDown"] == "true"}
			}
		case "fill":
			w.Fill = r.binOf(prefix + d.Transport)
			w.Capacity = int(r.num(d.Capacity))
			w.Expects = unresolvedText.ReplaceAllString(r.text(d.Expects), "")
			if w.Expects != "" && !r.isKind(w.Expects) {
				r.fail("fill expects unknown workpiece kind %q", w.Expects)
			}
		case "group":
			w.Widgets = r.widgets(d.Widgets, prefix)
		default:
			r.fail("unknown widget type %q", d.Type)
			continue
		}
		out = append(out, w)
	}
	return out
}

// places resolves the station's places into groups of buttons, one for each workpiece a place
// offers, after a gauge of how full it is where its action says how many it holds, and before
// a button that empties it. A place that offers nothing is left out.
func (r *resolver) places(defs []PlacingDef, instances []SceneInstance) []SceneWidget {
	out := []SceneWidget{}
	for i := range defs {
		d := &defs[i]
		for j := range i {
			if defs[j].Action == d.Action {
				r.fail("places %d and %d are both for %s: one place offers all it takes", j+1, i+1, d.Action)
			}
		}
		a, ok := r.plan.Actions[d.Action]
		if !ok {
			r.fail("place %d refers to unknown action %q", i+1, d.Action)
			continue
		}
		if a.Type != "placeWorkpiece" {
			r.fail("place %d: action %s does not place workpieces", i+1, d.Action)
			continue
		}
		if len(d.Offer) == 0 {
			continue
		}
		label := d.Label
		if label == "" {
			owner, _, _ := cutLast(d.Action, ".")
			for _, in := range instances {
				if in.ID == owner {
					label = in.Name
				}
			}
			label = cmp.Or(label, a.Label, d.Action)
		}
		group := SceneWidget{Type: "group", Show: "popup", Label: label, State: -1, Lamp: -1, DisabledWhen: -1, Fill: -1}
		if a.Capacity > 0 && a.Segment >= 0 {
			fill := r.plan.Bin(r.plan.Segments[a.Segment].Name)
			if fill < 0 {
				r.plan.Bins = append(r.plan.Bins, a.Segment)
				fill = len(r.plan.Bins) - 1
			}
			group.Widgets = append(group.Widgets, SceneWidget{Type: "fill", Show: "popup", State: -1, Lamp: -1, DisabledWhen: -1, Fill: fill, Capacity: a.Capacity})
		}
		for _, o := range d.Offer {
			k := r.kind(o.Kind)
			if k == nil {
				r.fail("place %d offers unknown workpiece kind %q", i+1, o.Kind)
				continue
			}
			if a.Family != "" && k.Family != a.Family {
				r.fail("place %d offers %s, but %s takes only the family %s", i+1, o.Kind, d.Action, a.Family)
				continue
			}
			b := SceneWidget{
				Type: "button", Show: "popup", Label: k.Label, State: -1, Lamp: -1, DisabledWhen: a.BlockedBy, Fill: -1,
				Action: d.Action, Args: map[string]string{"kind": k.ID}, Swatch: k.Material.Color, Piece: &ScenePiece{Kind: k.ID, UpsideDown: o.UpsideDown},
			}
			if o.UpsideDown {
				b.Label += ", upside down"
				b.Args["upsideDown"] = "true"
			}
			group.Widgets = append(group.Widgets, b)
		}
		if d.Empty != "" {
			e, ok := r.plan.Actions[d.Empty]
			switch {
			case !ok:
				r.fail("place %d refers to unknown action %q", i+1, d.Empty)
			case e.Type != "clearTransport":
				r.fail("place %d: action %s does not empty anything", i+1, d.Empty)
			default:
				group.Widgets = append(group.Widgets, SceneWidget{Type: "button", Show: "popup", Label: "Empty", State: -1, Lamp: -1, DisabledWhen: -1, Fill: -1, Action: d.Empty})
			}
		}
		out = append(out, group)
	}
	return out
}

func (r *resolver) kind(id string) *WorkpieceKind {
	for i := range r.bundle.Workpieces.Kinds {
		if r.bundle.Workpieces.Kinds[i].ID == id {
			return &r.bundle.Workpieces.Kinds[i]
		}
	}
	return nil
}

func (r *resolver) isKind(id string) bool {
	for _, k := range r.bundle.Workpieces.Kinds {
		if k.ID == id {
			return true
		}
	}
	return false
}

func (r *resolver) binOf(transport string) int {
	if i := r.plan.Bin(transport); i >= 0 {
		return i
	}
	seg := r.segmentRef(transport)
	r.plan.Bins = append(r.plan.Bins, seg)
	return len(r.plan.Bins) - 1
}

// scenePLC is the I/O table of the station's PLC k, as def names its signals.
func (r *resolver) scenePLC(st *StationDef, def StationPLCDef, k int) ScenePLC {
	p := ScenePLC{Module: def.Module, Inputs: []SceneSignal{}, Outputs: []SceneSignal{}, Analog: []SceneAnalog{}, AnalogOutputs: []SceneAnalog{}, Counters: []SceneCounter{}}
	naming := plcio.Naming{}
	if k < len(r.plan.Naming) {
		naming = r.plan.Naming[k]
	}
	p.Naming = naming
	seen := map[string]bool{}
	bits := map[string]bool{}
	p.Channels = []SceneChannel{}
	for i, list := range [][]PLCBitPlan{r.plan.PLCIn, r.plan.PLCOut} {
		for _, b := range list {
			address := plcio.BitAddress(i == 0, b.Addr).String()
			if b.PLC != k || bits[address] {
				continue
			}
			bits[address] = true
			p.Channels = append(p.Channels, SceneChannel{Address: address, Connector: b.Connector, Pin: b.Pin, Byte: b.Addr.Byte, Bit: b.Addr.Bit, Input: i == 0})
		}
	}
	slices.SortStableFunc(p.Channels, func(a, b SceneChannel) int {
		if a.Input != b.Input {
			if a.Input {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.Byte, b.Byte), cmp.Compare(a.Bit, b.Bit))
	})
	list := "plc"
	if k > 0 {
		list = "plcs " + def.Module
	}
	for i := range def.Signals {
		s := &def.Signals[i]
		r.where = fmt.Sprintf("station %s, %s.signals[%d]", st.ID, list, i)
		at, err := r.plan.Address(k, s.Address)
		if err != nil {
			r.fail("%v", err)
			continue
		}
		address := at.String()
		if seen[address] {
			r.fail("address %s is named twice", s.Address)
			continue
		}
		seen[address] = true
		if c, ok := r.plan.CounterAt(k, at); ok {
			r.addCounter(&p, k, c, s.Name, s.Variable, s.Description)
			continue
		}
		if !at.IsBit() {
			x, ok := r.plan.AnalogAt(k, at)
			if !ok {
				r.fail("address %s is not on a PLC connector", s.Address)
				continue
			}
			r.addAnalog(&p, k, x, s.Name, s.Description)
			continue
		}
		a, inImage := at.InImage()
		if !inImage || !bits[address] {
			r.fail("address %s is not on a PLC connector", s.Address)
			continue
		}
		sig := SceneSignal{Name: s.Name, Address: address, Shown: r.plan.Show(k, at), Variable: s.Variable, Description: s.Description, Byte: a.Byte, Bit: a.Bit}
		if at.Input {
			p.Inputs = append(p.Inputs, sig)
		} else {
			p.Outputs = append(p.Outputs, sig)
		}
	}
	r.where = "station " + st.ID
	r.defaultSignals(&p, seen, k)
	// A counter the station does not name is named by its place.
	for _, c := range r.plan.PLCCounters {
		if c.PLC == k && !seen[c.Address.String()] {
			r.addCounter(&p, k, c, fmt.Sprintf("Counter%d", c.Channel+1), "", "")
		}
	}
	slices.SortStableFunc(p.Counters, func(a, b SceneCounter) int { return cmp.Compare(a.Channel, b.Channel) })
	return p
}

// addCounter lists a fast counter of PLC k under a name.
func (r *resolver) addCounter(p *ScenePLC, k int, c PLCCounterPlan, name, variable, description string) {
	sc := SceneCounter{Name: name, Address: c.Address.String(), Shown: r.plan.Show(k, c.Address), Variable: variable, Description: description, Channel: c.Channel, A: r.plan.Show(k, c.InA)}
	if c.B >= 0 {
		sc.B = r.plan.Show(k, c.InB)
	}
	p.Counters = append(p.Counters, sc)
}

// defaultSignals names the bits a station leaves unnamed, so that a station put together
// from modules has an I/O table without writing one. Only a bit that reaches a device counts.
// Its name is the symbol a module gives a pin on its way, the outermost module's first, or
// else the outermost pin with a function, as instance.pin; its description is that pin's,
// as the magazine's "Slide retracted" over its switch's. A symbol already in use is not
// taken twice.
func (r *resolver) defaultSignals(p *ScenePLC, named map[string]bool, k int) {
	found := map[string]*pin{}
	symbol := map[string]*pin{}
	depth := func(q *pin) int { return strings.Count(q.inst.def.ID, "/") }
	// Only a net with a device on it means something, not a spare socket.
	device := map[string]bool{}
	for _, in := range r.order {
		for _, q := range in.pins {
			if q.def.Reads != "" || q.def.Drives != "" {
				device[r.find(q.key)] = true
			}
		}
	}
	for _, in := range r.order {
		for _, q := range in.pins {
			if !q.declared || !device[r.find(q.key)] {
				continue
			}
			addr, ok := r.netPLC[r.find(q.key)]
			if !ok || named[addr] || r.netPLCOf[r.find(q.key)] != k {
				continue
			}
			if best := found[addr]; q.def.Function != "" && (best == nil || depth(q) < depth(best)) {
				found[addr] = q
			}
			if best := symbol[addr]; q.def.Symbol != "" && (best == nil || depth(q) < depth(best)) {
				symbol[addr] = q
			}
		}
	}
	used := map[string]bool{}
	for _, list := range [][]SceneSignal{p.Inputs, p.Outputs} {
		for _, s := range list {
			used[s.Name] = true
		}
	}
	for _, s := range append(slices.Clone(p.Analog), p.AnalogOutputs...) {
		used[s.Name] = true
	}
	addrs := slices.Sorted(maps.Keys(found))
	var inputs, outputs []SceneSignal
	for _, addr := range addrs {
		q := found[addr]
		at, err := plcio.ParseAddress(addr)
		if err != nil {
			continue
		}
		name := q.inst.def.ID + "." + q.name
		if s := symbol[addr]; s != nil && !used[s.def.Symbol] {
			name = s.def.Symbol
		}
		used[name] = true
		module := cmp.Or(q.inst.def.Name, q.inst.mod.Name)
		a, bit := at.InImage()
		if !bit {
			if x, ok := r.plan.AnalogAt(k, at); ok {
				r.addAnalog(p, k, x, name, module+": "+q.def.Function)
			}
			continue
		}
		sig := SceneSignal{Name: name, Address: addr, Shown: r.plan.Show(k, at), Description: module + ": " + q.def.Function, Byte: a.Byte, Bit: a.Bit}
		if at.Input {
			inputs = append(inputs, sig)
		} else {
			outputs = append(outputs, sig)
		}
	}
	order := func(a, b SceneSignal) int { return cmp.Or(cmp.Compare(a.Byte, b.Byte), cmp.Compare(a.Bit, b.Bit)) }
	slices.SortFunc(inputs, order)
	slices.SortFunc(outputs, order)
	p.Inputs = append(p.Inputs, inputs...)
	p.Outputs = append(p.Outputs, outputs...)
	byChannel := func(a, b SceneAnalog) int { return cmp.Compare(a.Channel, b.Channel) }
	slices.SortStableFunc(p.Analog, byChannel)
	slices.SortStableFunc(p.AnalogOutputs, byChannel)
}

// addAnalog lists an analogue channel of PLC k under a name.
func (r *resolver) addAnalog(p *ScenePLC, k int, x PLCAnalogPlan, name, description string) {
	a := SceneAnalog{Name: name, Address: x.Address.String(), Shown: r.plan.Show(k, x.Address), Description: description, Channel: x.Channel, Range: x.Scaling.Range, Unit: x.Scaling.Unit, Type: "INT"}
	if x.Scaling.Real {
		a.Type = "REAL"
	}
	if x.Address.Input {
		p.Analog = append(p.Analog, a)
	} else {
		p.AnalogOutputs = append(p.AnalogOutputs, a)
	}
}
