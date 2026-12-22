package sim

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/toblu96/taktwin/internal/model"
)

// Two things touch at a gap of zero. These keep rounding errors from counting as contact.
const (
	touching     = 1e-6 // mm
	deeper       = 1e-9 // mm
	contactSteps = 7    // halvings of one step of the simulation, to find where contact is
	shoveStep    = 0.25 // mm
	shoveLimit   = 30.0 // mm, more than a blade's tip can reach into a workpiece
	stackRest    = 0.01 // mm from the end of a stack or a pusher's path that counts as there
	stackReach   = 8.0  // mm from a pusher's path to the surface it leaves a workpiece on
	pushTake     = 5.0  // mm a pusher without a stack may have come out and still take a workpiece along
	placeRoom    = 0.5  // mm that must be left around a workpiece put on a transport
)

// box is a box in station coordinates, as a corner and the three edges from it.
type box struct {
	o, u, v, w model.Point
}

func solidBox(s *model.SolidPlan, states []float64) box {
	return chainBox(&s.Chain, s.Min, s.Max, states)
}

// chainBox is the box from min to max in the frame at the end of a chain, in the station.
func chainBox(chain *model.Chain, min, max model.Point, states []float64) box {
	o := chain.Apply(min, states)
	edge := func(p model.Point) model.Point {
		q := chain.Apply(p, states)
		return model.Point{X: q.X - o.X, Y: q.Y - o.Y, Z: q.Z - o.Z}
	}
	return box{o,
		edge(model.Point{X: max.X, Y: min.Y, Z: min.Z}),
		edge(model.Point{X: min.X, Y: max.Y, Z: min.Z}),
		edge(model.Point{X: min.X, Y: min.Y, Z: max.Z})}
}

// has tells whether a point is inside the box.
func (b box) has(c model.Point) bool {
	d := model.Point{X: c.X - b.o.X, Y: c.Y - b.o.Y, Z: c.Z - b.o.Z}
	for _, e := range []model.Point{b.u, b.v, b.w} {
		n := e.X*e.X + e.Y*e.Y + e.Z*e.Z
		if t := (d.X*e.X + d.Y*e.Y + d.Z*e.Z) / n; n == 0 || t < 0 || t > 1 {
			return false
		}
	}
	return true
}

func obstacleBox(o *model.ObstaclePlan) box { return box{o.Origin, o.U, o.V, o.W} }

func (b box) center() model.Point {
	return model.Point{
		X: b.o.X + (b.u.X+b.v.X+b.w.X)/2,
		Y: b.o.Y + (b.u.Y+b.v.Y+b.w.Y)/2,
		Z: b.o.Z + (b.u.Z+b.v.Z+b.w.Z)/2,
	}
}

// away is the level direction out of the upright face of the box that a point lies furthest
// beyond, measured in halves of the box's size, as a long blade pushes straight out of its
// face whichever part of it meets a workpiece. It is zero for a point at the middle.
func (b box) away(c model.Point) model.Point {
	m := b.center()
	best, out := 0.0, model.Point{}
	for _, e := range []model.Point{b.u, b.v, b.w} {
		n := e.X*e.X + e.Y*e.Y + e.Z*e.Z
		if n < 1e-12 || math.Abs(e.Z) > 0.7*math.Sqrt(n) {
			continue // too small, or not upright
		}
		t := 2 * ((c.X-m.X)*e.X + (c.Y-m.Y)*e.Y + (c.Z-m.Z)*e.Z) / n
		if math.Abs(t) > best {
			sign := math.Copysign(1, t)
			best, out = math.Abs(t), level(model.Point{X: sign * e.X, Y: sign * e.Y})
		}
	}
	return out
}

