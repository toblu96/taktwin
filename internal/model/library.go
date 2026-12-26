package model

import (
	"archive/zip"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/toblu96/taktwin/internal/fields"
	"github.com/toblu96/taktwin/internal/version"
	"github.com/toblu96/taktwin/st"
	"io"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// PackageExtension is the file extension of a collection, or of a station package, as a
// file: a zip with the same folders as the catalog.
const PackageExtension = ".taktwin"

// CollectionFile is the manifest at the root of a collection: a library layer of stations,
// modules, accessories, parts, workpieces and exercises that is installed, updated and
// removed as a whole, such as the app's own reference models. A layer without one, such as
// the user's own stations, belongs to no collection.
const CollectionFile = "collection.json"

// CollectionDef is the content of collection.json.
type CollectionDef struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
	// Station is the station the app opens first, if this is the first collection to name one.
	Station string `json:"station,omitempty"`
	// Workpieces are what a new station and a module tried out on its own work with, if
	// this is the first collection to name them.
	Workpieces string `json:"workpieces,omitempty"`
	// App is the oldest version of Taktwin that reads the collection, such as 0.5.0. An
	// older app refuses it.
	App string `json:"app,omitempty"`
}

// NewerAppError says that a collection needs a newer version of Taktwin than this one.
type NewerAppError struct {
	Collection, App string
}

func (e *NewerAppError) Error() string {
	return fmt.Sprintf("the collection %s needs Taktwin %s or newer, and this is %s", e.Collection, e.App, version.Version)
}

// ReadCollection reads the manifest of a layer; ok is false for a layer without one.
func ReadCollection(layer fs.FS) (c CollectionDef, ok bool, err error) {
	data, err := fs.ReadFile(layer, CollectionFile)
	if errors.Is(err, fs.ErrNotExist) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	// Which app it needs comes first, as a newer collection may be written in another way.
	var head CollectionDef
	if json.Unmarshal(data, &head) == nil && version.Newer(head.App, version.Version) {
		return head, false, &NewerAppError{Collection: cmp.Or(head.Name, head.ID), App: head.App}
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, false, fmt.Errorf("%s: %w", CollectionFile, err)
	}
	if !safeID.MatchString(c.ID) {
		return c, false, fmt.Errorf("%s: invalid collection id %q", CollectionFile, c.ID)
	}
	return c, true, nil
}

// Library finds model files in layers. Earlier layers win, so the user's own module shadows
// a collection's of the same id; a station finds the modules and parts of its own collection
// before those of the others, so that each collection's ids need only be unique in it.
type Library struct {
	layers []fs.FS
	// collections are the layers' collection ids, "" for a layer of none.
	collections []string
}

// NewLibrary returns a library over the given layers.
func NewLibrary(layers ...fs.FS) *Library {
	l := &Library{layers: layers}
	for _, layer := range layers {
		c, _, _ := ReadCollection(layer)
		l.collections = append(l.collections, c.ID)
	}
	return l
}

// collectionOf is the collection of the layer a file comes from, the front one that has it.
func (l *Library) collectionOf(name string) string {
	for i, layer := range l.layers {
		if _, err := fs.Stat(layer, name); err == nil {
			return l.collections[i]
		}
	}
	return ""
}

