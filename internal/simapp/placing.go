package simapp

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// BuilderPlaceable is an action that puts workpieces in, which a place of the station can
// offer: Name says where, Kinds are the workpieces it takes, and Empty is an action that
// empties the same transport, for a button that does, or empty.
type BuilderPlaceable struct {
	Action string   `json:"action"`
	Name   string   `json:"name"`
	Kinds  []string `json:"kinds"`
	Empty  string   `json:"empty"`
}

// SetPlacing sets the places where people put workpieces in, in the order they are shown.
// A place that offers nothing is kept, and not shown.
func (s *BuilderService) SetPlacing(placing []model.PlacingDef) (BuilderState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.draft == nil {
		return BuilderState{}, errors.New("no station is being built")
	}
	if err := s.mayBuild(); err != nil {
		return BuilderState{}, err
	}
	families := map[string]string{}
	for _, k := range s.bundle.Workpieces.Kinds {
		families[k.ID] = k.Family
	}
	d := s.draft.clone()
	d.Placing = make([]model.PlacingDef, 0, len(placing))
	for _, p := range placing {
		a, ok := s.plan.Actions[p.Action]
		if !ok || a.Type != "placeWorkpiece" {
			return BuilderState{}, fmt.Errorf("the station has no place %s", p.Action)
		}
		for _, o := range p.Offer {
			if f, ok := families[o.Kind]; !ok || (a.Family != "" && f != a.Family) {
				return BuilderState{}, fmt.Errorf("%s takes no %s", p.Action, o.Kind)
			}
		}
		p.Label = strings.TrimSpace(p.Label)
		if p.Offer == nil {
			p.Offer = []model.OfferDef{}
		}
		d.Placing = append(d.Placing, p)
	}
	return s.commit(d)
}

// placeable lists the actions of the plan that put workpieces in, those of the places first,
// in their order, then the rest by name, but for those onto a transport a place is on.
func placeable(d *draft, bundle *model.Bundle, plan *model.Plan) []BuilderPlaceable {
	names := instanceNames(plan)
	var order []string
	for _, p := range d.Placing {
		if !slices.Contains(order, p.Action) {
			order = append(order, p.Action)
		}
	}
	// One not in use that puts onto the same transport as one that is would be the same place.
	used := map[int]bool{}
	for _, name := range order {
		if a, ok := plan.Actions[name]; ok && a.Segment >= 0 {
			used[a.Segment] = true
		}
	}
	var rest []string
	for name, a := range plan.Actions {
		if a.Type == "placeWorkpiece" && !slices.Contains(order, name) && !strings.HasSuffix(name, ".test") && !used[a.Segment] {
			rest = append(rest, name)
		}
	}
	slices.Sort(rest)
	out := []BuilderPlaceable{}
	for _, name := range append(order, rest...) {
		a, ok := plan.Actions[name]
		if !ok || a.Type != "placeWorkpiece" {
			continue
		}
		p := BuilderPlaceable{Action: name, Name: placeName(name, a, plan, names), Kinds: []string{}, Empty: emptyFor(name, a, plan)}
		for _, k := range bundle.Workpieces.Kinds {
			if a.Family == "" || k.Family == a.Family {
				p.Kinds = append(p.Kinds, k.ID)
			}
		}
		out = append(out, p)
	}
	return out
}

// instanceNames are the names of the station's modules and their parts, by id.
func instanceNames(plan *model.Plan) map[string]string {
	names := map[string]string{}
	for _, in := range plan.Scene.Instances {
		names[in.ID] = in.Name
	}
	return names
}

// placeName says where an action puts workpieces: the module it belongs to, or for one of
// the station's own, the module of its transport.
func placeName(name string, a model.ActionPlan, plan *model.Plan, names map[string]string) string {
	instance, _, ok := strings.Cut(name, ".")
	if !ok && a.Segment >= 0 {
		instance, _, _ = strings.Cut(plan.Segments[a.Segment].Name, ".")
	}
	if a.Label != "" && ok {
		return cmp.Or(names[instance], instance) + ", " + strings.ToLower(a.Label[:1]) + a.Label[1:]
	}
	return cmp.Or(names[instance], a.Label, name)
}

