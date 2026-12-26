package model

import (
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The levels of the catalog: stations, the modules they are built from, the accessories that
// go onto modules, and shared parts.
const (
	LevelStation   = "station"
	LevelModule    = "module"
	LevelAccessory = "accessory"
	LevelPart      = "part"
)

// previewMaterial colours the parts of a part that take their colour from where it is used.
const previewMaterial = "terminalGray"

// EntryRef names another entry of the catalog.
type EntryRef struct {
	ID string `json:"id"`
	// Ref names the entry among those of other collections with the same id, such as
	// reference:pick-place; it is the id of a station and of one of the user's own.
	Ref   string `json:"ref"`
	Level string `json:"level"`
	Name  string `json:"name"`
}

// Entry is one thing in the catalog, for browsing. A file that cannot be read is
// still listed, with the reason in Error, so that one broken import hides nothing.
type Entry struct {
	EntryRef
	Group       string     `json:"group,omitempty"`
	Description string     `json:"description,omitempty"`
	Version     int        `json:"version,omitempty"`
	Contains    []EntryRef `json:"contains"`
	Error       string     `json:"error,omitempty"`
	// Unknown are the fields of its file that this version does not know, and leaves out.
	Unknown []string `json:"unknown,omitempty"`
	// Mounts are the kinds of site a module can be screwed onto, such as plate-slot.
	Mounts []string `json:"mounts"`
	// Role is what the module is to the builder, such as station for what a station stands on.
	Role string `json:"role,omitempty"`
	// Collection is the collection the entry comes from, "" for the user's own.
	Collection string `json:"collection"`
}

// names lists the entries in a folder across all layers.
func (l *Library) names(dir string, wanted func(fs.DirEntry) (string, bool)) []string {
	seen := map[string]bool{}
	for _, layer := range l.layers {
		items, err := fs.ReadDir(layer, dir)
		if err != nil {
			continue
		}
		for _, item := range items {
			if name, ok := wanted(item); ok {
				seen[name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

func folders(item fs.DirEntry) (string, bool) { return item.Name(), item.IsDir() }

func jsonFiles(item fs.DirEntry) (string, bool) {
	name, ok := strings.CutSuffix(item.Name(), ".json")
	return name, ok && !item.IsDir()
}

// partsIn finds the parts a model tree uses.
func partsIn(nodes []NodeDef, found map[string]bool) {
	for i := range nodes {
		if nodes[i].Part != "" {
			found[nodes[i].Part] = true
		}
		partsIn(nodes[i].Children, found)
	}
}

// resolveRef is the reference that names, whatever a station's own collection is, what a
// reference names in the library with a collection first, "" for what it does not have.
func (l *Library) resolveRef(collection, ref string, files func(id string) []string) string {
	c, id, err := SplitRef(ref)
	if err != nil {
		return ""
	}
	lib := l.Prefer(collection)
	i, _, ok := lib.locate(c, files(id)...)
	if !ok {
		return ""
	}
	return Ref(lib.collections[i], id)
}

func partFiles(id string) []string { return []string{path.Join("parts", id+".json")} }

// Entries lists the whole catalog, with what each entry contains and is used in. A module or
// part is listed for each collection that has one of its id.
func (l *Library) Entries() []Entry {
	type raw struct {
		entry   Entry
		modules []string
		parts   []string
	}
	var all []raw
	add := func(collection, id, level, group, name, description string, version int, err error) *raw {
		e := Entry{EntryRef: EntryRef{ID: id, Ref: Ref(collection, id), Level: level, Name: cmp.Or(name, id)}, Group: group, Description: description, Version: version, Contains: []EntryRef{}, Mounts: []string{}, Collection: collection}
		if err != nil {
			e.Error = err.Error()
		}
		all = append(all, raw{entry: e})
		return &all[len(all)-1]
	}
	// uses notes what a model of a collection names, as references.
	uses := func(r *raw, collection string, modules []InstanceDef, model []NodeDef) {
		for i := range modules {
			if ref := l.resolveRef(collection, modules[i].Module, moduleFiles); ref != "" {
				r.modules = append(r.modules, ref)
			}
		}
		parts := map[string]bool{}
		partsIn(model, parts)
		for _, p := range slices.Sorted(maps.Keys(parts)) {
			if ref := l.resolveRef(collection, p, partFiles); ref != "" {
				r.parts = append(r.parts, ref)
			}
		}
	}
	for _, id := range l.names("stations", folders) {
		var st StationDef
		err := l.read(path.Join("stations", id, "station.json"), &st)
		if err == nil {
			// A station that reads fine can still not fit together, such as a screw beside its slot.
			var b *Bundle
			if b, err = l.Load(id); err == nil {
				_, err = b.Resolve(nil)
			}
		}
		r := add("", id, LevelStation, "", st.Name, st.Description, 0, err)
		r.entry.Collection = l.collectionOf(path.Join("stations", id, "station.json"))
		if i, file, ok := l.locate("", path.Join("stations", id, "station.json")); ok {
			r.entry.Unknown = unknownIn(l.layers[i], file, st)
		}
		uses(r, l.Home(&st), st.Modules, nil)
	}
	seen := map[string]bool{}
	for _, kind := range []struct{ level, folder string }{{LevelModule, "modules"}, {LevelAccessory, "accessories"}} {
		for i, layer := range l.layers {
			items, _ := fs.ReadDir(layer, kind.folder)
			for _, item := range items {
				c, id := l.collections[i], item.Name()
				// A module's own folder wins over an accessory with the same name, and the
				// front layer of the user's own over the others.
				if !item.IsDir() || seen[Ref(c, id)] {
					continue
				}
				seen[Ref(c, id)] = true
				var m ModuleDef
				err := decodeFile(layer, path.Join(kind.folder, id, "module.json"), &m)
				if err == nil {
					err = m.checkRole()
				}
				r := add(c, id, kind.level, m.Group, m.Name, m.Description, m.Version, err)
				r.entry.Role = m.Role
				r.entry.Unknown = unknownIn(layer, path.Join(kind.folder, id, "module.json"), m)
				for _, mount := range m.Mounts {
					if !slices.Contains(r.entry.Mounts, mount.Type) {
						r.entry.Mounts = append(r.entry.Mounts, mount.Type)
					}
				}
				uses(r, c, m.Modules, m.Model)
			}
		}
	}
	for i, layer := range l.layers {
		items, _ := fs.ReadDir(layer, "parts")
		for _, item := range items {
			id, ok := jsonFiles(item)
			c := l.collections[i]
			if !ok || seen["part "+Ref(c, id)] {
				continue
			}
			seen["part "+Ref(c, id)] = true
			var p PartDef
			err := decodeFile(layer, path.Join("parts", item.Name()), &p)
			r := add(c, id, LevelPart, "", p.Name, "", 0, err)
			uses(r, c, nil, p.Model)
		}
	}

	find := func(ref string, part bool) *raw {
		for i := range all {
			if all[i].entry.Ref == ref && all[i].entry.Level != LevelStation && (all[i].entry.Level == LevelPart) == part {
				return &all[i]
			}
		}
		return nil
	}
	link := func(from *raw, to *raw) {
		if to == nil || slices.Contains(from.entry.Contains, to.entry.EntryRef) {
			return
		}
		from.entry.Contains = append(from.entry.Contains, to.entry.EntryRef)
	}
	for i := range all {
		for _, ref := range all[i].modules {
			link(&all[i], find(ref, false))
		}
		for _, ref := range all[i].parts {
			link(&all[i], find(ref, true))
		}
	}
	out := make([]Entry, 0, len(all))
	for i := range all {
		out = append(out, all[i].entry)
	}
	order := []string{LevelStation, LevelModule, LevelAccessory, LevelPart}
	slices.SortStableFunc(out, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(slices.Index(order, a.Level), slices.Index(order, b.Level)), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Collection, b.Collection))
	})
	return out
}

// Preview loads one entry on its own, with no PLC around it, to look at and try out: a
// station by its id, anything else by its reference. A single module becomes a small station
// in which all its parameters can be changed.
func (l *Library) Preview(level, ref string) (*Bundle, error) {
	if level == LevelStation {
		if !safeID.MatchString(ref) {
			return nil, fmt.Errorf("invalid id %q", ref)
		}
		b, err := l.Load(ref)
		if err != nil {
			return nil, err
		}
		b.Preview = true
		return b, nil
	}
	collection, id, err := SplitRef(ref)
	if err != nil {
		return nil, err
	}
	files := moduleFiles(id)
	if level == LevelPart {
		files = partFiles(id)
	}
	layer, _, ok := l.locate(collection, files...)
	if !ok {
		return nil, fmt.Errorf("%s: %w", files[len(files)-1], fs.ErrNotExist)
	}
	b := l.newBundle(l.collections[layer])
	b.Preview = true
	st := &b.Station
	// A single module is tried out with the workpieces of its own collection.
	st.Format, st.ID, st.Workpieces = StationFormat, id, l.previewWorkpieces(level, ref)
	if level == LevelPart {
		p := &PartDef{}
		if err := decodeFile(l.layers[layer], files[0], p); err != nil {
			return nil, err
		}
		b.Modules[ref] = &ModuleDef{Format: FormatVersion, ID: id, Name: cmp.Or(p.Name, id), Level: LevelPart, Model: []NodeDef{{Part: ref, Material: previewMaterial}}, collection: b.Collection, ref: Ref(b.Collection, id)}
		if err := b.loadParts(b.lib, b.Modules[ref].Model, nil); err != nil {
			return nil, err
		}
	}
	if err := b.complete([]InstanceDef{{ID: id, Module: ref}}); err != nil {
		return nil, err
	}
	m := b.Modules[ref]
	st.Name, st.Description = m.Name, m.Description
	st.Modules = []InstanceDef{{ID: id, Module: ref, Params: map[string]Num{}}}
	// Only what people may change is offered: the settings with a label.
	for _, p := range m.Parameters {
		if p.Label == "" {
			continue
		}
		value, err := m.Value(p.Default, nil)
		if err != nil {
			continue
		}
		st.Parameters = append(st.Parameters, previewParameter(p, value, id))
		st.Modules[0].Params[p.ID] = Num{src: p.ID, set: true}
	}
	return b, nil
}

// previewWorkpieces is the workpiece set a module or part is tried out with: the one the
// module names, else the one its own collection names, so that a module meets what it was
// made for, else the library's default.
func (l *Library) previewWorkpieces(level, ref string) string {
	sets := l.names("workpieces", jsonFiles)
	collection, id, _ := SplitRef(ref)
	files := partFiles(id)
	if level != LevelPart {
		files = moduleFiles(id)
	}
	layer, file, ok := l.locate(collection, files...)
	if !ok {
		return l.DefaultWorkpieces()
	}
	m := &ModuleDef{}
	if level != LevelPart && decodeFile(l.layers[layer], file, m) == nil && m.Workpieces != "" && slices.Contains(sets, m.Workpieces) {
		return m.Workpieces
	}
	if c, ok := l.Collection(l.collections[layer]); ok && c.Workpieces != "" && slices.Contains(sets, c.Workpieces) {
		return c.Workpieces
	}
	return l.DefaultWorkpieces()
}

// previewParameter makes a module's parameter editable, with a range around its default.
func previewParameter(p ParameterDef, value float64, module string) StationParameterDef {
	s := StationParameterDef{
		ID: p.ID, Label: cmp.Or(p.Label, p.ID), Unit: p.Unit, Kind: p.Kind, Description: p.Description, Options: p.Options, Names: p.Names,
		Default: value, Module: module, Advanced: p.Label == "", Boolean: p.Default.flag,
	}
	if p.Min != nil && p.Max != nil {
		s.Min, s.Max, s.Step = *p.Min, *p.Max, cmp.Or(p.Step, previewStep(*p.Max-*p.Min))
		return s
	}
	if len(p.Options) > 0 {
		s.Min, s.Max = slices.Min(p.Options), slices.Max(p.Options)
		return s
	}
	switch {
	case p.Default.flag:
		s.Max, s.Step = 1, 1
	case p.Unit == "%":
		s.Max, s.Step = 100, 1
	case value == 0:
		s.Min, s.Max, s.Step = -500, 500, 1
	case value > 0:
		s.Max, s.Step = value*4, previewStep(value)
	default:
		s.Min, s.Step = value*4, previewStep(-value)
	}
	return s
}

func previewStep(value float64) float64 {
	if value >= 10 {
		return 1
	}
	return 0.1
}

// SceneTest places a workpiece to see how a module reacts, while previewing it.
type SceneTest struct {
	Label string `json:"label"`
	Place string `json:"place"`           // action that takes the kind of workpiece
	Clear string `json:"clear"`           // action that removes it again
	Holds bool   `json:"holds,omitempty"` // one held in place, not a queue on a transport
	// Kinds are the workpiece kinds that fit, all of them when it is nil.
	Kinds []string `json:"kinds,omitempty"`
}

// addPreviewTests adds the ways to try out one module: a workpiece held in front of each
// sensor, one placed on each transport of its own, and for a module without a transport, one
// where each process works.
func (r *resolver) addPreviewTests() {
	r.tests = map[string][]SceneTest{}
	if !r.bundle.Preview || len(r.bundle.Station.Docks) > 0 || len(r.bundle.Station.Placing) > 0 {
		return
	}
	radius := r.bundle.Workpieces.Diameter / 2
	add := func(instance, id, label string, seg int, at float64, holds bool, kinds []string) {
		name := instance + "." + id
		r.plan.Actions[name+".test"] = ActionPlan{Type: "placeWorkpiece", Segment: seg, At: at, BlockedBy: -1}
		r.plan.Actions[name+".testClear"] = ActionPlan{Type: "clearTransport", Segment: seg, BlockedBy: -1}
		r.tests[instance] = append(r.tests[instance], SceneTest{Label: label, Place: name + ".test", Clear: name + ".testClear", Holds: holds, Kinds: kinds})
	}
	where := r.where
	defer func() { r.where = where }()
	for _, in := range r.order {
		// What a module's transports take may depend on its own settings.
		r.enter(in)
		for i := range in.mod.Transport {
			name := in.def.ID + "." + in.mod.Transport[i].ID
			if seg, ok := r.segs[name]; ok && !in.mod.Transport[i].Shared {
				t := &in.mod.Transport[i]
				at, kinds := min(radius, r.plan.Segments[seg].Length/2), r.kindsFor(in.mod, t.ID)
				if fed, far := r.fedBy(in, seg); fed != nil {
					// A source fills the start at once, so a workpiece to try goes at the far end,
					// where the ones it puts wait, and only what the source puts fits there.
					if far {
						at = r.plan.Segments[seg].Length
					}
					kinds = slices.DeleteFunc(fed, func(k string) bool { return kinds != nil && !slices.Contains(kinds, k) })
				}
				add(in.def.ID, t.ID, "Place on "+cmp.Or(t.Label, t.ID), seg, at, false, kinds)
			}
		}
	}
	for i := range r.plan.Sensors {
		s := &r.plan.Sensors[i]
		instance, id, _ := cutLast(s.Name, ".")
		// Far enough along the beam that it does not touch the sensor, and near enough for one
		// that sees no further than a few mm.
		at := max(s.Reach/2, radius+3)
		kinds, length := map[string]float64{}, at
		for k := range r.bundle.Workpieces.Kinds {
			kind := &r.bundle.Workpieces.Kinds[k]
			kinds[kind.ID] = max(s.Reach/2, r.halfAt(kind, r.bundle.Workpieces.Height/2)+min(3, s.Reach/8))
			length = max(length, kinds[kind.ID])
		}
		from := Point{s.Origin.X, s.Origin.Y, s.Origin.Z - r.bundle.Workpieces.Height/2}
		seg := SegmentPlan{
			Name: s.Name + ".test", From: from, To: Point{from.X + s.Dir.X*(length+1), from.Y + s.Dir.Y*(length+1), from.Z},
			Length: length + 1, Drive: -1, Reverse: -1, Factor: -1, FreeFrom: -1, Next: -1, Prev: -1, Travel: r.state(s.Name + ".test.travel"), Count: r.state(s.Name + ".test.count"), Before: r.state(s.Name + ".test.before"),
		}
		r.plan.Segments = append(r.plan.Segments, seg)
		add(instance, id, "Hold in front of the sensor", len(r.plan.Segments)-1, at, true, nil)
		place := r.plan.Actions[s.Name+".test"]
		place.Kinds = kinds
		r.plan.Actions[s.Name+".test"] = place
	}
	for i := range r.plan.Processes {
		p := &r.plan.Processes[i]
		instance, id, _ := cutLast(p.Name, ".")
		in := r.instances[instance]
		if in == nil || len(in.mod.Transport) > 0 {
			continue
		}
		z, kinds := r.under(p)
		if len(kinds) == 0 {
			continue
		}
		r.plan.Segments = append(r.plan.Segments, SegmentPlan{
			Name: p.Name + ".test", From: Point{p.Origin.X, p.Origin.Y, z}, To: Point{p.Origin.X + 1, p.Origin.Y, z},
			Length: 1, Drive: -1, Reverse: -1, Factor: -1, FreeFrom: -1, Next: -1, Prev: -1, Travel: r.state(p.Name + ".test.travel"), Count: r.state(p.Name + ".test.count"), Before: r.state(p.Name + ".test.before"),
		})
		label := "Put where it works"
		if about := r.plan.Devices[p.Name].Label; about != "" {
			label = "Put under the " + strings.ToLower(strings.TrimPrefix(about, "the "))
		}
		add(instance, id, label, len(r.plan.Segments)-1, 0, true, kinds)
	}
	r.alone = true
	for _, in := range r.order {
		r.enter(in)
		r.examplePlaces(in)
	}
}

// exampleCatch is how far off a workpiece may be set down at a place of an example to stand there.
const exampleCatch = 20

// examplePlaces makes the places where the examples in a module's help have workpieces: a nest at
// each, which holds what is put there or what the module sets down. One whose position cannot be
// worked out is left out, which the help says, as a mistake there never keeps a module from
// loading.
func (r *resolver) examplePlaces(in *instance) {
	if in.mod.Help == nil || r.err != nil {
		return
	}
	help := *in.mod.Help
	help.Examples, help.problems = nil, slices.Clone(help.problems)
	for _, x := range in.mod.Help.Examples {
		on := r.enabled(x.When)
		if r.err != nil {
			r.err = nil
			help.problems = append(help.problems, HelpProblem{Title: fmt.Sprintf("The example “%s” is left out", x.Name), Text: "Its “when” is a formula with the module's parameters, and cannot be worked out."})
			continue
		}
		if on {
			help.Examples = append(help.Examples, x)
		}
	}
	in.help = &help
	for i, x := range help.Examples {
		for k, s := range x.Steps {
			if s.Place == nil || s.Place.At == nil {
				continue
			}
			at := in.world(r.vec(*s.Place.At))
			if r.err != nil {
				r.err = nil
				continue
			}
			name := in.def.ID + ExamplePlace(i, k)
			r.plan.Segments = append(r.plan.Segments, SegmentPlan{
				Name: name, From: at, To: at, Capture: exampleCatch, Drive: -1, Reverse: -1, Factor: -1, FreeFrom: -1, Next: -1, Prev: -1,
				Travel: r.state(name + ".travel"), Count: r.state(name + ".count"), Before: r.state(name + ".before"),
			})
			r.plan.Actions[name] = ActionPlan{Type: "placeWorkpiece", Segment: len(r.plan.Segments) - 1, BlockedBy: -1}
		}
	}
}

// under is the height at which the most kinds of workpiece stand with their top where a process
// works, and those kinds.
func (r *resolver) under(p *ProcessPlan) (z float64, kinds []string) {
	height := func(k *WorkpieceKind) float64 {
		return cmp.Or(k.Height, r.bundle.Workpieces.Height)
	}
	all := r.bundle.Workpieces.Kinds
	for i := range all {
		base := p.Origin.Z - p.Reach/2 - height(&all[i])
		var fit []string
		for k := range all {
			if top := base + height(&all[k]); top <= p.Origin.Z && top >= p.Origin.Z-p.Reach {
				fit = append(fit, all[k].ID)
			}
		}
		if len(fit) > len(kinds) {
			z, kinds = base, fit
		}
	}
	return z, kinds
}

// halfAt is how far a kind of workpiece reaches from its middle at a height over its bottom.
func (r *resolver) halfAt(kind *WorkpieceKind, height float64) float64 {
	if len(kind.Size) > 0 {
		return kind.Size[0] / 2
	}
	points := kind.Points
	if len(points) == 0 {
		points = r.bundle.Workpieces.Points
	}
	half, widest := 0.0, 0.0
	for i, p := range points {
		widest = max(widest, p[0])
		if i == 0 {
			continue
		}
		a, b := points[i-1], p
		if a[1] > b[1] {
			a, b = b, a
		}
		if height < a[1] || height > b[1] {
			continue
		}
		at := max(a[0], b[0])
		if b[1] > a[1] {
			at = a[0] + (b[0]-a[0])*(height-a[1])/(b[1]-a[1])
		}
		half = max(half, at)
	}
	return cmp.Or(half, widest, r.bundle.Workpieces.Diameter/2)
}

// kindsFor are the workpiece kinds a module's transport takes, as its own placeWorkpiece
// actions say by their family, such as cartons on a carton conveyor, or as the one a pusher
// fills it from takes: nil when they do not say, and then every kind fits. A family the set
// does not have leaves none.
func (r *resolver) kindsFor(mod *ModuleDef, transport string) []string {
	return r.kindsVia(mod, transport, len(mod.Devices))
}

// kindsVia is kindsFor, following pushers back at most hops times, so that pushers that fill
// each other in a ring cannot lead it round forever.
func (r *resolver) kindsVia(mod *ModuleDef, transport string, hops int) []string {
	families := map[string]bool{}
	for _, a := range mod.Actions {
		if a.Type == "placeWorkpiece" && a.Transport == transport && a.Family != "" {
			families[a.Family] = true
		}
	}
	if len(families) == 0 {
		// One that a pusher fills from another takes what that one takes.
		for _, d := range mod.Devices {
			if d.Type == "pusher" && d.To == transport && d.From != transport && hops > 0 && r.enabled(d.When) {
				return r.kindsVia(mod, d.From, hops-1)
			}
		}
		return nil
	}
	kinds := []string{}
	for _, k := range r.bundle.Workpieces.Kinds {
		if families[k.Family] {
			kinds = append(kinds, k.ID)
		}
	}
	return kinds
}

// fedBy gives the kinds that the sources of a module put onto one of its transports, nil when
// none does, and whether they put them at its start, so that its far end is free.
func (r *resolver) fedBy(in *instance, seg int) (kinds []string, start bool) {
	g := &r.plan.Segments[seg]
	for i := range r.plan.Sources {
		s := &r.plan.Sources[i]
		if !strings.HasPrefix(s.Name, in.def.ID+".") {
			continue
		}
		at := s.Chain.Apply(s.Origin, nil)
		if toSegment(at, g.From, g.To) > 1 {
			continue
		}
		for _, k := range s.Kinds {
			if !slices.Contains(kinds, k) {
				kinds = append(kinds, k)
			}
		}
		start = start || dist(at, g.From) < dist(at, g.To)
	}
	return kinds, start
}

// toSegment is how far a point is from the nearest point of a straight segment.
func toSegment(p, a, b Point) float64 {
	d := Point{b.X - a.X, b.Y - a.Y, b.Z - a.Z}
	n := d.X*d.X + d.Y*d.Y + d.Z*d.Z
	if n == 0 {
		return dist(p, a)
	}
	f := max(0, min(1, ((p.X-a.X)*d.X+(p.Y-a.Y)*d.Y+(p.Z-a.Z)*d.Z)/n))
	return dist(p, Point{a.X + d.X*f, a.Y + d.Y*f, a.Z + d.Z*f})
}

func cutLast(s, sep string) (string, string, bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

// behaviour says in words what the devices and transports of a module do, from the
// values it is resolved with, and notes for each what it is.
func (r *resolver) behaviour(in *instance) []string {
	out := []string{}
	about := func(of map[string]DeviceAbout, id, label string, from int) {
		of[in.def.ID+"."+id] = DeviceAbout{Label: label, Text: strings.Join(out[from:], " ")}
	}
	mm := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	for i := range in.mod.Devices {
		d := &in.mod.Devices[i]
		if !r.enabled(d.When) {
			continue
		}
		from := len(out)
		switch d.Type {
		case "cylinder":
			how := "A spring returns it when the valve switches off."
			switch d.Valve {
			case "bistable":
				how = "It keeps its position until the other valve coil switches."
			case "closedCentre":
				how = "With neither valve coil on, it stops where it is."
			case "exhaustCentre":
				how = "With neither valve coil on, it stops and is let go free."
			}
			if back := r.num(d.RetractSpeed); back > 0 {
				how += fmt.Sprintf(" It goes back in %s s.", mm(round2(r.num(d.Stroke)/back)))
			}
			if d.Air != "" {
				how += " It needs compressed air to move."
			}
			moves := fmt.Sprintf("moves %s mm", mm(r.num(d.Stroke)))
			if turn := r.turns(in.mod, d.ID); turn > 0 {
				moves = fmt.Sprintf("turns it by %s°", mm(round2(turn)))
			}
			out = append(out, fmt.Sprintf("Cylinder, at rest %s: %s in %s s. %s", d.Rest, moves, mm(round2(r.num(d.Stroke)/r.num(d.Speed))), how))
		case "rotarySolenoid":
			out = append(out, fmt.Sprintf("Rotary solenoid: turns %s° in %s s while switched on and returns when switched off.", mm(r.num(d.Stroke)), mm(round2(r.num(d.Stroke)/r.num(d.Speed)))))
		case "rotaryDrive":
			out = append(out, fmt.Sprintf("Semi-rotary drive: swivels %s° in %s s while switched on and swivels back when switched off.", mm(r.num(d.Stroke)), mm(round2(r.num(d.Stroke)/r.num(d.Speed)))))
		case "distanceSensor":
			how := "Measures"
			if r.vec(d.Direction) == (Point{}) {
				how = "Measures straight down"
			}
			if cone := r.num(d.Cone); cone > 0 {
				how = fmt.Sprintf("Ultrasonic: %s to the nearest surface within a cone of %s°,", strings.ToLower(how), mm(cone))
			}
			line := fmt.Sprintf("%s from %s to %s mm as 0 to 10 V", how, mm(r.num(d.Min)), mm(r.num(d.Reach)))
			if near := r.num(d.Threshold); near > 0 {
				line += fmt.Sprintf(", and switches on when something is within %s mm", mm(near))
			}
			out = append(out, line+".")
		case "lightGrid":
			out = append(out, fmt.Sprintf("Light grid: %s beams %s mm long, %s mm apart, each on while broken, with how many are and the highest.", mm(r.num(d.Beams)), mm(r.num(d.Reach)), mm(math.Sqrt(r.vec(d.Pitch).X*r.vec(d.Pitch).X+r.vec(d.Pitch).Y*r.vec(d.Pitch).Y+r.vec(d.Pitch).Z*r.vec(d.Pitch).Z))))
		case "codeReader":
			what := "the code of its kind"
			if d.Gives == "id" {
				what = "its id"
			}
			out = append(out, fmt.Sprintf("Code reader: reads %s off the first workpiece within %s mm.", what, mm(r.num(d.Reach))))
		case "rfid":
			out = append(out, fmt.Sprintf("RFID reader: reads and writes the tag of the nearest workpiece within %s mm, word by word.", mm(r.num(d.Reach))))
		case "source":
			how := "puts one each time its input comes on"
			if every := r.num(d.Every); every > 0 {
				how = fmt.Sprintf("puts one each %s s, and each time its input comes on", mm(every))
			}
			var kinds []string
			for _, id := range d.Kinds {
				for k := range r.bundle.Workpieces.Kinds {
					if kind := &r.bundle.Workpieces.Kinds[k]; kind.ID == id {
						id = strings.ToLower(cmp.Or(kind.Label, id))
						break
					}
				}
				if !slices.Contains(kinds, id) {
					kinds = append(kinds, id)
				}
			}
			what := "of " + strings.Join(kinds, ", ")
			if len(d.Kinds) > 1 && d.Pick == "random" {
				what = "picked at random from " + strings.Join(kinds, ", ")
			} else if len(d.Kinds) > 1 {
				what = "in turn of " + strings.Join(kinds, ", ")
			}
			line := fmt.Sprintf("Source: %s, %s, as soon as there is room.", how, what)
			if limit := r.num(d.Max); limit > 0 {
				line += fmt.Sprintf(" It is empty after %s.", mm(limit))
			}
			out = append(out, line)
		case "sink":
			out = append(out, "Sink: takes away every workpiece that comes into it, and counts them.")
		case "vehicle":
			out = append(out, fmt.Sprintf("Vehicle: drives along the tracks of the floor at %s mm/s while its input forward is on, and takes the branch at a junction while its input branch is on.", mm(r.num(d.Speed))))
		case "scale":
			out = append(out, fmt.Sprintf("Scale: weighs what stands on it, up to %s g as 0 to 10 V.", mm(r.num(d.Max))))
		case "gripper":
			switch {
			case d.Cylinder != "":
				out = append(out, "Picks up the workpiece between its jaws when they close, carries it, and sets it down on what is below when they open.")
			case d.Detect == "metal":
				out = append(out, "Magnet: holds a metal workpiece it touches from above while switched on, and sets it down on what is below when switched off.")
			default:
				out = append(out, "Suction cup: holds a workpiece it touches from above while the vacuum is on, and sets it down on what is below when it goes off.")
			}
		case "axis":
			how := fmt.Sprintf("Moves %s mm in %s s while its motor runs, and stops wherever the motor stops.", mm(r.num(d.Stroke)), mm(round2(r.num(d.Stroke)/r.num(d.Speed))))
			if d.Wrap {
				how = fmt.Sprintf("Turns a full turn in %s s while its motor runs, on and on, and stops wherever the motor stops.", mm(round2(r.num(d.Stroke)/r.num(d.Speed))))
			}
			if len(d.Targets) > 0 {
				how = fmt.Sprintf("Drives to one of %d fixed positions, at %s %s/s.", len(d.Targets), mm(round2(r.num(d.Speed))), unitOf(in.mod, d.ID))
			} else if d.Setpoint {
				how = fmt.Sprintf("Drives to the position it is given, at %s %s/s.", mm(round2(r.num(d.Speed))), unitOf(in.mod, d.ID))
			}
			if ramp := r.num(d.Ramp); ramp > 0 {
				how += fmt.Sprintf(" It takes %s s to get up to speed and to stop.", mm(ramp))
			}
			if r.num(d.Limited) >= 0.5 {
				how += " Its force is limited: it stops on what it presses on."
			}
			out = append(out, "Axis: "+how)
		case "encoder":
			what := d.Transport
			if d.Axis != "" {
				what = d.Axis
			}
			out = append(out, fmt.Sprintf("Encoder: counts once each %s mm (or degrees) that %s moves, with its two tracks.", mm(r.num(d.Resolution)), what))
		case "logic":
			what := d.Expr
			if what == "" {
				what = fmt.Sprintf("on from %s until %s", d.Set, d.Reset)
			}
			out = append(out, fmt.Sprintf("Logic %s: %s.", d.ID, what))
		case "pusher":
			out = append(out, "Pushes the lowest workpiece of the stack out with its cylinder, and leaves it on what lies below at the end of the stroke.")
		case "fixture":
			out = append(out, fmt.Sprintf("Fixture %s: while on, holds the workpiece in it where it is, whatever the transport under it does.", d.ID))
		case "solid":
			if text := "Solid: workpieces cannot pass through it, and it cannot move into them."; !slices.Contains(out, text) {
				out = append(out, text)
			}
		case "reedSwitch":
			out = append(out, fmt.Sprintf("Position sensor: on when %s is %s.", d.Cylinder, d.At))
		case "sensor":
			var what string
			switch d.Detect {
			case "metal":
				what = fmt.Sprintf("Inductive: switches on for metal within %s mm, less for metals other than steel, and nothing else.", mm(round2(r.num(d.Reach))))
			case "reflection":
				what = fmt.Sprintf("Switches on when the first surface within %s mm reflects at least %s%% of the light.", mm(round2(r.num(d.Reach))), mm(r.num(d.Threshold)))
			case "capacitive":
				what = fmt.Sprintf("Capacitive: switches on for any material within %s mm", mm(round2(r.num(d.Reach))))
				if th := r.num(d.Threshold); th > 0 {
					what += fmt.Sprintf(" with a relative permittivity of at least %s, also through a wall of less", mm(th))
				}
				what += "."
			case "colour":
				what = fmt.Sprintf("Colour sensor: says which of its %d taught colours the first surface within %s mm has.", len(d.Colours), mm(round2(r.num(d.Reach))))
			default:
				what = fmt.Sprintf("Switches on when what is in its %s mm beam lets less than %s%% of the light through.", mm(round2(r.num(d.Reach))), mm(r.num(d.Threshold)))
			}
			if delay := r.num(d.OffDelay); delay > 0 {
				what += fmt.Sprintf(" Stays on for %s s after it passes.", mm(delay))
			}
			if d.Mirror != nil && r.enabled(d.Mirror.When) {
				what += fmt.Sprintf(" A mirror folds the beam, which runs on for another %s mm.", mm(r.num(d.Mirror.Reach)))
			}
			out = append(out, what)
		case "motorController":
			out = append(out, "Motor controller: one direction input runs the motor, both or none stop it, and creep halves the speed.")
		case "button":
			out = append(out, fmt.Sprintf("Button %s: on while pressed.", d.ID))
		case "key":
			out = append(out, fmt.Sprintf("Key switch %s: stays where it is turned.", d.ID))
		case "process":
			if hold := r.num(d.Time); hold > 0 {
				out = append(out, fmt.Sprintf("Works on the workpiece under it, and is done once it has been on for %s s.", mm(hold)))
			}
		}
		about(r.plan.Devices, d.ID, d.Label, from)
	}
	for i := range in.mod.Transport {
		t := &in.mod.Transport[i]
		idx, ok := r.segs[in.def.ID+"."+t.ID]
		if !ok {
			continue
		}
		s := &r.plan.Segments[idx]
		from := len(out)
		switch {
		case t.Static:
			out = append(out, "A surface to put workpieces on.")
		case t.Shared:
			out = append(out, fmt.Sprintf("Guides workpieces along a %s mm curve at the speed of the transport before it.", mm(round2(s.Length))))
		case t.Drive != "":
			out = append(out, fmt.Sprintf("Moves workpieces %s mm at %s mm/s while its drive runs.", mm(round2(s.Length)), mm(round2(s.Speed))))
		default:
			out = append(out, fmt.Sprintf("Workpieces slide %s mm by gravity at %s mm/s and queue at the end.", mm(round2(s.Length)), mm(round2(s.Speed))))
		}
		about(r.plan.Transports, t.ID, t.Label, from)
	}
	// Many places of one kind, as on a rack, say so once.
	return slices.Compact(out)
}

// turns is by how many degrees a device turns a node of its module, 0 where it moves it.
func (r *resolver) turns(mod *ModuleDef, device string) float64 {
	for _, j := range mod.Joints {
		if strings.HasPrefix(j.Driver, device+".") && j.Type == "revolute" && len(j.Range) == 2 {
			return math.Abs(r.num(j.Range[1]) - r.num(j.Range[0]))
		}
	}
	return 0
}

func round2(v float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 2, 64), 64)
	return f
}

// unitOf is what a device moves a node of its module in: degrees where its joint turns it, and
// mm otherwise.
func unitOf(mod *ModuleDef, device string) string {
	for _, j := range mod.Joints {
		if strings.HasPrefix(j.Driver, device+".") && j.Type == "revolute" {
			return "°"
		}
	}
	return "mm"
}
