package simapp

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// Unlocks: an exercise opens chosen items of its station to students, who may change them
// while the rest stays as the exercise has it. An item is a pin of a terminal, a connector
// that a cable is plugged into, the name of a PLC signal, or a setting of a module. Each has a
// value in a station, its fact, such as what a pin carries or where a cable goes, and two
// stations are compared by their facts and by the rest of the station, which nothing opens.
//
// What the teacher hands out is the start: the original's station. The teacher's own values
// for the open items are their solution's, so the original takes what the teacher changes of
// the locked items and keeps the start of the open ones.

// The kinds of item an exercise opens.
const (
	OpenPin     = "pin"
	OpenCable   = "cable"
	OpenName    = "name"
	OpenSetting = "setting"
)

// errLockedStation refuses what changes more of an exercise's station than it opens.
var errLockedStation = errors.New("only what the exercise opens can change: its modules, their places and the rest stay as they are")

// itemKey names an item of a kind, as pin:belt/io.T.I2.
func itemKey(kind, ref string) string { return kind + ":" + ref }

// openSet are the keys of the items an exercise opens.
func openSet(u *model.UnlocksDef) map[string]bool {
	out := map[string]bool{}
	if u == nil {
		return out
	}
	for kind, refs := range map[string][]string{OpenPin: u.Pins, OpenCable: u.Cables, OpenName: u.Names, OpenSetting: u.Settings} {
		for _, ref := range refs {
			out[itemKey(kind, ref)] = true
		}
	}
	return out
}

// unlocksOf lists open items by their keys as an exercise has them, each kind sorted.
func unlocksOf(open map[string]bool) *model.UnlocksDef {
	u := &model.UnlocksDef{}
	for _, key := range slices.Sorted(maps.Keys(open)) {
		kind, ref, _ := strings.Cut(key, ":")
		switch kind {
		case OpenPin:
			u.Pins = append(u.Pins, ref)
		case OpenCable:
			u.Cables = append(u.Cables, ref)
		case OpenName:
			u.Names = append(u.Names, ref)
		case OpenSetting:
			u.Settings = append(u.Settings, ref)
		}
	}
	if u.Empty() {
		return nil
	}
	return u
}

// viewOf is a station to look at and change without running it, from its file and the
// library its modules come from.
func viewOf(lib *model.Library, data []byte) (*BuilderService, error) {
	d := &draft{}
	if err := json.Unmarshal(data, d); err != nil {
		return nil, fmt.Errorf("%s: %w", StationFile, err)
	}
	v := &BuilderService{lib: lib.Prefer(lib.Home(&model.StationDef{ID: d.ID, Collection: d.Collection}))}
	bundle, plan, err := v.load(d)
	if err != nil {
		return nil, err
	}
	v.draft, v.bundle, v.plan = d, bundle, plan
	return v, nil
}

// facts are the values of the items of the station being built, by their keys: what a
// terminal's pin carries, where a connector's cable goes, the names the station gives its
// signals, and the settings it gives its modules. An item without a value, such as a spare
// pin, a free connector or a setting left at its default, is missing.
func (s *BuilderService) facts() map[string]string {
	out := map[string]string{}
	for _, st := range s.wiring().Stations {
		for _, b := range st.Boxes {
			if b.Kind != "terminal" {
				continue
			}
			for _, c := range b.Connectors {
				for _, p := range c.Pins {
					if p.Function != "" || p.Source != "" {
						out[itemKey(OpenPin, b.ID+"."+c.ID+"."+p.Pin)] = p.Source + "\x00" + p.Function
					}
				}
			}
		}
	}
	for _, c := range s.draft.Cables {
		out[itemKey(OpenCable, c.From)] = c.To
		out[itemKey(OpenCable, c.To)] = c.From
	}
	for ref, name := range s.names() {
		out[itemKey(OpenName, ref)] = name
	}
	for _, m := range s.draft.Modules {
		for p, v := range m.Params {
			out[itemKey(OpenSetting, m.ID+"."+p)] = compactJSON(v)
		}
		for part, change := range m.Parts {
			for p, v := range change.Params {
				out[itemKey(OpenSetting, m.ID+"/"+part+"."+p)] = compactJSON(v)
			}
		}
	}
	return out
}

func compactJSON(raw json.RawMessage) string {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return string(raw)
	}
	return b.String()
}

