package model

import (
	"cmp"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
)

// piece is the box along the station's axes around a drawn node of a module, and what it is,
// with its middle in the module's own frame.
type piece struct {
	lo, hi Point
	what   string
}

// piecesOf lists the drawn nodes of an instance and the parts it draws. What slides stands at
// the start of its way for end 0 and at its end for end 1; what turns or follows a path stays
// where it rests. What cannot be touched, such as a beam of light, is left out, and so are labels.
func (r *resolver) piecesOf(in *instance, end int) []piece {
	slides := map[string]Point{}
	for _, j := range in.mod.Joints {
		if j.Type == "prismatic" && r.enabled(j.When) {
			axis, by := r.vec(j.Axis), r.num(j.Range[end])
			n := math.Sqrt(axis.X*axis.X + axis.Y*axis.Y + axis.Z*axis.Z)
			slides[j.Node] = Point{axis.X / n * by, axis.Y / n * by, axis.Z / n * by}
		}
	}
	var out []piece
	var walk func(nodes []NodeDef, links []ChainLink, depth int)
	walk = func(nodes []NodeDef, links []ChainLink, depth int) {
		if depth > 8 {
			return
		}
		for i := range nodes {
			n := &nodes[i]
			if !r.enabled(n.When) || n.NoPick || n.Label != nil {
				continue
			}
			link := ChainLink{Position: r.vec(n.Position), Rotation: r.vec(n.Rotation)}
			copies := 1
			var step Point
			if n.Repeat != nil {
				copies, step = int(r.num(n.Repeat.Count)), r.vec(n.Repeat.Step)
			}
			for c := range copies {
				f := float64(c)
				at := append(links[:len(links):len(links)], ChainLink{Position: Point{step.X * f, step.Y * f, step.Z * f}}, ChainLink{Position: slides[n.Name]}, link)
				for _, box := range r.boxesOf(n.Geometry) {
					lo, hi := box[0], box[1]
					chain := Chain{At: in.at, RotX: in.rotX, RotY: in.rotY, RotZ: in.rotZ, Links: at}
					p := piece{lo: Point{math.Inf(1), math.Inf(1), math.Inf(1)}, hi: Point{math.Inf(-1), math.Inf(-1), math.Inf(-1)}}
					for k := range 8 {
						corner := Point{lo.X, lo.Y, lo.Z}
						if k&1 != 0 {
							corner.X = hi.X
						}
						if k&2 != 0 {
							corner.Y = hi.Y
						}
						if k&4 != 0 {
							corner.Z = hi.Z
						}
						q := chain.Apply(corner, nil)
						p.lo = Point{min(p.lo.X, q.X), min(p.lo.Y, q.Y), min(p.lo.Z, q.Z)}
						p.hi = Point{max(p.hi.X, q.X), max(p.hi.Y, q.Y), max(p.hi.Z, q.Z)}
					}
					local := Chain{Links: at}
					c := local.Apply(Point{(lo.X + hi.X) / 2, (lo.Y + hi.Y) / 2, (lo.Z + hi.Z) / 2}, nil)
					p.what = fmt.Sprintf("%s %s %s at [%.0f %.0f %.0f]", in.def.ID, cmp.Or(n.Name, n.Geometry.Type), n.Material, c.X, c.Y, c.Z)
					out = append(out, p)
				}
				if part := r.bundle.Parts[n.Part]; part != nil {
					walk(part.Model, at, depth+1)
				}
				walk(n.Children, at, depth+1)
			}
		}
	}
	walk(in.mod.Model, nil, 0)
	return out
}

