package sim

import (
	"math"
	"sort"

	"github.com/toblu96/taktwin/internal/model"
)

// foot is the outline of an upright workpiece seen from above: a circle, as a round cup,
// or a rectangle turned to its heading, as a pallet or a cardboard box.
type foot struct {
	x, y   float64 // its centre
	r      float64 // radius of a round one; 0 for a rectangle
	a, b   float64 // half its length along its heading and half its width, for a rectangle
	ux, uy float64 // its heading, a unit vector
}

func round(c model.Point, r float64) foot { return foot{x: c.X, y: c.Y, r: r, ux: 1} }

// rect is a rectangle of length along dir and width across it, centred at c.
func rect(c model.Point, length, width float64, dir model.Point) foot {
	n := math.Hypot(dir.X, dir.Y)
	ux, uy := 1.0, 0.0
	if n > 1e-9 {
		ux, uy = dir.X/n, dir.Y/n
	}
	return foot{x: c.X, y: c.Y, a: length / 2, b: width / 2, ux: ux, uy: uy}
}

func (f foot) round() bool { return f.r > 0 || f.a == 0 && f.b == 0 }

// local gives a point in the frame of the foot: along its heading, and to the left of it.
func (f foot) local(x, y float64) (float64, float64) {
	dx, dy := x-f.x, y-f.y
	return dx*f.ux + dy*f.uy, -dx*f.uy + dy*f.ux
}

// contains tells whether a point is inside the foot grown by margin, or shrunk by a negative one.
func (f foot) contains(x, y, margin float64) bool {
	if f.round() {
		return math.Hypot(x-f.x, y-f.y) <= f.r+margin
	}
	lx, ly := f.local(x, y)
	return math.Abs(lx) <= f.a+margin && math.Abs(ly) <= f.b+margin
}

// middle tells whether a point is over the middle of the foot: within half its radius, or
// half its length and width, as a tool must be to work on it.
func (f foot) middle(x, y float64) bool {
	if f.round() {
		return math.Hypot(x-f.x, y-f.y) <= f.r/2
	}
	lx, ly := f.local(x, y)
	return math.Abs(lx) <= f.a/2 && math.Abs(ly) <= f.b/2
}

// support is how far the foot reaches from its centre in the direction of the unit vector n.
func (f foot) support(nx, ny float64) float64 {
	if f.round() {
		return f.r
	}
	return f.a*math.Abs(nx*f.ux+ny*f.uy) + f.b*math.Abs(-nx*f.uy+ny*f.ux)
}

// extent is the radius of the circle around the foot.
func (f foot) extent() float64 {
	if f.round() {
		return f.r
	}
	return math.Hypot(f.a, f.b)
}

// narrow is half its smaller width: the radius of a round one.
func (f foot) narrow() float64 {
	if f.round() {
		return f.r
	}
	return math.Min(f.a, f.b)
}

// gapTo returns how far apart two feet are, and below zero how deep they overlap. Two round
// ones keep the plain distance of their centres less both radii. A round one and a rectangle
// measure from the circle's centre to the nearest point of the rectangle, which is no deeper
// than zero while the centre is inside it. Two rectangles separate along their sides.
func (f foot) gapTo(g foot) float64 {
	switch {
	case f.round() && g.round():
		return math.Hypot(f.x-g.x, f.y-g.y) - f.r - g.r
	case f.round():
		return g.toPoint(f.x, f.y) - f.r
	case g.round():
		return f.toPoint(g.x, g.y) - g.r
	}
	dx, dy := g.x-f.x, g.y-f.y
	gap := math.Inf(-1)
	for _, n := range [][2]float64{{f.ux, f.uy}, {-f.uy, f.ux}, {g.ux, g.uy}, {-g.uy, g.ux}} {
		gap = math.Max(gap, math.Abs(dx*n[0]+dy*n[1])-f.support(n[0], n[1])-g.support(n[0], n[1]))
	}
	return gap
}

// toPoint is how far a point is from a rectangle, zero inside it.
func (f foot) toPoint(x, y float64) float64 {
	lx, ly := f.local(x, y)
	return math.Hypot(math.Max(0, math.Abs(lx)-f.a), math.Max(0, math.Abs(ly)-f.b))
}

// boxFoot is the footprint of an upright box, from a corner o and its two level edges u and v.
func boxFoot(o, u, v model.Point) foot {
	c := model.Point{X: o.X + (u.X+v.X)/2, Y: o.Y + (u.Y+v.Y)/2}
	return rect(c, math.Hypot(u.X, u.Y), math.Hypot(v.X, v.Y), u)
}

// enter returns where a level ray o + t·d first meets a rectangle, as t, and whether it does
// at all for some t in [0, reach]. d need not be a unit vector.
func (f foot) enter(ox, oy, dx, dy, reach float64) (float64, bool) {
	lx, ly := f.local(ox, oy)
	ldx, ldy := dx*f.ux+dy*f.uy, -dx*f.uy+dy*f.ux
	lo, hi := math.Inf(-1), math.Inf(1)
	for _, axis := range [][3]float64{{lx, ldx, f.a}, {ly, ldy, f.b}} {
		p, d, half := axis[0], axis[1], axis[2]
		if math.Abs(d) < 1e-12 {
			if math.Abs(p) > half {
				return 0, false
			}
			continue
		}
		t1, t2 := (-half-p)/d, (half-p)/d
		lo, hi = math.Max(lo, math.Min(t1, t2)), math.Min(hi, math.Max(t1, t2))
	}
	if lo > hi || hi < 0 || lo > reach {
		return 0, false
	}
	return math.Max(lo, 0), true
}

