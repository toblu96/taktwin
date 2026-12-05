package sim

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

func (p *Plant) isJaw(position int) bool {
	for g := range p.plan.Grippers {
		if p.plan.Grippers[g].Position == position {
			return true
		}
	}
	return false
}

func (p *Plant) refreshTips() {
	for g := range p.plan.Grippers {
		tip := &p.plan.Grippers[g].Tip
		p.tips[g] = tip.Point(p.v)
		ahead := tip.Apply(model.Point{X: 1}, p.v)
		p.turns[g] = math.Atan2(ahead.Y-p.tips[g].Y, ahead.X-p.tips[g].X)
	}
}

// cupLip is how many points round its lip a suction cup touches a surface with, besides
// its middle.
const cupLip = 12

// cupGap returns how far the lip of suction cup g is above the surface of workpiece i
// below it, and below zero how far it went into it. Where it is not over the workpiece, or
// the workpiece is held or falling, they cannot meet.
func (p *Plant) cupGap(g, i int) float64 {
	w := &p.parts[i]
	if _, held := p.carrier[w.seg]; held || w.fall != nil {
		return math.Inf(1)
	}
	tip := p.tips[g]
	top, over := p.lipTop(g, w)
	if !over {
		return math.Inf(1)
	}
	return tip.Z - top
}

// lipTop returns the highest surface of a workpiece under the lip of suction cup g, which
// is what the cup comes down onto, and whether the lip is over it at all.
func (p *Plant) lipTop(g int, w *part) (float64, bool) {
	top, over := math.Inf(-1), false
	p.lip(g, func(x, y float64) {
		if t, ok := p.topAt(w, x, y); ok {
			top, over = math.Max(top, t), true
		}
	})
	return top, over
}

// lip calls at with the middle of suction cup g and points round its lip.
func (p *Plant) lip(g int, at func(x, y float64)) {
	tip, r := p.tips[g], p.plan.Grippers[g].Cup/2
	at(tip.X, tip.Y)
	for k := range cupLip {
		a := 2 * math.Pi * float64(k) / cupLip
		at(tip.X+r*math.Cos(a), tip.Y+r*math.Sin(a))
	}
}

// seals tells whether suction cup g lies flat on a workpiece: its whole lip on its surface,
// within sealGap of the tip, so that the vacuum holds it, whatever kind it is. A load that
// only rests on the workpiece, such as a box on a pallet, is not part of it: lying on one, the
// cup holds nothing rather than lifting the pallet by it.
func (p *Plant) seals(g int, w *part) bool {
	tip, sealed := p.tips[g], true
	p.lip(g, func(x, y float64) {
		t, of, ok := p.surfaceAt(w, x, y)
		sealed = sealed && ok && math.Abs(t-tip.Z) <= sealGap && (of < 0 || !p.loose(w.loads[of]))
	})
	return sealed
}

// sealGap is how far a surface may be from the lip of a suction cup that holds on it: its
// bellows give that much.
const sealGap = 1.0 // mm

// updateGrippers picks up what the jaws close on and sets it down as they open. Jaws that
// close on a workpiece they cannot hold have hit it.
func (p *Plant) updateGrippers() {
	p.refreshTips()
	for g := range p.plan.Grippers {
		grip := &p.plan.Grippers[g]
		holding := false
		for i := range p.parts {
			holding = holding || (p.parts[i].seg == grip.Segment && p.parts[i].fall == nil)
		}
		if grip.Hold >= 0 {
			p.v[grip.Holding] = b2f(p.suck(g, holding))
			continue
		}
		open := p.v[grip.Open] >= 0.5
		switch {
		case holding && open:
			p.release(g)
			holding = false
		case !holding && !open:
			if i, ok := p.stalled[grip.Position]; ok {
				if p.canHold(g, i) {
					w := &p.parts[i]
					c, tip := p.world(w), p.tips[g]
					w.off = turned(model.Point{X: c.X - tip.X, Y: c.Y - tip.Y, Z: c.Z - tip.Z}, -p.turns[g])
					w.dir = turned(p.headingOf(w), -p.turns[g])
					w.seg, w.s, w.across = grip.Segment, 0, 0
					holding = true
				} else {
					c := met()
					c.part, c.solid = i, p.solidOf(grip)
					p.report(c)
				}
			}
		}
		p.v[grip.Holding] = b2f(holding)
	}
}

// suck runs a gripper that holds while its state is on, such as a suction cup, and reports
// whether it holds a workpiece: it takes one its tip touches from above as the state comes
// on, or while it is on, and lets go when the state drops.
func (p *Plant) suck(g int, holding bool) bool {
	grip := &p.plan.Grippers[g]
	on := p.v[grip.Hold] >= 0.5
	switch {
	case holding && !on:
		p.release(g)
		return false
	case holding || !on:
		return holding
	}
	tip := p.tips[g]
	for i := range p.parts {
		w := &p.parts[i]
		if _, carried := p.carrier[w.seg]; carried || w.fall != nil || grip.Metal && !p.kinds[w.kind].Metal {
			continue
		}
		c := p.world(w)
		top := c.Z + p.heightOf(w)
		if grip.Cup > 0 && p.seals(g, w) || grip.Cup == 0 && p.reaches(w, tip, grip.Reach) && tip.Z >= top-1 && tip.Z <= top+grip.Reach {
			w.off = turned(model.Point{X: c.X - tip.X, Y: c.Y - tip.Y, Z: c.Z - tip.Z}, -p.turns[g])
			w.dir = turned(p.headingOf(w), -p.turns[g])
			w.seg, w.s, w.across = grip.Segment, 0, 0
			return true
		}
	}
	return false
}

// canHold tells whether a workpiece is between a gripper's jaws.
func (p *Plant) canHold(g, i int) bool {
	grip := &p.plan.Grippers[g]
	w, tip := &p.parts[i], p.tips[g]
	c := p.world(w)
	return p.reaches(w, tip, grip.Reach) && tip.Z >= c.Z && tip.Z <= c.Z+p.heightOf(w)
}

// reaches tells whether a gripper's tip is over a workpiece: within reach of the axis of a
// round one, or over a block.
func (p *Plant) reaches(w *part, tip model.Point, reach float64) bool {
	f := p.footOf(w)
	if f.round() {
		return math.Hypot(f.x-tip.X, f.y-tip.Y) <= reach
	}
	return f.contains(tip.X, tip.Y, 0)
}

// solidOf returns a solid moved by a gripper's jaws, to name it in a report.
func (p *Plant) solidOf(grip *model.GripperPlan) int {
	for s := range p.plan.Solids {
		for _, l := range p.plan.Solids[s].Chain.Links {
			if l.Joint && l.State == grip.Position {
				return s
			}
		}
	}
	return 0
}

// release puts a held workpiece on the straight transport or surface right below it. With
// nothing there it falls, which counts as lost.
func (p *Plant) release(g int) {
	grip := &p.plan.Grippers[g]
	for i := range p.parts {
		w := &p.parts[i]
		if w.seg != grip.Segment || w.fall != nil {
			continue
		}
		c := p.world(w)
		if p.joinOnto(i, c, grip.Reach+2) {
			return
		}
		heading := p.headingOf(w)
		best, bestS, ok := p.surfaceBelow(c, grip.Reach, -1)
		if !ok {
			w.fall, w.dir = &fall{at: c, dir: model.Point{X: 1}}, heading
			return
		}
		w.seg, w.s, w.off, w.dir = best, bestS, model.Point{}, heading
		return
	}
}
