package plcprog

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/st"
)

// Channel is a row of the I/O list: an input or output of the PLC by its address, the name the
// program gives it, and what the station has wired there, which the program cannot change.
type Channel struct {
	// At is the address, such as %IX0.0, and Type how the program reads it.
	At    string `json:"at"`
	Type  string `json:"type"`
	Input bool   `json:"input"`
	// Group is what the row is listed under: its connector and byte, as X1 · inputs, byte 0.
	Group string `json:"group"`
	Pin   string `json:"pin"`
	// Variable is the program's name for it, "" for none: the program reads it by its address.
	Variable string `json:"variable"`
	// Signal and Description are what the station has wired there, "" for a spare one, and
	// Suggested the name it suggests for it.
	Signal      string `json:"signal"`
	Description string `json:"description"`
	Suggested   string `json:"suggested"`
	// Gone says that the station no longer has the address, which the program still names.
	Gone bool `json:"gone"`
}

// Channels lists the rows of the project's I/O list: every input and output of the station's
// PLC, then the addresses the program names that the station no longer has.
func (p *Project) Channels() []Channel {
	out := []Channel{}
	seen := map[string]bool{}
	for _, s := range p.signals {
		at := s.Place()
		seen[at] = true
		out = append(out, Channel{At: at, Type: cmpOr(s.Type, "BOOL"), Input: s.Input, Group: groupOf(s), Pin: s.Pin, Variable: p.Meta.IO[at], Signal: s.Name,
			Description: s.Description, Suggested: Suggestion(p.signals, at)})
	}
	for _, at := range slices.Sorted(maps.Keys(p.Meta.IO)) {
		if !seen[at] {
			out = append(out, Channel{At: at, Type: typeAt(at), Input: strings.HasPrefix(at, "%I"), Group: "Not on the station", Variable: p.Meta.IO[at], Gone: true})
		}
	}
	return out
}

// groupOf is what a signal's row is listed under.
func groupOf(s Signal) string {
	way := "outputs"
	if s.Input {
		way = "inputs"
	}
	switch t := cmpOr(s.Type, "BOOL"); {
	case t == "BOOL" && s.Connector != "":
		return fmt.Sprintf("%s · %s, byte %d", s.Connector, way, s.Byte)
	case t == "BOOL":
		return fmt.Sprintf("%s%s, byte %d", strings.ToUpper(way[:1]), way[1:], s.Byte)
	case t == "DINT" && s.Input:
		return "Fast counters"
	}
	return "Analogue " + way
}

// typeAt is how the program reads an address the station does not have: by its size.
func typeAt(at string) string {
	if len(at) < 3 {
		return "BOOL"
	}
	switch at[2] {
	case 'B':
		return "BYTE"
	case 'W':
		return "INT"
	case 'D':
		return "DINT"
	}
	return "BOOL"
}

// ioList writes the I/O list as the program sees it: a global variable at its address for each
// name, in the order of the station's I/O table, with what is wired there as its comment.
func ioList(names map[string]string, signals []Signal) string {
	var b strings.Builder
	b.WriteString("(* The I/O list: the names the program gives the PLC's inputs and outputs, at their addresses.\n   Taktwin writes it from the names in the I/O list; change them there. *)\nVAR_GLOBAL\n")
	seen := map[string]bool{}
	for _, s := range signals {
		at := s.Place()
		seen[at] = true
		n := names[at]
		if n == "" {
			continue
		}
		what := "spare"
		if s.Name != "" {
			what = comment(s.Name)
			if s.Description != "" {
				what += ": " + comment(s.Description)
			}
		}
		fmt.Fprintf(&b, "\t%s AT %s : %s; (* %s *)\n", n, at, cmpOr(s.Type, "BOOL"), what)
	}
	for _, at := range slices.Sorted(maps.Keys(names)) {
		if !seen[at] && names[at] != "" {
			fmt.Fprintf(&b, "\t%s AT %s : %s; (* not on the station *)\n", names[at], at, typeAt(at))
		}
	}
	b.WriteString("END_VAR\n")
	return b.String()
}