// emptyFor is an action that empties the transport a placeWorkpiece puts onto, one of the same
// module first, or empty.
func emptyFor(name string, a model.ActionPlan, plan *model.Plan) string {
	if a.Segment < 0 {
		return ""
	}
	prefix := name[:strings.LastIndex(name, ".")+1]
	var found []string
	for other, c := range plan.Actions {
		if c.Type == "clearTransport" && c.Segment == a.Segment && c.Over == nil && !strings.HasSuffix(other, ".testClear") {
			found = append(found, other)
		}
	}
	slices.SortFunc(found, func(x, y string) int {
		return cmp.Or(b2i(!strings.HasPrefix(x, prefix))-b2i(!strings.HasPrefix(y, prefix)), strings.Compare(x, y))
	})
	if len(found) == 0 {
		return ""
	}
	return found[0]
}

// tidyPlacing keeps the station's places and docks in step with its modules, after bare, the
// station without them, has been resolved into plan. Buttons of the docks that put workpieces
// in become places, as an older builder or an author wrote them, one for each action, and
// buttons that take workpieces off a place's transport go. Places and widgets whose
// module is gone are dropped. A module that was not in before, unless that is nil, gets a
// place for each action it offers to the dock, with every kind it takes, the right way up.
func tidyPlacing(d, before *draft, bundle *model.Bundle, plan *model.Plan) {
	modules := map[string]bool{}
	for _, m := range d.Modules {
		modules[m.ID] = true
	}
	stationActions := map[string]bool{}
	for _, raw := range d.Actions {
		var a struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(raw, &a)
		stationActions[a.ID] = true
	}
	there := func(ref string) bool { return ref == "" || modules[owner(ref)] }
	d.Docks = pruneDocks(d.Docks, func(field, ref string) bool {
		if field == "action" && !strings.Contains(ref, ".") {
			return stationActions[ref]
		}
		return there(ref)
	})
	d.Docks = docksToPlaces(d, plan)
	// What is put in at a place is taken off by a click in the 3D view, or with its Empty
	// button: other buttons that clear its transport go.
	placed, empties := map[int]bool{}, map[string]bool{}
	for _, p := range d.Placing {
		if a, ok := plan.Actions[p.Action]; ok && a.Segment >= 0 {
			placed[a.Segment] = true
		}
		empties[p.Empty] = true
	}
	d.Docks = pruneDocks(d.Docks, func(field, ref string) bool {
		a, ok := plan.Actions[ref]
		return field != "action" || !ok || a.Type != "clearTransport" || !placed[a.Segment] || empties[ref]
	})
	d.Placing = slices.DeleteFunc(d.Placing, func(p model.PlacingDef) bool {
		a, ok := plan.Actions[p.Action]
		return !ok || a.Type != "placeWorkpiece"
	})
	kinds := map[string]string{}
	for _, k := range bundle.Workpieces.Kinds {
		kinds[k.ID] = k.Family
	}
	for i := range d.Placing {
		p := &d.Placing[i]
		family := plan.Actions[p.Action].Family
		p.Offer = slices.DeleteFunc(p.Offer, func(o model.OfferDef) bool {
			f, ok := kinds[o.Kind]
			return !ok || (family != "" && f != family)
		})
		if e, ok := plan.Actions[p.Empty]; p.Empty != "" && (!ok || e.Type != "clearTransport") {
			p.Empty = ""
		}
	}
	if before == nil {
		return
	}
	known := map[string]bool{}
	for _, m := range before.Modules {
		known[m.ID] = true
	}
	for _, m := range d.Modules {
		if !known[m.ID] {
			addDefaults(d, m, bundle, plan)
		}
	}
}

