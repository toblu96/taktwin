package sim

import (
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

// Sensors look along rays (ADR 0003, K26–K38). A ray meets what it passes by its real shape:
// a round workpiece by the outline a lathe turns from its profile, inside as well as outside,
// a block as the box it is, what was filled into a workpiece by the level it stands at, and a
// machine part as the box of its solid.

// hit is where a ray meets something: a body of a workpiece, what was filled into one, or a
// solid, t mm along it.
type hit struct {
	t       float64
	part    int // index in parts, or -1 for a solid
	body    int // 0 the workpiece itself, then each load in turn
	filling bool
	solid   int // index in the plan's solids, or -1
}

// rayHits appends to dst everything a ray from o along d meets within reach, nearest first.
// d need not be a unit vector: reach is in mm along it. A solid that holds the ray's origin is
// where the sensor sits and is left out, as with ends also one that holds its end, where the
// receiver of a through-beam sits.
func (p *Plant) rayHits(dst []hit, o, d model.Point, reach float64, ends bool) []hit {
	return p.rayHitsWith(dst, -1, model.Point{}, o, d, reach, ends, false)
}

// rayHitsWith is rayHits, but with only >= 0 meets of the workpieces only that one, with its
// base at at, and with outline it meets each body by its outline, as if its inside were full.
func (p *Plant) rayHitsWith(dst []hit, only int, at model.Point, o, d model.Point, reach float64, ends, outline bool) []hit {
	if dot(d, d) < 1e-12 {
		return dst
	}
	d = unit(d)
	end := model.Point{X: o.X + d.X*reach, Y: o.Y + d.Y*reach, Z: o.Z + d.Z*reach}
	out, from := dst, len(dst)
	// Only the workpieces near the ray can meet it.
	near := p.nearRay[:0]
	if only >= 0 {
		near = append(near, only)
	} else {
		near = p.nearby(near, model.Point{X: math.Min(o.X, end.X) - p.reach - p.tall, Y: math.Min(o.Y, end.Y) - p.reach - p.tall},
			model.Point{X: math.Max(o.X, end.X) + p.reach + p.tall, Y: math.Max(o.Y, end.Y) + p.reach + p.tall})
	}
	p.nearRay = near
	for _, i := range near {
		w := &p.parts[i]
		c := p.world(w)
		if only >= 0 {
			c = at
		}
		for k := range len(w.loads) + 1 {
			b := p.body(w, c, k)
			if outline {
				b.shape = p.outlineOf(b)
			}
			if t, ok := p.rayBody(o, d, reach, b); ok {
				out = append(out, hit{t: t, part: i, body: k, solid: -1})
			}
			if t, ok := p.rayFilling(o, d, reach, b); ok {
				out = append(out, hit{t: t, part: i, body: k, filling: true, solid: -1})
			}
		}
	}
	lo := model.Point{X: min(o.X, end.X), Y: min(o.Y, end.Y), Z: min(o.Z, end.Z)}
	hi := model.Point{X: max(o.X, end.X), Y: max(o.Y, end.Y), Z: max(o.Z, end.Z)}
	for s := range p.plan.Solids {
		var b box
		if len(p.boxes) == len(p.plan.Solids) {
			// One whose box lies apart from the ray's is out of its way.
			if bb := p.bounds[s]; bb[0].X > hi.X || bb[1].X < lo.X || bb[0].Y > hi.Y || bb[1].Y < lo.Y || bb[0].Z > hi.Z || bb[1].Z < lo.Z {
				continue
			}
			b = p.boxes[s]
		} else {
			b = solidBox(&p.plan.Solids[s], p.v)
		}
		if b.has(o) || ends && b.has(end) {
			continue
		}
		if t, ok := rayBox(o, d, reach, b); ok {
			out = append(out, hit{t: t, part: -1, solid: s})
		}
	}
	slices.SortStableFunc(out[from:], func(a, b hit) int {
		switch {
		case a.t < b.t:
			return -1
		case a.t > b.t:
			return 1
		}
		return 0
	})
	return out
}

// kindOf is the kind of the body a ray meets, "" for a solid.
func (p *Plant) kindOf(h hit) string {
	if h.part < 0 {
		return ""
	}
	w := &p.parts[h.part]
	if h.body == 0 {
		return w.kind
	}
	return w.loads[h.body-1].kind
}

// rayBody gives how far along a ray from o along the unit vector d it first meets a body,
// and whether it does within reach. A tilted body counts as the cylinder around it, as its
// outline only holds upright.
func (p *Plant) rayBody(o, d model.Point, reach float64, b body) (float64, bool) {
	f := b.foot
	if !f.round() {
		return rayBox(o, d, reach, footBox(f, b.z, b.height))
	}
	shape := b.shape
	if shape == nil || b.tilted {
		r := f.r
		if b.tilted && shape != nil {
			r = shape.widest(0, b.height)
		}
		shape = profile{{0, 0}, {r, 0}, {r, b.height}, {0, b.height}}
	}
	return rayProfile(o, d, reach, f.x, f.y, b.z, shape)
}

// rayFilling gives how far along a ray it first meets what was filled into a body, and whether
// it does: the filling has the shape of the inside up to its level.
func (p *Plant) rayFilling(o, d model.Point, reach float64, b body) (float64, bool) {
	if b.tilted || !b.foot.round() {
		return 0, false
	}
	level, _, filled := p.filling(b.kind, b.marks, b.upsideDown)
	if !filled {
		return 0, false
	}
	return rayProfile(o, d, reach, b.foot.x, b.foot.y, b.z, p.cavities[b.kind].upTo(level))
}

// outlineOf is the shape of a round body as if its inside were full: its outside, closed
// across at its rim.
func (p *Plant) outlineOf(b body) profile {
	c, ok := p.cavities[b.kind]
	pr := p.shapes[b.kind]
	if !ok || b.tilted {
		return b.shape
	}
	start := len(pr) - len(c.wall)
	out := append(slices.Clone(pr[:start+1]), [2]float64{0, pr[start][1]})
	if b.upsideDown {
		return out.turned(b.height)
	}
	return out
}

// footBox is the box of an upright block with the footprint f, from its base at z up.
func footBox(f foot, z, height float64) box {
	return box{
		o: model.Point{X: f.x - f.a*f.ux + f.b*f.uy, Y: f.y - f.a*f.uy - f.b*f.ux, Z: z},
		u: model.Point{X: 2 * f.a * f.ux, Y: 2 * f.a * f.uy},
		v: model.Point{X: -2 * f.b * f.uy, Y: 2 * f.b * f.ux},
		w: model.Point{Z: height},
	}
}

// upTo is the shape of what fills a cavity up to a level above the base: a disc at the level,
// and the wall below it down to the floor.
func (cv cavity) upTo(level float64) profile {
	out := profile{{0, level}, {cv.wall.widest(level, level), level}}
	for _, q := range cv.wall {
		if q[1] < level {
			out = append(out, q)
		}
	}
	return out
}

// rayBox gives how far along a ray from o along the unit vector d it enters a box, 0 where it
// starts inside, and whether it does within reach.
func rayBox(o, d model.Point, reach float64, b box) (float64, bool) {
	lo, hi := 0.0, reach
	rel := model.Point{X: o.X - b.o.X, Y: o.Y - b.o.Y, Z: o.Z - b.o.Z}
	for _, e := range []model.Point{b.u, b.v, b.w} {
		n := dot(e, e)
		if n < 1e-12 {
			return 0, false
		}
		at, step := dot(rel, e)/n, dot(d, e)/n
		if math.Abs(step) < 1e-15 {
			if at < 0 || at > 1 {
				return 0, false
			}
			continue
		}
		t1, t2 := -at/step, (1-at)/step
		lo, hi = math.Max(lo, math.Min(t1, t2)), math.Min(hi, math.Max(t1, t2))
		if lo > hi {
			return 0, false
		}
	}
	return lo, true
}

// rayProfile gives how far along a ray from o along the unit vector d it first meets the
// surface that a lathe turns from a profile about the upright axis through (cx, cy), with its
// base at z0, and whether it does within reach. Each piece of the profile is a ring, a
// cylinder or a cone, so a ray meets the outside of a cup, its rim, or the floor inside it,
// whichever comes first.
func rayProfile(o, d model.Point, reach, cx, cy, z0 float64, pr profile) (float64, bool) {
	px, py, pz := o.X-cx, o.Y-cy, o.Z-z0
	best, found := math.Inf(1), false
	try := func(t float64, ok bool) {
		if ok && t >= -1e-9 && t <= reach && t < best {
			best, found = math.Max(0, t), true
		}
	}
	for i := 1; i < len(pr); i++ {
		r1, z1, r2, z2 := pr[i-1][0], pr[i-1][1], pr[i][0], pr[i][1]
		if z1 == z2 {
			if math.Abs(d.Z) < 1e-12 {
				continue
			}
			t := (z1 - pz) / d.Z
			rho := math.Hypot(px+t*d.X, py+t*d.Y)
			try(t, rho >= math.Min(r1, r2)-1e-9 && rho <= math.Max(r1, r2)+1e-9)
			continue
		}
		// The radius at a height z is r1 + (z - z1)·k, and the ray is there at pz + t·dz.
		k := (r2 - r1) / (z2 - z1)
		a0, b0 := r1+(pz-z1)*k, k*d.Z
		qa := d.X*d.X + d.Y*d.Y - b0*b0
		qb := 2 * (px*d.X + py*d.Y - a0*b0)
		qc := px*px + py*py - a0*a0
		lo, hi := math.Min(z1, z2), math.Max(z1, z2)
		check := func(t float64) {
			z := pz + t*d.Z
			try(t, z >= lo-1e-9 && z <= hi+1e-9 && a0+b0*t >= -1e-9)
		}
		if math.Abs(qa) < 1e-12 {
			if math.Abs(qb) > 1e-12 {
				check(-qc / qb)
			}
			continue
		}
		disc := qb*qb - 4*qa*qc
		if disc < 0 {
			continue
		}
		s := math.Sqrt(disc)
		check((-qb - s) / (2 * qa))
		check((-qb + s) / (2 * qa))
	}
	return best, found
}