// names are the names the station being built gives the signals of its PLCs, by the item
// each is: the pin of the device it reaches, as names follow their sensors and actuators when
// pins swap, or the PLC and address where no device reaches it.
func (s *BuilderService) names() map[string]string {
	devices := s.devicesAt()
	out := map[string]string{}
	for _, def := range append([]*draftPLC{&s.draft.PLC}, pointers(s.draft.PLCs)...) {
		plc, k := s.plcKey(def)
		for _, sig := range def.Signals {
			at := plc + ":" + canonical(s.plan, k, sig.Address)
			out[cmp.Or(devices[at], at)] = sig.Name
		}
	}
	return out
}

// plcKey is how names and addresses name a PLC of the station being built, "" where it has
// only one, and its index among the station's PLCs.
func (s *BuilderService) plcKey(def *draftPLC) (string, int) {
	plc, k := def.Module, slices.Index(s.plan.PLCs, def.Module)
	if def == &s.draft.PLC {
		k = 0
	}
	if len(s.draft.PLCs) == 0 {
		plc = ""
	}
	return plc, k
}

// devicesAt is the device pin that reaches each PLC address, by PLC:address.
func (s *BuilderService) devicesAt() map[string]string {
	out := map[string]string{}
	for device, at := range deviceAddresses(s.plan) {
		if d, ok := out[at]; !ok || device < d {
			out[at] = device
		}
	}
	return out
}

// nameRef is the item of the name of the signal at an address of a PLC, as a station's
// wiring names them, "" for the first PLC of a station with one.
func (s *BuilderService) nameRef(plc, address string) string {
	at := plc + ":" + address
	return cmp.Or(s.devicesAt()[at], at)
}

// rest is the station being built without the values of its items: its modules, where they
// are and the rest, which no exercise opens.
func (s *BuilderService) rest() string {
	c := s.draft.clone()
	c.Format, c.Cables, c.Wires = 0, nil, nil
	c.PLC.Signals = nil
	for i := range c.PLCs {
		c.PLCs[i].Signals = nil
	}
	for i := range c.Modules {
		m := &c.Modules[i]
		m.Params, m.Rewire = nil, nil
		for id, part := range m.Parts {
			part.Params = nil
			if part.Place == nil && !part.Removed {
				delete(m.Parts, id)
			}
		}
		if len(m.Parts) == 0 {
			m.Parts = nil
		}
	}
	data, _ := json.Marshal(c)
	return string(data)
}

