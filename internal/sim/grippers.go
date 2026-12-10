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

// frame is the axes x, y and z of a gripper's tip in the station, of unit length.
type frame [3]model.Point

// to turns a direction in the frame into the station.
func (f frame) to(v model.Point) model.Point {
	return model.Point{
		X: f[0].X*v.X + f[1].X*v.Y + f[2].X*v.Z,
		Y: f[0].Y*v.X + f[1].Y*v.Y + f[2].Y*v.Z,
		Z: f[0].Z*v.X + f[1].Z*v.Y + f[2].Z*v.Z,
	}
}

// from turns a direction in the station into the frame.
func (f frame) from(v model.Point) model.Point {
	return model.Point{X: dot(v, f[0]), Y: dot(v, f[1]), Z: dot(v, f[2])}
}

// refreshTips works out where each gripper's tip is, and how it is turned.
func (p *Plant) refreshTips() {
	for g := range p.plan.Grippers {
		tip := &p.plan.Grippers[g].Tip
		o := tip.Point(p.v)
		p.tips[g] = o
		for k, e := range []model.Point{{X: 1}, {Y: 1}, {Z: 1}} {
			a := tip.Apply(e, p.v)
			p.frames[g][k] = model.Point{X: a.X - o.X, Y: a.Y - o.Y, Z: a.Z - o.Z}
		}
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
	if _, held := p.holder(w.seg); held || w.fall != nil {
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
// within sealGap of the tip, so that the vacuum holds it, whatever kind it is. Under its
// middle there only has to be the workpiece, as the cup also seals round a blind bore. It
// gives the body under the middle of the cup, -1 for the workpiece itself. The whole lip has
// to lie on what the cup then lifts: lying on a box that rests on a pallet and on the pallet
// beside it, it holds nothing, rather than lifting one by the other.
func (p *Plant) seals(g int, w *part) (int, bool) {
	tip, sealed, under := p.tips[g], true, []int{}
	p.lip(g, func(x, y float64) {
		t, of, ok := p.surfaceAt(w, x, y)
		middle := len(under) == 0
		sealed = sealed && ok && (middle || math.Abs(t-tip.Z) <= sealGap)
		under = append(under, of)
	})
	if !sealed {
		return 0, false
	}
	base, with := p.lifted(w, under[0])
	for _, of := range under {
		if base >= 0 && (of < 0 || !with[of]) {
			return 0, false
		}
	}
	return under[0], true
}

// sealGap is how far a surface may be from the lip of a suction cup that holds on it: its
// bellows give that much.
const sealGap = 1.0 // mm

// updateGrippers picks up what the jaws close on and sets it down as they open. Jaws that
// close on a workpiece they cannot hold have hit it.
func (p *Plant) updateGrippers(dt float64) {
	p.refreshTips()
	for g := range p.plan.Grippers {
		grip := &p.plan.Grippers[g]
		holding := false
		for i := range p.parts {
			holding = holding || (p.parts[i].seg == grip.Segment && p.parts[i].fall == nil)
		}
		if grip.Hold >= 0 {
			p.v[grip.Holding] = b2f(p.suck(g, holding, dt))
			continue
		}
		// Jaws whose cylinder has no force, without air or let go free, open as what they hold
		// pushes them apart.
		open := p.v[grip.Open] >= 0.5 || p.free[grip.Position]
		switch {
		case holding && open:
			p.release(g)
			holding = false
		case !holding && !open:
			if i, ok := p.stalled[grip.Position]; ok {
				if k, ok := p.bodyAt(&p.parts[i], p.tips[g], grip.Reach); ok {
					p.take(g, i, k)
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
// on, or while it is on, once it has touched it for its build-up time, and lets go when the
// state drops (K14).
func (p *Plant) suck(g int, holding bool, dt float64) bool {
	grip := &p.plan.Grippers[g]
	on := p.v[grip.Hold] >= 0.5
	switch {
	case holding && !on:
		p.release(g)
		return false
	case holding || !on:
		p.vacuum[g] = 0
		return holding
	}
	i, k, ok := p.touched(g)
	if !ok {
		p.vacuum[g] = 0
		return false
	}
	if p.vacuum[g] += dt; p.vacuum[g] < grip.BuildUp-1e-9 {
		return false
	}
	p.take(g, i, k)
	return true
}

// touched finds what a gripper that holds by a state would hold now: a workpiece, and which
// of its bodies, -1 for itself, that its cup seals on, or that its tip touches from above.
func (p *Plant) touched(g int) (int, int, bool) {
	grip := &p.plan.Grippers[g]
	tip := p.tips[g]
	for i := range p.parts {
		w := &p.parts[i]
		if _, carried := p.holder(w.seg); carried || w.fall != nil || grip.Metal && !p.kinds[w.kind].Metal {
			continue
		}
		if grip.Cup > 0 {
			if k, ok := p.seals(g, w); ok {
				return i, k, true
			}
			continue
		}
		if top := p.world(w).Z + p.heightOf(w); p.reaches(w, tip, grip.Reach) && tip.Z >= top-1 && tip.Z <= top+grip.Reach {
			_, k, _ := p.surfaceAt(w, tip.X, tip.Y)
			return i, k, true
		}
	}
	return 0, 0, false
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
		if jaw(grip, &p.plan.Solids[s]) {
			return s
		}
	}
	return 0
}

// jawOf tells whether solid s moves with the jaws of gripper g. They touch what the gripper
// holds, as that is how they hold it, so what it carries does not hit them, also as it is
// turned between them.
func (p *Plant) jawOf(g, s int) bool {
	return jaw(&p.plan.Grippers[g], &p.plan.Solids[s])
}

// jaw tells whether a solid moves with the jaws of a gripper.
func jaw(grip *model.GripperPlan, s *model.SolidPlan) bool {
	if grip.Position < 0 {
		return false
	}
	for _, l := range s.Chain.Joints() {
		if l.State == grip.Position {
			return true
		}
	}
	return false
}

// release sets a held workpiece down: into a nest under it, onto a workpiece it goes onto, or
// on the straight transport or surface right below it, in that order (K16). With nothing there
// it falls, which counts as lost.
func (p *Plant) release(g int) {
	grip := &p.plan.Grippers[g]
	for i := range p.parts {
		w := &p.parts[i]
		if w.seg != grip.Segment || w.fall != nil {
			continue
		}
		c := p.world(w)
		heading := p.headingOf(w)
		laid, lying := p.laid(i)
		w = &p.parts[i]
		if lying {
			// It lies on its side from now on: under its middle is where it is.
			c, heading = laid, w.dir
		} else if p.nest(i, c, c.Z-grip.Reach-2, c.Z+2) || p.joinOnto(i, c, grip.Reach+2) {
			return
		}
		best, bestS, ok := p.surfaceBelow(c, grip.Reach, -1)
		if !ok {
			w.fall, w.dir = &fall{at: c, dir: model.Point{X: 1}}, heading
			if d, edge := p.edgeUnder(w, c); edge && !lying {
				w.fall.dir, w.fall.velocity, w.fall.over = d, model.Point{X: d.X * tipSpeed / 4, Y: d.Y * tipSpeed / 4}, true
			}
			return
		}
		w.seg, w.s, w.off, w.dir = best, bestS, model.Point{}, heading
		return
	}
}

// laid lays workpiece i, which a gripper sets down, on its side, where it is a round one that
// can lie so, with nothing on it, turned between 45° and 135°: it spills what is in it, and lies with its axis
// level the way it pointed, from its base to its top. It gives the point under its middle
// (K12).
func (p *Plant) laid(i int) (model.Point, bool) {
	w := &p.parts[i]
	if !p.liesOnItsSide(w.kind) || len(w.loads) > 0 {
		return model.Point{}, false
	}
	base, up, h := p.world(w), p.upOf(w), p.kindHeight(w.kind)
	if math.Abs(up.Z) > math.Cos(math.Pi/4) {
		return model.Point{}, false
	}
	mid := model.Point{X: base.X + up.X*h/2, Y: base.Y + up.Y*h/2, Z: base.Z + up.Z*h/2 - p.radiusOf(w.kind)}
	if w.upsideDown {
		up = model.Point{X: -up.X, Y: -up.Y, Z: -up.Z}
	}
	axis := level(up)
	p.spill(i, axis, model.Point{})
	w = &p.parts[i]
	w.side, w.upsideDown, w.dir, w.up = true, false, axis, model.Point{}
	return mid, true
}

// edgeUnder tells whether a workpiece set down with its base at c, its middle over nothing,
// still has a surface under part of its footprint, and gives the level way from there to its
// middle, which it tips over the edge to (K12).
func (p *Plant) edgeUnder(w *part, c model.Point) (model.Point, bool) {
	f := p.footOf(w)
	var sum model.Point
	n := 0
	try := func(x, y float64) {
		if _, ok := p.supportAt(model.Point{X: x, Y: y, Z: c.Z}, 2, 40, -1); ok {
			sum, n = model.Point{X: sum.X + x, Y: sum.Y + y}, n+1
		}
	}
	if f.round() {
		for k := range 16 {
			a := 2 * math.Pi * float64(k) / 16
			try(f.x+0.9*f.r*math.Cos(a), f.y+0.9*f.r*math.Sin(a))
		}
	} else {
		for _, a := range []float64{-0.9, 0, 0.9} {
			for _, b := range []float64{-0.9, 0, 0.9} {
				try(f.x+a*f.a*f.ux-b*f.b*f.uy, f.y+a*f.a*f.uy+b*f.b*f.ux)
			}
		}
	}
	if n == 0 {
		return model.Point{}, false
	}
	d := level(model.Point{X: c.X - sum.X/float64(n), Y: c.Y - sum.Y/float64(n)})
	return d, d != (model.Point{})
}
