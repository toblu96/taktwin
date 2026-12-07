package sim

import (
	"math"
	"slices"

	"github.com/toblu96/taktwin/internal/model"
)

// Mark is a special position of a module that others are lined up with, such as where a
// stopper holds a workpiece or where a gripper comes down, in station coordinates.
type Mark struct {
	Owner string      `json:"owner"`
	Label string      `json:"label"`
	At    model.Point `json:"at"`
}

// Marks finds the special positions of a station at rest: where a part standing in a
// transport stops a workpiece, where a gripper comes down, where a magazine pushes to, where
// a transport branches off another, where one hands its workpieces on, where workpieces
// come and go, and the points that modules declare.
func Marks(plan *model.Plan) []Mark {
	p := New(plan)
	out := []Mark{}
	for i := range plan.Solids {
		s := &plan.Solids[i]
		for j := range plan.Segments {
			seg := &plan.Segments[j]
			// A module's own parts are left out, except one that stays put, as an end stop.
			if seg.Drive < 0 || root(seg.Name) == s.Root && !fixed(s) {
				continue
			}
			if stop, ok := p.holdsAt(s, seg); ok {
				out = append(out, Mark{Owner: s.Root, Label: "Holds a workpiece here", At: model.PointOn(seg, stop)})
			}
		}
	}
	for _, g := range plan.Grippers {
		for _, at := range lowered(&g.Tip, len(plan.States)) {
			out = append(out, Mark{Owner: root(g.Name), Label: "The gripper comes down here", At: at})
		}
	}
	for _, push := range plan.Pushers {
		to := &plan.Segments[push.To]
		out = append(out, Mark{Owner: root(push.Name), Label: "Pushes workpieces to here", At: model.PointOn(to, to.Length)})
	}
	for i := range plan.Segments {
		seg := &plan.Segments[i]
		for _, b := range seg.Branches {
			to := &plan.Segments[b.To]
			out = append(out, Mark{Owner: root(to.Name), Label: "Takes workpieces off here", At: to.From})
		}
		if seg.HandsOver {
			out = append(out, Mark{Owner: root(seg.Name), Label: "Hands workpieces on here", At: seg.To})
		}
		if seg.Capture > 0 {
			out = append(out, Mark{Owner: root(seg.Name), Label: "Centres a workpiece set down here", At: model.PointOn(seg, seg.Length/2)})
		}
		// A nest that rides on a table stops where it stands at rest, for modules to line up with.
		if seg.Rides != nil && !seg.Arc && slices.ContainsFunc(seg.Rides.Joints(), func(l model.ChainLink) bool { return l.Revolute }) {
			out = append(out, Mark{Owner: root(seg.Name), Label: "A nest stops here", At: seg.To})
		}
	}
	for k := range plan.Fixtures {
		f := &plan.Fixtures[k]
		b := chainBox(&f.Chain, f.Min, f.Max, p.v)
		c := b.center()
		lo, _ := b.bounds()
		out = append(out, Mark{Owner: root(f.Name), Label: "Holds a workpiece here while it is on", At: model.Point{X: c.X, Y: c.Y, Z: lo.Z}})
	}
	for k := range plan.Points {
		pt := &plan.Points[k]
		for _, at := range spots(pt, len(plan.States)) {
			out = append(out, Mark{Owner: pt.Root, Label: pt.Label, At: at})
		}
	}
	out = append(out, p.beamMarks()...)
	for _, d := range p.dists {
		if at, ok := p.below(d.Origin, d.Max); ok {
			out = append(out, Mark{Owner: root(nameOfState(plan, d.Distance)), Label: "A distance sensor measures here", At: at})
		}
	}
	for _, pr := range plan.Processes {
		if at, ok := p.below(pr.Origin, pr.Reach+p.height); ok {
			out = append(out, Mark{Owner: root(pr.Name), Label: "Works on a workpiece here", At: at})
		}
	}
	for k := range plan.Sources {
		s := &plan.Sources[k]
		out = append(out, Mark{Owner: root(s.Name), Label: "Puts new workpieces here", At: s.Chain.Apply(s.Origin, p.v)})
	}
	for k := range plan.Sinks {
		s := &plan.Sinks[k]
		b := chainBox(&s.Chain, s.Min, s.Max, p.v)
		c := b.center()
		_, hi := b.bounds()
		out = append(out, Mark{Owner: root(s.Name), Label: "Takes away workpieces here", At: model.Point{X: c.X, Y: c.Y, Z: hi.Z}})
	}
	return out
}

