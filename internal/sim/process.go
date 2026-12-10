package sim

import (
	"maps"
	"slices"
)

// updateProcesses works on the workpieces under processes that are on. A process works on a
// workpiece once each time it is switched on, and is done with it until it is switched off. It
// leaves its mark, or fixes all that rests on the workpiece, as a press does. One with a rate
// instead adds to its mark for as long as it is on.
func (p *Plant) updateProcesses(dt float64) {
	for k := range p.plan.Processes {
		pr, st := &p.plan.Processes[k], &p.works[k]
		under := -1
		for i := range p.parts {
			w := &p.parts[i]
			if w.fall != nil {
				continue
			}
			c := p.world(w)
			if top := c.Z + p.heightOf(w); p.footOf(w).middle(pr.Origin.X, pr.Origin.Y) && top <= pr.Origin.Z+0.5 && top >= pr.Origin.Z-pr.Reach {
				under = i
				break
			}
		}
		id := 0
		if under >= 0 {
			id = p.parts[under].id
		}
		on := p.v[pr.On] >= 0.5
		if pr.Rate > 0 {
			// Fills for as long as it is on, as a valve while it is open (K41).
			if on && under >= 0 {
				w := &p.parts[under]
				marks := maps.Clone(w.marks)
				if marks == nil {
					marks = map[string]float64{}
				}
				marks[pr.Mark] += pr.Rate * dt
				w.marks = marks
				p.overflow(w, pr.Mark)
			}
			p.v[pr.Busy], p.v[pr.Done] = b2f(on && under >= 0), 0
			continue
		}
		if id != st.id || !on {
			*st = work{id: id}
		}
		if on && under >= 0 && !st.done {
			if st.timer += dt; st.timer >= pr.Time-1e-9 {
				w := &p.parts[under]
				if pr.Mark != "" {
					marks := maps.Clone(w.marks)
					if marks == nil {
						marks = map[string]float64{}
					}
					if pr.Adds {
						marks[pr.Mark] += pr.Amount
					} else {
						marks[pr.Mark] = pr.Amount
					}
					w.marks = marks
					p.overflow(w, pr.Mark)
				}
				p.rework(pr, w)
				if pr.Fixes {
					w.loads = slices.Clone(w.loads)
					for k := range w.loads {
						if w.loads[k].bond == rests {
							w.loads[k].bond = pressed
						}
					}
				}
				st.done = true
			}
		}
		p.v[pr.Busy] = b2f(on && under >= 0 && !st.done)
		p.v[pr.Done] = b2f(under >= 0 && st.done)
	}
}
