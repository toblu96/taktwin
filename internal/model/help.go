package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// HelpDef is what a module's author adds to the help that the app works out by itself: what its
// signals mean together, and examples of how to use them. A mistake in it never keeps the module
// from working. What has one is left out, and Problems says why.
type HelpDef struct {
	// Tables say what signals mean together, such as the bits of a code.
	Tables []HelpTableDef `json:"tables,omitempty"`
	// Notes are sentences that are good to know. {homed} in one is the signal at that pin, which
	// has another name in a program.
	Notes []string `json:"notes,omitempty"`
	// Examples show how to use the module. The app runs each one, and makes a timing diagram and
	// a program of it.
	Examples []HelpExampleDef `json:"examples,omitempty"`

	problems []HelpProblem
}

// HelpTableDef is a table of what signals mean together.
type HelpTableDef struct {
	// Title says what the table is about, such as Level to take from.
	Title string `json:"title"`
	// Signals are pins of the module, in the order of the digits in Rows, by the pin alone or
	// with its connector, such as X1.Q0.
	Signals []string `json:"signals"`
	// Rows say what each combination means, as "001": "level 2", with a digit for each signal: 0
	// for off, 1 for on and - where it makes no difference.
	Rows HelpRows `json:"rows"`
}

// HelpRows are the rows of a table in the order the file has them.
type HelpRows []HelpRowDef

// HelpRowDef is a row of a table: a digit for each signal, and what they mean.
type HelpRowDef struct{ Bits, Text string }

// HelpExampleDef is an example of how to use the module, done step by step.
type HelpExampleDef struct {
	// Name says what the example does, such as Take a workpiece out of level 2.
	Name string `json:"name"`
	// When is a formula with the module's parameters: the example is there only while it is not 0,
	// for a module that works another way with other settings.
	When  Num           `json:"when,omitzero"`
	Steps []HelpStepDef `json:"steps"`
}

// HelpStepDef is a step of an example. It puts a workpiece on, switches signals, and then waits.
type HelpStepDef struct {
	// Say tells what the step does. It shows while the example plays, and stands as a comment in
	// the program.
	Say string `json:"say,omitempty"`
	// Place puts a workpiece on the module, in front of a sensor or where a gripper takes it.
	Place *HelpPlaceDef `json:"place,omitempty"`
	// Set switches outputs of the PLC on or off, by their pins.
	Set map[string]bool `json:"set,omitempty"`
	// Until are the inputs of the PLC that the step waits for, and how each has to be. The example
	// fails where they do not come.
	Until map[string]bool `json:"until,omitempty"`
	// For is how many seconds the step goes on after that.
	For float64 `json:"for,omitempty"`
}

// HelpPlaceDef is a workpiece that an example puts on, either on something of the module's or at
// a place of its own.
type HelpPlaceDef struct {
	// On is the id of a transport, a sensor or a placeWorkpiece action of the module, or of a
	// module it contains, such as belt or stopper.belt.
	On string `json:"on,omitempty"`
	// At is where the middle of the workpiece's bottom is, in mm in the module's own frame, where
	// the module has nothing for it to stand on, such as the place that a gripper takes it from.
	// What the module sets down there stands there too.
	At *Vec3 `json:"at,omitempty"`
	// Kind is the kind of workpiece, as the workpiece set names it. A place At without one starts
	// out empty, for the module to set something down.
	Kind string `json:"kind,omitempty"`
}

// ExamplePlace is the action that puts the workpiece of a step of an example at the place of its
// own that the step gives, without the module's id. Examples and steps count from 0.
func ExamplePlace(example, step int) string { return fmt.Sprintf(".example%d.%d", example+1, step+1) }

// HelpProblem is a mistake in a module's help: what is left out for it, and why.
type HelpProblem struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Problems are the mistakes found as the help was read.
func (h *HelpDef) Problems() []HelpProblem { return h.problems }

// Help is what the author of a module wrote about it, by the module's full id, or nil.
func (p *Plan) Help(instance string) *HelpDef {
	in := p.instances[instance]
	switch {
	case in == nil:
		return nil
	case in.help != nil:
		return in.help
	}
	return in.mod.Help
}

