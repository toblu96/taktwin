package sim

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

func (p *Plant) updateSensors(dt float64) {
	for i := range p.sensors {
		s := &p.sensors[i]
		seen := false
		if !p.failed[i] {
			for j := range p.parts {
				w := &p.parts[j]
				if p.sees(s, w) && p.hits(s, p.footOf(w), p.world(w).Z, p.heightOf(w)) {
					seen = true
					break
				}
			}
		}
		p.hold[i] = math.Max(0, p.hold[i]-dt)
		if seen {
			p.hold[i] = s.OffDelay
		}
		p.v[s.Detected] = b2f(seen || p.hold[i] > 0)
		p.v[s.Free] = b2f(!seen && p.hold[i] <= 0)
	}
	p.updateDistances()
}

// updateDistances measures down to the nearest surface below each distance sensor: the
// shape of a workpiece as its profile has it, such as the floor of a cup lying with its
// opening up, or its closed bottom when it lies upside down, and what it carries.
func (p *Plant) updateDistances() {
	for i := range p.dists {
		d := &p.dists[i]
		distance, seen := d.Surface, false
		for j := range p.parts {
			w := &p.parts[j]
			if top, ok := p.topAt(w, d.Origin.X, d.Origin.Y); ok && (!seen || d.Origin.Z-top < distance) {
				distance, seen = d.Origin.Z-top, true
			}
		}
		p.v[d.Distance] = distance
		p.v[d.Value] = math.Min(10, math.Max(0, (distance-d.Min)/(d.Max-d.Min)*10))
		p.v[d.Detected] = b2f(seen && distance <= d.Threshold)
	}
}

// sees tells whether a workpiece in range makes a sensor switch.
func (p *Plant) sees(s *model.SensorPlan, w *part) bool {
	k := p.kinds[w.kind]
	if s.Has != "" && !p.has(w, s.Has) {
		return false
	}
	switch s.Detect {
	case "metal":
		return k.Metal
	case "reflection":
		return k.Reflectivity >= s.Threshold
	default:
		return k.Transparency < s.Threshold
	}
}

func (p *Plant) hits(s *model.SensorPlan, f foot, z, height float64) bool {
	if p.beamHits(s.Origin, s.Dir, s.Reach, f, z, height) {
		return true
	}
	return s.Mirror != nil && p.beamHits(s.Mirror.Origin, s.Mirror.Dir, s.Mirror.Reach, f, z, height)
}

// beamHits reports whether a beam meets an upright workpiece with the footprint f and its
// base at height z.
func (p *Plant) beamHits(origin, dir model.Point, reach float64, f foot, z, height float64) bool {
	flat := dir.X*dir.X + dir.Y*dir.Y
	c := model.Point{X: f.x, Y: f.y, Z: z}
	if flat < 1e-9 {
		// Straight up or down, as a sensor in the floor of a magazine.
		far := origin.Z + dir.Z*reach
		over := math.Hypot(c.X-origin.X, c.Y-origin.Y) < f.r
		if !f.round() {
			over = f.contains(origin.X, origin.Y, 0)
		}
		return over && math.Max(origin.Z, far) >= c.Z && math.Min(origin.Z, far) <= c.Z+height
	}
	if !f.round() {
		t, ok := f.enter(origin.X, origin.Y, dir.X, dir.Y, reach)
		at := origin.Z + t*dir.Z
		return ok && at >= c.Z && at <= c.Z+height
	}
	radius := f.r
	vx, vy := c.X-origin.X, c.Y-origin.Y
	t := (vx*dir.X + vy*dir.Y) / flat
	px, py := origin.X+t*dir.X-c.X, origin.Y+t*dir.Y-c.Y
	offset := px*px + py*py
	if offset >= radius*radius {
		return false
	}
	// Distance along the beam to where it enters the workpiece.
	enter := t - math.Sqrt((radius*radius-offset)/flat)
	if enter > reach || t+radius < 0 {
		return false
	}
	at := origin.Z + t*dir.Z
	return at >= c.Z && at <= c.Z+height
}