// addDefaults gives a module that was just added the places and dock buttons it offers.
func addDefaults(d *draft, m draftModule, bundle *model.Bundle, plan *model.Plan) {
	def := bundle.Modules[m.Module]
	if def == nil {
		return
	}
	names := instanceNames(plan)
	var buttons []map[string]any
	seen := map[string]bool{}
	var walk func(def *model.ModuleDef, prefix string)
	walk = func(def *model.ModuleDef, prefix string) {
		for _, a := range def.Actions {
			name := prefix + "." + a.ID
			ap, ok := plan.Actions[name]
			if !ok || !ap.Dock || seen[name] {
				continue
			}
			seen[name] = true
			if ap.Type != "placeWorkpiece" {
				continue
			}
			p := model.PlacingDef{Action: name, Label: cmp.Or(names[prefix], prefix), Offer: []model.OfferDef{}}
			for _, k := range bundle.Workpieces.Kinds {
				if ap.Family == "" || k.Family == ap.Family {
					p.Offer = append(p.Offer, model.OfferDef{Kind: k.ID})
				}
			}
			if ap.Capacity > 0 {
				p.Empty = emptyFor(name, ap, plan)
				seen[p.Empty] = true
			}
			if !slices.ContainsFunc(d.Placing, func(q model.PlacingDef) bool { return q.Action == name }) {
				d.Placing = append(d.Placing, p)
			}
		}
		for _, a := range def.Actions {
			name := prefix + "." + a.ID
			if ap, ok := plan.Actions[name]; ok && ap.Dock && ap.Type == "clearTransport" && !slices.ContainsFunc(d.Placing, func(q model.PlacingDef) bool { return q.Empty == name }) {
				buttons = append(buttons, map[string]any{"type": "button", "label": cmp.Or(ap.Label, a.ID), "action": name})
			}
		}
		for _, c := range def.Modules {
			if inner := bundle.Modules[c.Module]; inner != nil {
				walk(inner, prefix+"/"+c.ID)
			}
		}
	}
	walk(def, m.ID)
	if len(buttons) == 0 {
		return
	}
	group, _ := json.Marshal(map[string]any{"type": "group", "label": cmp.Or(names[m.ID], m.ID), "widgets": buttons})
	for i, raw := range d.Docks {
		var dock struct {
			Place   string            `json:"place"`
			Widgets []json.RawMessage `json:"widgets"`
		}
		if json.Unmarshal(raw, &dock) == nil && dock.Place == "bottom" {
			dock.Widgets = append(dock.Widgets, group)
			d.Docks[i], _ = json.Marshal(dock)
			return
		}
	}
	dock, _ := json.Marshal(map[string]any{"place": "bottom", "widgets": []json.RawMessage{group}})
	d.Docks = append(d.Docks, dock)
}

// pruneDocks drops the widgets of docks that refer to something not there, and groups and
// docks left with nothing.
func pruneDocks(docks []json.RawMessage, there func(field, ref string) bool) []json.RawMessage {
	var keep func(list []any) []any
	keep = func(list []any) []any {
		out := []any{}
		for _, item := range list {
			w, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if inner, ok := w["widgets"].([]any); ok {
				if w["widgets"] = keep(inner); len(w["widgets"].([]any)) == 0 {
					continue
				}
				out = append(out, w)
				continue
			}
			gone := false
			for _, field := range []string{"action", "device", "state", "transport", "disabledWhen"} {
				if ref, ok := w[field].(string); ok && !there(field, ref) {
					gone = true
				}
			}
			if !gone {
				out = append(out, w)
			}
		}
		return out
	}
	var out []json.RawMessage
	for _, raw := range docks {
		var dock map[string]any
		if json.Unmarshal(raw, &dock) != nil {
			out = append(out, raw)
			continue
		}
		widgets, _ := dock["widgets"].([]any)
		if dock["widgets"] = keep(widgets); len(dock["widgets"].([]any)) == 0 {
			continue
		}
		data, _ := json.Marshal(dock)
		out = append(out, data)
	}
	return out
}