// holdsAt tells where along a straight transport a solid, as it stands now, holds a
// workpiece: in front of it, where its corners reach into the band a workpiece sweeps along
// the path, between the belt and a workpiece's top.
func (p *Plant) holdsAt(s *model.SolidPlan, seg *model.SegmentPlan) (float64, bool) {
	if seg.Arc || seg.Length == 0 {
		return 0, false
	}
	radius := p.plan.Scene.Workpieces.Diameter / 2
	b := solidBox(s, p.v)
	c := b.center()
	d := model.Point{X: (seg.To.X - seg.From.X) / seg.Length, Y: (seg.To.Y - seg.From.Y) / seg.Length, Z: (seg.To.Z - seg.From.Z) / seg.Length}
	along := (c.X-seg.From.X)*d.X + (c.Y-seg.From.Y)*d.Y + (c.Z-seg.From.Z)*d.Z
	on := model.PointOn(seg, math.Max(0, math.Min(seg.Length, along)))
	half := (math.Abs(dot(b.u, d)) + math.Abs(dot(b.v, d)) + math.Abs(dot(b.w, d))) / 2
	n := model.Point{X: -d.Y, Y: d.X}
	lo, hi, low, high := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for k := range 8 {
		q := b.o
		for e, edge := range []model.Point{b.u, b.v, b.w} {
			if k>>e&1 == 1 {
				q = model.Point{X: q.X + edge.X, Y: q.Y + edge.Y, Z: q.Z + edge.Z}
			}
		}
		off := (q.X-on.X)*n.X + (q.Y-on.Y)*n.Y
		lo, hi, low, high = math.Min(lo, off), math.Max(hi, off), math.Min(low, q.Z), math.Max(high, q.Z)
	}
	if hi < -radius || lo > radius || high < on.Z || low > on.Z+p.plan.Scene.Workpieces.Height {
		return 0, false
	}
	stop := along - half - radius
	return stop, stop >= 0 && stop <= seg.Length
}

// fixed tells whether a solid never moves, as an end stop.
func fixed(s *model.SolidPlan) bool { return len(jointsOf(&s.Chain)) == 0 }

// nameOfState is the name of a state, or empty.
func nameOfState(plan *model.Plan, state int) string {
	if state < 0 || state >= len(plan.States) {
		return ""
	}
	return plan.States[state]
}

// beamMarks finds where the beam of each sensor, and each beam of a light grid, crosses a
// transport: a workpiece is moved along each one, and where the beam meets it, a mark goes in
// the middle. The workpiece is the smallest kind that transport is for.
func (p *Plant) beamMarks() []Mark {
	out := []Mark{}
	sensors := slices.Clone(p.sensors)
	for _, g := range p.grids {
		for k := range g.Broken {
			sensors = append(sensors, model.SensorPlan{
				Name:   g.Name,
				Origin: model.Point{X: g.Origin.X + float64(k)*g.Pitch.X, Y: g.Origin.Y + float64(k)*g.Pitch.Y, Z: g.Origin.Z + float64(k)*g.Pitch.Z},
				Dir:    g.Dir, Reach: g.Reach,
			})
		}
	}
	for j := range p.segments {
		seg := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || seg.Length == 0 {
			continue
		}
		w := part{kind: p.probeKind(j), seg: j}
		for k := range sensors {
			sensor := &sensors[k]
			from := -1.0
			for s := 0.0; ; s = math.Min(s+probeStep, seg.Length) {
				w.s, w.dir = s, level(tangent(seg, s))
				if p.crosses(sensor, &w) {
					if from < 0 {
						from = s
					}
				} else if from >= 0 {
					out = append(out, Mark{Owner: root(sensor.Name), Label: "A sensor sees workpieces here", At: model.PointOn(seg, (from+s-probeStep)/2)})
					from = -1
				}
				if s == seg.Length {
					if from >= 0 {
						out = append(out, Mark{Owner: root(sensor.Name), Label: "A sensor sees workpieces here", At: model.PointOn(seg, (from+s)/2)})
					}
					break
				}
			}
		}
	}
	return out
}

