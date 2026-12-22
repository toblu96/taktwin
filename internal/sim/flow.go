package sim

import (
	"maps"
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

// feed is what a source keeps between steps: whether its input put was on, how long until it
// puts the next one by its time, whether one is due, how many it has put, which kind comes
// next in turn, and its random numbers, the same each run.
type feed struct {
	was   bool
	timer float64
	due   bool
	count int
	turn  int
	seed  uint64
}

// updateSources puts new workpieces where sources are due to, each as soon as there is room
// (K39).
func (p *Plant) updateSources(dt float64) {
	for k := range p.plan.Sources {
		s, f := &p.plan.Sources[k], &p.feeds[k]
		put := p.v[s.Put] >= 0.5
		if put && !f.was {
			f.due = true
		}
		f.was = put
		if s.Every > 0 {
			if f.timer -= dt; f.timer <= 1e-9 {
				f.due = true
				f.timer += s.Every
			}
		}
		empty := s.Max > 0 && f.count >= s.Max
		if f.due && !empty && p.feed(s, f) {
			f.due = false
			f.count++
			empty = s.Max > 0 && f.count >= s.Max
		}
		if empty {
			f.due = false
		}
		p.v[s.Count], p.v[s.Waiting], p.v[s.Empty] = float64(f.count), b2f(f.due), b2f(empty)
	}
}

// feed puts the next workpiece of a source with its base at its origin, unless another one is
// in the way or nearer than the source's gap. It falls from there, and so lands on the transport right under it at once, or
// on what it meets on its way down.
func (p *Plant) feed(s *model.SourcePlan, f *feed) bool {
	at := s.Chain.Apply(s.Origin, p.v)
	n := f.turn % len(s.Kinds)
	seed := f.seed
	if s.Random {
		seed = seed*6364136223846793005 + 1442695040888963407
		n = int(seed>>33) % len(s.Kinds)
	}
	w := part{kind: s.Kinds[n], fall: &fall{at: at}}
	if s.Heading != (model.Point{}) {
		to := s.Chain.Apply(model.Point{X: s.Origin.X + s.Heading.X, Y: s.Origin.Y + s.Heading.Y, Z: s.Origin.Z + s.Heading.Z}, p.v)
		w.dir = level(model.Point{X: to.X - at.X, Y: to.Y - at.Y})
	} else if seg, _, ok := p.surfaceBelow(at, p.radius, -1); ok {
		sp := p.segments[seg].SegmentPlan
		w.dir = level(model.Point{X: sp.To.X - sp.From.X, Y: sp.To.Y - sp.From.Y})
	}
	if w.dir == (model.Point{}) {
		w.dir = model.Point{X: 1}
	}
	room := math.Max(placeRoom, s.Gap)
	near := p.spanOf(&w)
	for i := range p.parts {
		// The span is cheap to look at, and no nearer than the workpiece.
		if p.parts[i].gone || near.gapToSpan(p.spanOf(&p.parts[i])) >= room {
			continue
		}
		if p.partsGap(&w, &p.parts[i]) < room {
			return false
		}
	}
	f.turn, f.seed = f.turn+1, seed
	p.nextID++
	w.id = p.nextID
	p.parts = append(p.parts, w)
	return true
}

// updateSinks takes away the workpieces whose middle is in the box of a sink, resting there or
// falling through it, with all that is on them, and counts them (K40).
func (p *Plant) updateSinks() {
	for k := range p.plan.Sinks {
		s := &p.plan.Sinks[k]
		b := chainBox(&s.Chain, s.Min, s.Max, p.v)
		lo, hi := b.bounds()
		for i := range p.within(lo, hi) {
			w := &p.parts[i]
			if _, held := p.holder(w.seg); w.gone || held && w.fall == nil {
				continue
			}
			c := p.world(w)
			c.Z += p.heightOf(w) / 2
			if !b.has(c) {
				continue
			}
			w.gone = true
			p.v[s.Count]++
			p.v[s.Value] = float64(p.kinds[w.kind].Code)
			p.taken[w.kind]++
		}
	}
	p.sweep()
}

// Taken returns how many workpieces of each kind the sinks have taken away since the reset.
func (p *Plant) Taken() map[string]int { return maps.Clone(p.taken) }

// rework changes what a process makes of the workpiece it works on: its kind, and a word of
// its tag (K41).
func (p *Plant) rework(pr *model.ProcessPlan, w *part) {
	if pr.Becomes != "" {
		// A kind the set has no such kind for stays as it is, as a part marked again.
		if _, ok := p.kinds[model.KindBecomes(pr.Becomes, w.kind)]; ok {
			w.kind = model.KindBecomes(pr.Becomes, w.kind)
		}
	}
	if words := p.kinds[w.kind].Tag; pr.Word >= 0 && pr.Word < words {
		data := make([]float64, words)
		copy(data, w.data)
		data[pr.Word] = pr.Amount
		w.data = data
	}
}
