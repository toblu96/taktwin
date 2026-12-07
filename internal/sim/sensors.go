package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

func (p *Plant) updateSensors(dt float64) {
	for i := range p.sensors {
		s := &p.sensors[i]
		seen := !p.failed[i] && p.seen(s)
		if s.Detect == "colour" {
			n, _ := p.colourMatch(s, p.beamHits(s, -1, model.Point{}))
			if p.failed[i] {
				n = 0
			}
			p.v[s.Value] = float64(n)
			for k, m := range s.Matches {
				p.v[m] = b2f(n == k+1)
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
	p.updateLightGrids()
	p.updateScales()
	p.updateReaders()
	clear(p.was)
	for i := range p.parts {
		p.was[p.parts[i].id] = p.world(&p.parts[i])
	}
}

// seen tells whether what a sensor's beam meets makes it switch: metal for an inductive one,
// a first surface that sends back at least its threshold for a diffuse one, and for a
// through-beam less light than its threshold getting through all that the beam crosses.
// Each workpiece and each load it carries counts by its own shape and material, so that a
// beam at the height of a cap sees the cap, and a machine part (a solid) blocks the beam
// and sends back what its reflectivity says. A workpiece that passed the beam since the
// sensor last looked is seen too, however fast it went (K38).
func (p *Plant) seen(s *model.SensorPlan) bool {
	if p.switches(s, p.beamHits(s, -1, model.Point{})) {
		return true
	}
	lo, hi := beamBox(s)
	r := p.reach + p.tall
	for i := range p.within(model.Point{X: lo.X - r, Y: lo.Y - r}, model.Point{X: hi.X + r, Y: hi.Y + r}) {
		w := &p.parts[i]
		was, ok := p.was[w.id]
		c := p.world(w)
		if !ok || dist(was, c) <= passStep {
			continue
		}
		// Look again at where it was in between, a step of passStep at a time, by itself.
		steps := int(math.Ceil(dist(was, c) / passStep))
		for k := 1; k < steps; k++ {
			f := float64(k) / float64(steps)
			at := model.Point{X: was.X + (c.X-was.X)*f, Y: was.Y + (c.Y-was.Y)*f, Z: was.Z + (c.Z-was.Z)*f}
			if p.switches(s, p.beamHits(s, i, at)) {
				return true
			}
		}
	}
	return false
}

// passStep is how far apart, in mm, a sensor looks again at where a fast workpiece was
// between two steps.
const passStep = 1.0

// beamHits is everything a sensor's beam meets, nearest first, also past a mirror that folds
// it, leaving out workpieces that do not have what it looks for. With only >= 0 it meets of
// the workpieces only that one, with its base at at.
func (p *Plant) beamHits(s *model.SensorPlan, only int, at model.Point) []hit {
	outline := s.Detect == "capacitive"
	hits := p.rayHitsWith(p.hits[:0], only, at, s.Origin, s.Dir, s.Reach, s.Detect == "beam", outline)
	if s.Mirror != nil {
		n := len(hits)
		hits = p.rayHitsWith(hits, only, at, s.Mirror.Origin, s.Mirror.Dir, s.Mirror.Reach, true, outline)
		for k := n; k < len(hits); k++ {
			hits[k].t += s.Reach
		}
	}
	if s.Has != "" {
		hits = slices.DeleteFunc(hits, func(h hit) bool { return h.part >= 0 && !p.has(&p.parts[h.part], s.Has) })
	}
	p.hits = hits
	return hits
}

// beamBox is the box over the floor that a sensor's beam crosses.
func beamBox(s *model.SensorPlan) (lo, hi model.Point) {
	lo, hi = model.Point{X: math.Inf(1), Y: math.Inf(1)}, model.Point{X: math.Inf(-1), Y: math.Inf(-1)}
	add := func(o, d model.Point, reach float64) {
		d = unit(d)
		for _, q := range []model.Point{o, {X: o.X + d.X*reach, Y: o.Y + d.Y*reach}} {
			lo.X, lo.Y, hi.X, hi.Y = math.Min(lo.X, q.X), math.Min(lo.Y, q.Y), math.Max(hi.X, q.X), math.Max(hi.Y, q.Y)
		}
	}
	add(s.Origin, s.Dir, s.Reach)
	if s.Mirror != nil {
		add(s.Mirror.Origin, s.Mirror.Dir, s.Mirror.Reach)
	}
	return lo, hi
}

// switches tells whether what a sensor's beam meets makes it switch.
func (p *Plant) switches(s *model.SensorPlan, hits []hit) bool {
	switch s.Detect {
	case "metal":
		// An inductive sensor sees metal within its range, scaled by the metal (K29).
		for _, h := range hits {
			switch {
			case h.filling:
			case h.part < 0:
				if p.plan.Solids[h.solid].Metal {
					return true
				}
			default:
				if k := p.kinds[p.kindOf(h)]; k.Metal && h.t <= s.Reach*cmp.Or(k.Inductive, 1) {
					return true
				}
			}
		}
		return false
	case "capacitive":
		// A capacitive sensor sees any material it is tuned to within its range, and looks
		// through what it is not tuned to, as a thin wall (K30).
		for _, h := range hits {
			if p.dielectric(h) >= s.Threshold {
				return true
			}
		}
		return false
	case "colour":
		_, ok := p.colourMatch(s, hits)
		return ok
	case "reflection":
		if len(hits) == 0 {
			return false
		}
		return p.reflects(hits[0]) >= s.Threshold
	}
	light := 100.0
	for _, h := range hits {
		switch {
		case h.filling:
		case h.part < 0:
			light = 0
		default:
			light *= p.kinds[p.kindOf(h)].Transparency / 100
		}
	}
	return len(hits) > 0 && light < s.Threshold
}

// dielectric is the relative permittivity of what a ray meets: a body's by its kind, a
// filling's by its marks, metal more than any, and a machine part only if it is metal.
func (p *Plant) dielectric(h hit) float64 {
	if h.part < 0 {
		if p.plan.Solids[h.solid].Metal {
			return math.Inf(1)
		}
		return 0
	}
	if h.filling {
		w := &p.parts[h.part]
		marks := w.marks
		if h.body > 0 {
			marks = w.loads[h.body-1].marks
		}
		best := 0.0
		for _, m := range p.plan.Scene.Workpieces.Marks {
			if marks[m.ID] > 0 && (m.Volume > 0 || m.Fill > 0) {
				best = math.Max(best, cmp.Or(m.Dielectric, defaultDielectric))
			}
		}
		return best
	}
	k := p.kinds[p.kindOf(h)]
	if k.Metal {
		return math.Inf(1)
	}
	return cmp.Or(k.Dielectric, defaultDielectric)
}

// defaultDielectric is the relative permittivity of a material that does not say, as most
// plastics have.
const defaultDielectric = 3.0

// colourMatch gives the number, from 1, of the taught colour of a colour sensor that the
// first surface its ray meets is nearest to, and whether one is within its tolerance (K31). A
// machine part has no colour it is taught.
func (p *Plant) colourMatch(s *model.SensorPlan, hits []hit) (int, bool) {
	if len(hits) == 0 || hits[0].part < 0 {
		return 0, false
	}
	c, ok := model.ParseColour(p.colourOf(hits[0]))
	if !ok {
		return 0, false
	}
	best, found, nearest := 0, false, math.Inf(1)
	for k, t := range s.Colours {
		off := math.Sqrt((c[0]-t[0])*(c[0]-t[0])+(c[1]-t[1])*(c[1]-t[1])+(c[2]-t[2])*(c[2]-t[2])) / (255 * math.Sqrt(3)) * 100
		if off <= s.Tolerance && off < nearest {
			best, found, nearest = k+1, true, off
		}
	}
	return best, found
}

// colourOf is the colour of what a ray meets on a workpiece: a filling's by its mark, or else
// by the body, a body's by its kind.
func (p *Plant) colourOf(h hit) string {
	if h.filling {
		w := &p.parts[h.part]
		marks := w.marks
		if h.body > 0 {
			marks = w.loads[h.body-1].marks
		}
		for _, m := range p.plan.Scene.Workpieces.Marks {
			if marks[m.ID] > 0 && (m.Volume > 0 || m.Fill > 0) && m.Material != nil {
				return m.Material.Color
			}
		}
	}
	return p.kinds[p.kindOf(h)].Material.Color
}

// reflects is how much light, in percent, the surface a ray meets sends back: a body's or
// a filling's by the kind of the body, a machine part's by its own reflectivity.
func (p *Plant) reflects(h hit) float64 {
	if h.part < 0 {
		return p.plan.Solids[h.solid].Reflectivity
	}
	return p.kinds[p.kindOf(h)].Reflectivity
}

// updateDistances measures along each distance sensor's ray to the first surface it meets,
// of a workpiece by its real shape, such as the floor of a cup lying with its opening up or
// the level of what was filled into it, or of a machine part. An ultrasonic one with a cone
// measures to the nearest surface within it.
func (p *Plant) updateDistances() {
	for i := range p.dists {
		d := &p.dists[i]
		reach := math.Max(d.Max, d.Surface)
		distance, seen := d.Surface, false
		p.cone = coneRays(p.cone[:0], d.Dir, d.Cone)
		for _, ray := range p.cone {
			hits := p.rayHits(p.hits[:0], d.Origin, ray, reach, false)
			if len(hits) > 0 && (!seen || hits[0].t < distance) {
				distance, seen = hits[0].t, true
			}
			p.hits = hits
		}
		p.v[d.Distance] = distance
		p.v[d.Value] = math.Min(10, math.Max(0, (distance-d.Min)/(d.Max-d.Min)*10))
		p.v[d.Detected] = b2f(seen && distance <= d.Threshold)
	}
}

// coneRays are the rays of a cone of an angle in degrees about a direction: the direction
// itself, and rings at half and all of the half angle, of coneRing rays each. A cone of 0 is
// the one ray.
func coneRays(dst []model.Point, dir model.Point, angle float64) []model.Point {
	dir = unit(dir)
	out := append(dst, dir)
	if angle <= 0 {
		return out
	}
	// Two directions square to it and to each other.
	side := cross(dir, model.Point{Z: 1})
	if dot(side, side) < 1e-9 {
		side = cross(dir, model.Point{X: 1})
	}
	m := math.Sqrt(dot(side, side))
	side = model.Point{X: side.X / m, Y: side.Y / m, Z: side.Z / m}
	other := cross(dir, side)
	half := angle / 2 * math.Pi / 180
	for _, a := range []float64{half / 2, half} {
		for k := range coneRing {
			b := 2 * math.Pi * float64(k) / coneRing
			c, s := math.Cos(b)*math.Sin(a), math.Sin(b)*math.Sin(a)
			out = append(out, model.Point{
				X: dir.X*math.Cos(a) + side.X*c + other.X*s,
				Y: dir.Y*math.Cos(a) + side.Y*c + other.Y*s,
				Z: dir.Z*math.Cos(a) + side.Z*c + other.Z*s,
			})
		}
	}
	return out
}

// coneRing is how many rays make up each ring of a cone.
const coneRing = 12

// crosses tells whether a sensor's beam, or its rest past a mirror, meets any part of a
// workpiece.
func (p *Plant) crosses(s *model.SensorPlan, w *part) bool {
	c := p.world(w)
	for k := range len(w.loads) + 1 {
		b := p.body(w, c, k)
		if _, ok := p.rayBody(s.Origin, unit(s.Dir), s.Reach, b); ok {
			return true
		}
		if s.Mirror != nil {
			if _, ok := p.rayBody(s.Mirror.Origin, unit(s.Mirror.Dir), s.Mirror.Reach, b); ok {
				return true
			}
		}
	}
	return false
}

// unit is a direction of length 1.
func unit(d model.Point) model.Point {
	n := math.Sqrt(dot(d, d))
	if n < 1e-12 {
		return d
	}
	return model.Point{X: d.X / n, Y: d.Y / n, Z: d.Z / n}
}

// updateLightGrids works out which beams of each light grid are broken (K33). Each beam is a
// through-beam of its own, which also sees what passed it within a step.
func (p *Plant) updateLightGrids() {
	for i := range p.grids {
		g := &p.grids[i]
		count, highest := 0, 0
		for k, state := range g.Broken {
			beam := model.SensorPlan{
				Origin: model.Point{X: g.Origin.X + float64(k)*g.Pitch.X, Y: g.Origin.Y + float64(k)*g.Pitch.Y, Z: g.Origin.Z + float64(k)*g.Pitch.Z},
				Dir:    g.Dir, Reach: g.Reach, Detect: "beam", Threshold: g.Threshold,
			}
			broken := p.seen(&beam)
			p.v[state] = b2f(broken)
			if broken {
				count, highest = count+1, k+1
			}
		}
		p.v[g.Count], p.v[g.Highest] = float64(count), float64(highest)
		p.v[g.Detected], p.v[g.Free] = b2f(count > 0), b2f(count == 0)
	}
}

// updateScales weighs what each scale's transport carries, with all that stands on it and what
// was filled into it (K34).
func (p *Plant) updateScales() {
	for _, s := range p.plan.Scales {
		mass, any := 0.0, false
		for i := range p.parts {
			if w := &p.parts[i]; w.seg == s.Segment && w.fall == nil {
				mass, any = mass+p.massOf(w), true
			}
		}
		p.v[s.Mass] = mass
		p.v[s.Value] = math.Min(10, mass/s.Max*10)
		p.v[s.Detected] = b2f(any && mass >= s.Threshold)
	}
}

// massOf is how heavy a workpiece is in g, with what stands on it and what was filled into
// each part of it.
func (p *Plant) massOf(w *part) float64 {
	marks := func(m map[string]float64) float64 {
		g := 0.0
		for _, mark := range p.plan.Scene.Workpieces.Marks {
			g += m[mark.ID] * mark.Mass
		}
		return g
	}
	g := p.kinds[w.kind].Mass + marks(w.marks)
	for _, l := range w.loads {
		g += p.kinds[l.kind].Mass + marks(l.marks)
	}
	return g
}

// updateReaders reads the workpieces in front of each code reader and RFID reader. A code
// reader reads the first workpiece its ray meets, as long as no machine part is in front of
// it, and gives its kind's code or its id (K35). An RFID reader reads the tag of the nearest
// workpiece that carries one, through anything in front of it, and writes store at address
// to it as write comes on (K36).
func (p *Plant) updateReaders() {
	for i := range p.readers {
		r := &p.readers[i]
		hits := p.rayHits(p.hits[:0], r.Origin, r.Dir, r.Reach, false)
		p.hits = hits
		if !r.RFID {
			value := 0.0
			if len(hits) > 0 && hits[0].part >= 0 {
				if r.ID {
					value = float64(p.idOf(hits[0]))
				} else {
					value = float64(p.kinds[p.kindOf(hits[0])].Code)
				}
			}
			p.v[r.Value], p.v[r.Detected] = value, b2f(value > 0)
			continue
		}
		write := p.v[r.Write] >= 0.5
		edge := write && !p.writing[i]
		p.writing[i] = write
		tag := slices.IndexFunc(hits, func(h hit) bool { return h.part >= 0 && !h.filling && p.kinds[p.kindOf(h)].Tag > 0 })
		if tag < 0 {
			p.v[r.Present], p.v[r.Tag], p.v[r.Data] = 0, 0, 0
			continue
		}
		h := hits[tag]
		words, address := p.kinds[p.kindOf(h)].Tag, int(math.Round(p.v[r.Address]))
		if edge && address >= 0 && address < words {
			p.writeTag(h, words, address, p.v[r.Store])
		}
		data := p.tagData(h)
		p.v[r.Present], p.v[r.Tag], p.v[r.Data] = 1, float64(p.idOf(h)), 0
		if address >= 0 && address < len(data) {
			p.v[r.Data] = data[address]
		}
	}
}

// idOf is the id of the body a ray meets: the workpiece's, or the load's.
func (p *Plant) idOf(h hit) int {
	w := &p.parts[h.part]
	if h.body == 0 {
		return w.id
	}
	return w.loads[h.body-1].id
}

// tagData are the words on the tag of the body a ray meets.
func (p *Plant) tagData(h hit) []float64 {
	w := &p.parts[h.part]
	if h.body == 0 {
		return w.data
	}
	return w.loads[h.body-1].data
}

// writeTag writes a word to the tag of the body a ray meets, which holds that many words. The
// words are copied first, as a load shares them with the workpiece it came from.
func (p *Plant) writeTag(h hit, words, address int, value float64) {
	data := make([]float64, words)
	copy(data, p.tagData(h))
	data[address] = value
	w := &p.parts[h.part]
	if h.body == 0 {
		w.data = data
		return
	}
	w.loads = slices.Clone(w.loads)
	w.loads[h.body-1].data = data
}