// probeStep is how far in mm a workpiece is moved at a time to find where sensors see it.
const probeStep = 1.0

// probeKind is the smallest kind of workpiece that a transport is for: of the families that
// actions put on it, or of any family.
func (p *Plant) probeKind(seg int) string {
	families := map[string]bool{}
	for _, a := range p.plan.Actions {
		if a.Segment == seg && a.Family != "" {
			families[a.Family] = true
		}
	}
	best, area := "", math.Inf(1)
	for _, k := range p.plan.Scene.Workpieces.Kinds {
		if len(families) > 0 && !families[k.Family] {
			continue
		}
		a := math.Pi * p.radiusOf(k.ID) * p.radiusOf(k.ID)
		if len(k.Size) == 2 {
			a = k.Size[0] * k.Size[1]
		}
		if a < area {
			best, area = k.ID, a
		}
	}
	return best
}

// tangent is the way a transport runs at a distance along it.
func tangent(seg *model.SegmentPlan, s float64) model.Point {
	a, b := model.PointOn(seg, math.Max(0, s-0.5)), model.PointOn(seg, math.Min(seg.Length, s+0.5))
	return model.Point{X: b.X - a.X, Y: b.Y - a.Y, Z: b.Z - a.Z}
}

// below finds the point of a transport right below a point, within reach mm under it.
func (p *Plant) below(c model.Point, reach float64) (model.Point, bool) {
	best, found := model.Point{}, false
	for j := range p.segments {
		seg := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || seg.Length == 0 {
			continue
		}
		s, d := nearestOn(seg, c)
		at := model.PointOn(seg, s)
		if d <= model.LinkTolerance && at.Z <= c.Z && c.Z-at.Z <= reach && (!found || at.Z > best.Z) {
			best, found = at, true
		}
	}
	return best, found
}

// nearestOn is the distance along a transport of its point nearest to c seen from above, and
// how far that is from c across.
func nearestOn(seg *model.SegmentPlan, c model.Point) (float64, float64) {
	best, gap := 0.0, math.Inf(1)
	for s := 0.0; ; s = math.Min(s+probeStep, seg.Length) {
		at := model.PointOn(seg, s)
		if d := math.Hypot(at.X-c.X, at.Y-c.Y); d < gap {
			best, gap = s, d
		}
		if s == seg.Length {
			return best, gap
		}
	}
}

// Path is a transport as the builder shows it: a line through points the way it carries
// workpieces, and where it hands them on.
type Path struct {
	Owner  string        `json:"owner"`
	Points []model.Point `json:"points"`
	// Moves is how it carries workpieces: "driven" while its drive runs, "gravity" always, or
	// "still" for a surface that carries nothing along.
	Moves string `json:"moves"`
	// Reverses says that it can also run backwards.
	Reverses bool `json:"reverses"`
	// Width is how wide its surface is, for one that carries workpieces wherever they are
	// across it, or 0.
	Width     float64    `json:"width,omitempty"`
	Handovers []Handover `json:"handovers"`
}