var identifierName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// SetIO names the input or output at an address, or takes its name away with "", after which
// the program reads it by its address.
func (p *Project) SetIO(at, name string) error {
	if !p.UsesIO() {
		return errors.New("the program has no I/O list: it was made with the Bits list")
	}
	name = strings.TrimSpace(name)
	if _, named := p.Meta.IO[at]; !named && !slices.ContainsFunc(p.signals, func(s Signal) bool { return s.Place() == at }) {
		return fmt.Errorf("the PLC has no input or output %s", at)
	}
	io := maps.Clone(p.Meta.IO)
	if name == "" {
		delete(io, at)
	} else {
		if err := p.validName(name); err != nil {
			return err
		}
		for a, n := range io {
			if a != at && strings.EqualFold(n, name) {
				return fmt.Errorf("%s is the name of %s already", n, a)
			}
		}
		io[at] = name
	}
	m := p.Meta
	m.IO = io
	if err := writeMeta(p.Dir, m); err != nil {
		return err
	}
	p.Meta = m
	return nil
}

// validName checks that a name can be a variable of the I/O list.
func (p *Project) validName(name string) error {
	switch {
	case !identifierName.MatchString(name):
		return fmt.Errorf("%q is no name for a variable: letters, digits and _, not starting with a digit", name)
	case st.Reserved(name):
		return fmt.Errorf("%s is a word of Structured Text, which no variable can be named", strings.ToUpper(name))
	}
	entries, _ := os.ReadDir(p.Dir)
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name+".st") {
			return fmt.Errorf("%s is the name of a POU of the program", name)
		}
	}
	return nil
}

// UseIOList moves a project made before the I/O list onto it, as Taktwin makes projects now:
// the names IO_Mapping gives the Bits list become the I/O list's, the names leave the global
// variable lists, IO_Mapping and the Bits list go, and code that read the Bits list by its
// names reads the I/O list. A mapping that does more than give names stays, and it says so.
func (p *Project) UseIOList() error {
	if p.UsesIO() {
		return errors.New("the program has the I/O list already")
	}
	if _, err := os.Stat(filepath.Join(p.Dir, IOFile)); err == nil {
		return errors.New("the program has a POU named IO, which is the I/O list's name: rename it first")
	}
	bitsNames := map[string]Signal{}
	for _, s := range p.signals {
		if s.Name != "" {
			bitsNames[strings.ToUpper(s.Address)] = s
		}
	}
	io := map[string]string{}
	mapping, err := os.ReadFile(filepath.Join(p.Dir, "IO_Mapping.st"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	assign := regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*:=\s*([A-Za-z_][A-Za-z0-9_]*)\s*;$`)
	frame := regexp.MustCompile(`(?i)^(PROGRAM\s+IO_Mapping|END_PROGRAM)$`)
	for _, line := range strings.Split(stripComments(string(mapping)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || frame.MatchString(line) {
			continue
		}
		m := assign.FindStringSubmatch(line)
		if m == nil {
			return fmt.Errorf("IO_Mapping does more than name the inputs and outputs (%s): move that into another POU first", line)
		}
		if s, ok := bitsNames[strings.ToUpper(m[2])]; ok && s.Input {
			io[s.Place()] = m[1]
		} else if s, ok := bitsNames[strings.ToUpper(m[1])]; ok && !s.Input {
			io[s.Place()] = m[2]
		} else {
			return fmt.Errorf("IO_Mapping does more than name the inputs and outputs (%s): move that into another POU first", line)
		}
	}
	named := map[string]bool{}
	for _, n := range io {
		named[strings.ToUpper(n)] = true
	}
	files, err := p.Files()
	if err != nil {
		return err
	}
	// Code that reads the Bits list by its names reads the I/O list's, or the address.
	var alts []string
	for _, k := range slices.Sorted(maps.Keys(bitsNames)) {
		alts = append(alts, regexp.QuoteMeta(bitsNames[k].Address))
	}
	var bitsRef *regexp.Regexp
	if len(alts) > 0 {
		bitsRef = regexp.MustCompile(`(?i)\b(?:Bits\.)?(` + strings.Join(alts, "|") + `)\b`)
	}
	decl := regexp.MustCompile(`(?m)^[ \t]*([A-Za-z_][A-Za-z0-9_]*)[ \t]*:[^;\n]*;[^\n]*\n?`)
	// A name that leaves a global variable list is no longer reached through it, as GVL.start.
	var lists []string
	for _, f := range files {
		if f.Kind == "GVL" && !f.ReadOnly {
			lists = append(lists, regexp.QuoteMeta(strings.TrimSuffix(f.Name, ".st")))
		}
	}
	var listRef *regexp.Regexp
	if len(lists) > 0 {
		listRef = regexp.MustCompile(`(?i)\b(?:` + strings.Join(lists, "|") + `)\.([A-Za-z_][A-Za-z0-9_]*)\b`)
	}
	for _, f := range files {
		if f.ReadOnly || strings.EqualFold(f.Name, "IO_Mapping.st") {
			continue
		}
		src, err := p.Read(f.Name)
		if err != nil {
			return err
		}
		out := src
		if f.Kind == "GVL" {
			out = decl.ReplaceAllStringFunc(out, func(line string) string {
				if named[strings.ToUpper(decl.FindStringSubmatch(line)[1])] {
					return ""
				}
				return line
			})
			out = strings.Replace(out, "\n\t(* The station's signals by name, as IO_Mapping sets them from the Bits list *)\n", "\n", 1)
		}
		if listRef != nil {
			out = listRef.ReplaceAllStringFunc(out, func(ref string) string {
				if n := listRef.FindStringSubmatch(ref)[1]; named[strings.ToUpper(n)] {
					return n
				}
				return ref
			})
		}
		if bitsRef != nil {
			out = bitsRef.ReplaceAllStringFunc(out, func(ref string) string {
				s := bitsNames[strings.ToUpper(bitsRef.FindStringSubmatch(ref)[1])]
				return cmpOr(io[s.Place()], s.Place())
			})
		}
		out = regexp.MustCompile(`(?im)^[ \t]*IO_Mapping[ \t]*\([ \t]*\)[ \t]*;[ \t]*\r?\n?`).ReplaceAllString(out, "")
		if out != src {
			if err := os.WriteFile(filepath.Join(p.Dir, f.Name), []byte(out), 0o644); err != nil {
				return err
			}
		}
	}
	for _, name := range []string{"IO_Mapping.st", BitsFile} {
		if err := os.Remove(filepath.Join(p.Dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	m := p.Meta
	m.Programs = slices.DeleteFunc(slices.Clone(m.Programs), func(s string) bool { return strings.EqualFold(s, "IO_Mapping") })
	m.IO = io
	if err := writeMeta(p.Dir, m); err != nil {
		return err
	}
	p.Meta = m
	return nil
}

func stripComments(src string) string {
	return regexp.MustCompile(`(?s)\(\*.*?\*\)|//[^\n]*`).ReplaceAllStringFunc(src, func(c string) string {
		// Lines stay where they are.
		return strings.Repeat("\n", strings.Count(c, "\n"))
	})
}