// strictly reads JSON that may hold nothing the type does not know.
func strictly(data []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(into)
}

// UnmarshalJSON reads each table and example on its own, so that a mistake costs only that one.
func (h *HelpDef) UnmarshalJSON(data []byte) error {
	*h = HelpDef{}
	left := func(title string, err error) {
		h.problems = append(h.problems, HelpProblem{Title: title, Text: plain(err)})
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		left("The help is left out", errors.New(`"help" is an object with tables, notes and examples`))
		return nil
	}
	list := func(name string) (out []json.RawMessage) {
		if raw, ok := fields[name]; ok {
			delete(fields, name)
			if err := json.Unmarshal(raw, &out); err != nil {
				left(fmt.Sprintf("The %s are left out", name), fmt.Errorf("%q is a list", name))
			}
		}
		return out
	}
	for i, raw := range list("tables") {
		var t HelpTableDef
		if err := strictly(raw, &t); err != nil {
			left(called("table", raw, "title", i)+" is left out", err)
			continue
		}
		h.Tables = append(h.Tables, t)
	}
	for i, raw := range list("notes") {
		var n string
		if json.Unmarshal(raw, &n) != nil {
			left(fmt.Sprintf("Note %d is left out", i+1), errors.New("a note is a text"))
			continue
		}
		h.Notes = append(h.Notes, n)
	}
	for i, raw := range list("examples") {
		var x HelpExampleDef
		if err := strictly(raw, &x); err != nil {
			left(called("example", raw, "name", i)+" is left out", err)
			continue
		}
		h.Examples = append(h.Examples, x)
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		left(fmt.Sprintf("“%s” in the help is left out", name), errors.New("the help has tables, notes and examples"))
	}
	return nil
}

// called is how a table or example is named in a problem: by its title, or else its number.
func called(what string, raw json.RawMessage, field string, i int) string {
	var names map[string]any
	if json.Unmarshal(raw, &names) == nil {
		if name, ok := names[field].(string); ok && name != "" {
			return fmt.Sprintf("The %s “%s”", what, name)
		}
	}
	return fmt.Sprintf("%s%s %d", strings.ToUpper(what[:1]), what[1:], i+1)
}

// plain is an error of reading JSON as someone who writes the file would say it.
func plain(err error) string {
	if wrong := new(json.UnmarshalTypeError); errors.As(err, &wrong) {
		kinds := map[string]string{"bool": "true or false", "string": "a text", "float64": "a number", "slice": "a list", "struct": "an object", "map": "an object", "ptr": "an object"}
		if want := kinds[wrong.Type.Kind().String()]; want != "" && wrong.Field != "" {
			return fmt.Sprintf("“%s” is %s, not a %s.", wrong.Field, want, wrong.Value)
		}
	}
	text := strings.TrimPrefix(err.Error(), "json: ")
	if name, ok := strings.CutPrefix(text, "unknown field "); ok {
		return "It has no field " + strings.Replace(strings.Replace(name, `"`, "“", 1), `"`, "”", 1) + "."
	}
	return strings.ToUpper(text[:1]) + text[1:] + "."
}

// UnmarshalJSON reads the rows in the order they are written.
func (r *HelpRows) UnmarshalJSON(data []byte) error {
	wrong := errors.New(`the rows are an object, such as "001": "level 2"`)
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return wrong
	}
	*r = nil
	for dec.More() {
		bits, err := dec.Token()
		if err != nil {
			return err
		}
		text, err := dec.Token()
		if err != nil && err != io.EOF {
			return err
		}
		s, ok := text.(string)
		if !ok {
			return wrong
		}
		*r = append(*r, HelpRowDef{Bits: bits.(string), Text: s})
	}
	return nil
}

// MarshalJSON writes the rows in their order.
func (r HelpRows) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, row := range r {
		if i > 0 {
			out.WriteByte(',')
		}
		bits, _ := json.Marshal(row.Bits)
		text, err := json.Marshal(row.Text)
		if err != nil {
			return nil, err
		}
		out.Write(bits)
		out.WriteByte(':')
		out.Write(text)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}
