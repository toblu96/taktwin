package sim

import (
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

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
		if l.kind == what || p.kinds[l.kind].Family == what || l.marks[what] > 0 {
			return true
		}
	}
	return false
}

func (p *Plant) world(w *part) model.Point {
	if w.fall != nil {
		return w.fall.at
	}
	if g, held := p.holder(w.seg); held {
		off := p.frames[g].to(w.off)
		return model.Point{X: p.tips[g].X + off.X, Y: p.tips[g].Y + off.Y, Z: p.tips[g].Z + off.Z}
	}
	return onPath(p.segments[w.seg].SegmentPlan, w.s, w.across)
}

// upOf is which way a workpiece's top points in the station: as its transport tilts it, as it
// tumbles while it falls, or as the tool that holds it turns it (K17).
func (p *Plant) upOf(w *part) model.Point {
	if w.side {
		return w.dir
	}
	if f := w.fall; f != nil {
		sin, cos := math.Sincos(f.tumbled)
		return model.Point{X: f.dir.X * sin, Y: f.dir.Y * sin, Z: cos}
	}
	if g, held := p.holder(w.seg); held {
		return p.frames[g].to(w.up)
	}
	return p.segments[w.seg].up
}

// headingOf is the way a workpiece's length points in the station, level and of unit length.
func (p *Plant) headingOf(w *part) model.Point {
	if g, held := p.holder(w.seg); held && w.fall == nil {
		if d := level(p.frames[g].to(w.dir)); d != (model.Point{}) {
			return d
		}
		return model.Point{X: 1}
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
	if w.side {
		return rect(c, p.kindHeight(w.kind), 2*p.radiusOf(w.kind), w.dir)
	}
	return round(c, p.radiusOf(w.kind))
}

// radiusOf is the radius of a round kind: the widest of its outline, or the set's radius for
// a plain cylinder.
// reachOf is how far a workpiece reaches from its middle over the floor at most, with what is
// on it.
func (p *Plant) reachOf(w *part) float64 {
	r := p.kindReach(w.kind)
	if w.side {
		r = math.Hypot(r, p.kindHeight(w.kind)/2)
	}
	for _, l := range w.loads {
		r = math.Max(r, math.Hypot(l.off.X, l.off.Y)+p.kindReach(l.kind))
	}
	return r
}

func (p *Plant) kindReach(kind string) float64 {
	if size := p.kinds[kind].Size; len(size) == 2 {
		return math.Hypot(size[0], size[1]) / 2
	}
	return p.radiusOf(kind)
}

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
	// up is the way its axis points while it is tilted, from its base: zero where that is not
	// known, as for a load.
	up model.Point
	// marks are its own, which say what was filled into it, and upsideDown whether it lies
	// turned over, with shape turned with it.
	marks      map[string]float64
	upsideDown bool
}

// tilted tells whether a workpiece does not stand upright: on a sloping transport, or
// tumbling as it falls.
func (p *Plant) tilted(w *part) bool {
	if w.fall != nil {
		return w.fall.tumbled != 0
	}
	return !w.side && p.upOf(w).Z < 1-1e-9
}

// body gives a body of a workpiece whose base is at c: 0 is the workpiece itself, and then
// each load it carries in turn.
func (p *Plant) body(w *part, c model.Point, k int) body {
	if k == 0 {
		b := body{foot: p.footOf(w), z: c.Z, height: p.ownHeight(w), kind: w.kind, shape: p.shapes[w.kind], tilted: p.tilted(w), marks: w.marks, upsideDown: w.upsideDown}
		if w.upsideDown {
			b.shape = p.turnedTo[w.kind]
		}
		if w.side {
			b.shape = nil
		}
		if b.tilted && !w.side {
			b.up = p.upOf(w)
		}
		return b
	}
	l := w.loads[k-1]
	b := body{foot: p.loadFoot(w, l), z: c.Z + l.off.Z, height: p.kindHeight(l.kind), kind: l.kind, shape: p.shapes[l.kind], tilted: p.tilted(w) || l.up != model.Point{}, marks: l.marks, upsideDown: l.upsideDown}
	if l.upsideDown {
		b.shape = p.turnedTo[l.kind]
	}
	if b.tilted && !w.side && b.foot.round() {
		// A round load tilts with what it is on: its base where its place in the workpiece's
		// frame is, and its axis the way the workpiece's frame turns its own.
		x, y, z := p.axesOf(w)
		in := func(q model.Point) model.Point {
			return model.Point{X: q.X*x.X + q.Y*y.X + q.Z*z.X, Y: q.X*x.Y + q.Y*y.Y + q.Z*z.Y, Z: q.X*x.Z + q.Y*y.Z + q.Z*z.Z}
		}
		off := in(l.off)
		at := model.Point{X: c.X + off.X, Y: c.Y + off.Y, Z: c.Z + off.Z}
		b.foot, b.z, b.up = round(at, b.foot.r), at.Z, z
		if l.up != (model.Point{}) {
			b.up = unit(in(l.up))
		}
	}
	return b
}

