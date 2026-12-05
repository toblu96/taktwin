package sim

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

func (p *Plant) updateSensors(dt float64) {
	for i := range p.sensors {
		s := &p.sensors[i]
		seen := !p.failed[i] && p.seen(s)
		p.hold[i] = math.Max(0, p.hold[i]-dt)
		if seen {
			p.hold[i] = s.OffDelay
		}
		p.v[s.Detected] = b2f(seen || p.hold[i] > 0)
		p.v[s.Free] = b2f(!seen && p.hold[i] <= 0)
	}
	p.updateDistances()
}

// seen tells whether what a sensor's beam meets makes it switch: metal for an inductive one,
// a first surface that sends back at least its threshold for a diffuse one, and for a
// through-beam less light than its threshold getting through all that the beam crosses.
// Each workpiece and each load it carries counts by its own shape and material, so that a
// beam at the height of a cap sees the cap.
func (p *Plant) seen(s *model.SensorPlan) bool {
	light, first, firstKind, metal, crossed := 100.0, math.Inf(1), "", false, false
	for j := range p.parts {
		w := &p.parts[j]
		if s.Has != "" && !p.has(w, s.Has) {
			continue
		}
		c := p.world(w)
		for k := range len(w.loads) + 1 {
			b := p.body(w, c, k)
			t, ok := p.beamMeets(s, b)
			if !ok {
				continue
			}
			kind := p.kinds[b.kind]
			crossed = true
			light *= kind.Transparency / 100
			metal = metal || kind.Metal
			if t < first {
				first, firstKind = t, b.kind
			}
		}
	}
	switch s.Detect {
	case "metal":
		return metal
	case "reflection":
		return crossed && p.kinds[firstKind].Reflectivity >= s.Threshold
	default:
		return crossed && light < s.Threshold
	}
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

// crosses tells whether a sensor's beam meets any part of a workpiece.
func (p *Plant) crosses(s *model.SensorPlan, w *part) bool {
	c := p.world(w)
	for k := range len(w.loads) + 1 {
		if _, ok := p.beamMeets(s, p.body(w, c, k)); ok {
			return true
		}
	}
	return false
}

// beamMeets gives how far along a sensor's beam it meets a body, also past a mirror that
// folds it, and whether it does.
func (p *Plant) beamMeets(s *model.SensorPlan, b body) (float64, bool) {
	if t, ok := meets(s.Origin, s.Dir, s.Reach, b); ok {
		return t, true
	}
	if s.Mirror != nil {
		if t, ok := meets(s.Mirror.Origin, s.Mirror.Dir, s.Mirror.Reach, b); ok {
			return s.Reach + t, true
		}
	}
	return 0, false
}

// meets gives how far along a beam it first meets an upright body, and whether it does
// within reach. A round body is as wide as its outline at the height the beam passes it.
func meets(origin, dir model.Point, reach float64, b body) (float64, bool) {
	flat := dir.X*dir.X + dir.Y*dir.Y
	c := model.Point{X: b.foot.x, Y: b.foot.y, Z: b.z}
	if flat < 1e-9 {
		// Straight up or down, as a sensor in the floor of a magazine.
		far := origin.Z + dir.Z*reach
		lo, hi := math.Min(origin.Z, far), math.Max(origin.Z, far)
		if hi < c.Z || lo > c.Z+b.height {
			return 0, false
		}
		f := b.across(math.Max(lo, c.Z), math.Min(hi, c.Z+b.height))
		over := math.Hypot(c.X-origin.X, c.Y-origin.Y) < f.r
		if !f.round() {
			over = f.contains(origin.X, origin.Y, 0)
		}
		t := c.Z - origin.Z // up to its base
		if dir.Z < 0 {
			t = origin.Z - (c.Z + b.height) // down to its top
		}
		return math.Max(0, t/math.Abs(dir.Z)), over
	}
	if !b.foot.round() {
		t, ok := b.foot.enter(origin.X, origin.Y, dir.X, dir.Y, reach)
		at := origin.Z + t*dir.Z
		return t, ok && at >= c.Z && at <= c.Z+b.height
	}
	vx, vy := c.X-origin.X, c.Y-origin.Y
	t := (vx*dir.X + vy*dir.Y) / flat
	at := origin.Z + t*dir.Z
	if at < c.Z || at > c.Z+b.height {
		return 0, false
	}
	radius := b.across(at, at).r
	px, py := origin.X+t*dir.X-c.X, origin.Y+t*dir.Y-c.Y
	offset := px*px + py*py
	if offset >= radius*radius {
		return 0, false
	}
	// Distance along the beam to where it enters the workpiece.
	enter := t - math.Sqrt((radius*radius-offset)/flat)
	if enter > reach || t+radius < 0 {
		return 0, false
	}
	return math.Max(0, enter), true
}
