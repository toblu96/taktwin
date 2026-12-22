package sim

import (
	"math"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// upOf returns the surface normal of a segment, for tilting workpieces on it.
func upOf(s *model.SegmentPlan) model.Point {
	if s.Arc || (s.To.X == s.From.X && s.To.Y == s.From.Y) {
		return model.Point{Z: 1}
	}
	d := model.Point{X: (s.To.X - s.From.X) / s.Length, Y: (s.To.Y - s.From.Y) / s.Length, Z: (s.To.Z - s.From.Z) / s.Length}
	up := model.Point{X: -d.Z * d.X, Y: -d.Z * d.Y, Z: 1 - d.Z*d.Z}
	n := math.Sqrt(up.X*up.X + up.Y*up.Y + up.Z*up.Z)
	return model.Point{X: up.X / n, Y: up.Y / n, Z: up.Z / n}
}

// takeSegments takes over the transports and sensors of a plan. One that rides on a moving
// node gets a copy of its own, which follows the node.
func (p *Plant) takeSegments(plan *model.Plan) {
	p.sensors, p.dists, p.grids = slices.Clone(plan.Sensors), slices.Clone(plan.Distances), slices.Clone(plan.LightGrids)
	p.readers, p.writing = slices.Clone(plan.Readers), make([]bool, len(plan.Readers))
	p.rides, p.rideYaw = p.rides[:0], p.rideYaw[:0]
	for i := range plan.Segments {
		s := &plan.Segments[i]
		if s.Rides != nil {
			own := *s
			s = &own
			p.rides, p.rideYaw = append(p.rides, i), append(p.rideYaw, math.NaN())
		}
		p.segments[i] = segment{SegmentPlan: s, up: upOf(s)}
		p.wide = p.wide || s.Width > 0
	}
	if p.v != nil {
		p.refreshRides()
	}
}

// refreshRides moves the transports and sensors that ride on nodes to where those nodes are now.
func (p *Plant) refreshRides() {
	for i := range p.sensors {
		if s := &p.sensors[i]; s.Rides != nil {
			s.Origin = s.Rides.Apply(s.Local[0], p.v)
			along := s.Rides.Apply(s.Local[1], p.v)
			s.Dir = model.Point{X: along.X - s.Origin.X, Y: along.Y - s.Origin.Y, Z: along.Z - s.Origin.Z}
		}
	}
	for i := range p.dists {
		if d := &p.dists[i]; d.Rides != nil {
			d.Origin = d.Rides.Apply(d.Local[0], p.v)
			along := d.Rides.Apply(d.Local[1], p.v)
			d.Dir = model.Point{X: along.X - d.Origin.X, Y: along.Y - d.Origin.Y, Z: along.Z - d.Origin.Z}
		}
	}
	for i := range p.grids {
		if g := &p.grids[i]; g.Rides != nil {
			g.Origin = g.Rides.Apply(g.Local[0], p.v)
			along, next := g.Rides.Apply(g.Local[1], p.v), g.Rides.Apply(g.Local[2], p.v)
			g.Dir = model.Point{X: along.X - g.Origin.X, Y: along.Y - g.Origin.Y, Z: along.Z - g.Origin.Z}
			g.Pitch = model.Point{X: next.X - g.Origin.X, Y: next.Y - g.Origin.Y, Z: next.Z - g.Origin.Z}
		}
	}
	for i := range p.readers {
		if r := &p.readers[i]; r.Rides != nil {
			r.Origin = r.Rides.Apply(r.Local[0], p.v)
			along := r.Rides.Apply(r.Local[1], p.v)
			r.Dir = model.Point{X: along.X - r.Origin.X, Y: along.Y - r.Origin.Y, Z: along.Z - r.Origin.Z}
		}
	}
	for k, i := range p.rides {
		s := &p.segments[i]
		s.Follow(p.v)
		s.up = upOf(s.SegmentPlan)
		// What lies on it turns with it, as a pallet on a shuttle that takes a bend.
		yaw, ok := yawOf(s.Rides, p.v)
		if !ok {
			continue
		}
		if was := p.rideYaw[k]; !math.IsNaN(was) && yaw != was {
			for j := range p.parts {
				if w := &p.parts[j]; w.seg == i && w.fall == nil {
					w.dir = turned(w.dir, yaw-was)
				}
			}
		}
		p.rideYaw[k] = yaw
	}
}

// yawOf is which way the frame at the end of a chain faces about the vertical, in radians:
// where its x points, or its y less a quarter turn where its x points up or down.
func yawOf(c *model.Chain, v []float64) (float64, bool) {
	o := c.Apply(model.Point{}, v)
	for k, e := range []model.Point{{X: 1}, {Y: 1}} {
		a := c.Apply(e, v)
		if d := level(model.Point{X: a.X - o.X, Y: a.Y - o.Y}); d != (model.Point{}) {
			return math.Atan2(d.Y, d.X) - float64(k)*math.Pi/2, true
		}
	}
	return 0, false
}

// join is the transport that the end of segment i meets now, where one of the two rides on
// a node, or -1, and where on it a workpiece arrives: below 0 where it crosses a gap, as from
// the open end of a belt into the nest of a rotary indexing table on the next stand.
func (p *Plant) join(i int) (int, float64) {
	if len(p.rides) == 0 {
		return -1, 0
	}
	s := &p.segments[i]
	root := func(name string) string {
		name, _, _ = strings.Cut(name, ".")
		name, _, _ = strings.Cut(name, "/")
		return name
	}
	for j := range p.segments {
		o := &p.segments[j]
		if j == i || (s.Rides == nil && o.Rides == nil) || o.Arc || root(o.Name) == root(s.Name) {
			continue
		}
		if dist(s.To, o.From) <= model.LinkTolerance {
			return j, 0
		}
		if s.Open && !s.Arc && o.Length > 0 {
			dir, other := unitOf(s.From, s.To), unitOf(o.From, o.To)
			rel := model.Point{X: o.From.X - s.To.X, Y: o.From.Y - s.To.Y, Z: o.From.Z - s.To.Z}
			ahead := rel.X*dir.X + rel.Y*dir.Y + rel.Z*dir.Z
			side := math.Hypot(math.Hypot(rel.X-dir.X*ahead, rel.Y-dir.Y*ahead), rel.Z-dir.Z*ahead)
			if dir.X*other.X+dir.Y*other.Y+dir.Z*other.Z >= 0.999 && ahead > 0 && ahead <= model.BridgeGap && side <= model.LinkTolerance {
				return j, -ahead
			}
		}
	}
	return -1, 0
}

// keepAcross is where across a transport a workpiece arrives that was that far across the
// one before: in the middle of one without a width.
func (p *Plant) keepAcross(seg int, across float64) float64 {
	if p.segments[seg].Width <= 0 {
		return 0
	}
	return across
}

// unitOf is the direction from a to b.
func unitOf(a, b model.Point) model.Point {
	d := model.Point{X: b.X - a.X, Y: b.Y - a.Y, Z: b.Z - a.Z}
	l := math.Sqrt(d.X*d.X + d.Y*d.Y + d.Z*d.Z)
	if l == 0 {
		return d
	}
	return model.Point{X: d.X / l, Y: d.Y / l, Z: d.Z / l}
}

// updateRuns works out how fast each transport runs, from -1 backwards to 1 forwards: at once
// the way its drive says, or with a ramp getting there over that many seconds (ADR 0003, K3).
// One without a drive always runs, as by gravity.
func (p *Plant) updateRuns(dt float64) {
	for i := range p.segments {
		s := &p.segments[i]
		want := 0.0
		switch {
		case s.Reverse >= 0 && p.v[s.Reverse] >= 0.5:
			want = -1
		case s.Drive < 0 || p.v[s.Drive] >= 0.5:
			want = 1
		}
		p.runs[i] = towards(p.runs[i], want, s.Ramp, dt)
	}
}

// towards moves a speed, from -1 to 1, towards the one wanted: at once without a ramp, or by
// dt/ramp.
func towards(now, want, ramp, dt float64) float64 {
	if ramp <= 0 {
		return want
	}
	if step := dt / ramp; now < want {
		return math.Min(want, now+step)
	} else {
		return math.Max(want, now-step)
	}
}

func (s *segment) speed(p *Plant) float64 {
	if s.Factor >= 0 {
		return s.Speed * p.v[s.Factor]
	}
	return s.Speed
}

// updatePushers takes the lowest workpiece of a stack along with a cylinder, and leaves it
// on what lies below at the end of the stroke. Without anything there, it stays out there,
// or past the open end of the slide it drops, as a tablet pushed off a plate into a cup.
func (p *Plant) updatePushers() {
	for k := range p.plan.Pushers {
		push := &p.plan.Pushers[k]
		to := &p.segments[push.To]
		at := p.v[push.Position] * to.Length
		for i := range p.parts {
			w := &p.parts[i]
			if w.fall != nil {
				continue
			}
			if push.From < 0 && w.seg != push.To && at > 0 && at <= pushTake && p.standsAt(w, to.From) {
				w.seg, w.s, w.across = push.To, 0, 0
			}
			if push.From >= 0 && w.seg == push.From && at > 0 && w.s >= p.segments[push.From].Length-stackRest {
				w.seg, w.s, w.across = push.To, 0, 0
			}
			if w.seg != push.To {
				continue
			}
			w.s = math.Max(w.s, at)
			if w.s >= to.Length-stackRest && to.Next >= 0 {
				// Over the gap onto the next station's belt, which takes it on from there.
				w.seg, w.s, w.across = to.Next, to.NextAt, 0
				continue
			}
			if w.s >= to.Length-stackRest {
				c := p.world(w)
				if at, ok := p.supportAt(c, stackReach, stackReach, push.To); ok {
					w.seg, w.s, w.across = at.seg, at.s, at.across
				} else if seg, s, ok := p.surfaceBelow(c, stackReach, push.To); ok {
					w.seg, w.s, w.across = seg, s, 0
				} else if to.Open {
					// Its middle just past the end, so that it does not land on the slide again.
					d := unitOf(to.From, to.To)
					w.fall = &fall{at: model.Point{X: c.X + d.X, Y: c.Y + d.Y, Z: c.Z}}
				}
			}
		}
	}
}

// standsAt tells whether a workpiece stands on a transport with its centre at a point, as
// in the nest that an ejector empties.
func (p *Plant) standsAt(w *part, at model.Point) bool {
	if _, held := p.holder(w.seg); held {
		return false
	}
	c := p.world(w)
	return math.Hypot(c.X-at.X, c.Y-at.Y) <= model.LinkTolerance && math.Abs(c.Z-at.Z) <= 2
}

// surfaceBelow finds the straight transport right below a point.
func (p *Plant) surfaceBelow(c model.Point, reach float64, except int) (int, float64, bool) {
	best, bestS, bestGap := -1, 0.0, math.Inf(1)
	for j := range p.segments {
		s := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || s.Arc || j == except {
			continue
		}
		dx, dy := s.To.X-s.From.X, s.To.Y-s.From.Y
		if dx == 0 && dy == 0 {
			continue // a stack
		}
		along := s.Length * ((c.X-s.From.X)*dx + (c.Y-s.From.Y)*dy) / (dx*dx + dy*dy)
		along = math.Max(0, math.Min(s.Length, along))
		at := model.PointOn(s, along)
		gap := c.Z - at.Z
		if math.Hypot(c.X-at.X, c.Y-at.Y) <= reach && gap > -4 && gap < 40 && gap < bestGap {
			best, bestS, bestGap = j, along, gap
		}
	}
	return best, bestS, best >= 0
}

func (p *Plant) move(i int, dt float64) {
	w := p.parts[i]
	if w.fall != nil {
		f := w.fall
		f.velocity.Z -= gravity * dt
		was := f.at
		f.at = model.Point{X: f.at.X + f.velocity.X*dt, Y: f.at.Y + f.velocity.Y*dt, Z: f.at.Z + f.velocity.Z*dt}
		// One that drops straight down, as from a feeder, does not tumble.
		if f.dir != (model.Point{}) {
			f.tumbled += tumbleRate * dt
		}
		if f.tumbled >= spillAngle {
			p.spill(i, f.dir, f.velocity)
		}
		p.land(i, was)
		return
	}
	if _, held := p.holder(w.seg); held || p.clamped(&w) {
		return
	}
	s := &p.segments[w.seg]
	// One that does not move, such as a nest or a slide a pusher pushes along, carries
	// nothing on: what is on it stays until something moves it.
	if s.Speed == 0 {
		return
	}
	run := p.runs[w.seg]
	if run < 0 {
		p.moveBack(i, &w, s, -run*dt)
		return
	}
	// Past FreeFrom the leading edge is over the next segment and gravity
	// finishes the transfer.
	if s.FreeFrom >= 0 && w.s >= s.FreeFrom {
		run = 1
	}
	if run == 0 {
		return
	}
	next := w
	next.s = w.s + s.speed(p)*run*dt
	moved := false
	for j := range s.Branches {
		b := &s.Branches[j]
		if (b.State < 0 || p.v[b.State] >= 0.5) && w.s < b.At && next.s >= b.At {
			next.seg, next.s = b.To, next.s-b.At
			moved = true
			break
		}
	}
	if moved {
		next.across = 0
	}
	if !moved && next.s >= s.Length {
		joined, joinedAt := -1, 0.0
		if s.Next < 0 {
			joined, joinedAt = p.join(w.seg)
		}
		switch {
		case s.Next >= 0:
			next.seg, next.s = s.Next, next.s-s.Length+s.NextAt
			next.across = p.keepAcross(next.seg, next.across)
		case joined >= 0:
			next.seg, next.s = joined, next.s-s.Length+joinedAt
			next.across = p.keepAcross(next.seg, next.across)
		case s.Open && s.Width > 0 && p.handOn(&w, &next, 1):
		case s.Open:
			p.tipOff(i, s, 1, s.speed(p)*run)
			return
		default:
			next.s = s.Length
		}
	}
	p.advance(i, &w, &next)
}

// land puts a falling workpiece onto a straight transport it falls onto, as from the end of
// a belt onto another one below it or beside it, or onto a slide. was is where it fell from
// in the last step.
func (p *Plant) land(i int, was model.Point) {
	w := &p.parts[i]
	at := w.fall.at
	if w.gone {
		return
	}
	pose := p.poseOf(w)
	if pose == 0 && (p.nest(i, at, at.Z, was.Z+0.5) || p.joinOnto(i, at, 0.5)) {
		return
	}
	if pose == 1 {
		// On its side, it lies with its middle half its height further over the edge.
		h := p.kindHeight(w.kind)
		at = model.Point{X: at.X + w.fall.dir.X*h/2, Y: at.Y + w.fall.dir.Y*h/2, Z: at.Z}
	}
	for j := range p.segments {
		s := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || s.Arc || s.Length == 0 {
			continue
		}
		dx, dy := s.To.X-s.From.X, s.To.Y-s.From.Y
		if dx == 0 && dy == 0 {
			continue // a stack
		}
		along := s.Length * ((at.X-s.From.X)*dx + (at.Y-s.From.Y)*dy) / (dx*dx + dy*dy)
		if along < 0 || along > s.Length {
			continue
		}
		on, across := model.PointOn(s, along), 0.0
		if s.Width > 0 {
			var ok bool
			if along, across, on.Z, ok = onSurface(s, at); !ok {
				continue
			}
			on = onPath(s, along, across)
		}
		if math.Hypot(at.X-on.X, at.Y-on.Y) > p.footOf(w).narrow() || was.Z < on.Z-0.5 || at.Z > on.Z {
			continue
		}
		next := *w
		next.fall, next.seg, next.s, next.across, next.off = nil, j, along, across, model.Point{}
		switch pose {
		case 1:
			next.side, next.dir = true, w.fall.dir
		case 2:
			next.upsideDown = !next.upsideDown
		}
		if p.occupied(i, &next) || !p.clearOfSolids(&next) {
			continue
		}
		if pose == 1 {
			// Its opening is to the side now: what is in it comes out.
			p.spill(i, w.fall.dir, w.fall.velocity)
			next.marks, next.loads = p.parts[i].marks, p.parts[i].loads
		}
		p.parts[i] = next
		return
	}
}

// poseOf is the pose a falling workpiece lands in: 0 as it is, 1 on its side and 2 upside
// down, by how far it turned as it tipped over an edge it was set down on. Only a round one
// with nothing on it lands other than upright, and only one that can lie on its side does so;
// a flat one lands on its base or its top (K12).
func (p *Plant) poseOf(w *part) int {
	f := w.fall
	if !f.over || len(w.loads) > 0 || len(p.kinds[w.kind].Size) == 2 {
		return 0
	}
	switch {
	case !p.liesOnItsSide(w.kind):
		if f.tumbled >= math.Pi/2 {
			return 2
		}
	case f.tumbled >= 3*math.Pi/4:
		return 2
	case f.tumbled >= math.Pi/4:
		return 1
	}
	return 0
}

// liesOnItsSide tells whether a round kind can lie on its side: one at least as long as its
// radius. A flatter one, as a coin, falls onto its base or its top.
func (p *Plant) liesOnItsSide(kind string) bool {
	return len(p.kinds[kind].Size) != 2 && p.kindHeight(kind) >= p.radiusOf(kind)
}

// sweep removes the workpieces that were joined onto others.
func (p *Plant) sweep() {
	p.parts = slices.DeleteFunc(p.parts, func(w part) bool { return w.gone })
	p.grid.stale = true
}

// tipOff starts a workpiece falling from the end of a transport.
func (p *Plant) tipOff(i int, s *segment, sign, speed float64) {
	w := &p.parts[i]
	dx, dy := (s.To.X-s.From.X)/s.Length*sign, (s.To.Y-s.From.Y)/s.Length*sign
	w.fall = &fall{
		at:       p.world(w),
		dir:      model.Point{X: dx, Y: dy},
		velocity: model.Point{X: dx * (speed + tipSpeed), Y: dy * (speed + tipSpeed)},
	}
}

// moveBack runs a workpiece towards the start of a reversed transport. It stops there
// unless that end is open. Deflectors only act in the forward direction. dt is scaled by how
// fast the transport runs, as it ramps.
func (p *Plant) moveBack(i int, w *part, s *segment, dt float64) {
	next := *w
	next.s = w.s - s.speed(p)*dt
	switch {
	case s.Prev >= 0 && next.s <= s.PrevAt:
		// Back onto the transport before it, as onto the belt of the station next to it.
		next.seg, next.s = s.Prev, p.segments[s.Prev].Length+next.s-s.PrevAt
		next.across = p.keepAcross(next.seg, next.across)
	case s.Prev >= 0:
		// Still crossing the gap to it.
	case next.s <= 0 && s.Open && s.Width > 0 && p.handOn(w, &next, -1):
	case next.s <= 0 && s.Open:
		p.tipOff(i, s, -1, s.speed(p)*-p.runs[w.seg])
		return
	case next.s <= 0:
		next.s = 0
	}
	p.advance(i, w, &next)
}

// advance moves a workpiece as far as the solids let it, and not into other workpieces.
// Running into something only stops it: a collision takes something moving into it.
func (p *Plant) advance(i int, w, next *part) {
	if next.seg == w.seg && next.s == w.s {
		return
	}
	if p.intoSolid(w, next) && !p.steer(w, next) && !p.slip(w, next) {
		if next.seg != w.seg {
			return
		}
		from, to := w.s, next.s
		for range contactSteps {
			next.s = (from + to) / 2
			if p.intoSolid(w, next) {
				to = next.s
			} else {
				from = next.s
			}
		}
		next.s = from
	}
	if !p.blocked(i, w, next) {
		p.parts[i] = *next
		p.offSide(i)
		return
	}
	if next.seg != w.seg {
		return
	}
	// Right up to it, so that a stack adds up to its height.
	from, to := w.s, next.s
	for range contactSteps {
		next.s = (from + to) / 2
		if p.blocked(i, w, next) {
			to = next.s
		} else {
			from = next.s
		}
	}
	p.parts[i].s = from
}

// intoSolid reports whether moving from a to b would push a workpiece further into a solid.
func (p *Plant) intoSolid(a, b *part) bool {
	ca, cb := p.world(a), p.world(b)
	near := p.reach + p.lying + 1
	for s := range p.plan.Solids {
		// A solid whose box lies well apart from the workpiece, before and after, is not
		// in its way. Its stack may be taller than the tallest kind, so only below counts.
		if len(p.bounds) == len(p.plan.Solids) {
			lo, hi := p.bounds[s][0], p.bounds[s][1]
			if min(ca.X, cb.X)-near > hi.X || max(ca.X, cb.X)+near < lo.X || min(ca.Y, cb.Y)-near > hi.Y || max(ca.Y, cb.Y)+near < lo.Y || min(ca.Z, cb.Z)-1 > hi.Z {
				continue
			}
		}
		solid := &p.plan.Solids[s]
		if after := p.gapOf(solid, b); after < -touching && after < p.gapOf(solid, a)-deeper {
			return true
		}
	}
	return false
}

// blocked reports whether moving from a to b would push into another workpiece.
func (p *Plant) blocked(i int, a, b *part) bool {
	from, to := p.world(a), p.world(b)
	for j := range p.around(to, math.Max(p.reachOf(b)+math.Max(p.reach, p.lying), p.tall)) {
		if j == i || p.parts[j].fall != nil {
			continue
		}
		o := p.world(&p.parts[j])
		after := dist(to, o)
		// One on top of another, in a stack.
		if math.Abs(to.Z-o.Z) > math.Hypot(to.X-o.X, to.Y-o.Y) {
			lower := p.heightOf(&p.parts[j])
			if to.Z < o.Z {
				lower = p.heightOf(a)
			}
			if math.Abs(to.Z-o.Z) < lower && after < dist(from, o) {
				return true
			}
			continue
		}
		fb, fo := p.footOf(b), p.footOf(&p.parts[j])
		if fb.round() && fo.round() {
			// They meet where both reach furthest at the heights they share, by their outlines.
			if after < 2*p.reach && after < dist(from, o) && after < p.reachOf(b)+p.reachOf(&p.parts[j]) && after < p.sideReachOf(b, &p.parts[j]) {
				return true
			}
			continue
		}
		if g := fb.gapTo(fo); g < 0 && g < p.footOf(a).gapTo(fo) && to.Z < o.Z+p.heightOf(&p.parts[j])-0.5 && o.Z < to.Z+p.heightOf(b)-0.5 {
			return true
		}
	}
	return false
}

// occupied reports whether another workpiece is where w would be.
func (p *Plant) occupied(i int, w *part) bool {
	c, h := p.world(w), p.heightOf(w)
	for j := range p.around(c, math.Max(p.reachOf(w)+math.Max(p.reach, p.lying), p.tall)) {
		if j == i || p.parts[j].fall != nil {
			continue
		}
		o := p.world(&p.parts[j])
		if p.footOf(w).gapTo(p.footOf(&p.parts[j])) < -0.5 && c.Z < o.Z+p.heightOf(&p.parts[j]) && o.Z < c.Z+h {
			return true
		}
	}
	return false
}