// Handover is where a transport hands its workpieces on: from a point of it to a point of
// another module's transport, Onto, and How. "next" goes on from its end onto the start of
// the next, "gap" crosses a short gap onto it, "corner" goes over the side of a transport
// across its end, "branch" takes them off partway while the state When holds, "rides" goes
// onto a transport on a moving node where it stands at rest, and "falls" drops them off an
// open end, with nothing to take them. "pushes" is where a pusher leaves them at the end of
// its stroke, and "steers" where a module that declares a point to hand them on, as a gate
// over a belt, turns them off the transport they ride on onto the one that takes them.
type Handover struct {
	From model.Point `json:"from"`
	To   model.Point `json:"to"`
	Onto string      `json:"onto"`
	How  string      `json:"how"`
	When string      `json:"when,omitempty"`
	// By is the module that hands them on where that is not the transport's own, as a gate.
	By string `json:"by,omitempty"`
}

// Paths works out the transports of a station at rest, which way each runs and where it
// hands its workpieces on, by the rules the simulation runs by.
func Paths(plan *model.Plan) []Path {
	p := New(plan)
	out := []Path{}
	of := map[int]int{} // transport to its path
	for i := range p.segments {
		seg := p.segments[i].SegmentPlan
		if _, held := p.holder(i); held || seg.Length == 0 {
			continue
		}
		of[i] = len(out)
		path := Path{Owner: root(seg.Name), Moves: "driven", Reverses: seg.Reverse >= 0, Width: seg.Width, Handovers: []Handover{}}
		switch {
		case seg.Drive < 0 && seg.Speed <= 0:
			path.Moves = "still"
		case seg.Drive < 0:
			path.Moves = "gravity"
		}
		steps := 1
		if seg.Arc {
			steps = 12
		}
		for k := range steps + 1 {
			path.Points = append(path.Points, model.PointOn(seg, seg.Length*float64(k)/float64(steps)))
		}
		for _, b := range seg.Branches {
			to := &plan.Segments[b.To]
			path.Handovers = append(path.Handovers, Handover{From: model.PointOn(seg, b.At), To: to.From, Onto: root(to.Name), How: "branch", When: nameOfState(plan, b.State)})
		}
		if path.Moves != "still" {
			path.Handovers = append(path.Handovers, p.handsOn(i)...)
		}
		out = append(out, path)
	}
	// A module that hands workpieces on at a point, as a gate that steers them off a belt, does
	// so from the transport that carries them there onto the one under the point.
	for k := range plan.Points {
		pt := &plan.Points[k]
		if pt.Kind != "handOn" {
			continue
		}
		for _, at := range spots(pt, len(plan.States)) {
			j, _, ok := p.takenAt(at, pt.Root)
			i, s, carried := p.carriedTo(at, j)
			if _, shown := of[i]; !ok || !carried || !shown {
				continue
			}
			from, onto := p.segments[i].SegmentPlan, p.segments[j].SegmentPlan
			along, _ := alongLine(onto, at)
			out[of[i]].Handovers = append(out[of[i]].Handovers, Handover{From: model.PointOn(from, s), To: model.PointOn(onto, math.Max(0, along)), Onto: root(onto.Name), How: "steers", By: pt.Root})
		}
	}
	// A pusher leaves what it pushes on what lies below the end of its path, as it does running.
	for _, push := range plan.Pushers {
		k, ok := of[push.To]
		if !ok {
			continue
		}
		to := p.segments[push.To].SegmentPlan
		if to.Next >= 0 {
			next := p.segments[to.Next].SegmentPlan
			out[k].Handovers = append(out[k].Handovers, Handover{From: to.To, To: model.PointOn(next, math.Max(0, to.NextAt)), Onto: root(next.Name), How: "pushes"})
		} else if j, s, ok := p.surfaceBelow(to.To, stackReach, push.To); ok {
			below := p.segments[j].SegmentPlan
			out[k].Handovers = append(out[k].Handovers, Handover{From: to.To, To: model.PointOn(below, s), Onto: root(below.Name), How: "pushes"})
		}
	}
	return out
}

