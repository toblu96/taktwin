package model

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"sort"
	"testing"

	"github.com/toblu96/taktwin/catalog"
)

// No fixed part of a reference station floats: each touches another, through all of them
// down to the floor plate, as a part screwed to a machine does. The parts of a module are
// counted as the boxes around them, a ring as the disc it lies on, and a moving part not at
// all, as a joint holds it.
func TestNoPartOfAReferenceStationFloats(t *testing.T) {
	entries, err := fs.ReadDir(catalog.Reference, "stations")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Run(e.Name(), func(t *testing.T) {
			for _, part := range floating(t, e.Name()) {
				t.Errorf("%s touches nothing that stands on the floor", part)
			}
		})
	}
}

// floating loads a reference station and returns the fixed parts that do not touch, part by
// part, the floor plate.
func floating(t *testing.T, station string) []string {
	t.Helper()
	b, err := NewLibrary(catalog.Reference, catalog.Base).Load(station)
	if err != nil {
		t.Fatal(err)
	}
	num := func(s string) Num {
		var n Num
		if err := json.Unmarshal([]byte(s), &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Parts count as their nodes, and rings as the discs they lie on, in this copy only.
	var widen func(nodes []NodeDef) []NodeDef
	widen = func(nodes []NodeDef) []NodeDef {
		out := make([]NodeDef, len(nodes))
		for i, n := range nodes {
			if part := b.Parts[n.Part]; part != nil {
				n.Children = append(append([]NodeDef(nil), n.Children...), part.Model...)
			}
			if g := n.Geometry; g != nil && g.Type == "SectorGeometry" {
				disc := *g
				disc.Type, disc.Radius = "CylinderGeometry", g.Outer
				disc.From = Vec3{g.Center[0], g.Center[1], num("0")}
				disc.To = Vec3{g.Center[0], g.Center[1], g.Height}
				n.Geometry = &disc
			}
			n.Children = widen(n.Children)
			out[i] = n
		}
		return out
	}
	for id, m := range b.Modules {
		copied := *m
		copied.Model = widen(m.Model)
		b.Modules[id] = &copied
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	type box struct {
		lo, hi Point
		name   string
	}
	boxes := make([]box, 0, len(plan.Obstacles))
	for _, o := range plan.Obstacles {
		lo := Point{math.Inf(1), math.Inf(1), math.Inf(1)}
		hi := Point{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
		for i := range 8 {
			p := o.Origin
			if i&1 != 0 {
				p = Point{p.X + o.U.X, p.Y + o.U.Y, p.Z + o.U.Z}
			}
			if i&2 != 0 {
				p = Point{p.X + o.V.X, p.Y + o.V.Y, p.Z + o.V.Z}
			}
			if i&4 != 0 {
				p = Point{p.X + o.W.X, p.Y + o.W.Y, p.Z + o.W.Z}
			}
			lo = Point{min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)}
			hi = Point{max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)}
		}
		boxes = append(boxes, box{lo, hi, o.Name})
	}
	// Parts touch within a millimetre, as the boxes of tilted parts stand off a little.
	const touching = 1.0
	touch := func(a, b box) bool {
		return a.lo.X <= b.hi.X+touching && b.lo.X <= a.hi.X+touching &&
			a.lo.Y <= b.hi.Y+touching && b.lo.Y <= a.hi.Y+touching &&
			a.lo.Z <= b.hi.Z+touching && b.lo.Z <= a.hi.Z+touching
	}
	// Everything that touches the lowest part, the floor plate, through others stands.
	lowest := 0
	for i, b := range boxes {
		if b.lo.Z < boxes[lowest].lo.Z {
			lowest = i
		}
	}
	stands := make([]bool, len(boxes))
	stands[lowest] = true
	queue := []int{lowest}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		for j := range boxes {
			if !stands[j] && touch(boxes[k], boxes[j]) {
				stands[j] = true
				queue = append(queue, j)
			}
		}
	}
	var out []string
	for i, b := range boxes {
		if !stands[i] {
			out = append(out, fmt.Sprintf("a part of %s from (%.0f, %.0f, %.0f) to (%.0f, %.0f, %.0f)", b.name, b.lo.X, b.lo.Y, b.lo.Z, b.hi.X, b.hi.Y, b.hi.Z))
		}
	}
	sort.Strings(out)
	return out
}
