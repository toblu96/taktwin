package sim

import (
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

// joinOnto joins workpiece i, set down or dropped with its base at c, onto the workpiece
// right below it, if it goes onto that one's family: a lid onto the middle of a body's
// top, no more than above mm below c, or a box anywhere onto a pallet or onto what was put on
// it before. It is then gone after this step, and the one below carries it.
func (p *Plant) joinOnto(i int, c model.Point, above float64) bool {
	w := &p.parts[i]
	onto := p.kinds[w.kind].Onto
	if onto == nil {
		return false
	}
	for j := range p.parts {
		o := &p.parts[j]
		if _, held := p.carrier[o.seg]; j == i || held || o.fall != nil || o.gone || p.kinds[o.kind].Family != onto.Family {
			continue
		}
		var l load
		if onto.Free {
			var ok bool
			if l, ok = p.restOn(o, w, c, above); !ok {
				continue
			}
		} else {
			if len(o.loads) > 0 && p.kinds[o.loads[len(o.loads)-1].kind].Onto != nil {
				continue
			}
			oc := p.world(o)
			top := oc.Z + p.heightOf(o)
			if !p.footOf(o).middle(c.X, c.Y) || c.Z < top-onto.Depth-2 || c.Z > top+above {
				continue
			}
			l = load{kind: w.kind, off: model.Point{Z: p.heightOf(o) - onto.Depth}, dir: model.Point{X: 1}}
		}
		o.loads = append(slices.Clone(o.loads), l)
		w.gone = true
		if w.fall == nil {
			w.fall = &fall{at: c}
		}
		return true
	}
	return false
}

// restOn tells where workpiece w, with its base at c, comes to rest on carrier o: on its top,
// or on the highest of what was put on it before that lies under w, if that is no more than
// above mm below c. It gives the load as o carries it.
func (p *Plant) restOn(o, w *part, c model.Point, above float64) (load, bool) {
	of := p.footOf(o)
	if !of.contains(c.X, c.Y, 0) {
		return load{}, false
	}
	wf := p.footOf(w)
	wf.x, wf.y = c.X, c.Y
	top := p.kindHeight(o.kind)
	for _, l := range o.loads {
		if p.loadFoot(o, l).gapTo(wf) < -1 {
			top = math.Max(top, l.off.Z+p.kindHeight(l.kind))
		}
	}
	base := p.world(o).Z
	if c.Z < base+top-2 || c.Z > base+top+above {
		return load{}, false
	}
	lx, ly := of.local(c.X, c.Y)
	h := p.headingOf(w)
	return load{kind: w.kind, off: model.Point{X: lx, Y: ly, Z: top}, dir: model.Point{X: h.X*of.ux + h.Y*of.uy, Y: -h.X*of.uy + h.Y*of.ux}}, true
}

// loadFoot is the footprint of a load in the station.
func (p *Plant) loadFoot(o *part, l load) foot {
	of := p.footOf(o)
	c := model.Point{X: of.x + l.off.X*of.ux - l.off.Y*of.uy, Y: of.y + l.off.X*of.uy + l.off.Y*of.ux}
	k := p.kinds[l.kind]
	if len(k.Size) != 2 {
		return round(c, p.radius)
	}
	return rect(c, k.Size[0], k.Size[1], model.Point{X: l.dir.X*of.ux - l.dir.Y*of.uy, Y: l.dir.X*of.uy + l.dir.Y*of.ux})
}

// has tells whether a workpiece has a mark, or a joined part of that family or kind.
func (p *Plant) has(w *part, what string) bool {
	if what == "upsideDown" {
		return w.upsideDown
	}
	if w.marks[what] > 0 {
		return true
	}
	for _, l := range w.loads {
		if l.kind == what || p.kinds[l.kind].Family == what {
			return true
		}
	}
	return false
}

func (p *Plant) world(w *part) model.Point {
	if w.fall != nil {
		return w.fall.at
	}
	if g, held := p.carrier[w.seg]; held {
		off := turned(w.off, p.turns[g])
		return model.Point{X: p.tips[g].X + off.X, Y: p.tips[g].Y + off.Y, Z: p.tips[g].Z + off.Z}
	}
	return model.PointOn(p.segments[w.seg].SegmentPlan, w.s)
}

// headingOf is the way a workpiece's length points in the station, level and of unit length.
func (p *Plant) headingOf(w *part) model.Point {
	if g, held := p.carrier[w.seg]; held && w.fall == nil {
		return turned(w.dir, p.turns[g])
	}
	if w.dir == (model.Point{}) {
		return model.Point{X: 1}
	}
	return w.dir
}

// footOf is the footprint of a workpiece where it is.
func (p *Plant) footOf(w *part) foot {
	c := p.world(w)
	if k := p.kinds[w.kind]; len(k.Size) == 2 {
		return rect(c, k.Size[0], k.Size[1], p.headingOf(w))
	}
	return round(c, p.radius)
}

// level is the level part of a direction, of unit length, or zero.
func level(d model.Point) model.Point {
	n := math.Hypot(d.X, d.Y)
	if n < 1e-9 {
		return model.Point{}
	}
	return model.Point{X: d.X / n, Y: d.Y / n}
}

// topAt gives the height in the station of a workpiece's upper surface over a point, as a
// beam from straight above meets it: its own shape, turned over if it lies upside down, or
// what it carries, whichever is higher there. ok is false where the point is beside it.
func (p *Plant) topAt(w *part, x, y float64) (float64, bool) {
	top, _, ok := p.surfaceAt(w, x, y)
	return top, ok
}

// surfaceAt is topAt, and also which of the workpiece's loads that surface belongs to, or -1
// for the workpiece itself.
func (p *Plant) surfaceAt(w *part, x, y float64) (float64, int, bool) {
	base := p.world(w).Z
	top, ok := p.shapeTop(w.kind, p.footOf(w), x, y, w.upsideDown)
	of := -1
	for k, l := range w.loads {
		if t, over := p.shapeTop(l.kind, p.loadFoot(w, l), x, y, false); over && (!ok || l.off.Z+t > top) {
			top, of, ok = l.off.Z+t, k, true
		}
	}
	return base + top, of, ok
}

// loose tells whether a load only rests on the workpiece that carries it, as a box on a
// pallet, rather than being joined onto it, as a lid.
func (p *Plant) loose(l load) bool {
	onto := p.kinds[l.kind].Onto
	return onto != nil && onto.Free
}

// shapeTop gives the height of a kind's upper surface over a point, above its base, for a
// workpiece of it with the footprint f: a block is flat, and a round one has its profile, or
// is a plain cylinder without one.
func (p *Plant) shapeTop(kind string, f foot, x, y float64, upsideDown bool) (float64, bool) {
	height := p.kindHeight(kind)
	if !f.round() {
		return height, f.contains(x, y, 0)
	}
	points, scale := p.kinds[kind].Points, 1.0
	if len(points) == 0 {
		// The set's shape, with its top where the kind's height says, as the 3D view draws it.
		points = p.plan.Scene.Workpieces.Points
		if set := p.plan.Scene.Workpieces.Height; set > 0 {
			scale = height / set
		}
	}
	r := math.Hypot(x-f.x, y-f.y)
	if len(points) < 2 {
		return height, r <= f.r
	}
	top, ok := profileTop(points, height/scale, r, upsideDown)
	return top * scale, ok
}

func (p *Plant) heightOf(w *part) float64 {
	h := p.kindHeight(w.kind)
	for _, l := range w.loads {
		h = math.Max(h, l.off.Z+p.kindHeight(l.kind))
	}
	return h
}

func (p *Plant) kindHeight(kind string) float64 {
	if h := p.kinds[kind].Height; h > 0 {
		return h
	}
	return p.height
}
