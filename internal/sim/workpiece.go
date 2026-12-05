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
		return round(c, p.radiusOf(l.kind))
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
	return onPath(p.segments[w.seg].SegmentPlan, w.s, w.across)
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
	return round(c, p.radiusOf(w.kind))
}

// radiusOf is the radius of a round kind: the widest of its outline, or the set's radius for
// a plain cylinder.
func (p *Plant) radiusOf(kind string) float64 {
	if r, ok := p.radii[kind]; ok {
		return r
	}
	return p.radius
}

// shapeKind works out the outline of a round kind, its radius and its inside: its own points,
// or the set's with the top where the kind's height says, as the 3D view draws it.
func (p *Plant) shapeKind(k model.WorkpieceKind) {
	height := p.kindHeight(k.ID)
	var pr profile
	if len(k.Points) >= 2 {
		pr = slices.Clone(profile(k.Points))
	} else if set := p.plan.Scene.Workpieces; len(set.Points) >= 2 {
		scale := 1.0
		if set.Height > 0 {
			scale = height / set.Height
		}
		for _, q := range set.Points {
			pr = append(pr, [2]float64{q[0], q[1] * scale})
		}
	}
	if pr == nil {
		return
	}
	p.shapes[k.ID] = pr
	p.turnedTo[k.ID] = pr.turned(height)
	p.radii[k.ID] = pr.widest(math.Inf(-1), math.Inf(1))
	if c, ok := cavityOf(pr, height); ok {
		p.cavities[k.ID] = c
	}
}

// body is one solid piece of a workpiece: the workpiece itself, or a load it carries. It has
// a footprint, the height of its base in the station, how high it is, and its outline the way
// up it is, nil for a plain cylinder or a block. A tilted one lies on a slope or tumbles as it
// falls.
type body struct {
	foot      foot
	z, height float64
	kind      string
	shape     profile
	tilted    bool
}

// tilted tells whether a workpiece does not stand upright: on a sloping transport, or
// tumbling as it falls.
func (p *Plant) tilted(w *part) bool {
	if w.fall != nil {
		return w.fall.tumbled != 0
	}
	return p.segments[w.seg].up.Z < 1-1e-9
}

// body gives a body of a workpiece whose base is at c: 0 is the workpiece itself, and then
// each load it carries in turn.
func (p *Plant) body(w *part, c model.Point, k int) body {
	if k == 0 {
		b := body{foot: p.footOf(w), z: c.Z, height: p.kindHeight(w.kind), kind: w.kind, shape: p.shapes[w.kind], tilted: p.tilted(w)}
		if w.upsideDown {
			b.shape = p.turnedTo[w.kind]
		}
		return b
	}
	l := w.loads[k-1]
	return body{foot: p.loadFoot(w, l), z: c.Z + l.off.Z, height: p.kindHeight(l.kind), kind: l.kind, shape: p.shapes[l.kind], tilted: p.tilted(w)}
}

// bodies are what a workpiece is made of: itself, and each load it carries.
func (p *Plant) bodies(w *part) []body {
	c := p.world(w)
	out := make([]body, 0, len(w.loads)+1)
	for k := range len(w.loads) + 1 {
		out = append(out, p.body(w, c, k))
	}
	return out
}

// across is the footprint of a body where it reaches furthest between the heights lo and hi
// in the station, as a cap is narrower where it sinks into its housing. A height above or
// below the body counts as its nearest end. Its outline only says how wide it is at a height
// while it stands upright: a tilted one is as wide as it is anywhere.
func (b body) across(lo, hi float64) foot {
	if b.shape == nil || !b.foot.round() || b.tilted {
		return b.foot
	}
	lo, hi = math.Max(0, math.Min(b.height, lo-b.z)), math.Max(0, math.Min(b.height, hi-b.z))
	if lo > hi {
		lo, hi = hi, lo
	}
	f := b.foot
	f.r = b.shape.widest(lo, hi)
	return f
}