// Replace puts a program in place of the project's, as loading an example does: its files by
// name, and its task. A program without a task was written for the template before the I/O
// list, which it gets around it; one with a task and no names in it gets those the station
// suggests.
func (p *Project) Replace(files map[string][]byte) error {
	for name := range files {
		if name != MetaFile && (!fileName.MatchString(name) || strings.EqualFold(name, BitsFile)) {
			return fmt.Errorf("%s is no source file of a program", name)
		}
	}
	entries, err := os.ReadDir(p.Dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && (strings.HasSuffix(e.Name(), ".st") || e.Name() == MetaFile) {
			if err := os.Remove(filepath.Join(p.Dir, e.Name())); err != nil {
				return err
			}
		}
	}
	if data, ok := files[MetaFile]; ok {
		var m Meta
		if err := json.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("%s: %w", MetaFile, err)
		}
		if _, err := parseCycle(m.Cycle); err != nil {
			return err
		}
		if m.IO == nil {
			m.IO = suggested(p.signals)
		}
		if err := os.MkdirAll(p.Dir, 0o755); err != nil {
			return err
		}
		if err := writeMeta(p.Dir, m); err != nil {
			return err
		}
	} else if err := createLegacy(p.Dir, p.signals); err != nil {
		return err
	}
	for name, data := range files {
		if name == MetaFile {
			continue
		}
		if err := os.WriteFile(filepath.Join(p.Dir, name), data, 0o644); err != nil {
			return err
		}
	}
	q, err := Open(p.Dir, p.signals)
	if err != nil {
		return err
	}
	*p = *q
	return nil
}
