package sim

// A workpiece and what was set onto it form a tree: each load is on the workpiece itself or
// on a load before it, and holds on there by its bond (ADR 0003, K15, K21, K22). Moving the
// workpiece moves the whole tree. A tool takes the topmost body that rests, with all that is
// fixed to it or on it, and leaves the rest where it is.

import (
	"maps"
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

// joinOnto joins workpiece i, set down or dropped with its base at c, onto a workpiece right
// below it, if it goes onto that one's family: a lid onto the middle of the top of a body of
// that family, also one that was set onto another before, no more than above mm below c, or a
// box anywhere onto a pallet or onto what was put on it before. It takes along what was set
// onto it. It is then gone after this step, and the one below carries it.
func (p *Plant) joinOnto(i int, c model.Point, above float64) bool {
	w := &p.parts[i]
	onto := p.kinds[w.kind].Onto
	if onto == nil {
		return false
	}
	for j := range p.parts {
		o := &p.parts[j]
		if _, held := p.holder(o.seg); j == i || held || o.fall != nil || o.gone {
			continue
		}
		var l load
		var ok bool
		if onto.Free {
			if p.kinds[o.kind].Family != onto.Family {
				continue
			}
			l, ok = p.restOn(o, w, c, above)
		} else {
			l, ok = p.seatOn(o, w, c, above)
		}
		if !ok {
			continue
		}
		p.attach(o, w, l)
		switch l.bond {
		case jammed:
			p.note(p.label(w.kind) + " jams on " + p.label(p.body(o, p.world(o), l.on+1).kind))
		case lies:
			p.note(p.label(w.kind) + " lies on " + p.label(p.body(o, p.world(o), l.on+1).kind) + " the wrong way round and does not go on")
		}
		w.gone = true
		if w.fall == nil {
			w.fall = &fall{at: c}
		}
		return true
	}
	return false
}

// label is how people call a kind.
func (p *Plant) label(kind string) string {
	if l := p.kinds[kind].Label; l != "" {
		return l
	}
	return kind
}

// bondOf is how a kind holds on where it goes onto another one.
func (p *Plant) bondOf(kind string) bond {
	onto := p.kinds[kind].Onto
	switch {
	case onto == nil:
		return pressed
	case onto.Bond == "rests":
		return rests
	case onto.Bond == "fixed":
		return pressed
	case onto.Free:
		return rests
	}
	return pressed
}

// restOn tells where workpiece w, with its base at c, comes to rest on carrier o: on its top,
// or on the highest of what was put on it before that lies under w, if that is no more than
// above mm below c. It gives the load as o carries it.
func (p *Plant) restOn(o, w *part, c model.Point, above float64) (load, bool) {
	of := p.footOf(o)
	if !of.contains(c.X, c.Y, 0) {
		return load{}, false
	}
	wf := p.footOf(w)
	wf.x, wf.y = c.X, c.Y
	top, on := p.ownHeight(o), -1
	for k, l := range o.loads {
		if t := l.off.Z + p.kindHeight(l.kind); p.loadFoot(o, l).gapTo(wf) < -1 && t > top {
			top, on = t, k
		}
	}
	base := p.world(o).Z
	if c.Z < base+top-2 || c.Z > base+top+above {
		return load{}, false
	}
	lx, ly := of.local(c.X, c.Y)
	h := p.headingOf(w)
	return load{kind: w.kind, on: on, off: model.Point{X: lx, Y: ly, Z: top}, dir: model.Point{X: h.X*of.ux + h.Y*of.uy, Y: -h.X*of.uy + h.Y*of.ux}}, true
}

// seatOn tells where workpiece w, with its base at c, goes onto the middle of a body of
// carrier o that is of the family it goes onto: the highest such body that has nothing on its
// middle yet, under c, whose top is no more than above mm below c, or that w already sinks
// into. Within its tolerance of that body's middle, it sinks its depth into it, centred on
// it, or by all but what only a press pushes in (K41). Further off, it jams: it stays where it was set down, on that body's top, tilted away
// from its middle (K21). Where that body lies upside down or on its side, or w itself is
// upside down, it goes on only the right way round: it lies flat on top where it was set
// down (K20).
func (p *Plant) seatOn(o, w *part, c model.Point, above float64) (load, bool) {
	onto := p.kinds[w.kind].Onto
	oc, of := p.world(o), p.footOf(o)
	best, found := load{}, false
	for k := -1; k < len(o.loads); k++ {
		b := p.body(o, oc, k+1)
		if p.kinds[b.kind].Family != onto.Family || p.lidded(o, k) {
			continue
		}
		top := b.z + b.height
		wrongWay := b.upsideDown || k < 0 && o.side || w.upsideDown
		bottom := top - onto.Depth - 2
		if wrongWay {
			bottom = top - 2
		}
		if cv, ok := p.cavityIn(o, k); ok {
			bottom = math.Min(bottom, b.z+cv.floor-2)
		}
		if !b.foot.contains(c.X, c.Y, 0) || c.Z < bottom || c.Z > top+above || found && top-oc.Z <= best.off.Z+onto.Depth-best.proud {
			continue
		}
		seated := b.foot.middle(c.X, c.Y)
		if onto.Tolerance > 0 {
			seated = math.Hypot(c.X-b.foot.x, c.Y-b.foot.y) <= onto.Tolerance
		}
		dir := model.Point{X: 1}
		if k >= 0 {
			dir = o.loads[k].dir
		}
		if in, ok := p.into(o, w, k, b, c); ok {
			best, found = in, true
			continue
		}
		if wrongWay {
			lx, ly := of.local(c.X, c.Y)
			best, found = load{kind: w.kind, on: k, off: model.Point{X: lx, Y: ly, Z: top - oc.Z}, dir: dir, bond: lies}, true
			continue
		}
		if seated {
			lx, ly := of.local(b.foot.x, b.foot.y)
			best, found = load{kind: w.kind, on: k, off: model.Point{X: lx, Y: ly, Z: top - oc.Z - onto.Depth + onto.Press}, dir: dir, proud: onto.Press}, true
			continue
		}
		lx, ly := of.local(c.X, c.Y)
		mx, my := of.local(b.foot.x, b.foot.y)
		away := level(model.Point{X: lx - mx, Y: ly - my})
		sin, cos := math.Sincos(jamTilt)
		best, found = load{kind: w.kind, on: k, off: model.Point{X: lx, Y: ly, Z: top - oc.Z}, dir: dir, bond: jammed,
			up: model.Point{X: away.X * sin, Y: away.Y * sin, Z: cos}}, true
	}
	return best, found
}

// lidded tells whether something already went onto the middle of body k of a workpiece, -1
// for the workpiece itself, rather than into it.
func (p *Plant) lidded(w *part, k int) bool {
	return slices.ContainsFunc(w.loads, func(l load) bool {
		onto := p.kinds[l.kind].Onto
		return l.on == k && onto != nil && !onto.Free && l.bond != inside
	})
}

// cavityIn is the inside of body k of a workpiece, -1 for the workpiece itself, where it is
// cup-shaped and its opening is up.
func (p *Plant) cavityIn(w *part, k int) (cavity, bool) {
	kind := w.kind
	if k >= 0 {
		kind = w.loads[k].kind
	} else if w.upsideDown || w.side {
		return cavity{}, false
	}
	c, ok := p.cavities[kind]
	return c, ok
}

// into tells where workpiece w, with its base at c, goes into the cavity of body k of
// carrier o, whose body is b: where it fits through the narrowest of the inside and its middle
// is over that opening, it lies on the floor, or on the highest of what is in there already
// under it, kept off the wall (K23).
func (p *Plant) into(o, w *part, k int, b body, c model.Point) (load, bool) {
	cv, ok := p.cavityIn(o, k)
	if !ok {
		return load{}, false
	}
	opening := math.Inf(1)
	for _, q := range cv.wall {
		if q[1] > cv.floor {
			opening = math.Min(opening, q[0])
		}
	}
	wf := p.footOf(w)
	r := wf.extent()
	if r > opening-0.5 || math.Hypot(c.X-b.foot.x, c.Y-b.foot.y) > opening {
		return load{}, false
	}
	// Inside, its middle no further from the axis than leaves it clear of the wall.
	d := model.Point{X: c.X - b.foot.x, Y: c.Y - b.foot.y}
	if n, room := math.Hypot(d.X, d.Y), opening-r; n > room {
		d.X, d.Y = d.X*room/n, d.Y*room/n
	}
	wf.x, wf.y = b.foot.x+d.X, b.foot.y+d.Y
	oc, of := p.world(o), p.footOf(o)
	z := b.z - oc.Z + cv.floor
	for _, l := range o.loads {
		if l.on == k && l.bond == inside && p.loadFoot(o, l).gapTo(wf) < -1e-6 {
			z = math.Max(z, l.off.Z+p.kindHeight(l.kind))
		}
	}
	lx, ly := of.local(wf.x, wf.y)
	h := p.headingOf(w)
	return load{kind: w.kind, on: k, off: model.Point{X: lx, Y: ly, Z: z}, dir: model.Point{X: h.X*of.ux + h.Y*of.uy, Y: -h.X*of.uy + h.Y*of.ux}, bond: inside}, true
}

// attach makes workpiece w the load l of carrier o, with what w carries on it in turn. A
// load that jammed stays so; any other holds on as its kind does.
func (p *Plant) attach(o, w *part, l load) {
	l.id, l.marks, l.data, l.upsideDown = w.id, w.marks, w.data, w.upsideDown
	if l.bond != jammed && l.bond != inside && l.bond != lies {
		l.bond = p.bondOf(w.kind)
	}
	at := len(o.loads)
	loads := append(slices.Clone(o.loads), l)
	for _, m := range w.loads {
		xy := turned(model.Point{X: m.off.X, Y: m.off.Y}, math.Atan2(l.dir.Y, l.dir.X))
		m.off = model.Point{X: l.off.X + xy.X, Y: l.off.Y + xy.Y, Z: l.off.Z + m.off.Z}
		m.dir, m.up = turned(m.dir, math.Atan2(l.dir.Y, l.dir.X)), turned(m.up, math.Atan2(l.dir.Y, l.dir.X))
		if m.on < 0 {
			m.on = at
		} else {
			m.on += at + 1
		}
		loads = append(loads, m)
	}
	o.loads = loads
}

// lifted is what a tool lifts that takes hold of body k of a workpiece, -1 for the
// workpiece itself: the topmost body that rests or jammed below it or k itself, with everything fixed
// to that or on it. base is that body, or -1 where the tool lifts the whole workpiece, as
// what it holds is fixed all the way down. with tells for each load whether it goes along.
func (p *Plant) lifted(w *part, k int) (base int, with []bool) {
	base = k
	for base >= 0 && w.loads[base].bond == pressed {
		base = w.loads[base].on
	}
	if base < 0 {
		return -1, nil
	}
	with = make([]bool, len(w.loads))
	with[base] = true
	for m := base + 1; m < len(w.loads); m++ {
		with[m] = w.loads[m].on >= 0 && with[w.loads[m].on]
	}
	return base, with
}

// detach takes load base of workpiece i off it, with the loads that go along, as a
// workpiece of its own at the end of the parts. It gives the new one's index, where its base
// is in the station and the way it points. The caller puts it somewhere.
func (p *Plant) detach(i, base int, with []bool) (int, model.Point, model.Point) {
	w := &p.parts[i]
	l := w.loads[base]
	c, of := p.world(w), p.footOf(w)
	lf := p.loadFoot(w, l)
	at := model.Point{X: lf.x, Y: lf.y, Z: c.Z + l.off.Z}
	heading := level(model.Point{X: l.dir.X*of.ux - l.dir.Y*of.uy, Y: l.dir.X*of.uy + l.dir.Y*of.ux})
	turn := -math.Atan2(l.dir.Y, l.dir.X)
	n := part{id: l.id, kind: l.kind, marks: l.marks, data: l.data, seg: w.seg, s: w.s, across: w.across, dir: heading, upsideDown: l.upsideDown}
	// Where each load that stays or goes is now, by its index before.
	kept, taken := map[int]int{}, map[int]int{base: -1}
	var stays []load
	for m, x := range w.loads {
		switch {
		case m == base:
		case with[m]:
			xy := turned(model.Point{X: x.off.X - l.off.X, Y: x.off.Y - l.off.Y}, turn)
			x.off, x.dir, x.up, x.on = model.Point{X: xy.X, Y: xy.Y, Z: x.off.Z - l.off.Z}, turned(x.dir, turn), turned(x.up, turn), taken[x.on]
			taken[m] = len(n.loads)
			n.loads = append(n.loads, x)
		default:
			if x.on >= 0 {
				x.on = kept[x.on]
			}
			kept[m] = len(stays)
			stays = append(stays, x)
		}
	}
	w.loads = stays
	p.parts = append(p.parts, n)
	return len(p.parts) - 1, at, heading
}

// take lets gripper g hold what it lifts that takes hold of body k of workpiece i, -1 for
// the workpiece itself.
func (p *Plant) take(g, i, k int) {
	c, heading := p.world(&p.parts[i]), p.headingOf(&p.parts[i])
	if base, with := p.lifted(&p.parts[i], k); base >= 0 {
		i, c, heading = p.detach(i, base, with)
	}
	w, tip, f := &p.parts[i], p.tips[g], p.frames[g]
	up := p.upOf(w)
	if w.side {
		// Held, it keeps its way by its tool: its base is half its height back along its axis.
		h, r := p.kindHeight(w.kind), p.radiusOf(w.kind)
		c = model.Point{X: c.X - up.X*h/2, Y: c.Y - up.Y*h/2, Z: c.Z + r}
		w.side = false
	}
	w.off = f.from(model.Point{X: c.X - tip.X, Y: c.Y - tip.Y, Z: c.Z - tip.Z})
	w.dir, w.up = f.from(heading), f.from(up)
	w.seg, w.s, w.across = p.plan.Grippers[g].Segment, 0, 0
}

// bodyAt is the topmost body of a workpiece that jaws at tip close on: one that the tip is
// over, at its height, -1 for the workpiece itself. ok is false where there is none.
func (p *Plant) bodyAt(w *part, tip model.Point, reach float64) (int, bool) {
	c := p.world(w)
	k, ok := -1, false
	for j := range len(w.loads) + 1 {
		b := p.body(w, c, j)
		over := b.foot.contains(tip.X, tip.Y, 0)
		if b.foot.round() {
			over = math.Hypot(b.foot.x-tip.X, b.foot.y-tip.Y) <= reach
		}
		if over && tip.Z >= b.z && tip.Z <= b.z+b.height && (!ok || b.z >= p.body(w, c, k+1).z) {
			k, ok = j-1, true
		}
	}
	return k, ok
}

// spillAngle is how far a cup-shaped workpiece tips before what is in it comes out.
const spillAngle = math.Pi / 2

// spill empties workpiece i as it tips over towards dir, moving at velocity (K25). What was
// filled into it pours into a cup-shaped workpiece under its rim, or into a sink there, or
// is lost. What was put into it, and what only rests or jammed on it, falls off on the side
// it tips to, one after another clear of it and of each other, each where it was across that
// way, with its speed. Anything that does not go into a sink is reported.
func (p *Plant) spill(i int, dir, velocity model.Point) {
	w := &p.parts[i]
	spilt := false
	rim := p.world(w)
	up, h := p.upOf(w), p.kindHeight(w.kind)
	rim = model.Point{X: rim.X + up.X*h + dir.X*p.radiusOf(w.kind), Y: rim.Y + up.Y*h + dir.Y*p.radiusOf(w.kind), Z: rim.Z + up.Z*h}
	into := p.pourInto(i, rim)
	for _, m := range p.plan.Scene.Workpieces.Marks {
		if (m.Fill > 0 || m.Volume > 0) && w.marks[m.ID] > 0 {
			if into >= 0 {
				o := &p.parts[into]
				o.marks = maps.Clone(o.marks)
				if o.marks == nil {
					o.marks = map[string]float64{}
				}
				o.marks[m.ID] += w.marks[m.ID]
				p.overflow(o, m.ID)
			} else if !p.drains(rim) {
				spilt = true
			}
			w.marks = maps.Clone(w.marks)
			delete(w.marks, m.ID)
		}
	}
	out := p.footOf(w).support(dir.X, dir.Y) + 1
	for {
		w = &p.parts[i]
		k := slices.IndexFunc(w.loads, func(l load) bool { return l.bond != pressed })
		if k < 0 {
			break
		}
		c := p.world(w)
		base, with := p.lifted(w, k)
		n, at, heading := p.detach(i, base, with)
		r := p.footOf(&p.parts[n]).extent()
		side := (at.X-c.X)*-dir.Y + (at.Y-c.Y)*dir.X
		out += r
		at = model.Point{X: c.X + dir.X*out - dir.Y*side, Y: c.Y + dir.Y*out + dir.X*side, Z: at.Z}
		out += r + 1
		p.parts[n].fall = &fall{at: at, velocity: velocity, dir: dir}
		p.parts[n].dir = heading
		spilt = spilt || !p.drains(at)
	}
	if spilt {
		p.note(p.label(p.parts[i].kind) + " spills what was in it")
	}
}

// drains says whether what pours out at a point goes into a sink under it, as into the drain
// of a bin a station empties cups over, rather than being lost.
func (p *Plant) drains(at model.Point) bool {
	for k := range p.plan.Sinks {
		s := &p.plan.Sinks[k]
		b := chainBox(&s.Chain, s.Min, s.Max, p.v)
		lo, hi := b.bounds()
		if lo.Z <= at.Z && b.has(model.Point{X: at.X, Y: at.Y, Z: (lo.Z + hi.Z) / 2}) {
			return true
		}
	}
	return false
}

// pourInto finds the highest cup-shaped workpiece, other than from, whose opening is up and
// under a point, for what pours out there to go into, or -1.
func (p *Plant) pourInto(from int, at model.Point) int {
	best, bestZ := -1, math.Inf(-1)
	for j := range p.parts {
		o := &p.parts[j]
		if _, held := p.holder(o.seg); held || j == from || o.gone || o.fall != nil {
			continue
		}
		if _, ok := p.cavityIn(o, -1); !ok {
			continue
		}
		if c := p.world(o); p.footOf(o).contains(at.X, at.Y, 0) && c.Z < at.Z && c.Z > bestZ {
			best, bestZ = j, c.Z
		}
	}
	return best
}

// turnHeld works on what grippers hold as their tools turn it (K17, K25). One tipped as far
// as spillAngle spills what is in it and what only rests on it, and one turned over from then
// on lies upside down, its base at what is now its lower end, and is set down so. One with
// fixed loads keeps its way up, as they would then be below it.
func (p *Plant) turnHeld() {
	for i := 0; i < len(p.parts); i++ {
		w := &p.parts[i]
		if _, held := p.holder(w.seg); !held || w.fall != nil || w.gone {
			continue
		}
		up := p.upOf(w)
		if up.Z > math.Cos(spillAngle)+1e-9 {
			continue
		}
		dir := level(up)
		if dir == (model.Point{}) {
			dir = p.headingOf(w)
		}
		p.spill(i, dir, model.Point{})
		w = &p.parts[i]
		if up.Z < 0 && len(w.loads) == 0 {
			h := p.heightOf(w)
			w.upsideDown = !w.upsideDown
			w.off = model.Point{X: w.off.X + w.up.X*h, Y: w.off.Y + w.up.Y*h, Z: w.off.Z + w.up.Z*h}
			w.up = model.Point{X: -w.up.X, Y: -w.up.Y, Z: -w.up.Z}
		}
	}
}
