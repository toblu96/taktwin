package model

import "math"

// ChainLink is one level of the node tree between a module and a point in it: where
// the node sits, and the joint that moves what is under it.
type ChainLink struct {
	Position Point
	Rotation Point // degrees, as a node's rotation
	Joint    bool
	Revolute bool
	Axis     Point
	Origin   Point
	From, To float64
	State    int
	Path     []PathPiece // the way a path joint moves the node, or nil
	// Route moves what rides on a vehicle along the tracks: State is how far along its track it
	// is, Track the state with the number of that track, from 1, and RestTrack the track it
	// stands on at rest, From along it.
	Route     *Route
	Track     int
	RestTrack int
}

// Route is a network of tracks over the floor, in the station, that vehicles drive along.
type Route struct {
	Tracks []Track `json:"tracks"`
}

// Track is one track of a route: its path, how long it is, and the tracks it leads on to at
// its end, by their index, or -1. Prev is the track that leads onto it, which a vehicle
// going back goes onto at its start, and PrevBranch another one, which it goes onto instead
// while its input branch is on.
type Track struct {
	Name       string      `json:"name"`
	Path       []PathPiece `json:"path"`
	Length     float64     `json:"length"`
	Next       int         `json:"next"`
	Branch     int         `json:"branch"`
	Prev       int         `json:"prev"`
	PrevBranch int         `json:"prevBranch"`
}

// tracks are the tracks of a route, none for nil.
func (r *Route) tracks() []Track {
	if r == nil {
		return nil
	}
	return r.Tracks
}

// moveOn moves a point that stands with a vehicle at rest, at a distance along a track, to
// where the vehicle is now, turning as the track turns.
func (r *Route) moveOn(p Point, restTrack int, restAt float64, track int, at float64) Point {
	if restTrack < 0 || restTrack >= len(r.Tracks) {
		return p
	}
	if track < 0 || track >= len(r.Tracks) {
		track = restTrack
	}
	to, heading := PathAt(r.Tracks[track].Path, at)
	from, first := PathAt(r.Tracks[restTrack].Path, restAt)
	q := rotateAbout(Point{p.X - from.X, p.Y - from.Y, p.Z - from.Z}, Point{Z: 1}, (heading-first)*180/math.Pi)
	return Point{q.X + to.X, q.Y + to.Y, q.Z + to.Z}
}

// PathPiece is a line or an arc of the path of a path joint, in the node's frame: a line from
// From to To, or an arc round Center, Radius from it at the height of Center, from the angle
// Start through Sweep, in radians, left for a positive one. Length is how long it is.
type PathPiece struct {
	Arc    bool    `json:"arc,omitempty"`
	From   Point   `json:"from"`
	To     Point   `json:"to"`
	Center Point   `json:"center"`
	Radius float64 `json:"radius"`
	Start  float64 `json:"start"`
	Sweep  float64 `json:"sweep"`
	Length float64 `json:"length"`
}

// PathAt gives the point a distance along a path, and the way it runs there, in radians about
// z. Before its start and past its end it stays at them.
func PathAt(path []PathPiece, s float64) (Point, float64) {
	for i := range path {
		q := &path[i]
		if s > q.Length && i < len(path)-1 {
			s -= q.Length
			continue
		}
		s = math.Max(0, math.Min(q.Length, s))
		if !q.Arc {
			f := 0.0
			if q.Length > 0 {
				f = s / q.Length
			}
			return Point{q.From.X + (q.To.X-q.From.X)*f, q.From.Y + (q.To.Y-q.From.Y)*f, q.From.Z + (q.To.Z-q.From.Z)*f}, math.Atan2(q.To.Y-q.From.Y, q.To.X-q.From.X)
		}
		turn := 1.0
		if q.Sweep < 0 {
			turn = -1
		}
		a := q.Start + turn*s/q.Radius
		return Point{q.Center.X + q.Radius*math.Cos(a), q.Center.Y + q.Radius*math.Sin(a), q.Center.Z}, a + turn*math.Pi/2
	}
	return Point{}, 0
}

// moveAlong moves a point in a node's frame as a path joint does at a distance along its path.
func moveAlong(p Point, path []PathPiece, s float64) Point {
	at, heading := PathAt(path, s)
	start, first := PathAt(path, 0)
	q := rotateAbout(p, Point{Z: 1}, (heading-first)*180/math.Pi)
	return Point{q.X + at.X - start.X, q.Y + at.Y - start.Y, q.Z + at.Z - start.Z}
}

// Chain follows a point through the moving parts of a module into the station, the same
// way the viewer moves them.
type Chain struct {
	At               Point
	RotX, RotY, RotZ float64 // degrees
	Links            []ChainLink
	// Rides is the chain to the moving node that the module rides on, as a gripper screwed onto
	// the carriage of an axis, or nil. Frame is where that node is at rest: its origin and its
	// x, y and z axes, in the station. Where the module stands at rest is in the station too.
	Rides *Chain
	Frame [4]Point
}

