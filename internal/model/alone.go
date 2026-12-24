package model

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Alone returns a bundle with one module of a resolved station on its own, contained ones as
// well, with the settings it has there and the station's workpieces, to try out what it does.
// It stands as it does in the station, so that up stays up.
func (b *Bundle) Alone(plan *Plan, id string) (*Bundle, error) {
	in := plan.instances[id]
	if in == nil {
		return nil, fmt.Errorf("the station has no module %s", id)
	}
	def := *in.def
	def.ID = id[strings.LastIndex(id, "/")+1:]
	def.When, def.Place, def.SelectAs, def.MountedOn = Num{}, nil, "", ""
	def.At, def.Texts = Vec3{}, nil
	def.RotateX, def.RotateY, def.RotateZ = number(in.rotX), number(in.rotY), number(in.rotZ)
	def.Params = map[string]Num{}
	for id, v := range in.vars {
		def.Params[id] = number(v)
	}
	alone := *b
	alone.Preview = true
	alone.Station = StationDef{Format: StationFormat, ID: b.Station.ID, Name: in.mod.Name, Workpieces: b.Station.Workpieces, Modules: []InstanceDef{def}}
	return &alone, nil
}

// number is a value as a file would give it.
func number(v float64) Num { return Num{src: strconv.FormatFloat(v, 'g', -1, 64), set: true} }

// Motion is how a state moves a part of a station, as from 0 to 1 it goes: how far, in mm or
// degrees, and which way in the station, or about which axis for one that turns.
type Motion struct {
	Stroke float64
	Turns  bool
	Way    Point // unit length
}

// Motion finds the part that a state moves, such as a cylinder's position.
func (p *Plan) Motion(state int) (Motion, bool) {
	var found *Motion
	var walk func(nodes []SceneNode, turn mat3)
	walk = func(nodes []SceneNode, turn mat3) {
		for i := range nodes {
			n := &nodes[i]
			if found != nil {
				return
			}
			at := turn.mul(rotation(n.Rotation.X, n.Rotation.Y, n.Rotation.Z))
			if j := n.Joint; j != nil && j.State == state {
				way := j.Axis
				if j.Type == "path" && len(j.Path) > 0 {
					from, _ := PathAt(j.Path, j.From)
					to, _ := PathAt(j.Path, j.To)
					way = Point{to.X - from.X, to.Y - from.Y, to.Z - from.Z}
				} else if j.To < j.From {
					way = Point{-way.X, -way.Y, -way.Z}
				}
				if l := math.Sqrt(way.X*way.X + way.Y*way.Y + way.Z*way.Z); l > 0 {
					way = turn.apply(Point{way.X / l, way.Y / l, way.Z / l})
				}
				found = &Motion{Stroke: math.Abs(j.To - j.From), Turns: j.Type == "revolute", Way: way}
				return
			}
			walk(n.Children, at)
		}
	}
	for i := range p.Scene.Instances {
		in := &p.Scene.Instances[i]
		walk(in.Nodes, rotation(in.RotateX, in.RotateY, in.RotateZ))
	}
	if found == nil {
		return Motion{}, false
	}
	return *found, true
}
