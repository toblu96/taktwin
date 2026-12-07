package sim

import (
	"iter"
	"math"

	"github.com/toblu96/taktwin/internal/model"
)

// gridMargin is how far, in mm, a workpiece may move within a step after it was filed in the
// grid and still be found where it was filed: 25 m/s on the 2 ms clock.
const gridMargin = 50.0

// grid files the workpieces by where they are over the floor, in square cells over the area
// they cover, so that contact and sensing look only at those near a place instead of at every
// one (ADR 0003, scale). It is filed again at the start of each step and after workpieces are
// taken away; ones added after it was filed are always looked at.
type grid struct {
	base       float64 // the size of a cell, unless the workpieces are spread too far for it
	size       float64
	x0, y0     float64 // the corner of the first cell
	cols, rows int
	head       []int32 // per cell, the first workpiece in it, or -1
	next       []int32 // per workpiece, the next one in its cell, or -1
	at         []model.Point
	n          int // how many workpieces there were when it was filed
	stale      bool
}

// newGrid makes a grid with cells of a size.
func newGrid(size float64) grid {
	return grid{base: size, size: size, stale: true}
}

// file files every workpiece by where it is now.
func (p *Plant) file() {
	g := &p.grid
	g.n, g.stale = len(p.parts), false
	g.next, g.at = g.next[:0], g.at[:0]
	if len(p.parts) == 0 {
		g.cols, g.rows = 0, 0
		return
	}
	lo, hi := model.Point{X: math.Inf(1), Y: math.Inf(1)}, model.Point{X: math.Inf(-1), Y: math.Inf(-1)}
	for i := range p.parts {
		c := p.world(&p.parts[i])
		g.at = append(g.at, c)
		lo.X, lo.Y, hi.X, hi.Y = math.Min(lo.X, c.X), math.Min(lo.Y, c.Y), math.Max(hi.X, c.X), math.Max(hi.Y, c.Y)
	}
	// Workpieces spread far apart, as over a whole hall, get larger cells, about four for
	// each workpiece.
	g.size = math.Max(g.base, math.Sqrt((hi.X-lo.X+g.base)*(hi.Y-lo.Y+g.base)/float64(4*len(p.parts)+64)))
	g.x0, g.y0 = lo.X, lo.Y
	g.cols, g.rows = int((hi.X-lo.X)/g.size)+1, int((hi.Y-lo.Y)/g.size)+1
	cells := g.cols * g.rows
	if cap(g.head) < cells {
		g.head = make([]int32, cells)
	}
	g.head = g.head[:cells]
	for k := range g.head {
		g.head[k] = -1
	}
	for i, c := range g.at {
		col, row := g.cell(c.X, c.Y)
		k := row*g.cols + col
		g.next = append(g.next, g.head[k])
		g.head[k] = int32(i)
	}
}

// cell is the cell a point over the floor is in, or the nearest one.
func (g *grid) cell(x, y float64) (col, row int) {
	col = min(max(int(math.Floor((x-g.x0)/g.size)), 0), g.cols-1)
	row = min(max(int(math.Floor((y-g.y0)/g.size)), 0), g.rows-1)
	return col, row
}

// within yields each workpiece whose middle may be within the box from lo to hi over the
// floor, whatever their heights, and more: all those in the cells the box touches.
func (p *Plant) within(lo, hi model.Point) iter.Seq[int] {
	return func(yield func(int) bool) {
		g := &p.grid
		if g.stale || g.n > len(p.parts) {
			p.file()
		}
		if g.cols > 0 {
			c0, r0 := g.cell(lo.X-gridMargin, lo.Y-gridMargin)
			c1, r1 := g.cell(hi.X+gridMargin, hi.Y+gridMargin)
			for row := r0; row <= r1; row++ {
				for col := c0; col <= c1; col++ {
					for j := g.head[row*g.cols+col]; j >= 0; j = g.next[j] {
						if !yield(int(j)) {
							return
						}
					}
				}
			}
		}
		for j := g.n; j < len(p.parts); j++ {
			if !yield(j) {
				return
			}
		}
	}
}

// around yields each workpiece whose middle may be within r mm of a point over the floor.
func (p *Plant) around(c model.Point, r float64) iter.Seq[int] {
	return p.within(model.Point{X: c.X - r, Y: c.Y - r}, model.Point{X: c.X + r, Y: c.Y + r})
}

// nearby appends to dst the workpieces within, as within gives them, without a closure, for
// the rays the sensors cast in every step.
func (p *Plant) nearby(dst []int, lo, hi model.Point) []int {
	g := &p.grid
	if g.stale || g.n > len(p.parts) {
		p.file()
	}
	if g.cols > 0 {
		c0, r0 := g.cell(lo.X-gridMargin, lo.Y-gridMargin)
		c1, r1 := g.cell(hi.X+gridMargin, hi.Y+gridMargin)
		for row := r0; row <= r1; row++ {
			for col := c0; col <= c1; col++ {
				for j := g.head[row*g.cols+col]; j >= 0; j = g.next[j] {
					dst = append(dst, int(j))
				}
			}
		}
	}
	for j := g.n; j < len(p.parts); j++ {
		dst = append(dst, j)
	}
	return dst
}