// lockedChange names the first item, by its key, that is not open and differs between two
// stations, "station" where they differ in the rest, "name" where the names of locked signals
// differ, and "" where only open items differ.
func lockedChange(a, b *BuilderService, open map[string]bool) string {
	if a.rest() != b.rest() {
		return "station"
	}
	fa, fb := a.facts(), b.facts()
	keys := slices.Sorted(maps.Keys(fa))
	for k := range fb {
		if _, ok := fa[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		switch {
		case open[k], fa[k] == fb[k], strings.HasPrefix(k, OpenName+":"):
		case strings.HasPrefix(k, OpenCable+":") && throughOpen(fa[k], open) && throughOpen(fb[k], open):
		default:
			return k
		}
	}
	if !slices.Equal(a.lockedNames(open), b.lockedNames(open)) {
		return OpenName
	}
	return ""
}

// lockedNames are the names of the signals of the station being built that are not open,
// sorted. Which device a name is at follows the wiring, which has items of its own: a name
// goes along with its sensor when pins swap or a cable moves, and stays at its address when
// the cable is taken off. So only the names themselves count.
func (s *BuilderService) lockedNames(open map[string]bool) []string {
	devices := s.devicesAt()
	var out []string
	for _, def := range append([]*draftPLC{&s.draft.PLC}, pointers(s.draft.PLCs)...) {
		plc, k := s.plcKey(def)
		for _, sig := range def.Signals {
			at := plc + ":" + canonical(s.plan, k, sig.Address)
			if !open[itemKey(OpenName, cmp.Or(devices[at], at))] && !open[itemKey(OpenName, at)] {
				out = append(out, sig.Name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// throughOpen says whether a connector's cable may be plugged into or taken off from a
// connector that is open, where partner is the other end or "": a locked connector's cable
// still moves at its open end, between that and being free.
func throughOpen(partner string, open map[string]bool) bool {
	return partner == "" || open[itemKey(OpenCable, partner)]
}

// lockedPart is what of the station being built no exercise opening those items lets change:
// the rest of it, and the values of every item not open.
func (s *BuilderService) lockedPart(open map[string]bool) []byte {
	var b strings.Builder
	b.WriteString(s.rest())
	facts := s.facts()
	for _, k := range slices.Sorted(maps.Keys(facts)) {
		switch {
		case open[k], strings.HasPrefix(k, OpenName+":"):
		case strings.HasPrefix(k, OpenCable+":") && throughOpen(facts[k], open):
			// Free or plugged into an open connector, which the student may change.
		default:
			fmt.Fprintf(&b, "\n%s=%s", k, facts[k])
		}
	}
	for _, name := range s.lockedNames(open) {
		fmt.Fprintf(&b, "\nname=%s", name)
	}
	return []byte(b.String())
}

// refresh loads the station being built again after a change, without running it.
func (s *BuilderService) refresh() error {
	bundle, plan, err := s.resolve(s.draft)
	if err != nil {
		return plain(err)
	}
	s.bundle, s.plan = bundle, plan
	return nil
}

// setOpen gives the open items of the station being built the values given, missing ones
// none, with the builder's own steps: pins swap with another open pin of their terminal that
// carries what they should, cables are plugged and taken off, and names and settings are
// set. Items not open stay as they are. The station is changed in place, not run.
func (s *BuilderService) setOpen(want map[string]string, open map[string]bool) error {
	keys := slices.Sorted(maps.Keys(open))
	of := func(kind string) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return !strings.HasPrefix(k, kind+":") })
	}
	split := func(key string) (terminal, pin string) {
		ref := strings.TrimPrefix(key, OpenPin+":")
		i := strings.LastIndex(ref, ".")
		return ref[:i], ref[i+1:]
	}
	// Pins first, which move the names along with their devices.
	pins := of(OpenPin)
	for range len(pins) + 1 {
		now, moved := s.facts(), false
		for _, k := range pins {
			if now[k] == want[k] {
				continue
			}
			terminal, pin := split(k)
			// Another open pin of the terminal that carries what this one should, one that
			// is not as it should be itself first.
			var with string
			for _, o := range pins {
				t, p := split(o)
				if t == terminal && p != pin && pinClass(p) == pinClass(pin) && now[o] == want[k] && (with == "" || now[o] != want[o]) {
					with = p
				}
			}
			if with == "" {
				return fmt.Errorf("%s cannot get back what it carried: no open pin of its terminal carries it", strings.TrimPrefix(k, OpenPin+":"))
			}
			if err := s.movePinIn(s.draft, terminal, pin, with); err != nil {
				return err
			}
			if err := s.followNames(s.draft); err != nil {
				return err
			}
			if err := s.refresh(); err != nil {
				return err
			}
			moved = true
			break
		}
		if !moved {
			break
		}
	}
	cables := of(OpenCable)
	for range len(cables) + 1 {
		now, plugged := s.facts(), false
		for _, k := range cables {
			if now[k] == want[k] {
				continue
			}
			ref := strings.TrimPrefix(k, OpenCable+":")
			if want[k] == "" {
				_ = unplugIn(s.draft, ref)
			} else {
				plugIn(s.draft, ref, want[k])
			}
			if err := s.followNames(s.draft); err != nil {
				return err
			}
			if err := s.refresh(); err != nil {
				return err
			}
			plugged = true
			break
		}
		if !plugged {
			break
		}
	}
	now := s.facts()
	devices := deviceAddresses(s.plan)
	for _, k := range of(OpenName) {
		if now[k] == want[k] {
			continue
		}
		ref := strings.TrimPrefix(k, OpenName+":")
		at := cmp.Or(devices[ref], ref)
		plc, address, ok := strings.Cut(at, ":")
		if !ok {
			continue // the device no longer reaches the PLC
		}
		if err := s.setSignalIn(s.draft, plc, address, want[k]); err != nil {
			return err
		}
	}
	for _, k := range of(OpenSetting) {
		if now[k] == want[k] {
			continue
		}
		ref := strings.TrimPrefix(k, OpenSetting+":")
		i := strings.LastIndex(ref, ".")
		if i < 0 {
			continue
		}
		if err := setParamIn(s.draft, ref[:i], ref[i+1:], want[k]); err != nil {
			return err
		}
	}
	if err := s.refresh(); err != nil {
		return err
	}
	now = s.facts()
	for _, k := range keys {
		if now[k] != want[k] {
			return fmt.Errorf("%s could not be set as it was", s.label(k))
		}
	}
	return nil
}

// withOpen is a station's file with the values of its open items set as given.
func withOpen(lib *model.Library, station []byte, want map[string]string, open map[string]bool) ([]byte, error) {
	v, err := viewOf(lib, station)
	if err != nil {
		return nil, err
	}
	if err := v.setOpen(want, open); err != nil {
		return nil, err
	}
	return v.draft.bytes()
}

// openValues are the values of the open items of the station being built.
func (s *BuilderService) openValues(open map[string]bool) map[string]string {
	out := map[string]string{}
	for k, v := range s.facts() {
		if open[k] {
			out[k] = v
		}
	}
	return out
}

// item is an item of a station as people see it: what it is, the box of the wiring or the
// module it is on, and its value.
type item struct {
	Label, Where, Shown string
}

// pinCarries is what a pin carries as people read it: the device first, then its signal, as
// "B3 Pallet at end · beam interrupted".
func pinCarries(device, function string) string {
	if device == "" {
		return function
	}
	if function == "" {
		return device
	}
	return device + " · " + strings.ToLower(function[:1]) + function[1:]
}

// items are the items of the station being built that an exercise can open, by their keys.
func (s *BuilderService) items() map[string]item {
	out := map[string]item{}
	wiring := s.wiring()
	connectors := map[string]string{}
	for _, st := range wiring.Stations {
		for _, b := range st.Boxes {
			for _, c := range b.Connectors {
				connectors[c.Ref] = fmt.Sprintf("%s of %s", c.ID, boxName(b))
			}
		}
	}
	partner := map[string]string{}
	for _, c := range wiring.Cables {
		partner[c.From], partner[c.To] = c.To, c.From
	}
	devices := s.devicesAt()
	for _, st := range wiring.Stations {
		for _, b := range st.Boxes {
			for _, c := range b.Connectors {
				shown := "nothing"
				if p := partner[c.Ref]; p != "" {
					shown = cmp.Or(connectors[p], p)
				}
				out[itemKey(OpenCable, c.Ref)] = item{Label: "Cable at " + connectors[c.Ref], Where: b.ID, Shown: shown}
				for _, p := range c.Pins {
					carries := "spare"
					if p.Function != "" || p.Source != "" {
						carries = pinCarries(p.Source, cmp.Or(p.Function, "signal"))
					}
					pin := fmt.Sprintf("%s at %s of %s", p.Pin, c.ID, boxName(b))
					out[itemKey(OpenPin, b.ID+"."+c.ID+"."+p.Pin)] = item{Label: "Pin " + pin, Where: b.ID, Shown: carries}
					if p.Address == "" {
						continue
					}
					at := p.PLC + ":" + p.Address
					what := pin
					if p.Function != "" {
						what = pinCarries(p.Source, p.Function)
					}
					out[itemKey(OpenName, cmp.Or(devices[at], at))] = item{Label: "Name of " + what, Where: b.ID, Shown: cmp.Or(p.Name, "none")}
				}
			}
		}
	}
	for _, m := range s.draft.Modules {
		def := s.bundle.Modules[m.Module]
		if def == nil {
			continue
		}
		name := cmp.Or(m.Name, def.Name)
		add := func(id, name string, list []BuilderParam) {
			for _, p := range list {
				if p.Kind == "" {
					continue // not one people see
				}
				shown := strings.TrimSpace(cmp.Or(p.Value, p.Default) + " " + p.Unit)
				out[itemKey(OpenSetting, id+"."+p.ID)] = item{Label: fmt.Sprintf("%s of %s", cmp.Or(p.Label, p.ID), name), Where: id, Shown: shown}
			}
		}
		add(m.ID, name, params(def, m.Params, nil))
		for _, c := range def.Modules {
			sub := s.bundle.Modules[c.Module]
			if sub == nil {
				continue
			}
			var given map[string]json.RawMessage
			if change := m.Parts[c.ID]; change != nil {
				given = change.Params
			}
			add(m.ID+"/"+c.ID, cmp.Or(c.Name, sub.Name), params(sub, given, c.Params))
		}
	}
	return out
}

func boxName(b WiringBox) string {
	if b.Of != "" {
		return b.Name + ", " + b.Of
	}
	return b.Name
}

// label says what an item of the station being built is, by its key.
func (s *BuilderService) label(key string) string {
	if it, ok := s.items()[key]; ok {
		return it.Label
	}
	_, ref, _ := strings.Cut(key, ":")
	return ref
}

// --- A student building on an exercise's station changes only what it opens. ---

// mayBuild refuses what changes more than the items of a station, while a student builds.
func (s *BuilderService) mayBuild() error {
	if s.student != nil {
		return errLockedStation
	}
	return nil
}

// mayChange refuses to change items that are not open, while a student builds.
func (s *BuilderService) mayChange(keys ...string) error {
	if s.student == nil {
		return nil
	}
	for _, k := range keys {
		if !s.student[k] {
			return fmt.Errorf("%s is locked in this exercise", sentence(s.label(k)))
		}
	}
	return nil
}

// mayMovePin refuses to swap pins that are not both open.
func (s *BuilderService) mayMovePin(terminal, from, to string) error {
	return s.mayChange(itemKey(OpenPin, terminal+"."+from), itemKey(OpenPin, terminal+"."+to))
}

// mayPlug refuses to plug a cable from a onto b, or to take it off a where b is "", where that
// moves a cable at a connector that is locked. A locked connector's cable still goes on and
// off at an open one.
func (s *BuilderService) mayPlug(a, b string) error {
	if s.student == nil {
		return nil
	}
	partners := func(d *draft) map[string]string {
		out := map[string]string{}
		for _, c := range d.Cables {
			out[c.From], out[c.To] = c.To, c.From
		}
		return out
	}
	after := &draft{Cables: slices.Clone(s.draft.Cables)}
	if b == "" {
		_ = unplugIn(after, a)
	} else {
		plugIn(after, a, b)
	}
	was, now := partners(s.draft), partners(after)
	refs := slices.Sorted(maps.Keys(was))
	for ref := range now {
		if _, ok := was[ref]; !ok {
			refs = append(refs, ref)
		}
	}
	slices.Sort(refs)
	for _, ref := range refs {
		k := itemKey(OpenCable, ref)
		if was[ref] != now[ref] && !s.student[k] && !(throughOpen(was[ref], s.student) && throughOpen(now[ref], s.student)) {
			return s.mayChange(k)
		}
	}
	return nil
}

// mayName refuses to name a signal whose name is not open.
func (s *BuilderService) mayName(plc, address string) error {
	if s.student == nil {
		return nil
	}
	def := s.draft.plcDef(plc)
	if def == nil {
		return fmt.Errorf("the station has no PLC %s", plc)
	}
	key, k := s.plcKey(def)
	return s.mayChange(itemKey(OpenName, s.nameRef(key, canonical(s.plan, k, address))))
}

// mayParam refuses to change a setting that is not open.
func (s *BuilderService) mayParam(id, param string) error {
	return s.mayChange(itemKey(OpenSetting, id+"."+param))
}

// mayCommit refuses a station that differs from the one being built in more than the items
// a student may change: the backstop behind the steps' own checks.
func (s *BuilderService) mayCommit(d *draft, bundle *model.Bundle, plan *model.Plan) error {
	if s.student == nil || s.draft == nil {
		return nil
	}
	after := &BuilderService{lib: s.lib, draft: d, bundle: bundle, plan: plan}
	switch k := lockedChange(s, after, s.student); k {
	case "":
		return nil
	case "station":
		return errLockedStation
	case OpenName:
		// Names are set only where open, so what changes them here is a cable taken off,
		// which leaves the names of its signals behind at their addresses.
		return errors.New("the names of the signals stay with their sensors: plug the cable into another connector rather than taking it off")
	default:
		return fmt.Errorf("%s is locked in this exercise", sentence(s.label(k)))
	}
}

// OpenState says how the station being built is locked by an exercise: Student, that only the
// Items open can change; Teacher, that items can be opened and locked again. Items are keys,
// such as pin:belt/io.T.I2.
type OpenState struct {
	Student bool     `json:"student"`
	Teacher bool     `json:"teacher"`
	Items   []string `json:"items"`
}

// openState is how the station being built is locked, nil for one on no exercise.
func (s *BuilderService) openState() *OpenState {
	switch {
	case s.student != nil:
		return &OpenState{Student: true, Items: slices.Sorted(maps.Keys(s.student))}
	case s.project == "" || s.sim == nil:
		return nil
	}
	open, ok := s.sim.teacherOpen()
	if !ok {
		return nil
	}
	return &OpenState{Teacher: true, Items: slices.Sorted(maps.Keys(open))}
}
