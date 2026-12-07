package sim

// Nests and fixtures hold workpieces in place (ADR 0003, K16, K19). A nest is a transport
// with a capture: a workpiece set down or dropped near it goes onto it, centred, before
// anything else. A fixture holds what is in its box where it is while it is on, whatever the
// transport under it does.

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

// nest puts workpiece i, set down or dropped with its base at c, into a nest under it: onto
// the nearest point of a transport with a capture, within that distance of c, whose surface
// there is between the heights lo and hi, and where nothing is in the way. It keeps the way
// it points in the station.
func (p *Plant) nest(i int, c model.Point, lo, hi float64) bool {
	heading := p.headingOf(&p.parts[i])
	found := false
	p.nests(c, lo, hi, func(j int, along float64) bool {
		next := p.parts[i]
		next.fall, next.seg, next.s, next.across, next.off, next.dir = nil, j, along, 0, model.Point{}, heading
		if p.occupied(i, &next) {
			return false
		}
		p.parts[i], found = next, true
		return true
	})
	return found
}

// nests offers each nest under c, as nest finds them, by its transport and the point on it,
// until take takes one.
func (p *Plant) nests(c model.Point, lo, hi float64, take func(seg int, along float64) bool) {
	for j := range p.segments {
		s := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || s.Capture <= 0 || s.Arc {
			continue
		}
		along := 0.0
		if dx, dy := s.To.X-s.From.X, s.To.Y-s.From.Y; dx != 0 || dy != 0 {
			along = math.Max(0, math.Min(s.Length, s.Length*((c.X-s.From.X)*dx+(c.Y-s.From.Y)*dy)/(dx*dx+dy*dy)))
		}
		at := model.PointOn(s, along)
		if math.Hypot(c.X-at.X, c.Y-at.Y) > s.Capture || at.Z < lo || at.Z > hi {
			continue
		}
		if take(j, along) {
			return
		}
	}
}

// clamped tells whether a fixture that is on holds a workpiece where it is: its middle, half
// its height up, is in the fixture's box.
func (p *Plant) clamped(w *part) bool {
	if len(p.plan.Fixtures) == 0 || w.fall != nil {
		return false
	}
	c := p.world(w)
	c.Z += p.heightOf(w) / 2
	for k := range p.plan.Fixtures {
		f := &p.plan.Fixtures[k]
		if p.v[f.On] >= 0.5 && chainBox(&f.Chain, f.Min, f.Max, p.v).has(c) {
			return true
		}
	}
	return false
}

// updateFixtures says for each fixture whether it holds a workpiece.
func (p *Plant) updateFixtures() {
	for k := range p.plan.Fixtures {
		f := &p.plan.Fixtures[k]
		holding := false
		if p.v[f.On] >= 0.5 {
			b := chainBox(&f.Chain, f.Min, f.Max, p.v)
			for i := range p.parts {
				w := &p.parts[i]
				if _, held := p.holder(w.seg); held || w.fall != nil {
					continue
				}
				c := p.world(w)
				c.Z += p.heightOf(w) / 2
				holding = holding || b.has(c)
			}
		}
		p.v[f.Holding] = b2f(holding)
	}
}