// bounds returns the corners of the axis-aligned box around it.
func (b box) bounds() (lo, hi model.Point) {
	lo = model.Point{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	hi = model.Point{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}
	for i := range 8 {
		q := b.o
		for bit, e := range []model.Point{b.u, b.v, b.w} {
			if i>>bit&1 == 1 {
				q = model.Point{X: q.X + e.X, Y: q.Y + e.Y, Z: q.Z + e.Z}
			}
		}
		lo = model.Point{X: min(lo.X, q.X), Y: min(lo.Y, q.Y), Z: min(lo.Z, q.Z)}
		hi = model.Point{X: max(hi.X, q.X), Y: max(hi.Y, q.Y), Z: max(hi.Z, q.Z)}
	}
	return lo, hi
}

func dot(a, b model.Point) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func cross(a, b model.Point) model.Point {
	return model.Point{X: a.Y*b.Z - a.Z*b.Y, Y: a.Z*b.X - a.X*b.Z, Z: a.X*b.Y - a.Y*b.X}
}

// boxGap returns how far apart two boxes are along the axis that separates them best, by
// the separating axis theorem. It is negative while they overlap.
func boxGap(a, b box) float64 {
	d := model.Point{}
	ca, cb := a.center(), b.center()
	d = model.Point{X: cb.X - ca.X, Y: cb.Y - ca.Y, Z: cb.Z - ca.Z}
	ea, eb := [3]model.Point{a.u, a.v, a.w}, [3]model.Point{b.u, b.v, b.w}
	gap := math.Inf(-1)
	along := func(axis model.Point) {
		n := math.Sqrt(dot(axis, axis))
		if n < 1e-9 {
			return // parallel edges give no new axis
		}
		reach := 0.0
		for i := range 3 {
			reach += (math.Abs(dot(ea[i], axis)) + math.Abs(dot(eb[i], axis))) / 2
		}
		gap = max(gap, (math.Abs(dot(d, axis))-reach)/n)
	}
	for i := range 3 {
		along(ea[i])
		along(eb[i])
		for j := range 3 {
			along(cross(ea[i], eb[j]))
		}
	}
	return gap
}

// partGap returns how far an upright body is from a box: sideways where the body reaches
// furthest at the box's heights, or above or below it. It is negative while they overlap.
func (p *Plant) partGap(b box, body body) float64 {
	c, height := model.Point{X: body.foot.x, Y: body.foot.y, Z: body.z}, body.height
	upright := func(e model.Point) bool { return math.Abs(e.X)+math.Abs(e.Y) < 1e-6 }
	var u, v, w model.Point
	switch {
	case body.foot.round() && body.tilted && body.up != (model.Point{}):
		// A round one that is tilted or turned over, measured upright in its own frame, where
		// the box leans instead: so it reaches only as far as its true shape does, also from a
		// box that stands upright, such as the head of the gripper that turns it.
		return p.partGap(b.in(body), body.upright())
	case upright(b.w):
		u, v, w = b.u, b.v, b.w
	case upright(b.v):
		u, v, w = b.u, b.w, b.v
	case upright(b.u):
		u, v, w = b.v, b.w, b.u
	case body.foot.round() && !body.tilted:
		return tiltedGap(b, body)
	default:
		// A tilted box, such as a slide, and a workpiece that is not round: the box around the
		// workpiece is close enough.
		r := body.across(c.Z, c.Z+height).extent()
		return boxGap(b, box{
			model.Point{X: c.X - r, Y: c.Y - r, Z: c.Z},
			model.Point{X: 2 * r}, model.Point{Y: 2 * r}, model.Point{Z: height},
		})
	}
	low, high := math.Min(b.o.Z, b.o.Z+w.Z), math.Max(b.o.Z, b.o.Z+w.Z)
	f := body.across(low, high)
	var side float64
	if f.round() {
		// The point of the footprint nearest to the workpiece's axis.
		along := func(e model.Point) (float64, float64) {
			length := math.Hypot(e.X, e.Y)
			t := math.Max(0, math.Min(length, ((c.X-b.o.X)*e.X+(c.Y-b.o.Y)*e.Y)/length))
			return e.X / length * t, e.Y / length * t
		}
		ux, uy := along(u)
		vx, vy := along(v)
		side = math.Hypot(c.X-(b.o.X+ux+vx), c.Y-(b.o.Y+uy+vy)) - f.r
	} else {
		side = f.gapTo(boxFoot(b.o, u, v))
	}
	return math.Max(side, math.Max(low-(c.Z+height), c.Z-high))
}

// tiltedGap returns how far a round body is from a tilted box, such as the rail of a slide,
// by their true shapes: at the heights both reach, the least distance between the body's
// outline at a height and the box's cross-section there. Between two heights where the
// outline changes, that distance changes smoothly, so a ternary search finds its least. Clearly
// apart, it is only how far the boxes around the two are: less than the true distance, which
// is enough where all that matters is whether they touch. It is negative while they overlap.
func tiltedGap(b box, body body) float64 {
	lo, hi := math.Inf(1), math.Inf(-1)
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, q := range b.corners() {
		lo, hi = math.Min(lo, q.Z), math.Max(hi, q.Z)
		minX, maxX, minY, maxY = math.Min(minX, q.X), math.Max(maxX, q.X), math.Min(minY, q.Y), math.Max(maxY, q.Y)
	}
	top := body.z + body.height
	r := body.across(body.z, top).r
	c := model.Point{X: body.foot.x, Y: body.foot.y}
	apart := math.Max(lo-top, body.z-hi)
	if far := math.Max(apart, math.Max(math.Max(minX-c.X-r, c.X-r-maxX), math.Max(minY-c.Y-r, c.Y-r-maxY))); far > 5 {
		return far
	}
	from, to := math.Max(lo, body.z), math.Min(hi, top)
	if from > to {
		return apart
	}
	at := func(z float64) float64 {
		return sliceGap(b, z, c) - body.across(z, z).r
	}
	// The heights where the outline changes, which split the search.
	cuts := []float64{from, to}
	for _, q := range body.shape {
		if z := body.z + q[1]; z > from && z < to {
			cuts = append(cuts, z)
		}
	}
	slices.Sort(cuts)
	best := math.Inf(1)
	for k := 1; k < len(cuts); k++ {
		a, d := cuts[k-1], cuts[k]
		best = math.Min(best, math.Min(at(a), at(d)))
		for range 16 {
			m1, m2 := a+(d-a)/3, d-(d-a)/3
			f1, f2 := at(m1), at(m2)
			best = math.Min(best, math.Min(f1, f2))
			if f1 < f2 {
				d = m2
			} else {
				a = m1
			}
		}
	}
	return math.Max(best, apart)
}

// in turns the box into the frame of a tilted body, in which the body stands upright with its
// base at the origin.
func (b box) in(body body) box {
	z := body.up
	x := cross(model.Point{Y: 1}, z)
	if dot(x, x) < 1e-6 {
		x = cross(model.Point{X: 1}, z)
	}
	x = unit(x)
	y := cross(z, x)
	to := func(q model.Point) model.Point { return model.Point{X: dot(q, x), Y: dot(q, y), Z: dot(q, z)} }
	base := model.Point{X: b.o.X - body.foot.x, Y: b.o.Y - body.foot.y, Z: b.o.Z - body.z}
	return box{to(base), to(b.u), to(b.v), to(b.w)}
}

// upright is a tilted body as it stands in its own frame: upright, its base at the origin.
func (b body) upright() body {
	b.foot.x, b.foot.y, b.z, b.tilted, b.up = 0, 0, 0, false, model.Point{}
	return b
}

// corners are the eight corners of the box.
func (b box) corners() [8]model.Point {
	var out [8]model.Point
	for k := range 8 {
		q := b.o
		for i, e := range [3]model.Point{b.u, b.v, b.w} {
			if k>>i&1 == 1 {
				q = model.Point{X: q.X + e.X, Y: q.Y + e.Y, Z: q.Z + e.Z}
			}
		}
		out[k] = q
	}
	return out
}

// sliceGap returns how far a point is from the cross-section of a box at a height, level, and
// below zero how far inside it.
func sliceGap(b box, z float64, c model.Point) float64 {
	corners := b.corners()
	var points []model.Point
	for k := range 8 {
		for i := range 3 {
			if k>>i&1 == 1 {
				continue // each edge once, from the corner without that axis
			}
			p, q := corners[k], corners[k|1<<i]
			switch {
			case p.Z == q.Z && p.Z == z:
				points = append(points, p, q)
			case (p.Z-z)*(q.Z-z) <= 0 && p.Z != q.Z:
				t := (z - p.Z) / (q.Z - p.Z)
				points = append(points, model.Point{X: p.X + t*(q.X-p.X), Y: p.Y + t*(q.Y-p.Y)})
			}
		}
	}
	if len(points) == 0 {
		return math.Inf(1)
	}
	// The points lie round the edge of a convex polygon: in order by their angle about its middle.
	var mx, my float64
	for _, q := range points {
		mx, my = mx+q.X, my+q.Y
	}
	mx, my = mx/float64(len(points)), my/float64(len(points))
	slices.SortFunc(points, func(a, b model.Point) int {
		return cmp.Compare(math.Atan2(a.Y-my, a.X-mx), math.Atan2(b.Y-my, b.X-mx))
	})
	// Only a cross-section with an area has an inside: at a corner or along an edge it has none.
	nearest, inside, area := math.Inf(1), true, 0.0
	a := points[len(points)-1]
	for _, q := range points {
		dx, dy := q.X-a.X, q.Y-a.Y
		area += a.X*q.Y - q.X*a.Y
		t := 0.0
		if n := dx*dx + dy*dy; n > 0 {
			t = math.Max(0, math.Min(1, ((c.X-a.X)*dx+(c.Y-a.Y)*dy)/n))
		}
		nearest = math.Min(nearest, math.Hypot(c.X-(a.X+t*dx), c.Y-(a.Y+t*dy)))
		inside = inside && dx*(c.Y-a.Y)-dy*(c.X-a.X) >= 0
		a = q
	}
	if inside && math.Abs(area) > 1e-9 {
		return -nearest
	}
	return nearest
}

// gap returns how far an upright body is from a solid.
func (p *Plant) gap(s *model.SolidPlan, b body) float64 {
	if len(s.Outline) == 0 {
		return p.partGap(solidBox(s, p.v), b)
	}
	low := s.Chain.Apply(model.Point{Z: s.Min.Z}, p.v).Z
	high := s.Chain.Apply(model.Point{Z: s.Max.Z}, p.v).Z
	return math.Max(p.outlineGap(s, b.across(low, high)), math.Max(low-(b.z+b.height), b.z-high))
}

// gapOf returns how far a workpiece is from a solid: the nearest of its bodies.
func (p *Plant) gapOf(s *model.SolidPlan, w *part) float64 {
	gap, c := math.Inf(1), p.world(w)
	for k := range len(w.loads) + 1 {
		gap = math.Min(gap, p.gap(s, p.body(w, c, k)))
	}
	return gap
}

// boxGapOf returns how far a workpiece is from a box: the nearest of its bodies.
func (p *Plant) boxGapOf(b box, w *part) float64 {
	gap, c := math.Inf(1), p.world(w)
	for k := range len(w.loads) + 1 {
		gap = math.Min(gap, p.partGap(b, p.body(w, c, k)))
	}
	return gap
}

// nearOutline returns how far a point is from a solid's outline, below zero inside it, and
// the way to the outline's nearest point from it.
func (p *Plant) nearOutline(s *model.SolidPlan, c model.Point) (float64, model.Point) {
	inside, nearest := false, math.Inf(1)
	var to model.Point
	a := s.Chain.Apply(s.Outline[len(s.Outline)-1], p.v)
	for _, q := range s.Outline {
		b := s.Chain.Apply(q, p.v)
		dx, dy := b.X-a.X, b.Y-a.Y
		t := math.Max(0, math.Min(1, ((c.X-a.X)*dx+(c.Y-a.Y)*dy)/(dx*dx+dy*dy)))
		if d := math.Hypot(c.X-(a.X+t*dx), c.Y-(a.Y+t*dy)); d < nearest {
			nearest, to = d, model.Point{X: a.X + t*dx - c.X, Y: a.Y + t*dy - c.Y}
		}
		if (a.Y > c.Y) != (b.Y > c.Y) && c.X < a.X+(c.Y-a.Y)/dy*dx {
			inside = !inside
		}
		a = b
	}
	if inside {
		nearest = -nearest
	}
	return nearest, to
}

// outlineGap returns how far a workpiece with the footprint f is from a solid's outline. It is
// negative while they overlap. A rectangle reaches towards the outline's nearest point as far
// as it reaches in that direction.
func (p *Plant) outlineGap(s *model.SolidPlan, f foot) float64 {
	nearest, to := p.nearOutline(s, model.Point{X: f.x, Y: f.y})
	if f.round() {
		return nearest - f.r
	}
	if n := math.Hypot(to.X, to.Y); n > 1e-9 {
		return nearest - f.support(to.X/n, to.Y/n)
	}
	return nearest - f.narrow()
}

// awayFrom returns the level direction that takes a point out of a solid fastest: away from
// the nearest point of its outline, where it has one, or else out of the nearest face of its
// box. It is zero where there is none, as straight above a box.
func (p *Plant) awayFrom(s *model.SolidPlan, c model.Point) model.Point {
	if len(s.Outline) == 0 {
		return solidBox(s, p.v).away(c)
	}
	nearest, to := p.nearOutline(s, c)
	if nearest < 0 {
		return level(to)
	}
	return level(model.Point{X: -to.X, Y: -to.Y})
}

// skin is how much of a fixed part may be touched before it counts. It keeps a surface
// modelled a hair too high, such as a shallow recess, from stopping a workpiece set on it.
const skin = 0.25 // mm

// contact is what stopped a move: which solid or carried workpiece met what. Unused
// fields are -1.
type contact struct {
	solid    int // a solid that moved
	part     int // the workpiece it met
	other    int // another solid it met
	obstacle int // a fixed part it met
	carried  int // a workpiece that was carried along
	cup      int // an empty suction cup that came down onto the workpiece
}

func met() contact {
	return contact{solid: -1, part: -1, other: -1, obstacle: -1, carried: -1, cup: -1}
}

// pairs calls visit with the gap of everything a cylinder moves and what that can meet, until
// visit returns true. It always goes through them in the same order.
//
// Most of what it pairs is far apart. Where a cheap bound says so, it gives that bound in
// place of the gap: it is never more than the gap, and above far, so it says just as well that
// they do not touch, at a fraction of the cost. A station with many workpieces would otherwise
// spend most of each step measuring the shapes of workpieces nowhere near what moves.
func (p *Plant) pairs(m *moved, visit func(float64, contact) bool) {
	if len(m.solids) > 0 || len(m.grippers) > 0 {
		for t := range p.plan.Solids {
			p.placeSolid(t)
		}
	}
	p.spans = p.spans[:0]
	for i := range p.parts {
		p.spans = append(p.spans, p.spanOf(&p.parts[i]))
	}
	for _, s := range m.solids {
		solid := &p.plan.Solids[s]
		b := solidBox(solid, p.v)
		lo, hi := p.solidAt[s][0], p.solidAt[s][1]
		for i := range p.parts {
			w := &p.parts[i]
			if p.pushed(m, w) {
				continue
			}
			c := met()
			c.solid, c.part = s, i
			gap := p.spans[i].gapTo(lo, hi)
			if gap <= far {
				gap = p.gapOf(solid, w)
			}
			if visit(gap, c) {
				return
			}
		}
		for _, o := range p.near[s] {
			c := met()
			c.solid, c.obstacle = s, o
			if visit(boxGap(b, obstacleBox(&p.plan.Obstacles[o]))+skin, c) {
				return
			}
		}
		for t := range p.plan.Solids {
			if other := &p.plan.Solids[t]; other.Carrier != solid.Carrier {
				c := met()
				c.solid, c.other = s, t
				gap := apart(lo, hi, p.solidAt[t])
				if gap <= far {
					gap = boxGap(b, solidBox(other, p.v))
				}
				if visit(gap, c) {
					return
				}
			}
		}
	}
	for _, k := range m.pushers {
		for i := range p.parts {
			w := &p.parts[i]
			push := &p.plan.Pushers[k]
			if w.seg != push.To || w.fall != nil {
				continue
			}
			// Where the cylinder is about to take it.
			ahead := *w
			ahead.s = math.Max(w.s, p.v[push.Position]*p.segments[push.To].Length)
			for j := range p.parts {
				if j != i {
					c := met()
					c.carried, c.part = i, j
					gap := p.spans[i].moved(p.world(&ahead)).gapToSpan(p.spans[j])
					if gap <= far {
						gap = p.partsGap(&ahead, &p.parts[j])
					}
					if visit(gap, c) {
						return
					}
				}
			}
		}
	}
	for _, g := range m.grippers {
		if p.plan.Grippers[g].Cup > 0 {
			// The lip of the cup meets what it comes down onto. It goes through every workpiece,
			// held or not, so that the gaps keep their order from one position to the next.
			tip, r := p.tips[g], p.plan.Grippers[g].Cup/2
			for i := range p.parts {
				c := met()
				c.cup, c.part = g, i
				// Not over the workpiece at all, its lip cannot meet it.
				gap := math.Inf(1)
				if sp := p.spans[i]; max(math.Abs(tip.X-sp.c.X), math.Abs(tip.Y-sp.c.Y)) <= sp.r+r {
					gap = p.cupGap(g, i)
				}
				if visit(gap, c) {
					return
				}
			}
		}
		for i := range p.parts {
			w := &p.parts[i]
			if w.seg != p.plan.Grippers[g].Segment || w.fall != nil {
				continue
			}
			for j := range p.parts {
				if j != i {
					c := met()
					c.carried, c.part = i, j
					gap := p.spans[i].gapToSpan(p.spans[j])
					if gap <= far {
						gap = p.partsGap(w, &p.parts[j])
					}
					if visit(gap, c) {
						return
					}
				}
			}
			for _, o := range p.nearTip[g] {
				c := met()
				c.carried, c.obstacle = i, o
				if visit(p.boxGapOf(obstacleBox(&p.plan.Obstacles[o]), w)+skin, c) {
					return
				}
			}
			for t := range p.plan.Solids {
				if !slices.Contains(m.solids, t) && !p.jawOf(g, t) {
					c := met()
					c.carried, c.other = i, t
					lo, hi := p.solidAt[t][0], p.solidAt[t][1]
					gap := p.spans[i].gapTo(lo, hi)
					if gap <= far {
						gap = p.gapOf(&p.plan.Solids[t], w)
					}
					if visit(gap, c) {
						return
					}
				}
			}
		}
	}
}

// pushed tells whether a cylinder has a workpiece in front of its pusher, which it takes
// along instead of running into.
func (p *Plant) pushed(m *moved, w *part) bool {
	for _, k := range m.pushers {
		push := &p.plan.Pushers[k]
		if w.seg == push.To || (push.From >= 0 && w.seg == push.From && w.s >= p.segments[push.From].Length-stackRest) {
			return true
		}
	}
	return false
}

// partsGap returns how far apart two upright workpieces are: the nearest of what each is
// made of, itself and what it carries, so that a carton set down beside another one on a
// pallet only meets the pallet where it stands on it.
func (p *Plant) partsGap(a, b *part) float64 {
	gap, ca, cb := math.Inf(1), p.world(a), p.world(b)
	for i := range len(a.loads) + 1 {
		x := p.body(a, ca, i)
		for j := range len(b.loads) + 1 {
			gap = math.Min(gap, bodyGap(x, p.body(b, cb, j)))
		}
	}
	return gap
}

// bodyGap returns how far apart two bodies are, and below zero how deep they overlap:
// sideways where they reach furthest at the heights they share, by their outlines, or one
// above the other.
func bodyGap(x, y body) float64 {
	lo, hi := math.Max(x.z, y.z), math.Min(x.z+x.height, y.z+y.height)
	side := x.across(lo, hi).gapTo(y.across(lo, hi))
	if x.foot.round() && y.foot.round() {
		side = math.Hypot(x.foot.x-y.foot.x, x.foot.y-y.foot.y) - together(x, y, lo, hi)
	}
	return math.Max(side, math.Max(y.z-(x.z+x.height), x.z-(y.z+y.height)))
}

// pressed compares the gaps with those saved in p.before, and returns the first that went
// further below zero.
func (p *Plant) pressed(m *moved) (contact, bool) {
	k := 0
	var hit contact
	found := false
	p.pairs(m, func(gap float64, c contact) bool {
		was := p.before[k]
		k++
		if gap < -touching && gap < was-deeper {
			hit, found = c, true
		}
		return found
	})
	return hit, found
}

// report notes a collision.
// note tells the top bar of something that went wrong in this step, once each.
func (p *Plant) note(text string) {
	if !slices.Contains(p.hit, text) {
		p.hit = append(p.hit, text)
	}
	if !slices.Contains(p.everHit, text) {
		p.everHit = append(p.everHit, text)
	}
}

func (p *Plant) report(c contact) {
	who := "A carried workpiece"
	switch {
	case c.solid >= 0:
		who = p.plan.Solids[c.solid].Label
	case c.cup >= 0:
		who = "A suction cup"
	}
	what := "another workpiece"
	switch {
	case c.obstacle >= 0:
		what = p.plan.Obstacles[c.obstacle].Name
	case c.other >= 0:
		what = p.plan.Solids[c.other].Label
	case c.solid >= 0 || c.cup >= 0:
		what = "a workpiece"
	}
	text := sentence(who) + " hits " + midSentence(what)
	p.note(text)
	if c.obstacle >= 0 && !slices.ContainsFunc(p.struck, func(s struck) bool { return s.text == text }) {
		roots := []string{p.plan.Obstacles[c.obstacle].Root}
		if c.solid >= 0 {
			roots = append([]string{p.plan.Solids[c.solid].Root}, roots...)
		}
		p.struck = append(p.struck, struck{text, roots})
	}
}

// sentence starts a label as a sentence, such as "the dial" as "The dial".
func sentence(label string) string {
	r, size := utf8.DecodeRuneInString(label)
	return string(unicode.ToUpper(r)) + label[size:]
}

// midSentence puts a label that starts with an article after a verb, such as "The index
// bolt" as "the index bolt". Any other, such as a module's name, stays as it is.
func midSentence(label string) string {
	for _, article := range []string{"The ", "A ", "An "} {
		if strings.HasPrefix(label, article) {
			return strings.ToLower(article) + label[len(article):]
		}
	}
	return label
}

// struck is a fixed part something ran into, and the top-level modules of both.
type struck struct {
	text  string
	roots []string
}

// placeSolid works out the box round a solid's hull in the station, unless none of the
// states it depends on changed since.
func (p *Plant) placeSolid(t int) {
	by, was := p.solidBy[t], p.solidWas[t]
	if was != nil {
		same := true
		for i, k := range by {
			same = same && p.v[k] == was[i]
		}
		if same {
			return
		}
	}
	lo, hi := chainBox(&p.plan.Solids[t].Chain, p.hulls[t][0], p.hulls[t][1], p.v).bounds()
	p.solidAt[t] = [2]model.Point{lo, hi}
	if was == nil {
		was = make([]float64, len(by))
	}
	for i, k := range by {
		was[i] = p.v[k]
	}
	p.solidWas[t] = was
}

// far is how far apart two things must be by a cheap bound before pairs takes the bound for
// their gap instead of measuring it. Nothing moves that far in one step.
const far = 20.0 // mm

// span is a box round everything a workpiece is made of, itself and what it carries, however
// it lies: its middle, and how far it reaches from there along each axis at most.
type span struct {
	c model.Point
	r float64
}

// spanOf returns the span of a workpiece: as far round its middle as it reaches over the floor
// and as it is high, each way, so that it also holds one lying on its side, tilted or upside
// down.
func (p *Plant) spanOf(w *part) span {
	return span{p.world(w), p.reachOf(w) + p.heightOf(w)}
}

// moved returns the span with its middle at c.
func (s span) moved(c model.Point) span { return span{c, s.r} }

// gapTo returns how far the span is from the axis-aligned box from lo to hi along the axis
// that parts them best. No shape inside the span is nearer to one inside the box.
func (s span) gapTo(lo, hi model.Point) float64 {
	return max(lo.X-(s.c.X+s.r), (s.c.X-s.r)-hi.X,
		lo.Y-(s.c.Y+s.r), (s.c.Y-s.r)-hi.Y,
		lo.Z-(s.c.Z+s.r), (s.c.Z-s.r)-hi.Z)
}

// gapToSpan does the same for two spans.
func (s span) gapToSpan(o span) float64 {
	return max(math.Abs(s.c.X-o.c.X), math.Abs(s.c.Y-o.c.Y), math.Abs(s.c.Z-o.c.Z)) - s.r - o.r
}

// apart returns how far the axis-aligned box from lo to hi is from another one, along the axis
// that parts them best.
func apart(lo, hi model.Point, b [2]model.Point) float64 {
	blo, bhi := b[0], b[1]
	return max(blo.X-hi.X, lo.X-bhi.X, blo.Y-hi.Y, lo.Y-bhi.Y, blo.Z-hi.Z, lo.Z-bhi.Z)
}
