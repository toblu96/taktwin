package sim

// Transports with a width carry a workpiece wherever it is across them (ADR 0003, K7 to K9).
// A guide at an angle steers it across as the transport carries it on, and a solid that
// shoves pushes it across. Where its middle leaves the surface, at an end or a side, the
// surface right under it takes it over, a surface just ahead that its footprint reaches
// carries it over a gap, or it falls. A surface that rises under it, such as a lift, takes it
// over, and gives it back as it lowers.

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

const (
	// liftReach is how far a surface may stand above a workpiece's base and still take it
	// over: one that rose under it in this step, as a lift does.
	liftReach = 2.0 // mm
	// stepDown is how far below a workpiece's base a surface may be and still take it over
	// as it leaves another one, without a fall.
	stepDown = 2.0 // mm
	// steerSlope is how far across a guide may move a workpiece for each mm it is carried
	// along: a guide at up to 60° to the way it runs steers it, a steeper one stops it.
	steerSlope = 1.7320508075688772 // tan 60°
)

// onPath is the point of a transport a distance along it and a distance to the left of its
// middle, level. Past its ends it goes on straight, or round the arc.
func onPath(seg *model.SegmentPlan, s, across float64) model.Point {
	at := model.PointOn(seg, s)
	if across == 0 {
		return at
	}
	l := leftOf(seg, s)
	return model.Point{X: at.X + l.X*across, Y: at.Y + l.Y*across, Z: at.Z}
}

// leftOf is the level direction to the left of a transport, a distance along it.
func leftOf(seg *model.SegmentPlan, s float64) model.Point {
	if seg.Arc {
		dir := 1.0
		if seg.Sweep < 0 {
			dir = -1
		}
		a := seg.Start + dir*s/seg.Radius
		// Towards the centre for an arc that turns left, away from it for one that turns right.
		return model.Point{X: -dir * math.Cos(a), Y: -dir * math.Sin(a)}
	}
	d := level(model.Point{X: seg.To.X - seg.From.X, Y: seg.To.Y - seg.From.Y})
	return model.Point{X: -d.Y, Y: d.X}
}

// onSurface finds where a point lies over a transport with a width: how far along it and how
// far to the left of its middle, and the height of its surface there. ok is false where the
// point is beside it, past its ends, or it has no width.
func onSurface(seg *model.SegmentPlan, c model.Point) (s, across, z float64, ok bool) {
	if seg.Width <= 0 || seg.Length == 0 {
		return 0, 0, 0, false
	}
	if seg.Arc {
		a := math.Atan2(c.Y-seg.Center.Y, c.X-seg.Center.X) - seg.Start
		if seg.Sweep < 0 {
			a = -a
		}
		a = math.Mod(a+4*math.Pi, 2*math.Pi)
		s = a * seg.Radius
		r := math.Hypot(c.X-seg.Center.X, c.Y-seg.Center.Y)
		across = seg.Radius - r
		if seg.Sweep < 0 {
			across = -across
		}
	} else {
		dx, dy := seg.To.X-seg.From.X, seg.To.Y-seg.From.Y
		if dx == 0 && dy == 0 {
			return 0, 0, 0, false // a stack
		}
		s = seg.Length * ((c.X-seg.From.X)*dx + (c.Y-seg.From.Y)*dy) / (dx*dx + dy*dy)
		on, l := model.PointOn(seg, s), leftOf(seg, s)
		across = (c.X-on.X)*l.X + (c.Y-on.Y)*l.Y
	}
	if s < 0 || s > seg.Length || math.Abs(across) > seg.Width/2 {
		return 0, 0, 0, false
	}
	return s, across, model.PointOn(seg, s).Z, true
}

// spot is a place on a transport.
type spot struct {
	seg       int
	s, across float64
	z         float64 // the height of its surface there
}

// supportAt finds the highest surface of a transport with a width under a point, from below
// mm under it to above mm over it, other than the transport except, and where on that
// transport the point is.
func (p *Plant) supportAt(c model.Point, above, below float64, except int) (spot, bool) {
	best, found := spot{}, false
	for j := range p.segments {
		seg := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || j == except || seg.Width <= 0 {
			continue
		}
		s, across, z, ok := onSurface(seg, c)
		if !ok || z > c.Z+above || z < c.Z-below || found && z <= best.z {
			continue
		}
		best, found = spot{j, s, across, z}, true
	}
	return best, found
}