// ReadPackage opens station package data as a library layer.
func ReadPackage(r io.ReaderAt, size int64) (fs.FS, error) {
	z, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("not a station package: %w", err)
	}
	return z, nil
}

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// ReadFile returns a file as the first layer that has it holds it, such as a station's
// station.json, for copying it.
func (l *Library) ReadFile(name string) ([]byte, error) {
	for _, layer := range l.layers {
		data, err := fs.ReadFile(layer, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return data, err
	}
	return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
}

// Folder reads the files of a folder from the first collection that has it, such as the
// example program a collection has for a station's PLC. Layers of no collection, such as the
// user's own folder, where the projects of the programs are, are left out. It gives none for a
// folder no collection has.
func (l *Library) Folder(dir string) (map[string][]byte, error) {
	for i, layer := range l.layers {
		if l.collections[i] == "" {
			continue
		}
		items, err := fs.ReadDir(layer, dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out := map[string][]byte{}
		for _, it := range items {
			if it.IsDir() {
				continue
			}
			data, err := fs.ReadFile(layer, path.Join(dir, it.Name()))
			if err != nil {
				return nil, err
			}
			out[it.Name()] = data
		}
		return out, nil
	}
	return nil, nil
}

// LayerFile is a file of a folder in one layer of a library.
type LayerFile struct {
	Name string
	// Collection is the collection the layer is, "" for one of none such as the user's folder.
	Collection string
	Data       []byte
}

// Files reads the files of a folder in every layer that has it, the front layer first, such
// as the connections that collections and the user's folder bring. A file that cannot be read
// is left out.
func (l *Library) Files(dir string) []LayerFile {
	var out []LayerFile
	for i, layer := range l.layers {
		items, err := fs.ReadDir(layer, dir)
		if err != nil {
			continue
		}
		for _, it := range items {
			if it.IsDir() {
				continue
			}
			data, err := fs.ReadFile(layer, path.Join(dir, it.Name()))
			if err != nil {
				continue
			}
			out = append(out, LayerFile{Name: it.Name(), Collection: l.collections[i], Data: data})
		}
	}
	return out
}

// With returns a library with another layer in front, such as a station being edited.
func (l *Library) With(layer fs.FS) *Library {
	return NewLibrary(append([]fs.FS{layer}, l.layers...)...)
}

// Prefer returns the library with a collection's layers in front of the other collections',
// behind those of none such as the user's own: where a station of that collection finds the
// modules, parts and materials it names, so that two collections can each have a module of
// the same id. It is the library itself for "".
func (l *Library) Prefer(collection string) *Library {
	if collection == "" || !slices.Contains(l.collections, collection) {
		return l
	}
	out := &Library{}
	rank := func(c string) int {
		switch c {
		case "":
			return 0
		case collection:
			return 1
		}
		return 2
	}
	for r := range 3 {
		for i, layer := range l.layers {
			if rank(l.collections[i]) == r {
				out.layers = append(out.layers, layer)
				out.collections = append(out.collections, l.collections[i])
			}
		}
	}
	return out
}

// RefSeparator joins a collection's id and a module's or part's in a reference to the one of
// that collection, such as reference:pick-place, where a station names a module of another
// collection than its own that has one of the same id.
const RefSeparator = ":"

// Ref is the reference to a module or part of a collection, its plain id for one of none.
func Ref(collection, id string) string {
	if collection == "" {
		return id
	}
	return collection + RefSeparator + id
}

// SplitRef parses a reference to a module or part: its plain id, or the collection's id and
// its own.
func SplitRef(ref string) (collection, id string, err error) {
	collection, id, ok := strings.Cut(ref, RefSeparator)
	if !ok {
		collection, id = "", ref
	}
	if !safeID.MatchString(id) || ok && !safeID.MatchString(collection) {
		return "", "", fmt.Errorf("invalid id %q", ref)
	}
	return collection, id, nil
}

// locate finds the layer that has the first of the files: the front one, or for a collection
// given the front one of that collection. ok is false when none has one.
func (l *Library) locate(collection string, names ...string) (layer int, name string, ok bool) {
	for _, name := range names {
		for i, fsys := range l.layers {
			if collection != "" && l.collections[i] != collection {
				continue
			}
			if _, err := fs.Stat(fsys, name); err == nil {
				return i, name, true
			}
		}
	}
	return 0, "", false
}

func (l *Library) read(name string, into any) error {
	i, _, ok := l.locate("", name)
	if !ok {
		return fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	return decodeFile(l.layers[i], name, into)
}

// decodeFile reads a JSON file of a layer. A file of a newer format than this build reads is
// refused as such, as it might be misread. A field it does not know is left out: one that a
// newer version added without raising the format, or a misspelt one. UnknownFields names them.
func decodeFile(layer fs.FS, name string, into any) error {
	data, err := fs.ReadFile(layer, name)
	if err != nil {
		return err
	}
	var head struct {
		Format int `json:"format"`
	}
	if newest := newestFormat(name); json.Unmarshal(data, &head) == nil && head.Format > newest {
		return checkFormat(name, head.Format, 0, newest)
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// FileFields are the fields of a file that this version does not know, by where they are in it.
type FileFields struct {
	File   string
	Fields []string
}

// UnknownFields lists the files of a layer that have fields this version does not know. They
// are left out when the files are read, so whoever writes the files is told of them.
func UnknownFields(layer fs.FS) []FileFields {
	var out []FileFields
	for _, kind := range []struct {
		pattern string
		into    any
	}{
		{CollectionFile, CollectionDef{}},
		{"connectors.json", map[string]ConnectorType{}},
		{"materials.json", map[string]Material{}},
		{"stations/*/station.json", StationDef{}},
		{"exercises/*/exercise.json", ExerciseDef{}},
		{"modules/*/module.json", ModuleDef{}},
		{"accessories/*/module.json", ModuleDef{}},
		{"parts/*.json", PartDef{}},
		{"workpieces/*.json", WorkpieceSet{}},
	} {
		names, _ := fs.Glob(layer, kind.pattern)
		for _, name := range names {
			if unknown := unknownIn(layer, name, kind.into); len(unknown) > 0 {
				out = append(out, FileFields{File: name, Fields: unknown})
			}
		}
	}
	return out
}

func unknownIn(layer fs.FS, name string, into any) []string {
	data, err := fs.ReadFile(layer, name)
	if err != nil {
		return nil
	}
	return fields.Unknown(data, into)
}

// Formats are the newest formats of the files a layer holds, by kind: station, exercise,
// and module for modules, accessories, parts and workpieces, which share theirs.
func Formats(layer fs.FS) map[string]int {
	out := map[string]int{}
	note := func(kind, name string) {
		var head struct {
			Format int `json:"format"`
		}
		if data, err := fs.ReadFile(layer, name); err == nil && json.Unmarshal(data, &head) == nil {
			out[kind] = max(out[kind], head.Format)
		}
	}
	for kind, pattern := range map[string]string{
		"station":  "stations/*/station.json",
		"exercise": "exercises/*/exercise.json",
		"module":   "modules/*/module.json",
	} {
		names, _ := fs.Glob(layer, pattern)
		for _, name := range names {
			note(kind, name)
		}
	}
	for _, pattern := range []string{"accessories/*/module.json", "parts/*.json", "workpieces/*.json"} {
		names, _ := fs.Glob(layer, pattern)
		for _, name := range names {
			note("module", name)
		}
	}
	return out
}

// newestFormat is the newest format this build reads of a file, by its name: a station's,
// an exercise's, a module's, a workpiece set's, or that of parts.
func newestFormat(name string) int {
	switch path.Base(name) {
	case "station.json":
		return StationFormat
	case "exercise.json":
		return ExerciseFormat
	case "module.json":
		return ModuleFormat
	}
	if path.Base(path.Dir(name)) == "workpieces" {
		return WorkpieceFormat
	}
	return FormatVersion
}

// readMerged reads a JSON object of entries from every layer that has the file, an earlier
// layer's entry winning over a later one's, so that a collection adds connector types or
// materials to the others instead of hiding them.
func readMerged[T any](l *Library, name string, into *map[string]T) error {
	out := map[string]T{}
	found := false
	for i := len(l.layers) - 1; i >= 0; i-- {
		data, err := fs.ReadFile(l.layers[i], name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		var entries map[string]T
		if err := json.Unmarshal(data, &entries); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		maps.Copy(out, entries)
		found = true
	}
	if !found {
		return fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	*into = out
	return nil
}

// Collection is the manifest of a collection of the library, by its id.
func (l *Library) Collection(id string) (CollectionDef, bool) {
	for _, c := range l.Collections() {
		if c.ID == id {
			return c, true
		}
	}
	return CollectionDef{}, false
}

// StationCollection is the collection a station comes from, "" for the user's own.
func (l *Library) StationCollection(id string) string {
	return l.collectionOf(path.Join("stations", id, "station.json"))
}

// FileCollection is the collection a file of the library comes from, by its path such as
// parts/screw.json, "" for the user's own or one in no collection.
func (l *Library) FileCollection(name string) string { return l.collectionOf(name) }

// ExerciseCollection is the collection an exercise comes from, "" for the user's own.
func (l *Library) ExerciseCollection(id string) string {
	return l.collectionOf(path.Join("exercises", id, "exercise.json"))
}

// ModuleCollection is the collection a module or accessory comes from, by its reference, ""
// for the user's own or one the library does not have.
func (l *Library) ModuleCollection(ref string) string {
	collection, id, err := SplitRef(ref)
	if err != nil {
		return ""
	}
	i, _, ok := l.locate(collection, moduleFiles(id)...)
	if !ok {
		return ""
	}
	return l.collections[i]
}

// Short is how a station reading from the library names a module given by its reference:
// by its plain id where that finds the same one.
func (l *Library) Short(ref string) string {
	collection, id, err := SplitRef(ref)
	if err != nil || collection == "" {
		return ref
	}
	if i, _, ok := l.locate("", moduleFiles(id)...); ok && l.collections[i] == collection {
		return id
	}
	return ref
}

// moduleFiles are where a module of that id can be: its own folder first, then that of an
// accessory.
func moduleFiles(id string) []string {
	return []string{path.Join("modules", id, "module.json"), path.Join("accessories", id, "module.json")}
}

// Home is the collection whose modules, parts and materials a station's plain ids name: the
// one it says, else the first collection with a station of its id, as a project's copy of a
// station keeps it. It is "" for a station of the user's own, which finds what the library
// has first.
func (l *Library) Home(st *StationDef) string {
	if st.Collection != "" {
		return st.Collection
	}
	name := path.Join("stations", st.ID, "station.json")
	for i, layer := range l.layers {
		if l.collections[i] == "" {
			continue
		}
		if _, err := fs.Stat(layer, name); err == nil {
			return l.collections[i]
		}
	}
	return ""
}

// Collections lists the manifests of the layers that have one, the front one first. A
// manifest that cannot be read is left out.
func (l *Library) Collections() []CollectionDef {
	var out []CollectionDef
	for _, layer := range l.layers {
		if c, ok, err := ReadCollection(layer); ok && err == nil {
			out = append(out, c)
		}
	}
	return out
}

// DefaultStation is the station to open first: the first one a collection names that the
// library has, or else its first station; "" when it has none.
func (l *Library) DefaultStation() string {
	stations := l.Stations()
	for _, p := range l.Collections() {
		if slices.Contains(stations, p.Station) {
			return p.Station
		}
	}
	if len(stations) > 0 {
		return stations[0]
	}
	return ""
}

// DefaultWorkpieces are the workpieces of a new station and of a module tried out on its
// own: the first ones a collection names that the library has, or else its first; "" when
// it has none.
func (l *Library) DefaultWorkpieces() string {
	sets := l.names("workpieces", jsonFiles)
	for _, p := range l.Collections() {
		if slices.Contains(sets, p.Workpieces) {
			return p.Workpieces
		}
	}
	if len(sets) > 0 {
		return sets[0]
	}
	return ""
}

// StationName is the name of a station, or "" for one the library does not have.
func (l *Library) StationName(id string) string {
	var st struct {
		Name string `json:"name"`
	}
	if !safeID.MatchString(id) {
		return ""
	}
	data, err := l.ReadFile(path.Join("stations", id, "station.json"))
	if err != nil || json.Unmarshal(data, &st) != nil {
		return ""
	}
	return st.Name
}

// Stations lists the ids of all stations in the library.
func (l *Library) Stations() []string {
	seen := map[string]bool{}
	for _, layer := range l.layers {
		entries, err := fs.ReadDir(layer, "stations")
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				seen[e.Name()] = true
			}
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Bundle is a station with everything it references.
type Bundle struct {
	Station    StationDef
	Modules    map[string]*ModuleDef
	Parts      map[string]*PartDef
	Workpieces WorkpieceSet
	Materials  map[string]Material
	Connectors map[string]ConnectorType

	// Preview is set when looking at an entry on its own, without a working station
	// around it.
	Preview bool

	// Collection is the station's own collection, whose modules and parts its plain ids name.
	Collection string
	// lib is the library the station reads from, its own collection first.
	lib *Library
}

// newBundle is an empty bundle of a station of a collection, reading from the library.
func (l *Library) newBundle(collection string) *Bundle {
	return &Bundle{Modules: map[string]*ModuleDef{}, Parts: map[string]*PartDef{}, Collection: collection, lib: l.Prefer(collection)}
}

// Load reads a station and the files it references.
func (l *Library) Load(station string) (*Bundle, error) {
	if !safeID.MatchString(station) {
		return nil, fmt.Errorf("invalid station id %q", station)
	}
	var st StationDef
	if err := l.read(path.Join("stations", station, "station.json"), &st); err != nil {
		return nil, err
	}
	if err := checkFormat("station "+station, st.Format, OldestStationFormat, StationFormat); err != nil {
		return nil, err
	}
	if st.Collection != "" && !safeID.MatchString(st.Collection) {
		return nil, fmt.Errorf("station %s: invalid collection id %q", station, st.Collection)
	}
	b := l.newBundle(l.Home(&st))
	b.Station = st
	if err := b.complete(b.Station.Modules); err != nil {
		return nil, err
	}
	return b, nil
}

// complete reads what a station needs besides its own file, from its library.
func (b *Bundle) complete(instances []InstanceDef) error {
	l := b.lib
	if !safeID.MatchString(b.Station.Workpieces) {
		return fmt.Errorf("station %s: invalid workpieces id %q", b.Station.ID, b.Station.Workpieces)
	}
	if err := l.read(path.Join("workpieces", b.Station.Workpieces+".json"), &b.Workpieces); err != nil {
		return err
	}
	if err := checkFormat("workpieces "+b.Station.Workpieces, b.Workpieces.Format, OldestFormat, WorkpieceFormat); err != nil {
		return err
	}
	for _, k := range b.Workpieces.Kinds {
		if len(k.Size) != 0 && len(k.Size) != 2 {
			return fmt.Errorf("workpieces %s: kind %s needs its size as length and width", b.Station.Workpieces, k.ID)
		}
		if k.Onto != nil && k.Onto.Bond != "" && k.Onto.Bond != "rests" && k.Onto.Bond != "fixed" {
			return fmt.Errorf("workpieces %s: kind %s rests or is fixed where it goes onto another one, not %q", b.Station.Workpieces, k.ID, k.Onto.Bond)
		}
		if k.Onto != nil && (k.Onto.Press < 0 || k.Onto.Press > k.Onto.Depth) {
			return fmt.Errorf("workpieces %s: kind %s is pressed in %g mm of its depth of %g mm", b.Station.Workpieces, k.ID, k.Onto.Press, k.Onto.Depth)
		}
		if k.Tight < 0 {
			return fmt.Errorf("workpieces %s: kind %s leaves a pressed part %g mm short of home, which cannot be less than 0", b.Station.Workpieces, k.ID, k.Tight)
		}
		if k.Onto != nil && k.Onto.Press > 0 && k.Onto.Bond != "rests" {
			return fmt.Errorf("workpieces %s: kind %s is pressed in, so it needs to rest where it goes onto another one until it is", b.Station.Workpieces, k.ID)
		}
		if err := b.loadParts(l, k.Model, nil); err != nil {
			return fmt.Errorf("workpieces %s, kind %s: %w", b.Station.Workpieces, k.ID, err)
		}
	}
	if err := readMerged(l, "materials.json", &b.Materials); err != nil {
		return err
	}
	if err := readMerged(l, "connectors.json", &b.Connectors); err != nil {
		return err
	}
	return b.loadModules(l, instances, nil, true)
}

// key is what the bundle keeps a module or part of a collection under, found in one of the
// files: its plain id where that names it for the station, else its reference.
func (b *Bundle) key(collection, id string, files ...string) string {
	if i, _, ok := b.lib.locate("", files...); ok && b.lib.collections[i] == collection || collection == "" {
		return id
	}
	return Ref(collection, id)
}

// loadModules reads the modules that instances use, and the ones those contain, from the
// library given: the station's for its own instances, and for those of a module the
// station's with the module's collection first. A station's instances keep the reference
// they give; those of a module are given the key their module is kept under.
func (b *Bundle) loadModules(l *Library, instances []InstanceDef, using []string, own bool) error {
	for i := range instances {
		ref := instances[i].Module
		collection, id, err := SplitRef(ref)
		if err != nil {
			return fmt.Errorf("invalid module id %q", ref)
		}
		if m := b.Modules[ref]; own && m != nil {
			// Such as a part being looked at on its own.
			if err := b.loadModules(l.Prefer(m.collection), m.Modules, append(using, ref), false); err != nil {
				return err
			}
			continue
		}
		files := moduleFiles(id)
		layer, file, found := l.locate(collection, files...)
		if !found {
			if collection != "" {
				return fmt.Errorf("module %s: the collection %s has none of that id", ref, collection)
			}
			return fmt.Errorf("%s: %w", files[1], fs.ErrNotExist)
		}
		from := l.collections[layer]
		key := ref
		if !own {
			key = b.key(from, id, files...)
			instances[i].Module = key
		}
		if slices.Contains(using, key) {
			return fmt.Errorf("module %s contains itself", key)
		}
		m := b.Modules[key]
		if m == nil {
			// Modules come first, and the accessories that go onto them.
			dir := path.Dir(file)
			m = &ModuleDef{Level: LevelModule}
			if file == files[1] {
				m.Level = LevelAccessory
			}
			if err := decodeFile(l.layers[layer], file, m); err != nil {
				return err
			}
			m.collection, m.ref, m.file = from, Ref(from, id), file
			for k := range m.Devices {
				if d := &m.Devices[k]; d.Type == "program" {
					if err := compileProgram(l.layers[layer], dir, d); err != nil {
						return fmt.Errorf("module %s, program %s: %w", key, d.ID, err)
					}
				}
			}
			if err := checkFormat("module "+key, m.Format, OldestFormat, ModuleFormat); err != nil {
				return err
			}
			if err := m.checkRole(); err != nil {
				return fmt.Errorf("module %s: %w", key, err)
			}
			if m.Help != nil && m.Format < ModuleFormat {
				m.Help.problems = append(m.Help.problems, HelpProblem{Title: "Older apps can't say what is wrong", Text: fmt.Sprintf("A module with help is of format %d, but this one says %d. An older app fails on it without a word on updating.", ModuleFormat, m.Format)})
			}
			b.Modules[key] = m
			if err := b.loadParts(l.Prefer(from), m.Model, nil); err != nil {
				return fmt.Errorf("module %s: %w", key, err)
			}
			if slices.ContainsFunc(m.Mounts, func(m MountDef) bool { return m.Head.set }) {
				// Drawn by the plain id, as the station has it.
				if err := b.loadParts(b.lib, []NodeDef{{Part: ScrewPart}}, nil); err != nil {
					return fmt.Errorf("module %s: %w", key, err)
				}
			}
		}
		if err := b.loadModules(l.Prefer(m.collection), m.Modules, append(using, key), false); err != nil {
			return err
		}
	}
	return nil
}

// loadParts reads the parts a model uses from the library given, and names each in the
// model by the key the bundle keeps it under. using holds the parts being read, so a part
// that includes itself gives an error instead of never finishing.
func (b *Bundle) loadParts(l *Library, nodes []NodeDef, using []string) error {
	for i := range nodes {
		if ref := nodes[i].Part; ref != "" {
			collection, id, err := SplitRef(ref)
			if err != nil {
				return fmt.Errorf("invalid part id %q", ref)
			}
			file := path.Join("parts", id+".json")
			layer, _, found := l.locate(collection, file)
			if !found {
				return fmt.Errorf("%s: %w", file, fs.ErrNotExist)
			}
			from := l.collections[layer]
			key := b.key(from, id, file)
			nodes[i].Part = key
			if slices.Contains(using, key) {
				return fmt.Errorf("part %s includes itself", key)
			}
			part := b.Parts[key]
			if part == nil {
				part = &PartDef{}
				if err := decodeFile(l.layers[layer], file, part); err != nil {
					return err
				}
				if err := checkFormat("part "+key, part.Format, OldestFormat, FormatVersion); err != nil {
					return err
				}
				part.collection = from
				b.Parts[key] = part
			}
			if err := b.loadParts(l.Prefer(part.collection), part.Model, append(using, key)); err != nil {
				return err
			}
		}
		if err := b.loadParts(l, nodes[i].Children, using); err != nil {
			return err
		}
	}
	return nil
}

// Collection is the collection the module comes from, "" for the user's own.
func (m *ModuleDef) Collection() string { return m.collection }

// Ref is the reference that names the module whatever a station's own collection is.
func (m *ModuleDef) Ref() string { return m.ref }

// source names where the module comes from in an error: its file, or its id where it was
// not read from one.
func (m *ModuleDef) source() string {
	if m.file != "" {
		return m.file
	}
	return "module " + m.ID
}

// checkRole reports a role the builder does not know, or a station without its size.
func (m *ModuleDef) checkRole() error {
	switch {
	case m.Role != "" && !slices.Contains(Roles, m.Role):
		return fmt.Errorf("role %q is none of %v", m.Role, Roles)
	case m.Role == RolePLC && m.Addresses == nil:
		return errors.New("a module of the plc role needs addresses, how its program names the variables of its image")
	case m.Role == RolePLC && m.Addresses.Check() != nil:
		return fmt.Errorf("addresses: %w", m.Addresses.Check())
	case m.Role != RolePLC && m.Addresses != nil:
		return errors.New("only a module of the plc role has addresses")
	case m.Role == RoleStation && (m.Floor == nil || !m.Floor.Width.set || !m.Floor.Depth.set):
		return errors.New("a module of the station role needs its floor width and depth")
	case m.Role != RoleStation && m.Floor != nil:
		return errors.New("only a module of the station role stands on the floor")
	}
	return nil
}

// Value is what a number of the module is with the given settings, which a station writes as
// JSON, and the defaults of the others.
func (m *ModuleDef) Value(n Num, given map[string]json.RawMessage) (float64, error) {
	vars := env{}
	for _, p := range m.Parameters {
		if raw, ok := given[p.ID]; ok {
			var v Num
			if err := json.Unmarshal(raw, &v); err == nil {
				if f, err := v.eval(vars); err == nil {
					vars[p.ID] = f
					continue
				}
			}
		}
		f, err := p.Default.eval(vars)
		if err != nil {
			return 0, fmt.Errorf("module %s, parameter %s: %w", m.ID, p.ID, err)
		}
		vars[p.ID] = f
	}
	return n.eval(vars)
}

// WithRole lists the modules and accessories of a role, by reference: the modules first, a
// collection's by their plain id where that names them.
func (l *Library) WithRole(role string) []string {
	var out []string
	for _, folder := range []string{"modules", "accessories"} {
		for i, layer := range l.layers {
			items, _ := fs.ReadDir(layer, folder)
			for _, item := range items {
				name := path.Join(folder, item.Name(), "module.json")
				var m ModuleDef
				if !item.IsDir() || decodeFile(layer, name, &m) != nil || m.Role != role {
					continue
				}
				ref := Ref(l.collections[i], item.Name())
				if j, _, _ := l.locate("", moduleFiles(item.Name())...); j == i {
					ref = item.Name()
				}
				if !slices.Contains(out, ref) {
					out = append(out, ref)
				}
			}
		}
	}
	return out
}

// programName finds the name of the first PROGRAM of a source.
var programName = regexp.MustCompile(`(?im)^\s*PROGRAM\s+([A-Za-z_][A-Za-z0-9_]*)`)

// compileProgram compiles the Structured Text of a module's program device from the module's
// folder, and notes the names of its inputs and outputs.
func compileProgram(layer fs.FS, dir string, d *DeviceDef) error {
	if d.Source == "" || path.Base(d.Source) != d.Source || !strings.HasSuffix(strings.ToLower(d.Source), ".st") {
		return errors.New("needs its source, a .st file in the module's folder")
	}
	data, err := fs.ReadFile(layer, path.Join(dir, d.Source))
	if err != nil {
		return err
	}
	pou := d.Program
	if pou == "" {
		m := programName.FindStringSubmatch(string(data))
		if m == nil {
			return fmt.Errorf("%s has no PROGRAM", d.Source)
		}
		pou = m[1]
	}
	prog, diags := st.Compile(st.Project{Files: map[string]string{d.Source: string(data)}, Programs: []string{pou}})
	if prog == nil {
		for _, diag := range diags {
			if diag.Severity == st.SevError {
				return fmt.Errorf("%s:%d:%d: %s", diag.Pos.File, diag.Pos.Line, diag.Pos.Col, diag.Msg)
			}
		}
		return fmt.Errorf("%s does not build", d.Source)
	}
	d.compiled, d.pou, d.inputs, d.outputs = prog, pou, nil, nil
	for _, w := range st.NewRuntime(prog).Variables() {
		if w.Type != "PROGRAM" || !strings.EqualFold(w.Name, pou) {
			continue
		}
		d.pou = w.Name
		for _, v := range w.Children {
			switch v.Section {
			case "VAR_INPUT":
				d.inputs = append(d.inputs, v.Name)
			case "VAR_OUTPUT":
				d.outputs = append(d.outputs, v.Name)
			}
		}
	}
	return nil
}

// programPOU is the name of the PROGRAM a program device runs.
func programPOU(d *DeviceDef) string { return d.pou }