// boxesOf gives boxes around a geometry: one, or for a sector of a ring one for each few degrees of it.
func (r *resolver) boxesOf(g *GeometryDef) [][2]Point {
	if g == nil || g.Type != "SectorGeometry" {
		if lo, hi, ok := r.bounds(g); ok {
			return [][2]Point{{lo, hi}}
		}
		return nil
	}
	cx, cy, inner, outer := r.num(g.Center[0]), r.num(g.Center[1]), r.num(g.Inner), r.num(g.Outer)
	start, end, height := r.num(g.Start), r.num(g.End), r.num(g.Height)
	var out [][2]Point
	for a := start; a < end; a += 5 {
		b := min(a+5, end)
		lo := Point{math.Inf(1), math.Inf(1), 0}
		hi := Point{math.Inf(-1), math.Inf(-1), height}
		for _, deg := range []float64{a, b} {
			for _, radius := range []float64{inner, outer} {
				x, y := cx+radius*math.Cos(deg*math.Pi/180), cy+radius*math.Sin(deg*math.Pi/180)
				lo.X, lo.Y, hi.X, hi.Y = min(lo.X, x), min(lo.Y, y), max(hi.X, x), max(hi.Y, y)
			}
		}
		out = append(out, [2]Point{lo, hi})
	}
	return out
}

// floating finds the pieces that nothing holds: neither the floor nor, through the pieces they
// touch, anything that stands on it. Modules hold each other where they meet, so a module
// that hangs in another, as a lifting deck does in a belt, is held by it.
func floating(t *testing.T, b *Bundle, end int) []string {
	t.Helper()
	_, r, err := b.resolveWith(nil, nil)
	if err != nil {
		t.Fatalf("%s: %v", b.Station.ID, err)
	}
	var pieces []piece
	for _, in := range r.order {
		if end > 0 && in.carrier != nil {
			continue // it moves with what carries it, which this does not follow
		}
		r.vars = in.vars
		pieces = append(pieces, r.piecesOf(in, end)...)
	}
	// The floor, and anything lying on it, such as a marking on it.
	const touch, floor = 0.6, 10
	parent := make([]int, len(pieces)+1)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	ground := len(pieces)
	for i, a := range pieces {
		if a.lo.Z <= floor {
			parent[find(i)] = find(ground)
		}
		for j := i + 1; j < len(pieces); j++ {
			c := pieces[j]
			if a.lo.X-touch <= c.hi.X && c.lo.X-touch <= a.hi.X && a.lo.Y-touch <= c.hi.Y && c.lo.Y-touch <= a.hi.Y && a.lo.Z-touch <= c.hi.Z && c.lo.Z-touch <= a.hi.Z {
				parent[find(i)] = find(j)
			}
		}
	}
	groups := map[int][]string{}
	var roots []int
	for i, p := range pieces {
		if g := find(i); g != find(ground) {
			if groups[g] == nil {
				roots = append(roots, g)
			}
			groups[g] = append(groups[g], p.what)
		}
	}
	var out []string
	for _, g := range roots {
		out = append(out, strings.Join(groups[g], ", "))
	}
	return out
}

// stands tells whether a module stands on something under it, such as the floor or a table,
// rather than only ever hanging in or on another module, which then holds it.
func stands(b *Bundle) bool {
	for _, m := range b.Modules {
		for _, mount := range m.Mounts {
			switch mount.Type {
			case "floor-rail", "table-top", "dial-station", "track":
				return true
			}
		}
	}
	return false
}

// Every part of the stations and modules of the app's collections is held: it stands on the
// floor, or touches something that does, so that nothing is drawn hanging in the air. A motor
// sits on its gearbox, a sensor on its bracket, and a piston rod stays in its cylinder when it
// is out. A module that only hangs in another one is
// checked where it does, in the stations, and so is one that stands on nothing of its own.
func TestNothingFloats(t *testing.T) {
	lib := NewLibrary(catalog.Reference, catalog.Base)
	for _, e := range lib.Entries() {
		if e.Level == LevelPart {
			continue
		}
		b, err := lib.Preview(e.Level, e.Ref)
		if err != nil {
			t.Errorf("%s: %v", e.Ref, err)
			continue
		}
		if e.Level != LevelStation && !stands(b) {
			continue
		}
		for end, where := range []string{"at rest", "with everything that slides at its end"} {
			for _, f := range floating(t, b, end) {
				t.Errorf("%s %s, %s: nothing holds %s", e.Level, e.ID, where, f)
			}
		}
	}
}
