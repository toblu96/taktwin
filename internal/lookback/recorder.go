package lookback

import (
	"cmp"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/st"
)

const (
	// frameEvery is how often the station is recorded, in its own time, and maxFrames how many
	// pictures of it are kept: the last five minutes.
	frameEvery = 100 * time.Millisecond
	maxFrames  = 3000
	// maxChanges and maxEntries are how many changes of signals and steps are kept of each PLC.
	maxChanges = 4000
	maxEntries = 400
)

// Recorder records a station while it is checked: the station itself, ten times a second, and of
// each PLC when its inputs and outputs changed and when its program went from step to step. The
// engine hands it what happens (engine.Recorder), and a soft PLC its program's variables. It is
// safe for concurrent use.
type Recorder struct {
	mu     sync.Mutex
	plcs   []*plcRecord
	frames []engine.Snapshot
	next   time.Duration
	now    time.Duration
}

// PLC is a PLC of the station to record: its id and name, its inputs and outputs, and for one that
// runs its program in the app the sources of the program and its cycle.
type PLC struct {
	ID, Name string
	Signals  []plcprog.Signal
	Sources  map[string]string
	Cycle    time.Duration
}

type plcRecord struct {
	PLC
	chart   *chart
	in, out plcio.Image
	started bool
	changes []change
	// trail is the steps of all chains in the order they were entered, and at which entry of it
	// each chain is, -1 for none yet.
	trail []entry
	at    []int
	// values are what the chains' variables were at the end of the cycle, and ran the ways on the
	// program took in it.
	values []string
	ran    []way
	ways   map[st.Pos]way
}

// change is an input or output that changed, by its place among the PLC's signals.
type change struct {
	at     time.Duration
	signal int
	on     bool
}

// entry is a time a chain was in a step.
type entry struct {
	chain int
	// step is its place in the chain, -1 for a value the CASE has no branch for.
	step     int
	value    string
	from, to time.Duration
	open     bool
	// first says that the chain started in it.
	first bool
	// went is the way on it took, and when its conditions first held.
	went *way
	when time.Duration
	// maybe is a way on that ran, but may have led back to the step.
	maybe *way
}

// New makes a recorder for the PLCs of a station, in the order the engine has them.
func New(plcs []PLC) *Recorder {
	r := &Recorder{}
	for _, p := range plcs {
		rec := &plcRecord{PLC: p, ways: map[st.Pos]way{}}
		if len(p.Sources) > 0 {
			rec.chart = readChart(p.Sources)
			for _, c := range rec.chart.chains {
				rec.at = append(rec.at, -1)
				for _, s := range c.steps {
					for _, w := range s.ways {
						rec.ways[w.at] = w
					}
				}
			}
		}
		r.plcs = append(r.plcs, rec)
	}
	return r
}

// Watcher hears what the program of a PLC does, or is nil for one that has no step chain.
func (r *Recorder) Watcher(k int) plcprog.Watcher {
	if c := r.plcs[k].chart; c == nil || len(c.chains) == 0 {
		return nil
	}
	return watcher{r, r.plcs[k]}
}

type watcher struct {
	r *Recorder
	p *plcRecord
}

// Ran implements plcprog.Watcher: of all statements, those that say where a chain goes on count.
func (w watcher) Ran(at st.Pos) {
	if way, ok := w.p.ways[at]; ok {
		w.r.mu.Lock()
		w.p.ran = append(w.p.ran, way)
		w.r.mu.Unlock()
	}
}

// Cycled implements plcprog.Watcher.
func (w watcher) Cycled(read func(string) (string, error)) {
	values := make([]string, len(w.p.chart.chains))
	for i, c := range w.p.chart.chains {
		// One that cannot be read, as after another program was loaded, has no steps.
		values[i], _ = read(c.path)
	}
	w.r.mu.Lock()
	w.p.values = values
	w.r.mu.Unlock()
}

// Scanned implements engine.Recorder: a PLC has got its inputs and given its outputs.
func (r *Recorder) Scanned(k int, at time.Duration, in, out plcio.Image) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k >= len(r.plcs) {
		return
	}
	p := r.plcs[k]
	if p.started && (in != p.in || out != p.out) {
		for i, s := range p.Signals {
			if s.Type != "BOOL" {
				continue
			}
			was, is := p.out, out
			if s.Input {
				was, is = p.in, in
			}
			a := plcio.Addr{Byte: uint8(s.Byte), Bit: uint8(s.Bit)}
			if on := is.Get(a); on != was.Get(a) {
				p.changes = append(p.changes, change{at: at, signal: i, on: on})
			}
		}
		if n := len(p.changes) - maxChanges; n > 0 {
			p.changes = slices.Delete(p.changes, 0, n)
		}
	}
	p.in, p.out, p.started = in, out, true
	p.follow(at)
}

// follow goes on with the trail after a cycle: which way each chain took, and which step it is in.
func (p *plcRecord) follow(at time.Duration) {
	if p.values == nil {
		return
	}
	for i, c := range p.chart.chains {
		v := p.values[i]
		var now *entry
		if k := p.at[i]; k >= 0 {
			now = &p.trail[k]
			p.take(c, now, at)
		}
		if now != nil && now.value == v || v == "" {
			continue
		}
		if now != nil {
			now.to, now.open = at, false
			if now.went == nil && now.maybe != nil {
				now.went, now.when = now.maybe, at
			}
		}
		e := entry{chain: i, value: v, from: at, open: true, first: now == nil, step: slices.IndexFunc(c.steps, func(s step) bool { return s.is(v) })}
		// A chain moved on before its CASE runs its new step in the same cycle.
		p.take(c, &e, at)
		p.trail = append(p.trail, e)
		p.at[i] = len(p.trail) - 1
	}
	p.ran = p.ran[:0]
	if n := len(p.trail) - maxEntries; n > 0 {
		p.trail = slices.Delete(p.trail, 0, n)
		for i := range p.at {
			p.at[i] = max(-1, p.at[i]-n)
		}
	}
}

// take notes the way on that a step took in this cycle, if it did. One that holds for several
// cycles, while the chain waits for its delay, counts from the first.
func (p *plcRecord) take(c chain, e *entry, at time.Duration) {
	if e.step < 0 || c.shared {
		return
	}
	for _, w := range c.steps[e.step].ways {
		switch ran := slices.ContainsFunc(p.ran, func(r way) bool { return r.at == w.at }); {
		case !ran:
		case w.maybe:
			e.maybe = &w
		case e.went == nil || e.went.at != w.at:
			e.went, e.when = &w, at
		}
	}
}

// Moved implements engine.Recorder: the station has moved on to a moment.
func (r *Recorder) Moved(at time.Duration, snapshot func() engine.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = at
	if at < r.next {
		return
	}
	r.next = at + frameEvery
	s := snapshot()
	s.Parameters = maps.Clone(s.Parameters)
	r.frames = append(r.frames, s)
	if n := len(r.frames) - maxFrames; n > 0 {
		r.frames = slices.Delete(r.frames, 0, n)
	}
}

// End keeps the station as it is now as the last picture.
func (r *Recorder) End(s engine.Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s.Parameters = maps.Clone(s.Parameters)
	r.frames = append(r.frames, s)
}

// At gives the station as it was at a moment of its time, in seconds: the last picture until then.
func (r *Recorder) At(t float64) (engine.Snapshot, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.frames) == 0 {
		return engine.Snapshot{}, false
	}
	i, _ := slices.BinarySearchFunc(r.frames, t+0.001, func(s engine.Snapshot, t float64) int { return cmp.Compare(s.Time, t) })
	return r.frames[max(0, i-1)], true
}