// together is how near the axes of two round bodies can come before they touch: the most
// that both reach out at any one height between lo and hi, by their outlines. Where they share
// no height, each counts at its end nearest to the other.
func together(x, y body, lo, hi float64) float64 {
	if lo > hi {
		lo, hi = hi, lo
	}
	best := 0.0
	try := func(z float64) { best = math.Max(best, x.across(z, z).extent()+y.across(z, z).extent()) }
	try(lo)
	try(hi)
	for _, b := range []body{x, y} {
		for _, q := range b.shape {
			if z := b.z + q[1]; z > lo && z < hi {
				try(z)
			}
		}
	}
	return best
}

// sideReach is how near the middles of two round workpieces can come before they touch: the
// most that any two of their bodies reach out at a height they share, and how far each of
// these is off the middle of its workpiece.
func (p *Plant) sideReach(a, b *part) float64 {
	ca, cb := p.world(a), p.world(b)
	best, found := 0.0, false
	for i := range len(a.loads) + 1 {
		x := p.body(a, ca, i)
		for j := range len(b.loads) + 1 {
			y := p.body(b, cb, j)
			lo, hi := math.Max(x.z, y.z), math.Min(x.z+x.height, y.z+y.height)
			if lo > hi {
				continue
			}
			off := math.Hypot(x.foot.x-ca.X, x.foot.y-ca.Y) + math.Hypot(y.foot.x-cb.X, y.foot.y-cb.Y)
			best, found = math.Max(best, off+together(x, y, lo, hi)), true
		}
	}
	if !found {
		x, y := p.body(a, ca, 0), p.body(b, cb, 0)
		return together(x, y, math.Max(x.z, y.z), math.Min(x.z+x.height, y.z+y.height))
	}
	return best
}

// contents gives how high above its base what was filled into a workpiece stands, and how
// far out from its middle it reaches there: the highest of its fillings, up to just below its
// rim, as the 3D view draws them. filled is false for one that is empty, has no inside, or
// lies upside down.
func (p *Plant) contents(w *part) (level, reach float64, filled bool) {
	c, ok := p.cavities[w.kind]
	if !ok || w.upsideDown {
		return 0, 0, false
	}
	for _, m := range p.plan.Scene.Workpieces.Marks {
		if m.Fill > 0 {
			level = math.Max(level, w.marks[m.ID]*m.Fill)
		}
	}
	if level <= 0 {
		return 0, 0, false
	}
	level = c.floor + math.Min(level, p.kindHeight(w.kind)-c.floor-0.5)
	return level, c.wall.widest(level, level), true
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
// beam from straight above meets it: its own shape, turned over if it lies upside down, what
// was filled into it, or what it carries, whichever is higher there. ok is false where the
// point is beside it.
func (p *Plant) topAt(w *part, x, y float64) (float64, bool) {
	top, _, ok := p.surfaceAt(w, x, y)
	return top, ok
}

// surfaceAt is topAt, and also which of the workpiece's loads that surface belongs to, or -1
// for the workpiece itself.
func (p *Plant) surfaceAt(w *part, x, y float64) (float64, int, bool) {
	base := p.world(w).Z
	f := p.footOf(w)
	top, ok := p.shapeTop(w.kind, f, x, y, w.upsideDown)
	if level, reach, filled := p.contents(w); filled && math.Hypot(x-f.x, y-f.y) <= reach && (!ok || level > top) {
		top, ok = level, true
	}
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
// workpiece of it with the footprint f: a block is flat, and a round one has its outline, or
// is a plain cylinder without one.
func (p *Plant) shapeTop(kind string, f foot, x, y float64, upsideDown bool) (float64, bool) {
	height := p.kindHeight(kind)
	if !f.round() {
		return height, f.contains(x, y, 0)
	}
	r := math.Hypot(x-f.x, y-f.y)
	shape := p.shapes[kind]
	if shape == nil {
		return height, r <= f.r
	}
	return profileTop(shape, height, r, upsideDown)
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