// docksToPlaces turns the buttons of d's docks that put workpieces in into places, one for
// each action, named as the group with its buttons, or after its module where there are more.
// A button that empties the transport goes with them, and a gauge of it where the place shows
// one. It returns the docks without them.
func docksToPlaces(d *draft, plan *model.Plan) []json.RawMessage {
	segment := func(transport string) int {
		for i := range plan.Segments {
			if plan.Segments[i].Name == transport {
				return i
			}
		}
		return -2
	}
	convert := func(label string, list []any) []any {
		var placed []int
		for _, item := range list {
			w, _ := item.(map[string]any)
			name, _ := w["action"].(string)
			if a, ok := plan.Actions[name]; ok && w["type"] == "button" && a.Type == "placeWorkpiece" && a.Segment >= 0 {
				placed = append(placed, a.Segment)
			}
		}
		if len(placed) == 0 {
			return list
		}
		// The buttons first, so that a button that empties the place can go with it.
		rest := []any{}
		for _, item := range list {
			w, _ := item.(map[string]any)
			name, _ := w["action"].(string)
			args, _ := w["args"].(map[string]any)
			kind, _ := args["kind"].(string)
			if a, ok := plan.Actions[name]; !ok || w["type"] != "button" || a.Type != "placeWorkpiece" || kind == "" {
				rest = append(rest, w)
				continue
			}
			// One place for each action, named as the first group with its buttons.
			i := slices.IndexFunc(d.Placing, func(p model.PlacingDef) bool { return p.Action == name })
			if i < 0 {
				d.Placing = append(d.Placing, model.PlacingDef{Action: name, Label: label, Offer: []model.OfferDef{}})
				i = len(d.Placing) - 1
			} else if d.Placing[i].Label != label {
				// Groups of other names, as one for each way up, are named after the module.
				d.Placing[i].Label = placeName(name, plan.Actions[name], plan, instanceNames(plan))
			}
			d.Placing[i].Offer = append(d.Placing[i].Offer, model.OfferDef{Kind: kind, UpsideDown: args["upsideDown"] == "true"})
		}
		out := []any{}
		for _, item := range rest {
			w, _ := item.(map[string]any)
			name, _ := w["action"].(string)
			a, ok := plan.Actions[name]
			switch {
			case ok && w["type"] == "button" && a.Type == "clearTransport" && slices.Contains(placed, a.Segment):
				for i := range d.Placing {
					if plan.Actions[d.Placing[i].Action].Segment == a.Segment {
						d.Placing[i].Empty = name
					}
				}
			case w["type"] == "fill" && slices.ContainsFunc(d.Placing, func(p model.PlacingDef) bool {
				// A place shows the gauge where its action says how many it holds.
				a := plan.Actions[p.Action]
				return a.Capacity > 0 && a.Segment == segment(stringOf(w["transport"]))
			}):
			default:
				out = append(out, w)
			}
		}
		return out
	}
	var out []json.RawMessage
	for _, raw := range d.Docks {
		var dock map[string]any
		if json.Unmarshal(raw, &dock) != nil {
			out = append(out, raw)
			continue
		}
		widgets, _ := dock["widgets"].([]any)
		var kept []any
		for _, item := range widgets {
			w, _ := item.(map[string]any)
			if inner, ok := w["widgets"].([]any); ok && w["type"] == "group" {
				if w["widgets"] = convert(stringOf(w["label"]), inner); len(w["widgets"].([]any)) == 0 {
					continue
				}
				kept = append(kept, w)
				continue
			}
			kept = append(kept, convert("", []any{w})...)
		}
		if len(kept) == 0 {
			continue
		}
		dock["widgets"] = kept
		data, _ := json.Marshal(dock)
		out = append(out, data)
	}
	return out
}

func stringOf(v any) string {
	s, _ := v.(string)
	return s
}
