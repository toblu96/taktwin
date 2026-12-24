package modhelp

import (
	"math"
	"slices"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
)

// tick is how often a run looks at the module.
const tick = 10 * time.Millisecond

// runner drives the module and records what it does.
type runner struct {
	e *engine.Engine
	// record, while a diagram is made, notes the states of every tick.
	record *recording
}

// recording is a run: the time and states of each tick, and what was done when.
type recording struct {
	watch  []int
	values [][]float64
	steps  []Step
}

func (r *recording) now() float64 { return round(float64(len(r.values)-1) * tick.Seconds()) }

func round(v float64) float64 { return math.Round(v*1000) / 1000 }

func (r *runner) note() {
	if r.record == nil {
		return
	}
	s := r.e.States()
	row := make([]float64, len(r.record.watch))
	for i, at := range r.record.watch {
		row[i] = s[at]
	}
	r.record.values = append(r.record.values, row)
}

// begin puts the module back to rest and starts to record the states given.
func (r *runner) begin(watch []int) {
	r.rest()
	r.record = &recording{watch: watch}
	r.note()
}

// end stops recording.
func (r *runner) end() *recording {
	rec := r.record
	r.record = nil
	return rec
}

// rest puts the module back to how it starts.
func (r *runner) rest() {
	r.record = nil
	r.e.Reset()
	r.wait(100 * time.Millisecond)
}

func (r *runner) wait(d time.Duration) {
	for ; d > 0; d -= tick {
		r.e.Advance(tick)
		r.note()
	}
}

func (r *runner) value(state int) float64 { return r.e.States()[state] }

// set switches the signals, each to its bit.
func (r *runner) set(signals []Signal, bits []bool) {
	step := Step{Set: map[string]bool{}}
	for i, s := range signals {
		if r.value(s.State) >= 0.5 != bits[i] {
			step.Set[s.Pin] = bits[i]
		}
		_ = r.e.SetPin(s.State, bits[i])
	}
	if r.record != nil && len(step.Set) > 0 {
		step.At = r.record.now()
		r.record.steps = append(r.record.steps, step)
	}
}

// settle waits until a position stands still, for limit at most, and says where that is and
// how long it took to get there.
func (r *runner) settle(state int, limit time.Duration) (at float64, took time.Duration) {
	last, still := r.value(state), time.Duration(0)
	for t := time.Duration(0); t < limit; t += tick {
		r.wait(tick)
		v := r.value(state)
		if v != last {
			took, still = t+tick, 0
		} else if still += tick; still >= 160*time.Millisecond {
			break
		}
		last = v
	}
	return last, took
}

// passes waits until a position has gone a distance from where it is, for limit at most.
func (r *runner) passes(state int, by float64, limit time.Duration) bool {
	from := r.value(state)
	for t := time.Duration(0); t < limit; t += tick {
		if math.Abs(r.value(state)-from) >= by {
			return true
		}
		r.wait(tick)
	}
	return math.Abs(r.value(state)-from) >= by
}

// row is a recorded state as a trace, without the points that say nothing new. scale turns its
// values into what is shown.
func (r *recording) row(i int, t Trace, scale float64) Trace {
	at := func(k int) [2]float64 {
		return [2]float64{round(float64(k) * tick.Seconds()), round(r.values[k][i] * scale)}
	}
	return t.through(len(r.values), at)
}

// gone is the distance gone, on a round of turn from whose end it starts again, or 0 for none.
func gone(by, turn float64) float64 {
	if turn > 0 && math.Abs(by) > turn/2 {
		return by - math.Copysign(turn, by)
	}
	return by
}

// speed is how fast a recorded state changes, each second, as a trace: turn is the round it
// goes on, or 0, and scale turns its values into what is shown.
func (r *recording) speed(i int, t Trace, scale, turn float64) Trace {
	n := len(r.values)
	at := func(k int) [2]float64 {
		a, b := max(0, k-4), min(n-1, k+4)
		v := gone(r.values[b][i]-r.values[a][i], turn) * scale / (float64(b-a) * tick.Seconds())
		return [2]float64{round(float64(k) * tick.Seconds()), math.Round(v)}
	}
	return t.through(n, at)
}

// through fills a trace from its value at each tick.
func (t Trace) through(n int, at func(k int) [2]float64) Trace {
	points := [][2]float64{at(0)}
	if !t.Level {
		for k := 1; k < n; k++ {
			if p := at(k); p[1] >= 0.5 != (points[len(points)-1][1] >= 0.5) {
				points = append(points, p)
			}
		}
		for i := range points {
			points[i][1] = math.Round(points[i][1])
		}
		t.Points = points
		return t
	}
	low, high := math.Inf(1), math.Inf(-1)
	for k := range n {
		low, high = min(low, at(k)[1]), max(high, at(k)[1])
	}
	// The line is kept where it leaves the straight way from the last point kept.
	slack := (high - low) / 150
	start := 0
	for k := 2; k < n; k++ {
		a, b := at(start), at(k)
		for j := start + 1; j < k; j++ {
			p := at(j)
			if on := a[1] + (b[1]-a[1])*(p[0]-a[0])/(b[0]-a[0]); math.Abs(on-p[1]) > slack {
				start = k - 1
				points = append(points, at(start))
				break
			}
		}
	}
	t.Points = append(points, at(n-1))
	return t
}

// changes says whether a recorded state goes on or off at all, or for an analogue one moves.
func (r *recording) changes(i int) int {
	n := 0
	for k := 1; k < len(r.values); k++ {
		if r.values[k][i] >= 0.5 != (r.values[k-1][i] >= 0.5) {
			n++
		}
	}
	return n
}

func (r *recording) moves(i int) bool {
	return slices.ContainsFunc(r.values, func(v []float64) bool { return math.Abs(v[i]-r.values[0][i]) > 0.05 })
}