// axesOf gives the directions of a workpiece's own frame in the station, as it lies tilted or
// turned: along its heading, across it, and the way its top points.
func (p *Plant) axesOf(w *part) (x, y, z model.Point) {
	z = unit(p.upOf(w))
	x = p.headingOf(w)
	if g, held := p.holder(w.seg); held && w.fall == nil && w.dir != (model.Point{}) {
		x = p.frames[g].to(w.dir)
	}
	x = model.Point{X: x.X - dot(x, z)*z.X, Y: x.Y - dot(x, z)*z.Y, Z: x.Z - dot(x, z)*z.Z}
	if dot(x, x) < 1e-9 {
		x = cross(model.Point{Y: 1}, z)
	}
	x = unit(x)
	return x, cross(z, x), z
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

// sideReachOf is sideReach, kept for each pair of workpieces upright with the same shapes,
// what they carry and where, at the same heights: a workpiece that queues on a transport
// asks it of the one ahead many times in every step.
func (p *Plant) sideReachOf(a, b *part) float64 {
	if p.tilted(a) || p.tilted(b) || a.fall != nil || b.fall != nil {
		return p.sideReach(a, b)
	}
	key := reachKey{a.id, b.id, shapeOf(a), shapeOf(b), p.world(a).Z - p.world(b).Z}
	if r, ok := p.sideMemo[key]; ok {
		return r
	}
	if len(p.sideMemo) > 4096 {
		clear(p.sideMemo)
	}
	r := p.sideReach(a, b)
	p.sideMemo[key] = r
	return r
}

// reachKey is what sideReach of two workpieces depends on while they stand upright.
type reachKey struct {
	a, b   int
	sa, sb uint64
	dz     float64
}

// shapeOf sums up a workpiece's shape and what it carries where, as a hash.
func shapeOf(w *part) uint64 {
	h := uint64(14695981039346656037)
	mix := func(v uint64) { h = (h ^ v) * 1099511628211 }
	word := func(s string) {
		for i := range len(s) {
			mix(uint64(s[i]))
		}
		mix(0xff)
	}
	flag := func(b bool) {
		if b {
			mix(1)
		} else {
			mix(2)
		}
	}
	word(w.kind)
	flag(w.upsideDown)
	flag(w.side)
	for _, l := range w.loads {
		word(l.kind)
		flag(l.upsideDown)
		for _, v := range []float64{l.off.X, l.off.Y, l.off.Z, l.up.X, l.up.Y, l.up.Z} {
			mix(math.Float64bits(v))
		}
	}
	return h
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
	return p.filling(w.kind, w.marks, w.upsideDown || w.side)
}

// filling is how high above its base what was filled into a body of a kind with these marks
// stands, and how far it reaches from the axis there.
func (p *Plant) filling(kind string, marks map[string]float64, upsideDown bool) (level, reach float64, filled bool) {
	c, ok := p.cavities[kind]
	if !ok || upsideDown {
		return 0, 0, false
	}
	top := p.kindHeight(kind) - 0.5
	for _, m := range p.plan.Scene.Workpieces.Marks {
		amount := marks[m.ID]
		switch {
		case amount <= 0:
		case m.Volume > 0:
			level = math.Max(level, c.fillLevel(amount*m.Volume*1000, top))
		case m.Fill > 0:
			level = math.Max(level, c.floor+math.Min(amount*m.Fill, top-c.floor))
		}
	}
	if level <= c.floor {
		return 0, 0, false
	}
	return level, c.wall.widest(level, level), true
}

// overflow keeps what a mark that fills a workpiece by volume says it holds to what fits
// below its rim: the rest overflows (K24).
func (p *Plant) overflow(w *part, mark string) {
	c, ok := p.cavities[w.kind]
	for _, m := range p.plan.Scene.Workpieces.Marks {
		if m.ID == mark && m.Volume > 0 && ok {
			w.marks[mark] = math.Min(w.marks[mark], c.holds(p.kindHeight(w.kind)-0.5)/(m.Volume*1000))
		}
	}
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
	if w.side && ok {
		// Lying on its side, it is round across its axis.
		r := p.radiusOf(w.kind)
		d := math.Abs((x-f.x)*-f.uy + (y-f.y)*f.ux)
		top = r + math.Sqrt(math.Max(0, r*r-d*d))
	}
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
	h := p.ownHeight(w)
	for _, l := range w.loads {
		h = math.Max(h, l.off.Z+p.kindHeight(l.kind))
	}
	return h
}

// ownHeight is how high a workpiece itself is, as it lies: as high as it is across, on its
// side.
func (p *Plant) ownHeight(w *part) float64 {
	if w.side {
		return 2 * p.radiusOf(w.kind)
	}
	return p.kindHeight(w.kind)
}

func (p *Plant) kindHeight(kind string) float64 {
	if h := p.kinds[kind].Height; h > 0 {
		return h
	}
	return p.height
}