// ride makes a chain ride on the node at the end of another one.
func (c *Chain) ride(on *Chain) {
	o := on.Apply(Point{}, nil)
	axis := func(p Point) Point {
		a := on.Apply(p, nil)
		return Point{a.X - o.X, a.Y - o.Y, a.Z - o.Z}
	}
	c.Rides, c.Frame = on, [4]Point{o, axis(Point{X: 1}), axis(Point{Y: 1}), axis(Point{Z: 1})}
}

// Joints returns the joints of a chain, and of the chains it rides on, nearest first.
func (c *Chain) Joints() []ChainLink {
	var out []ChainLink
	for ; c != nil; c = c.Rides {
		for i := len(c.Links) - 1; i >= 0; i-- {
			if c.Links[i].Joint {
				out = append(out, c.Links[i])
			}
		}
	}
	return out
}

func rotateAbout(p, axis Point, deg float64) Point {
	if deg == 0 {
		return p
	}
	n := math.Sqrt(axis.X*axis.X + axis.Y*axis.Y + axis.Z*axis.Z)
	if n == 0 {
		return p
	}
	k := Point{axis.X / n, axis.Y / n, axis.Z / n}
	c, s := math.Cos(deg*math.Pi/180), math.Sin(deg*math.Pi/180)
	dot := k.X*p.X + k.Y*p.Y + k.Z*p.Z
	return Point{
		p.X*c + (k.Y*p.Z-k.Z*p.Y)*s + k.X*dot*(1-c),
		p.Y*c + (k.Z*p.X-k.X*p.Z)*s + k.Y*dot*(1-c),
		p.Z*c + (k.X*p.Y-k.Y*p.X)*s + k.Z*dot*(1-c),
	}
}

// Point returns where the end of the chain is for the given states.
func (c *Chain) Point(states []float64) Point { return c.Apply(Point{}, states) }

// Apply returns where a point given in the frame of the end of the chain is. Without states,
// every joint is at rest.
func (c *Chain) Apply(p Point, states []float64) Point {
	for i := len(c.Links) - 1; i >= 0; i-- {
		l := &c.Links[i]
		if l.Joint {
			value := l.From
			if states != nil {
				value += (l.To - l.From) * states[l.State]
			}
			if l.Route != nil {
				track := l.RestTrack
				if states != nil {
					value, track = states[l.State], int(math.Round(states[l.Track]))-1
				}
				p = l.Route.moveOn(p, l.RestTrack, l.From, track, value)
			} else if l.Path != nil {
				p = moveAlong(p, l.Path, value)
			} else if l.Revolute {
				q := rotateAbout(Point{p.X - l.Origin.X, p.Y - l.Origin.Y, p.Z - l.Origin.Z}, l.Axis, value)
				p = Point{q.X + l.Origin.X, q.Y + l.Origin.Y, q.Z + l.Origin.Z}
			} else {
				p = Point{p.X + l.Axis.X*value, p.Y + l.Axis.Y*value, p.Z + l.Axis.Z*value}
			}
		}
		// A node's rotation is about x, then y, then z, applied to it from the inside out.
		p = rotateAbout(p, Point{Z: 1}, l.Rotation.Z)
		p = rotateAbout(p, Point{Y: 1}, l.Rotation.Y)
		p = rotateAbout(p, Point{X: 1}, l.Rotation.X)
		p = Point{p.X + l.Position.X, p.Y + l.Position.Y, p.Z + l.Position.Z}
	}
	p = rotateAbout(p, Point{X: 1}, c.RotX)
	p = rotateAbout(p, Point{Y: 1}, c.RotY)
	p = rotateAbout(p, Point{Z: 1}, c.RotZ)
	p = Point{p.X + c.At.X, p.Y + c.At.Y, p.Z + c.At.Z}
	if c.Rides == nil {
		return p
	}
	// Where it is at rest, from the node it rides on, which then moves.
	o := c.Frame[0]
	d := Point{p.X - o.X, p.Y - o.Y, p.Z - o.Z}
	return c.Rides.Apply(Point{dot(d, c.Frame[1]), dot(d, c.Frame[2]), dot(d, c.Frame[3])}, states)
}

// Local returns where a point of the station at rest is in the frame of the end of the chain.
func (c *Chain) Local(q Point) Point {
	o := c.Apply(Point{}, nil)
	axis := func(p Point) Point {
		a := c.Apply(p, nil)
		return Point{a.X - o.X, a.Y - o.Y, a.Z - o.Z}
	}
	x, y, z := axis(Point{X: 1}), axis(Point{Y: 1}), axis(Point{Z: 1})
	d := Point{q.X - o.X, q.Y - o.Y, q.Z - o.Z}
	return Point{dot(d, x), dot(d, y), dot(d, z)}
}

