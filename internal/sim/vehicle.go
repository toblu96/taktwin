package sim

import "math"

// updateVehicles drives each vehicle along its tracks, getting up to speed and stopping as its
// ramp says, and onto the next track at the end of one: its branch while its input branch is
// on. Going back, it goes onto the track that leads onto its own at its start, or the other
// one that does while its branch is on. Where no track leads on, it stops (K42).
func (p *Plant) updateVehicles(dt float64) {
	for k := range p.plan.Vehicles {
		vp := &p.plan.Vehicles[k]
		forward, backward := p.v[vp.Forward] >= 0.5, p.v[vp.Backward] >= 0.5
		want := 0.0
		switch {
		case forward && !backward:
			want = 1
		case backward && !forward:
			want = -1
		}
		run := towards(p.drives[k], want, vp.Ramp, dt)
		tracks := vp.Route.Tracks
		t := min(max(int(math.Round(p.v[vp.Track]))-1, 0), len(tracks)-1)
		s := p.v[vp.Value] + run*vp.Speed*dt
		for s > tracks[t].Length {
			next := tracks[t].Next
			if tracks[t].Branch >= 0 && p.v[vp.Branch] >= 0.5 {
				next = tracks[t].Branch
			}
			if next < 0 {
				s, run = tracks[t].Length, 0
				break
			}
			s -= tracks[t].Length
			t = next
		}
		for s < 0 {
			prev := tracks[t].Prev
			if tracks[t].PrevBranch >= 0 && (prev < 0 || p.v[vp.Branch] >= 0.5) {
				prev = tracks[t].PrevBranch
			}
			if prev < 0 {
				s, run = 0, 0
				break
			}
			t = prev
			s += tracks[t].Length
		}
		p.drives[k] = run
		p.v[vp.Track], p.v[vp.Value], p.v[vp.Moving] = float64(t+1), s, b2f(run != 0)
	}
}
