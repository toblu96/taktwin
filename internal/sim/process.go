package sim

import (
	"maps"
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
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
			if w.fall != nil || !p.becomes(pr, w) {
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
			st.timer += dt
			if pr.Fixes {
				p.pressHome(&p.parts[under], st.timer/pr.Time)
			}
			if st.timer >= pr.Time-1e-9 {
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

// becomes reports whether process pr works on workpiece w: always, unless it makes of w a kind
// that the set does not have.
func (p *Plant) becomes(pr *model.ProcessPlan, w *part) bool {
	if pr.Becomes == "" {
		return true
	}
	_, ok := p.kinds[model.KindBecomes(pr.Becomes, w.kind)]
	return ok
}

// pressHome pushes what stands proud of its seat on workpiece w, and what is on it, that far
// home, from 0 when the press starts to 1 when it is done, but never past how tight w is (K41).
func (p *Plant) pressHome(w *part, done float64) {
	if !slices.ContainsFunc(w.loads, func(l load) bool { return l.proud > 0 && l.bond == rests }) {
		return
	}
	w.loads = slices.Clone(w.loads)
	for k := range w.loads {
		l := &w.loads[k]
		if l.proud <= 0 || l.bond != rests {
			continue
		}
		left := 0.0
		if done < 1 {
			left = math.Min(l.proud, p.kinds[l.kind].Onto.Press*(1-done))
		}
		if l.on < 0 {
			// A tight bore stops what is pressed into it short of home.
			left = math.Max(left, math.Min(l.proud, p.kinds[w.kind].Tight))
		}
		d := l.proud - left
		with := map[int]bool{k: true}
		for m := k; m < len(w.loads); m++ {
			if with[m] || with[w.loads[m].on] && w.loads[m].on >= 0 {
				with[m] = true
				w.loads[m].off.Z -= d
			}
		}
		l.proud = left
	}
}