// path resolves the path of a path joint, and checks that its pieces join end to end.
func (r *resolver) path(j *JointDef) []PathPiece {
	return r.pieces(j.Path, "path joint on "+j.Node)
}

// pieces resolves a path of lines and arcs, and checks that its pieces join end to end.
func (r *resolver) pieces(path []PathDef, what string) []PathPiece {
	if len(path) == 0 {
		r.fail("%s needs a path", what)
		return nil
	}
	out := make([]PathPiece, 0, len(path))
	for i := range path {
		d := &path[i]
		var q PathPiece
		switch {
		case (d.Line == nil) == (d.Arc == nil):
			r.fail("%s needs a line or an arc for each piece", what)
			return nil
		case d.Line != nil:
			q = PathPiece{From: r.vec(d.Line.From), To: r.vec(d.Line.To)}
			q.Length = dist(q.From, q.To)
		default:
			a := d.Arc
			q = PathPiece{Arc: true, Center: Point{r.num(a.Center[0]), r.num(a.Center[1]), r.num(a.Z)}, Radius: r.num(a.Radius),
				Start: r.num(a.Start) * math.Pi / 180, Sweep: r.num(a.Sweep) * math.Pi / 180}
			q.Length = q.Radius * math.Abs(q.Sweep)
			if q.Radius <= 0 {
				r.fail("%s needs arcs with a radius above 0", what)
			}
		}
		if i > 0 {
			end, _ := PathAt(out[i-1:], out[i-1].Length)
			if start, _ := PathAt([]PathPiece{q}, 0); dist(end, start) > 0.5 {
				r.fail("%s: piece %d does not start where piece %d ends", what, i+1, i)
			}
		}
		out = append(out, q)
	}
	return out
}

// riding returns the module that a module rides on a moving node with: itself, or the part
// it belongs to, as a reed switch on a cylinder on a lift's platform. It is nil for one that
// stays put. owner is the module whose node it rides on, and node that node: the module
// around it that it is mounted on, or the one whose site it is screwed onto.
func riding(in *instance) (rider, owner *instance, node string) {
	for ; in != nil; in = in.parent {
		switch {
		case in.route != nil:
			return in, nil, ""

		case in.def.MountedOn != "" && in.parent != nil:
			return in, in.parent, in.def.MountedOn
		case in.carrier != nil:
			return in, in.carrier, in.carrierNode
		}
	}
	return nil, nil, ""
}

// rider is the chain to the moving node that a module rides on, as a sensor on a lift's
// platform, or nil for one that stays put. It goes on through what that node's module rides on
// in turn, as a gripper on a lift on an axis.
func (r *resolver) rider(in *instance) *Chain {
	rider, owner, node := riding(in)
	if rider != nil && rider.route != nil {
		return rider.route
	}
	if owner == nil {
		return nil
	}
	inst, vars, texts, where := r.inst, r.vars, r.texts, r.where
	r.enter(owner)
	c, ok := r.chainTo(owner, node)
	r.inst, r.vars, r.texts, r.where = inst, vars, texts, where
	if !ok {
		return nil
	}
	return c
}

// chainTo builds the chain to a named node of a module, or to the module itself without a name.
func (r *resolver) chainTo(in *instance, name string) (*Chain, bool) {
	if name == "" {
		c := &Chain{At: in.at, RotX: in.rotX, RotY: in.rotY, RotZ: in.rotZ}
		if on := r.rider(in); on != nil {
			c.ride(on)
		}
		return c, true
	}
	var walk func(nodes []NodeDef, path []*NodeDef) []*NodeDef
	walk = func(nodes []NodeDef, path []*NodeDef) []*NodeDef {
		for i := range nodes {
			n := &nodes[i]
			next := append(path[:len(path):len(path)], n)
			if n.Name == name {
				return next
			}
			if found := walk(n.Children, next); found != nil {
				return found
			}
		}
		return nil
	}
	path := walk(in.mod.Model, nil)
	if path == nil {
		return nil, false
	}
	c := &Chain{At: in.at, RotX: in.rotX, RotY: in.rotY, RotZ: in.rotZ}
	for _, n := range path {
		l := ChainLink{Position: r.vec(n.Position), Rotation: r.vec(n.Rotation)}
		for i := range in.mod.Joints {
			j := &in.mod.Joints[i]
			if j.Node == n.Name && r.enabled(j.When) {
				l.Joint, l.Revolute, l.Axis, l.Origin = true, j.Type == "revolute", r.vec(j.Axis), r.vec(j.Origin)
				l.From, l.To, l.State = r.num(j.Range[0]), r.num(j.Range[1]), r.local(j.Driver)
				if j.Type == "path" {
					l.Path = r.path(j)
				}
			}
		}
		c.Links = append(c.Links, l)
	}
	if on := r.rider(in); on != nil {
		c.ride(on)
	}
	return c, true
}