// handsOn is where a transport hands on what reaches its end, and with an open start that it
// runs backwards to, what falls off there. Nothing reaches an end past a part that stays put
// in the way, such as an end stop, or past a branch that always takes workpieces off.
func (p *Plant) handsOn(i int) []Handover {
	seg := p.segments[i].SegmentPlan
	stopped := slices.ContainsFunc(seg.Branches, func(b model.BranchPlan) bool { return b.State < 0 })
	for s := range p.plan.Solids {
		if solid := &p.plan.Solids[s]; fixed(solid) {
			_, held := p.holdsAt(solid, seg)
			stopped = stopped || held
		}
	}
	var out []Handover
	switch joined, at := p.join(i); {
	case stopped, seg.Next >= 0 && root(p.segments[seg.Next].Name) == root(seg.Name):
		// Held before its end, or going on within the module, as from one leg of a path to the next.
	case seg.Next >= 0:
		next := p.segments[seg.Next].SegmentPlan
		how := "next"
		switch {
		case seg.Across:
			how = "corner"
		case seg.NextAt < 0:
			how = "gap"
		}
		out = append(out, Handover{From: seg.To, To: model.PointOn(next, math.Max(0, seg.NextAt)), Onto: root(next.Name), How: how})
	case joined >= 0:
		next := p.segments[joined].SegmentPlan
		out = append(out, Handover{From: seg.To, To: model.PointOn(next, math.Max(0, at)), Onto: root(next.Name), How: "rides"})
	case seg.Open:
		out = append(out, p.offEnd(i, seg.To, tangent(seg, seg.Length)))
	}
	if seg.Open && seg.Reverse >= 0 && seg.Prev < 0 {
		back := tangent(seg, 0)
		out = append(out, p.offEnd(i, seg.From, model.Point{X: -back.X, Y: -back.Y, Z: -back.Z}))
	}
	return out
}

// offEnd is what becomes of workpieces leaving transport i at its end at, running the way
// dir: on one with a width, the surface under that end takes them over, or one a little
// ahead that a workpiece reaches across the gap, or that is less than model.BridgeGap ahead;
// otherwise they fall.
func (p *Plant) offEnd(i int, at, dir model.Point) Handover {
	falls := Handover{From: at, To: at, How: "falls"}
	if p.segments[i].Width <= 0 {
		return falls
	}
	d := level(dir)
	for ahead := 0.0; ahead <= math.Max(p.reach, model.BridgeGap); ahead += probeStep {
		c := model.Point{X: at.X + d.X*ahead, Y: at.Y + d.Y*ahead, Z: at.Z}
		on, ok := p.supportAt(c, liftReach, stepDown, i)
		if !ok {
			continue
		}
		next := p.segments[on.seg].SegmentPlan
		how := "next"
		switch t := level(tangent(next, on.s)); {
		case math.Abs(t.X*d.X+t.Y*d.Y) < 0.7:
			how = "corner"
		case ahead > 0:
			how = "gap"
		}
		return Handover{From: at, To: model.PointOn(next, on.s), Onto: root(next.Name), How: how}
	}
	return falls
}

// carriedTo finds the transport with a width, other than taker, that carries workpieces to
// where a module hands them on at c: one whose surface is level with c, within 4 mm, and that
// c is over or beside, as a workpiece at its side is. It returns it and how far along it c is.
func (p *Plant) carriedTo(c model.Point, taker int) (int, float64, bool) {
	radius := p.plan.Scene.Workpieces.Diameter / 2
	best, bestS, bestOff := -1, 0.0, math.Inf(1)
	for j := range p.segments {
		s := p.segments[j].SegmentPlan
		if _, held := p.holder(j); held || j == taker || s.Arc || s.Width <= 0 || s.Length == 0 || s.Drive < 0 && s.Speed <= 0 {
			continue
		}
		along, across := alongLine(s, c)
		if along < 0 || along > s.Length || math.Abs(across) > s.Width/2+radius {
			continue
		}
		if math.Abs(c.Z-model.PointOn(s, along).Z) > 4 || math.Abs(across) >= bestOff {
			continue
		}
		best, bestS, bestOff = j, along, math.Abs(across)
	}
	return best, bestS, best >= 0
}