// profileTop gives where a line straight down at radius r first meets a body turned from a
// profile of points (radius, height), as a lathe turns it, height high: the highest point of
// the profile at that radius, or with upsideDown the body turned over. ok is false where the
// line passes beside it.
func profileTop(points [][2]float64, height, r float64, upsideDown bool) (float64, bool) {
	top, ok := math.Inf(-1), false
	hit := func(z float64) {
		if upsideDown {
			z = height - z
		}
		top, ok = math.Max(top, z), true
	}
	for i := 1; i < len(points); i++ {
		r1, z1, r2, z2 := points[i-1][0], points[i-1][1], points[i][0], points[i][1]
		if r < math.Min(r1, r2) || r > math.Max(r1, r2) {
			continue
		}
		if r1 == r2 {
			hit(z1)
			hit(z2)
			continue
		}
		hit(z1 + (r-r1)/(r2-r1)*(z2-z1))
	}
	return top, ok
}

// profile is the outline of a round body as a lathe turns it: points of radius and height
// above its base, the way up the body is. It is nil for a plain cylinder or a block.
type profile [][2]float64

// widest is the largest radius of the profile between the heights lo and hi above its base.
func (pr profile) widest(lo, hi float64) float64 {
	r := 0.0
	for i := 1; i < len(pr); i++ {
		r1, z1, r2, z2 := pr[i-1][0], pr[i-1][1], pr[i][0], pr[i][1]
		a, b := math.Max(lo, math.Min(z1, z2)), math.Min(hi, math.Max(z1, z2))
		if a > b {
			continue
		}
		if z1 == z2 {
			r = math.Max(r, math.Max(r1, r2))
			continue
		}
		at := func(z float64) float64 { return r1 + (z-z1)/(z2-z1)*(r2-r1) }
		r = math.Max(r, math.Max(at(a), at(b)))
	}
	return r
}

// turned is the profile of the body turned over, height high.
func (pr profile) turned(height float64) profile {
	out := make(profile, len(pr))
	for i, q := range pr {
		out[len(pr)-1-i] = [2]float64{q[0], height - q[1]}
	}
	return out
}

// cavity is the inside of a cup-shaped body: the height of its floor, and its inner wall
// from the floor up to the rim, as a profile. sums holds how many mm³ it holds below each
// step of volumeStep above its floor, summed once, as a level is asked for in every step of
// the simulation, for every sensor that looks at a filled workpiece.
type cavity struct {
	floor float64
	wall  profile
	sums  []float64
}

// volumeStep is the step in which the inside of a cavity is summed up, in mm.
const volumeStep = 0.1

// summed is the cavity with the mm³ it holds below each step, up to its rim.
func (cv cavity) summed() cavity {
	rim := cv.floor
	for _, pt := range cv.wall {
		rim = math.Max(rim, pt[1])
	}
	n := int(math.Ceil((rim - cv.floor) / volumeStep))
	cv.sums = make([]float64, n+1)
	for i := range n {
		z := cv.floor + float64(i)*volumeStep
		r := cv.wall.widest(z+volumeStep/2, z+volumeStep/2)
		cv.sums[i+1] = cv.sums[i] + math.Pi*r*r*volumeStep
	}
	return cv
}

// fillLevel is how high above its base an amount of mm³ fills a cavity, up to top: the
// level at which the inside below holds that much, as its wall has it.
func (cv cavity) fillLevel(volume, top float64) float64 {
	if cv.sums == nil {
		cv = cv.summed()
	}
	// The first step that holds the rest of it.
	i := sort.Search(len(cv.sums)-1, func(i int) bool { return cv.sums[i+1] >= volume })
	z := cv.floor + float64(i)*volumeStep
	if i == len(cv.sums)-1 || z >= top {
		return top
	}
	dv := cv.sums[i+1] - cv.sums[i]
	return math.Min(top, z+volumeStep*(volume-cv.sums[i])/dv)
}

// holds is how many mm³ a cavity holds up to top.
func (cv cavity) holds(top float64) float64 {
	v := 0.0
	for z := cv.floor; z < top; z += volumeStep {
		r := cv.wall.widest(z+volumeStep/2, z+volumeStep/2)
		v += math.Pi * r * r * math.Min(volumeStep, top-z)
	}
	return v
}

// cavityOf finds the inside of a body turned from a profile whose last point is on its axis,
// below its top: the wall is the points before that, back for as long as they rise. ok is
// false for a body without one.
func cavityOf(pr profile, height float64) (cavity, bool) {
	n := len(pr)
	if n < 3 || pr[n-1][0] != 0 || pr[n-1][1] >= height {
		return cavity{}, false
	}
	start := n - 1
	for start > 0 && pr[start-1][1] >= pr[start][1] {
		start--
	}
	if start == n-1 {
		return cavity{}, false
	}
	return cavity{floor: pr[n-1][1], wall: pr[start:]}.summed(), true
}
