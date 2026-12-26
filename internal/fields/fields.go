// Package fields finds what a JSON file has that this version of Taktwin does not know, such as a
// field that a newer version added, and keeps it in the file when the file is written again.
package fields

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Unknown lists the fields of a JSON file that the type of into does not have, each by where it
// is, such as modules[belt].later: an element of a list by its id, or else by its number from 1.
// What a type reads in a way of its own is not looked into.
func Unknown(data []byte, into any) []string {
	var out []string
	find(data, reflect.TypeOf(into), "", &out)
	return out
}

func find(data []byte, t reflect.Type, at string, out *[]string) {
	t, looked := into(t)
	if !looked {
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		known := knownFields(t)
		for _, m := range members(data) {
			name := m.name
			if at != "" {
				name = at + "." + name
			}
			if of, ok := known.of(m.name); ok {
				find(m.value, of, name, out)
			} else {
				*out = append(*out, name)
			}
		}
	case reflect.Map:
		for _, m := range members(data) {
			find(m.value, t.Elem(), fmt.Sprintf("%s[%s]", at, m.name), out)
		}
	case reflect.Slice:
		for i, e := range elements(data) {
			name := idOf(e)
			if name == "" {
				name = fmt.Sprint(i + 1)
			}
			find(e, t.Elem(), fmt.Sprintf("%s[%s]", at, name), out)
		}
	}
}

// Keep gives a file as it is to be written, now, with the fields that the type of into does not
// have as they were in the file it was read from, was. An element of a list is the one it was by
// its id, by all else in it, or by its place in a list as long as before; what was in one that is
// gone goes with it.
func Keep(was, now []byte, into any) []byte {
	if len(was) == 0 || len(Unknown(was, into)) == 0 {
		return now
	}
	var out bytes.Buffer
	if err := json.Indent(&out, merge(was, now, reflect.TypeOf(into)), "", "  "); err != nil {
		return now
	}
	return append(out.Bytes(), '\n')
}

func merge(was, now []byte, t reflect.Type) []byte {
	t, looked := into(t)
	if !looked {
		return now
	}
	switch t.Kind() {
	case reflect.Struct, reflect.Map:
		var known names
		if t.Kind() == reflect.Struct {
			known = knownFields(t)
		}
		before, after := members(was), members(now)
		if after == nil {
			return now
		}
		for _, b := range before {
			i := slices.IndexFunc(after, func(m member) bool { return strings.EqualFold(m.name, b.name) })
			of, ok := t, true
			if t.Kind() == reflect.Map {
				of = t.Elem()
			} else {
				of, ok = known.of(b.name)
			}
			switch {
			case i >= 0 && ok:
				after[i].value = merge(b.value, after[i].value, of)
			case i < 0 && !ok:
				after = append(after, b)
			}
		}
		return object(after)
	case reflect.Slice:
		after := elements(now)
		if after == nil {
			return now
		}
		before := elements(was)
		for i, j := range pairs(before, after, t.Elem()) {
			if j >= 0 {
				after[i] = merge(before[j], after[i], t.Elem())
			}
		}
		return slices.Concat([]byte{'['}, bytes.Join(raw(after), []byte{','}), []byte{']'})
	}
	return now
}

// pairs gives which element of a list each one was before, or -1 for a new one.
func pairs(before, after []json.RawMessage, t reflect.Type) []int {
	out, used := make([]int, len(after)), make([]bool, len(before))
	match := func(same func(i, j int) bool) {
		for i := range after {
			for j := range before {
				if out[i] < 0 && !used[j] && same(i, j) {
					out[i], used[j] = j, true
				}
			}
		}
	}
	for i := range out {
		out[i] = -1
	}
	match(func(i, j int) bool { id := idOf(after[i]); return id != "" && id == idOf(before[j]) })
	plain := func(list []json.RawMessage) []string {
		var texts []string
		for _, e := range list {
			// Read and written, it has only what is known.
			v := reflect.New(t)
			_ = json.Unmarshal(e, v.Interface())
			text, _ := json.Marshal(v.Interface())
			texts = append(texts, string(text))
		}
		return texts
	}
	was, is := plain(before), plain(after)
	match(func(i, j int) bool { return idOf(after[i]) == "" && is[i] == was[j] })
	if len(before) == len(after) {
		match(func(i, j int) bool { return idOf(after[i]) == "" && i == j })
	}
	return out
}

var reads = reflect.TypeFor[json.Unmarshaler]()

// into is the type behind pointers, and whether what it holds is looked into: not of a type that
// reads its JSON in a way of its own, as json.RawMessage does.
func into(t reflect.Type) (reflect.Type, bool) {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t, t != nil && !reflect.PointerTo(t).Implements(reads)
}

// names are the types of a struct's fields, by their names in JSON.
type names map[string]reflect.Type

// of finds a field as encoding/json does, whatever the case of its letters.
func (n names) of(name string) (reflect.Type, bool) {
	if t, ok := n[name]; ok {
		return t, true
	}
	for known, t := range n {
		if strings.EqualFold(known, name) {
			return t, true
		}
	}
	return nil, false
}

func knownFields(t reflect.Type) names {
	out := names{}
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case f.Anonymous && name == "":
			if e, _ := into(f.Type); e.Kind() == reflect.Struct {
				for k, v := range knownFields(e) {
					if _, ok := out[k]; !ok {
						out[k] = v
					}
				}
			}
		case !f.IsExported() || name == "-":
		case name == "":
			out[f.Name] = f.Type
		default:
			out[name] = f.Type
		}
	}
	return out
}

type member struct {
	name  string
	value json.RawMessage
}

// members are the fields of a JSON object in their order, or nil for anything else.
func members(data []byte) []member {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	out := []member{}
	for dec.More() {
		var m member
		name, err := dec.Token()
		if err != nil || dec.Decode(&m.value) != nil {
			return nil
		}
		m.name, _ = name.(string)
		out = append(out, m)
	}
	return out
}

func elements(data []byte) (out []json.RawMessage) {
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	return out
}

// idOf is the id of an object, or "".
func idOf(data []byte) string {
	var head struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(data, &head)
	return head.ID
}

func object(all []member) []byte {
	parts := make([][]byte, len(all))
	for i, m := range all {
		name, _ := json.Marshal(m.name)
		parts[i] = slices.Concat(name, []byte{':'}, m.value)
	}
	return slices.Concat([]byte{'{'}, bytes.Join(parts, []byte{','}), []byte{'}'})
}

func raw(all []json.RawMessage) [][]byte {
	out := make([][]byte, len(all))
	for i := range all {
		out[i] = all[i]
	}
	return out
}
