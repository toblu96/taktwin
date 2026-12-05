package sim

import (
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

// updateSafety opens a safety relay while its reset holds, and closes it while its set does.
func (p *Plant) updateSafety() {
	p.cut = false
	for i := range p.plan.Safety {
		s := &p.plan.Safety[i]
		switch {
		case s.Reset(p.v) >= 0.5:
			p.v[s.OK] = 0
		case s.Set(p.v) >= 0.5:
			p.v[s.OK] = 1
		}
		p.cut = p.cut || p.v[s.OK] < 0.5
	}
}

// updateLogic works out the states of logic devices, in the order the modules declare them,
// so that one can read another above it in the same step.
func (p *Plant) updateLogic(dt float64) {
	for i := range p.plan.Logic {
		l := &p.plan.Logic[i]
		on := p.v[l.On] >= 0.5
		want := on
		if l.Expr != nil {
			p.v[l.Value] = l.Expr(p.v)
			want = p.v[l.Value] >= 0.5
		} else if l.Reset(p.v) >= 0.5 {
			want = false
		} else if l.Set(p.v) >= 0.5 {
			want = true
		}
		if want == on {
			p.waits[i] = 0
		} else {
			delay := l.OnDelay
			if !want {
				delay = l.OffDelay
			}
			if p.waits[i] += dt; p.waits[i] >= delay-1e-9 {
				on, p.waits[i] = want, 0
			}
		}
		p.v[l.On] = b2f(on)
		if l.Expr == nil {
			p.v[l.Value] = p.v[l.On]
		}
		// A device input that the PLC drives follows the PLC.
		if l.Drives >= 0 && !p.plcOut[l.Drives] {
			p.v[l.Drives] = p.v[l.On]
		}
	}
}

// copyNets feeds nets from the device states that drive them.
func (p *Plant) copyNets() {
	for i := range p.plan.Copies {
		c := &p.plan.Copies[i]
		if c.From < 0 {
			p.v[c.To] = b2f(c.Constant)
		} else if c.Analog {
			p.v[c.To] = p.v[c.From]
		} else {
			p.v[c.To] = b2f((p.v[c.From] >= 0.5) != c.Invert)
		}
	}
}

// updateMotors applies the function table of the DC motor controller: one
// direction input runs the motor, both brake it, none lets it stop. Creep speed
// is half of the set speed.
func (p *Plant) updateMotors() {
	for i := range p.plan.Motors {
		m := &p.plan.Motors[i]
		cw, ccw := p.v[m.Clockwise] >= 0.5, p.v[m.Counterclockwise] >= 0.5
		p.v[m.Forward] = b2f(cw && !ccw)
		p.v[m.Backward] = b2f(ccw && !cw)
		p.v[m.Running] = b2f(cw != ccw)
		p.v[m.Ready] = 1
		p.v[m.Factor] = 1
		if p.v[m.Creep] >= 0.5 {
			p.v[m.Factor] = 0.5
		}
	}
}

// updateAxes moves each axis while one of its inputs is on, as far as there is room. A
// positioning axis drives to the target of its record as its go input comes on.
func (p *Plant) updateAxes(dt float64) {
	for i := range p.plan.Axes {
		a := &p.plan.Axes[i]
		fwd, back := p.v[a.Forward] >= 0.5, p.v[a.Backward] >= 0.5
		pos := p.v[a.Position]
		if p.cut && a.Go >= 0 {
			// Without power its drive stops where it is, and forgets where it was going.
			p.goals[i] = math.NaN()
			p.v[a.Done] = 0
			p.goes[i] = p.v[a.Go] >= 0.5
			continue
		}
		if a.Go >= 0 {
			if goes := p.v[a.Go] >= 0.5; goes != p.goes[i] {
				p.goes[i] = goes
				if record := p.record(a); goes && a.Setpoint >= 0 {
					p.goals[i] = math.Max(0, math.Min(a.Stroke, p.v[a.Setpoint])) / a.Stroke
					p.v[a.Done] = 0
				} else if goes && record < len(a.Targets) {
					p.goals[i] = a.Targets[record] / a.Stroke
					p.v[a.Done] = 0
				}
			}
			if math.IsNaN(p.goals[i]) && fwd != back {
				p.v[a.Done] = 0
			}
			// Without enable its controller holds it where it is.
			if a.Enable >= 0 {
				enabled := p.v[a.Enable] >= 0.5
				p.v[a.Ready], p.v[a.Homed], p.v[a.Error] = b2f(enabled), 1, 0
				if !enabled {
					fwd, back = false, false
				}
			}
		}
		// A goal, from a record or from a controller that drives the axis, wins over its inputs.
		if !math.IsNaN(p.goals[i]) && (a.Enable < 0 || p.v[a.Enable] >= 0.5) {
			fwd, back = p.goals[i] > pos, p.goals[i] < pos
		}
		to := pos
		switch {
		case fwd && !back:
			to = pos + dt/a.Travel
		case back && !fwd:
			to = pos - dt/a.Travel
		}
		if goal := p.goals[i]; !math.IsNaN(goal) && (fwd && to >= goal || back && to <= goal || !fwd && !back && (a.Enable < 0 || p.v[a.Enable] >= 0.5)) {
			to = goal
		}
		if !a.Wrap {
			to = math.Max(0, math.Min(1, to))
		}
		reached := pos
		if dt > 0 {
			reached = p.travel(a.Position, a.Position, pos, to)
		}
		if a.Wrap {
			reached -= math.Floor(reached)
		}
		p.v[a.Position] = reached
		p.v[a.Value] = reached * a.Stroke
		p.v[a.Moving] = b2f(reached != pos)
		p.v[a.Start] = b2f(!a.Wrap && reached == 0)
		p.v[a.End] = b2f(!a.Wrap && reached == 1)
		if goal := p.goals[i]; !math.IsNaN(goal) && reached == goal {
			p.goals[i] = math.NaN()
			if a.Done >= 0 {
				p.v[a.Done] = 1
			}
		}
	}
}

// record is the target that a positioning axis's record inputs select.
func (p *Plant) record(a *model.AxisPlan) int {
	n := 0
	for bit, state := range a.Records {
		if p.v[state] >= 0.5 {
			n |= 1 << bit
		}
	}
	return n
}

func (p *Plant) updateCylinders(dt float64) {
	for i := range p.plan.Cylinders {
		c := &p.plan.Cylinders[i]
		target := p.target(c, dt == 0)
		pos := p.v[c.Position]
		if dt > 0 {
			if target {
				to := math.Min(1, pos+dt/c.Travel)
				// A stop in its path holds it there on its way out.
				if c.Stop >= 0 && p.v[c.Stop] >= 0.5 && pos <= c.StopAt+1e-9 {
					to = math.Min(to, c.StopAt)
				}
				pos = p.travel(c.Position, c.Position, pos, to)
			} else {
				pos = p.travel(c.Position, c.Position, pos, math.Max(0, pos-dt/c.Travel))
			}
		}
		p.v[c.Extended] = b2f(pos == 1)
		p.v[c.Retracted] = b2f(pos == 0)
		p.v[c.Commanded] = b2f(target)
		p.v[c.Midway] = b2f(pos >= 0.5)
	}
}

// travel moves a cylinder or axis from one position towards the next, as far as there is
// room for what it moves, and returns where it got. state is what the joints follow, and
// position the cylinder's or axis's own position.
func (p *Plant) travel(state, position int, from, to float64) float64 {
	p.v[state] = to
	m, moves := p.moves[state]
	if from == to || !moves {
		return to
	}
	p.v[state] = from
	p.refreshTips()
	p.before = p.before[:0]
	p.pairs(&m, func(gap float64, _ contact) bool {
		p.before = append(p.before, gap)
		return false
	})
	p.v[state] = to
	p.refreshTips()
	first, pressed := p.pressed(&m)
	for tries := 0; pressed && tries < len(p.parts); tries++ {
		if first.solid < 0 || first.part < 0 || !p.plan.Solids[first.solid].Shoves || !p.shove(first.part, &p.plan.Solids[first.solid]) {
			break
		}
		first, pressed = p.pressed(&m)
	}
	if !pressed {
		return to
	}
	reachable := from
	for range contactSteps {
		mid := (reachable + to) / 2
		p.v[state] = mid
		p.refreshTips()
		if _, pressed := p.pressed(&m); pressed {
			to = mid
		} else {
			reachable = mid
		}
	}
	p.v[state] = reachable
	p.refreshTips()
	switch {
	case first.solid >= 0 && first.part >= 0 && p.isJaw(position):
		p.stalled[position] = first.part // gripping, or it will say so
	case p.limited[position]:
		// Its pressure regulator lets it stop gently on what it presses on.
	default:
		p.report(first)
	}
	return reachable
}

// shove pushes a workpiece back along its transport until it is clear of a solid, and takes
// along what it runs into. It goes back and not forward, as what comes down between two
// workpieces has to end up in front of the second. On a transport with a width it goes away
// from the solid, also across, and one that falls is pushed on level as it falls, as off the
// edge it was shoved over. It reports whether that worked.
func (p *Plant) shove(i int, solid *model.SolidPlan) bool {
	w := p.parts[i]
	if w.fall != nil {
		return p.shoveFalling(i, solid)
	}
	if _, held := p.carrier[w.seg]; held {
		return false
	}
	// Back along its transport, or on one with a width, away from the middle of the solid,
	// also across it.
	along, across := -1.0, 0.0
	seg := p.segments[w.seg].SegmentPlan
	if seg.Width > 0 {
		c, m := p.world(&w), solidBox(solid, p.v).center()
		t, l := level(unitOf(model.PointOn(seg, w.s-0.5), model.PointOn(seg, w.s+0.5))), leftOf(seg, w.s)
		dx, dy := c.X-m.X, c.Y-m.Y
		along, across = dx*t.X+dy*t.Y, dx*l.X+dy*l.Y
		if n := math.Hypot(along, across); n > 1e-9 {
			along, across = along/n, across/n
		} else {
			along, across = -1, 0
		}
	}
	for d := shoveStep; d <= shoveLimit && w.s+along*d >= 0; d += shoveStep {
		c := w
		c.s, c.across = w.s+along*d, w.across+across*d
		if p.gapOf(solid, &c) >= -touching {
			p.parts[i].s, p.parts[i].across = c.s, c.across
			p.bump(i)
			p.offSide(i)
			return true
		}
	}
	return false
}

// shoveFalling pushes a falling workpiece level, away from the middle of a solid, until it is
// clear of it.
func (p *Plant) shoveFalling(i int, solid *model.SolidPlan) bool {
	f := p.parts[i].fall
	m := solidBox(solid, p.v).center()
	d := level(model.Point{X: f.at.X - m.X, Y: f.at.Y - m.Y})
	if d == (model.Point{}) {
		return false
	}
	at := f.at
	for step := shoveStep; step <= shoveLimit; step += shoveStep {
		f.at = model.Point{X: at.X + d.X*step, Y: at.Y + d.Y*step, Z: at.Z}
		if p.gapOf(solid, &p.parts[i]) >= -touching {
			return true
		}
	}
	f.at = at
	return false
}

// bump moves workpieces back, out of the way of one that was just shoved.
func (p *Plant) bump(i int) {
	for j := range p.parts {
		if j == i || p.parts[j].seg != p.parts[i].seg || p.parts[j].fall != nil || p.parts[j].s > p.parts[i].s {
			continue
		}
		if gap := p.partsGap(&p.parts[i], &p.parts[j]); gap < -touching {
			p.parts[j].s = math.Max(0, p.parts[j].s+gap)
			p.bump(j)
		}
	}
}

// target returns the end position a cylinder's valve drives it to. A monostable
// valve follows its coil and returns when it drops; a bistable one keeps the last
// position when neither or both coils are on.
func (p *Plant) target(c *model.CylinderPlan, atRest bool) bool {
	if c.Bistable {
		extend, retract := p.v[c.Extend] >= 0.5, p.v[c.Retract] >= 0.5
		if extend != retract {
			return extend
		}
		if atRest {
			return c.RestOut
		}
		return p.v[c.Commanded] >= 0.5
	}
	if c.RestOut {
		return p.v[c.Retract] < 0.5
	}
	return p.v[c.Extend] >= 0.5
}
