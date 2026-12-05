package sim

import (
	"math"
	"slices"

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
	o := s.Chain.Apply(s.Min, states)
	edge := func(p model.Point) model.Point {
		q := s.Chain.Apply(p, states)
		return model.Point{X: q.X - o.X, Y: q.Y - o.Y, Z: q.Z - o.Z}
	}
	return box{o,
		edge(model.Point{X: s.Max.X, Y: s.Min.Y, Z: s.Min.Z}),
		edge(model.Point{X: s.Min.X, Y: s.Max.Y, Z: s.Min.Z}),
		edge(model.Point{X: s.Min.X, Y: s.Min.Y, Z: s.Max.Z})}
}

func obstacleBox(o *model.ObstaclePlan) box { return box{o.Origin, o.U, o.V, o.W} }

func (b box) center() model.Point {
	return model.Point{
		X: b.o.X + (b.u.X+b.v.X+b.w.X)/2,
		Y: b.o.Y + (b.u.Y+b.v.Y+b.w.Y)/2,
		Z: b.o.Z + (b.u.Z+b.v.Z+b.w.Z)/2,
	}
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

// partGap returns how far an upright workpiece with the footprint f and its base at height z
// is from a box. It is negative while they overlap.
func (p *Plant) partGap(b box, f foot, z, height float64) float64 {
	c := model.Point{X: f.x, Y: f.y, Z: z}
	upright := func(e model.Point) bool { return math.Abs(e.X)+math.Abs(e.Y) < 1e-6 }
	var u, v, w model.Point
	switch {
	case upright(b.w):
		u, v, w = b.u, b.v, b.w
	case upright(b.v):
		u, v, w = b.u, b.w, b.v
	case upright(b.u):
		u, v, w = b.v, b.w, b.u
	default:
		// A tilted box, such as a slide: the box around the workpiece is close enough.
		r := f.extent()
		return boxGap(b, box{
			model.Point{X: c.X - r, Y: c.Y - r, Z: c.Z},
			model.Point{X: 2 * r}, model.Point{Y: 2 * r}, model.Point{Z: height},
		})
	}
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
	low, high := math.Min(b.o.Z, b.o.Z+w.Z), math.Max(b.o.Z, b.o.Z+w.Z)
	return math.Max(side, math.Max(low-(c.Z+height), c.Z-high))
}

// gap returns how far an upright workpiece with the footprint f and its base at height z is
// from a solid.
func (p *Plant) gap(s *model.SolidPlan, f foot, z, height float64) float64 {
	if len(s.Outline) == 0 {
		return p.partGap(solidBox(s, p.v), f, z, height)
	}
	low := s.Chain.Apply(model.Point{Z: s.Min.Z}, p.v).Z
	high := s.Chain.Apply(model.Point{Z: s.Max.Z}, p.v).Z
	return math.Max(p.outlineGap(s, f), math.Max(low-(z+height), z-high))
}

// gapOf returns how far a workpiece is from a solid.
func (p *Plant) gapOf(s *model.SolidPlan, w *part) float64 {
	return p.gap(s, p.footOf(w), p.world(w).Z, p.heightOf(w))
}

// outlineGap returns how far a workpiece with the footprint f is from a solid's outline. It is
// negative while they overlap. A rectangle reaches towards the outline's nearest point as far
// as it reaches in that direction.
func (p *Plant) outlineGap(s *model.SolidPlan, f foot) float64 {
	c := model.Point{X: f.x, Y: f.y}
	inside, nearest := false, math.Inf(1)
	var nx, ny float64
	a := s.Chain.Apply(s.Outline[len(s.Outline)-1], p.v)
	for _, q := range s.Outline {
		b := s.Chain.Apply(q, p.v)
		dx, dy := b.X-a.X, b.Y-a.Y
		t := math.Max(0, math.Min(1, ((c.X-a.X)*dx+(c.Y-a.Y)*dy)/(dx*dx+dy*dy)))
		if d := math.Hypot(c.X-(a.X+t*dx), c.Y-(a.Y+t*dy)); d < nearest {
			nearest, nx, ny = d, a.X+t*dx-c.X, a.Y+t*dy-c.Y
		}
		if (a.Y > c.Y) != (b.Y > c.Y) && c.X < a.X+(c.Y-a.Y)/dy*dx {
			inside = !inside
		}
		a = b
	}
	if inside {
		nearest = -nearest
	}
	if f.round() {
		return nearest - f.r
	}
	if n := math.Hypot(nx, ny); n > 1e-9 {
		return nearest - f.support(nx/n, ny/n)
	}
	return nearest - f.narrow()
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
func (p *Plant) pairs(m *moved, visit func(float64, contact) bool) {
	for _, s := range m.solids {
		solid := &p.plan.Solids[s]
		b := solidBox(solid, p.v)
		for i := range p.parts {
			w := &p.parts[i]
			if p.pushed(m, w) {
				continue
			}
			c := met()
			c.solid, c.part = s, i
			if visit(p.gapOf(solid, w), c) {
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
			if other := &p.plan.Solids[t]; other.Root != solid.Root {
				c := met()
				c.solid, c.other = s, t
				if visit(boxGap(b, solidBox(other, p.v)), c) {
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
					if visit(p.partsGap(&ahead, &p.parts[j]), c) {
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
			for i := range p.parts {
				c := met()
				c.cup, c.part = g, i
				if visit(p.cupGap(g, i), c) {
					return
				}
			}
		}
		for i := range p.parts {
			w := &p.parts[i]
			if w.seg != p.plan.Grippers[g].Segment || w.fall != nil {
				continue
			}
			f, z, height := p.footOf(w), p.world(w).Z, p.heightOf(w)
			for j := range p.parts {
				if j != i {
					c := met()
					c.carried, c.part = i, j
					if visit(p.partsGap(w, &p.parts[j]), c) {
						return
					}
				}
			}
			for _, o := range p.nearTip[g] {
				c := met()
				c.carried, c.obstacle = i, o
				if visit(p.partGap(obstacleBox(&p.plan.Obstacles[o]), f, z, height)+skin, c) {
					return
				}
			}
			for t := range p.plan.Solids {
				if !slices.Contains(m.solids, t) {
					c := met()
					c.carried, c.other = i, t
					if visit(p.gap(&p.plan.Solids[t], f, z, height), c) {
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
	gap := math.Inf(1)
	for _, x := range p.bodies(a) {
		for _, y := range p.bodies(b) {
			side := x.foot.gapTo(y.foot)
			gap = math.Min(gap, math.Max(side, math.Max(y.z-(x.z+x.height), x.z-(y.z+y.height))))
		}
	}
	return gap
}

// body is an upright block of a workpiece: its footprint, the height of its base and how high
// it is.
type body struct {
	foot      foot
	z, height float64
}

// bodies are what a workpiece is made of: itself, and each load it carries.
func (p *Plant) bodies(w *part) []body {
	c := p.world(w)
	out := []body{{p.footOf(w), c.Z, p.kindHeight(w.kind)}}
	for _, l := range w.loads {
		out = append(out, body{p.loadFoot(w, l), c.Z + l.off.Z, p.kindHeight(l.kind)})
	}
	return out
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
	text := who + " hits " + what
	if !slices.Contains(p.hit, text) {
		p.hit = append(p.hit, text)
	}
	if !slices.Contains(p.everHit, text) {
		p.everHit = append(p.everHit, text)
	}
	if c.obstacle >= 0 && !slices.ContainsFunc(p.struck, func(s struck) bool { return s.text == text }) {
		roots := []string{p.plan.Obstacles[c.obstacle].Root}
		if c.solid >= 0 {
			roots = append([]string{p.plan.Solids[c.solid].Root}, roots...)
		}
		p.struck = append(p.struck, struck{text, roots})
	}
}

// struck is a fixed part something ran into, and the top-level modules of both.
type struck struct {
	text  string
	roots []string
}