// handOn decides what happens to a workpiece whose middle is past the end of a transport
// with a width, at next: the surface under it takes it over, or a surface just ahead that its
// footprint reaches, or one less than model.BridgeGap ahead as between the belts of two
// stations side by side, carries it on over the gap, while it stays on this transport, past
// its end. It reports false where neither holds, so that it falls or stops.
func (p *Plant) handOn(w, next *part, way float64) bool {
	c := p.world(next)
	if at, ok := p.supportAt(c, liftReach, stepDown, w.seg); ok {
		next.seg, next.s, next.across = at.seg, at.s, at.across
		return true
	}
	// Bridging a gap: a surface at the same height under the front of its footprint.
	seg := p.segments[w.seg].SegmentPlan
	edge := math.Max(0, math.Min(seg.Length, next.s))
	d := level(unitOf(model.PointOn(seg, edge-way*0.5), model.PointOn(seg, edge+way*0.5)))
	r := math.Max(p.footOf(next).narrow(), model.BridgeGap)
	front := model.Point{X: c.X + d.X*r, Y: c.Y + d.Y*r, Z: c.Z}
	_, ok := p.supportAt(front, liftReach, stepDown, w.seg)
	return ok
}

// offSide decides what happens to a workpiece whose middle was moved past a side of a
// transport with a width: the surface under it takes it over, or while its footprint still
// reaches one at the same height beyond that side, it stays where it is, carried on over the
// gap. Otherwise it falls off that side.
func (p *Plant) offSide(i int) {
	w := &p.parts[i]
	seg := p.segments[w.seg].SegmentPlan
	if seg.Width <= 0 || math.Abs(w.across) <= seg.Width/2 {
		return
	}
	c := p.world(w)
	if at, ok := p.supportAt(c, liftReach, stepDown, w.seg); ok {
		w.seg, w.s, w.across = at.seg, at.s, at.across
		return
	}
	l := leftOf(seg, w.s)
	if w.across < 0 {
		l = model.Point{X: -l.X, Y: -l.Y}
	}
	r := p.footOf(w).support(l.X, l.Y)
	if _, ok := p.supportAt(model.Point{X: c.X + l.X*r, Y: c.Y + l.Y*r, Z: c.Z}, liftReach, stepDown, w.seg); ok {
		return
	}
	w.fall = &fall{at: c, dir: l, velocity: model.Point{X: l.X * tipSpeed / 4, Y: l.Y * tipSpeed / 4}}
}

// lift lets a surface that rose under a workpiece take it over, as a lift or a pop-up
// transfer does, and the one it was carried by before take it back as that sinks below it.
func (p *Plant) lift() {
	if !p.wide {
		return
	}
	for i := range p.parts {
		w := &p.parts[i]
		if _, held := p.holder(w.seg); held || w.fall != nil || w.gone {
			continue
		}
		c := p.world(w)
		if at, ok := p.supportAt(c, liftReach, -touching, w.seg); ok {
			w.seg, w.s, w.across = at.seg, at.s, at.across
		}
	}
}

// steer moves a workpiece that a solid stops on a transport with a width across it instead,
// as a guide at an angle does, as far as it needs to get past, but no more than steerSlope
// times how far it is carried along. It reports whether it could.
func (p *Plant) steer(w, next *part) bool {
	seg := p.segments[w.seg].SegmentPlan
	if seg.Width <= 0 || next.seg != w.seg {
		return false
	}
	reach := math.Abs(next.s-w.s) * steerSlope
	clear := func(across float64) bool {
		c := *next
		c.across = across
		return !p.intoSolid(w, &c)
	}
	best, found := 0.0, false
	for _, sign := range []float64{1, -1} {
		if !clear(next.across + sign*reach) {
			continue
		}
		lo, hi := 0.0, reach
		for range contactSteps + 3 {
			if mid := (lo + hi) / 2; clear(next.across + sign*mid) {
				hi = mid
			} else {
				lo = mid
			}
		}
		if !found || hi < math.Abs(best) {
			best, found = sign*hi, true
		}
	}
	if found {
		next.across += best
	}
	return found
}

// clearOfSolids moves a workpiece that lands on a transport with a width across it, the least
// it takes to be clear of every solid, as one that comes down on a rail beside a belt slides
// off it onto the belt. It reports false where there is no room for it across the transport.
func (p *Plant) clearOfSolids(w *part) bool {
	seg := p.segments[w.seg].SegmentPlan
	clear := func(across float64) bool {
		c := *w
		c.across = across
		for s := range p.plan.Solids {
			if p.gapOf(&p.plan.Solids[s], &c) < -touching {
				return false
			}
		}
		return true
	}
	if seg.Width <= 0 || clear(w.across) {
		return true
	}
	for d := shoveStep; d <= seg.Width; d += shoveStep {
		for _, across := range []float64{w.across - d, w.across + d} {
			if math.Abs(across) <= seg.Width/2 && clear(across) {
				w.across = across
				return true
			}
		}
	}
	return false
}
