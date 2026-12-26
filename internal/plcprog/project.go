// Package plcprog keeps the Structured Text projects of a station's PLCs and runs them as
// soft PLCs inside the app, which the simulation reaches over OPC UA as it would CODESYS.
// The language itself is the st module; this package only stores, builds and hosts.
package plcprog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/st"
)

// BitsFile is the global variable list the app writes from the station's I/O table into a
// project made before the I/O list: the Bits list, as a CODESYS project offers it over OPC UA,
// with every signal at its address under the name the PLC module gives it.
const BitsFile = "Bits.st"

// IOFile is the I/O list as the program sees it: a global variable at its address for every
// input and output the project names. The app makes it from the project's Meta.IO; it is never
// written into the folder.
const IOFile = "IO.st"

// MetaFile holds the task of a project, beside its source files.
const MetaFile = "project.json"

// Signal is a bit of the station's I/O table, as the PLC reaches it.
type Signal struct {
	Name        string // such as B1; "" for a spare bit, which nothing is wired to
	Address     string // such as IB0Bit00, as the PLC module names it
	At          string // where it is in the image, such as %IX0.0
	Type        string // BOOL, INT or REAL for an analogue channel, or DINT for a fast counter
	Variable    string // the name a program uses, such as band, if the station gives one
	Description string
	Input       bool
	Byte, Bit   int
	// Connector and Pin are where a bit is wired, as X1 and I0.
	Connector, Pin string
}

// Place is where a signal is in the image, as %IX0.0.
func (s Signal) Place() string {
	dir := "Q"
	if s.Input {
		dir = "I"
	}
	return cmpOr(s.At, fmt.Sprintf("%%%sX%d.%d", dir, s.Byte, s.Bit))
}

// Meta is the task of a project: the programs it calls each cycle, its interval, and the
// variable that holds the step of the sequence, to show in the simulation. IO is the I/O list's
// names by address, as %IX0.0, for a project that has one: a project made before it has the
// Bits list instead, and no IO.
type Meta struct {
	Programs []string          `json:"programs"`
	Cycle    string            `json:"cycle"`
	Step     string            `json:"step,omitempty"`
	IO       map[string]string `json:"io,omitempty"`
}

// metaJSON is a Meta as written: an I/O list without names stays one.
type metaJSON struct {
	Programs []string           `json:"programs"`
	Cycle    string             `json:"cycle"`
	Step     string             `json:"step,omitempty"`
	IO       *map[string]string `json:"io,omitempty"`
}

// writeMeta writes the task of a project into its folder.
func writeMeta(dir string, m Meta) error {
	out := metaJSON{Programs: m.Programs, Cycle: m.Cycle, Step: m.Step}
	if m.IO != nil {
		out.IO = &m.IO
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, MetaFile), append(data, '\n'), 0o644)
}

// readMeta reads the task of the project in a folder.
func readMeta(dir string) (Meta, error) {
	var m Meta
	data, err := os.ReadFile(filepath.Join(dir, MetaFile))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%s: %w", MetaFile, err)
	}
	return m, nil
}

// Project is a PLC's project in its folder.
type Project struct {
	Dir  string
	Meta Meta
	// Created says that Open made the project from the template.
	Created bool
	// signals are the station's I/O table, as Open was given it.
	signals []Signal
	// built is the sum of the saved sources the last Build compiled, and texts are the sources.
	built string
	texts map[string]string
}

// UsesIO says whether the project has the I/O list, rather than the Bits list of a project
// made before it.
func (p *Project) UsesIO() bool { return p.Meta.IO != nil }

// File is a source file of a project.
type File struct {
	Name     string `json:"name"`
	ReadOnly bool   `json:"readOnly"`
	// Kind is PROGRAM, FUNCTION_BLOCK, FUNCTION, GVL or TYPE, from what the file declares.
	Kind string `json:"kind"`
}

var fileName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\.st$`)

// Open reads the project in a folder, making it from the template first if there is none. A
// project made before the I/O list gets its Bits list written anew from the station's I/O table.
func Open(dir string, signals []Signal) (*Project, error) {
	p := &Project{Dir: dir, signals: signals}
	if _, err := os.Stat(filepath.Join(dir, MetaFile)); errors.Is(err, os.ErrNotExist) {
		if err := create(dir, signals); err != nil {
			return nil, err
		}
		p.Created = true
	}
	var err error
	if p.Meta, err = readMeta(dir); err != nil {
		return nil, err
	}
	if p.UsesIO() {
		// One that an older app wrote into it means nothing here.
		if err := os.Remove(filepath.Join(dir, BitsFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		return p, nil
	}
	if err := os.WriteFile(filepath.Join(dir, BitsFile), []byte(bitsList(signals)), 0o644); err != nil {
		return nil, err
	}
	return p, nil
}

// Files lists the project's source files, the I/O list or the Bits list first.
func (p *Project) Files() ([]File, error) {
	entries, err := os.ReadDir(p.Dir)
	if err != nil {
		return nil, err
	}
	var out []File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".st") {
			continue
		}
		src, _ := os.ReadFile(filepath.Join(p.Dir, e.Name()))
		if p.UsesIO() && strings.EqualFold(e.Name(), IOFile) {
			continue
		}
		out = append(out, File{Name: e.Name(), ReadOnly: e.Name() == BitsFile, Kind: kindOf(string(src))})
	}
	if p.UsesIO() {
		out = append(out, File{Name: IOFile, ReadOnly: true, Kind: "IO"})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ReadOnly != out[j].ReadOnly {
			return out[i].ReadOnly
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

var declares = regexp.MustCompile(`(?i)\b(PROGRAM|FUNCTION_BLOCK|FUNCTION|VAR_GLOBAL|TYPE)\b`)

// kindOf tells what a file declares first.
func kindOf(src string) string {
	// Comments do not count.
	src = regexp.MustCompile(`(?s)\(\*.*?\*\)|//[^\n]*`).ReplaceAllString(src, "")
	m := declares.FindString(src)
	switch strings.ToUpper(m) {
	case "VAR_GLOBAL":
		return "GVL"
	case "":
		return "EMPTY"
	}
	return strings.ToUpper(m)
}

// Read gives a file's source, and for the I/O list what the program sees of it.
func (p *Project) Read(name string) (string, error) {
	if !fileName.MatchString(name) {
		return "", fmt.Errorf("%q is no source file of the project", name)
	}
	if p.UsesIO() && name == IOFile {
		return ioList(p.Meta.IO, p.signals), nil
	}
	data, err := os.ReadFile(filepath.Join(p.Dir, name))
	return string(data), err
}

// Write saves a file's source. The Bits list is the station's and cannot be written.
func (p *Project) Write(name, src string) error {
	if err := p.writable(name); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(p.Dir, name), []byte(src), 0o644)
}

func (p *Project) writable(name string) error {
	if !fileName.MatchString(name) {
		return fmt.Errorf("%q is no name for a source file: letters, digits and _, ending in .st", name)
	}
	if strings.EqualFold(name, BitsFile) || strings.EqualFold(name, MetaFile) {
		return fmt.Errorf("%s comes from the station's I/O table and is written anew on each build", name)
	}
	// A project made by SaveFile has not read its task.
	if m, err := readMeta(p.Dir); err == nil && m.IO != nil && strings.EqualFold(name, IOFile) {
		return errors.New("IO is the I/O list's name: give the file another")
	}
	return nil
}

// Add makes a new file declaring a POU, a global variable list or a type, named after it.
func (p *Project) Add(name, kind string) (string, error) {
	file := strings.TrimSpace(name) + ".st"
	if err := p.free(file); err != nil {
		return "", err
	}
	src, err := NewFileText(strings.TrimSpace(name), kind)
	if err != nil {
		return "", err
	}
	return file, os.WriteFile(filepath.Join(p.Dir, file), []byte(src), 0o644)
}

// NewFileText is what a new file of a kind starts with: PROGRAM, FUNCTION_BLOCK, FUNCTION, GVL
// or TYPE.
func NewFileText(name, kind string) (string, error) {
	switch strings.ToUpper(kind) {
	case "PROGRAM":
		return fmt.Sprintf("PROGRAM %s\nVAR\nEND_VAR\n\nEND_PROGRAM\n", name), nil
	case "FUNCTION_BLOCK":
		return fmt.Sprintf("FUNCTION_BLOCK %s\nVAR_INPUT\nEND_VAR\nVAR_OUTPUT\nEND_VAR\nVAR\nEND_VAR\n\nEND_FUNCTION_BLOCK\n", name), nil
	case "FUNCTION":
		return fmt.Sprintf("FUNCTION %s : BOOL\nVAR_INPUT\nEND_VAR\n\n%s := FALSE;\nEND_FUNCTION\n", name, name), nil
	case "GVL":
		return "VAR_GLOBAL\nEND_VAR\n", nil
	case "TYPE":
		return fmt.Sprintf("TYPE %s :\nSTRUCT\nEND_STRUCT\nEND_TYPE\n", name), nil
	}
	return "", fmt.Errorf("%q is no kind of file: PROGRAM, FUNCTION_BLOCK, FUNCTION, GVL or TYPE", kind)
}

// Remove deletes a file.
func (p *Project) Remove(name string) error {
	if err := p.writable(name); err != nil {
		return err
	}
	return os.Remove(filepath.Join(p.Dir, name))
}

// Rename gives a file another name, and the POU in it with it: its declaration and its name
// within the file, and the task's programs and step. Other files that use the POU keep the old
// name, and say so when the program is checked. It gives the new file's name.
func (p *Project) Rename(name, to string) (string, error) {
	to, src, err := p.copyAs(name, to)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(p.Dir, to), []byte(src), 0o644); err != nil {
		return "", err
	}
	if err := os.Remove(filepath.Join(p.Dir, name)); err != nil {
		return "", err
	}
	from, base := strings.TrimSuffix(name, ".st"), strings.TrimSuffix(to, ".st")
	m := p.Meta
	m.Programs = slices.Clone(m.Programs)
	changed := false
	for i, prog := range m.Programs {
		if strings.EqualFold(prog, from) {
			m.Programs[i], changed = base, true
		}
	}
	if head, rest, ok := strings.Cut(m.Step, "."); ok && strings.EqualFold(head, from) {
		m.Step, changed = base+"."+rest, true
	}
	if changed {
		if err := writeMeta(p.Dir, m); err != nil {
			return "", err
		}
		p.Meta = m
	}
	return to, nil
}

// Duplicate copies a file under another name, with the POU in it named as the file. It gives
// the new file's name.
func (p *Project) Duplicate(name, to string) (string, error) {
	to, src, err := p.copyAs(name, to)
	if err != nil {
		return "", err
	}
	return to, os.WriteFile(filepath.Join(p.Dir, to), []byte(src), 0o644)
}

// copyAs gives the text of a file as it reads under another name, the POU in it renamed, after
// checking that the name is free.
func (p *Project) copyAs(name, to string) (string, string, error) {
	to = strings.TrimSpace(to)
	if !strings.HasSuffix(to, ".st") {
		to += ".st"
	}
	if err := p.writable(name); err != nil {
		return "", "", err
	}
	if err := p.free(to); err != nil {
		return "", "", err
	}
	base := strings.TrimSuffix(to, ".st")
	data, err := os.ReadFile(filepath.Join(p.Dir, name))
	if err != nil {
		return "", "", err
	}
	src := string(data)
	if kindOf(src) != "GVL" {
		src = renameWord(src, strings.TrimSuffix(name, ".st"), base)
	}
	return to, src, nil
}

// free says whether a new file can have a name: one a file may have, no word of the language,
// and none that another file has, in any case, as names in Structured Text are.
func (p *Project) free(file string) error {
	if err := p.writable(file); err != nil {
		return err
	}
	base := strings.TrimSuffix(file, ".st")
	if st.Reserved(base) {
		return fmt.Errorf("%s is a word of Structured Text, which no POU can be named", strings.ToUpper(base))
	}
	entries, err := os.ReadDir(p.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), file) {
			return fmt.Errorf("%s exists already", strings.TrimSuffix(e.Name(), ".st"))
		}
	}
	return nil
}

// renameWord puts a name in place of another wherever it stands as a word of the code, in any
// case, but not in comments or strings.
func renameWord(src, from, to string) string {
	var b strings.Builder
	word := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
	}
	for i := 0; i < len(src); {
		switch {
		case strings.HasPrefix(src[i:], "(*"):
			end := strings.Index(src[i+2:], "*)")
			if end < 0 {
				end = len(src) - i - 4
			}
			b.WriteString(src[i : i+end+4])
			i += end + 4
		case strings.HasPrefix(src[i:], "//"):
			end := strings.IndexByte(src[i:], '\n')
			if end < 0 {
				end = len(src) - i
			}
			b.WriteString(src[i : i+end])
			i += end
		case src[i] == '\'' || src[i] == '"':
			end := strings.IndexByte(src[i+1:], src[i])
			if end < 0 {
				end = len(src) - i - 2
			}
			b.WriteString(src[i : i+end+2])
			i += end + 2
		case word(src[i]):
			j := i
			for j < len(src) && word(src[j]) {
				j++
			}
			if strings.EqualFold(src[i:j], from) {
				b.WriteString(to)
			} else {
				b.WriteString(src[i:j])
			}
			i = j
		default:
			b.WriteByte(src[i])
			i++
		}
	}
	return b.String()
}

// SetMeta saves the task: its programs, interval and step. The I/O list's names stay as they
// are, as SetIO changes them.
func (p *Project) SetMeta(m Meta) error {
	if _, err := parseCycle(m.Cycle); err != nil {
		return err
	}
	m.IO = p.Meta.IO
	if err := writeMeta(p.Dir, m); err != nil {
		return err
	}
	p.Meta = m
	return nil
}

func parseCycle(s string) (time.Duration, error) {
	d, err := st.ParseTime(s)
	if err != nil || d < time.Millisecond || d > time.Second {
		return 0, fmt.Errorf("the task's interval %q is no time from T#1ms to T#1s", s)
	}
	return d, nil
}

// Build compiles the project as it is in its folder.
func (p *Project) Build() (*st.Program, []st.Diagnostic, error) { return p.BuildWith(nil) }

// BuildWith compiles the project with some files as given, by name, such as those being typed
// and not saved yet, and the others as they are in its folder.
func (p *Project) BuildWith(texts map[string]string) (*st.Program, []st.Diagnostic, error) {
	cycle, err := parseCycle(p.Meta.Cycle)
	if err != nil {
		return nil, nil, err
	}
	sources, err := p.sources(texts)
	if err != nil {
		return nil, nil, err
	}
	prog, diags := st.Compile(st.Project{Files: sources, Programs: p.Meta.Programs, Cycle: cycle})
	if len(texts) == 0 {
		p.built, p.texts = p.sum(sources), sources
	}
	return prog, diags, nil
}

// sources gives the text of every source file, some as given by name and the others as saved.
func (p *Project) sources(texts map[string]string) (map[string]string, error) {
	files, err := p.Files()
	if err != nil {
		return nil, err
	}
	sources := map[string]string{}
	for _, f := range files {
		if p.UsesIO() && f.Name == IOFile {
			sources[f.Name] = ioList(p.Meta.IO, p.signals)
			continue
		}
		if src, ok := texts[f.Name]; ok {
			sources[f.Name] = src
			continue
		}
		src, err := p.Read(f.Name)
		if err != nil {
			return nil, err
		}
		sources[f.Name] = src
	}
	return sources, nil
}

// Sum says what the project builds from as it is saved: its sources and its task, with the
// step it shows. Two sums are the same when what they load is.
func (p *Project) Sum() (string, error) {
	sources, err := p.sources(nil)
	if err != nil {
		return "", err
	}
	return p.sum(sources), nil
}

func (p *Project) sum(sources map[string]string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%q %q %q\n", p.Meta.Programs, p.Meta.Cycle, p.Meta.Step)
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		fmt.Fprintf(h, "%q %d\n%s", name, len(sources[name]), sources[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// identifier makes a name a program can use from a signal's name, such as K1_2 for
// K1-2.
func identifier(s string) string {
	b := []rune(s)
	for i, r := range b {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			b[i] = '_'
		}
	}
	out := string(b)
	if out == "" || out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	return out
}

func comment(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "(*", "( *"), "*)", "* )")
}

// bitsList writes the Bits list: every signal of the station at its address.
func bitsList(signals []Signal) string {
	var b strings.Builder
	b.WriteString("(* The Bits list: the station's I/O table, at the addresses of the PLC's image.\n   Taktwin writes it anew from the station on each build; change the names in IO_Mapping. *)\nVAR_GLOBAL\n")
	for _, s := range signals {
		if s.Name == "" {
			continue
		}
		fmt.Fprintf(&b, "\t%s AT %s : %s; (* %s: %s *)\n", s.Address, s.Place(), cmpOr(s.Type, "BOOL"), comment(s.Name), comment(s.Description))
	}
	b.WriteString("END_VAR\n")
	return b.String()
}

// templatePRG is the main program of a new project: a step chain, with the time it has been
// in its step.
const templatePRG = `(* The station's sequence as a step chain: each step sets the outputs it needs, and when it
   is done, goes on to the next one. inStep is how long the chain has been in its step. *)
PROGRAM PLC_PRG
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	lastStep : INT := -1;
	inStep : TON;           (* how long the chain has been in its step *)
END_VAR

(* The time in the step starts again whenever the step changes. *)
inStep(IN := currentStep = lastStep, PT := T#1h);
lastStep := currentStep;

CASE currentStep OF
	0: (* Init *)
		currentStep := 10;

	10: (* Base position *)
		;

END_CASE
END_PROGRAM
`

// create makes a new project from the template: the I/O list, with the names the station
// suggests for its signals, and PLC_PRG with an empty step chain.
func create(dir string, signals []Signal) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "PLC_PRG.st"), []byte(templatePRG), 0o644); err != nil {
		return err
	}
	return writeMeta(dir, Meta{Programs: []string{"PLC_PRG"}, Cycle: "T#20ms", Step: "PLC_PRG.currentStep", IO: suggested(signals)})
}

// suggested names the station's signals as it suggests: by the variable it gives one, or else
// by its name, each name once.
func suggested(signals []Signal) map[string]string {
	out := map[string]string{}
	taken := map[string]bool{}
	for _, s := range signals {
		if s.Name == "" {
			continue
		}
		n := identifier(cmpOr(s.Variable, s.Name))
		if taken[strings.ToUpper(n)] || st.Reserved(n) {
			continue
		}
		taken[strings.ToUpper(n)] = true
		out[s.Place()] = n
	}
	return out
}

// Suggestion is the name the station suggests for the signal at an address, "" for none.
func Suggestion(signals []Signal, at string) string {
	for _, s := range signals {
		if s.Place() == at && s.Name != "" {
			return identifier(cmpOr(s.Variable, s.Name))
		}
	}
	return ""
}

// createLegacy makes a project from the template before the I/O list, for an example program
// that was written for it: the step chain in a program of its own, a step handler that moves
// on to the next step after the step's delay, the mapping of the Bits list to names in a
// global variable list, and PLC_PRG calling them in that order.
func createLegacy(dir string, signals []Signal) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var names []string
	named := map[string]string{} // address to name
	for _, s := range signals {
		if s.Name == "" {
			continue
		}
		n := identifier(cmpOr(s.Variable, s.Name))
		if slices.ContainsFunc(names, func(o string) bool { return strings.EqualFold(o, n) }) || strings.EqualFold(n, s.Address) {
			continue
		}
		names = append(names, n)
		named[s.Address] = n
	}
	var gvl strings.Builder
	gvl.WriteString("VAR_GLOBAL\n\t(* The step chain *)\n\tcurrentStep : INT;  (* the step it is in *)\n\tnextStep : INT;     (* the step it goes to next *)\n\tstepDelay : TIME;   (* how long it waits before it goes there *)\n\n\t(* The station's signals by name, as IO_Mapping sets them from the Bits list *)\n")
	for _, s := range signals {
		if n, ok := named[s.Address]; ok {
			fmt.Fprintf(&gvl, "\t%s : %s; (* %s *)\n", n, cmpOr(s.Type, "BOOL"), comment(s.Description))
		}
	}
	gvl.WriteString("END_VAR\n")
	var io strings.Builder
	io.WriteString("(* Maps the Bits list to the names the program uses: inputs first, outputs after. *)\nPROGRAM IO_Mapping\n")
	for _, s := range signals {
		if n, ok := named[s.Address]; ok && s.Input {
			fmt.Fprintf(&io, "%s := %s;\n", n, s.Address)
		}
	}
	io.WriteString("\n")
	for _, s := range signals {
		if n, ok := named[s.Address]; ok && !s.Input {
			fmt.Fprintf(&io, "%s := %s;\n", s.Address, n)
		}
	}
	io.WriteString("END_PROGRAM\n")
	files := map[string]string{
		"GVL.st":        gvl.String(),
		"IO_Mapping.st": io.String(),
		"StepHandler.st": `(* Moves the step chain on: once nextStep differs from currentStep, it waits for delay
   and then makes nextStep the current step. *)
FUNCTION_BLOCK StepHandler
VAR_IN_OUT
	current : INT;     (* the step the chain is in *)
END_VAR
VAR_INPUT
	next : INT;        (* the step it goes to *)
	delay : TIME;      (* how long it waits first *)
END_VAR
VAR
	timer : TON;
END_VAR

IF current <> next THEN
	timer(IN := TRUE, PT := delay);
	IF timer.Q THEN
		current := next;
		timer(IN := FALSE);
	END_IF
ELSE
	timer(IN := FALSE);
END_IF
END_FUNCTION_BLOCK
`,
		"StepChain.st": `(* The station's sequence: each step sets the outputs it needs, and when it is done, the
   step to go to and how long to wait before that. *)
PROGRAM StepChain

CASE currentStep OF
	0: (* Init *)
		nextStep := 10;
		stepDelay := T#0ms;

	10: (* Base position *)
		;

END_CASE
END_PROGRAM
`,
		"PLC_PRG.st": `PROGRAM PLC_PRG
VAR
	stepHandler : StepHandler;
END_VAR

StepChain();
stepHandler(current := currentStep, next := nextStep, delay := stepDelay);
IO_Mapping();
END_PROGRAM
`,
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			return err
		}
	}
	return writeMeta(dir, Meta{Programs: []string{"PLC_PRG"}, Cycle: "T#20ms", Step: "GVL.currentStep"})
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Signals is the I/O table of one of a station's PLCs: every bit on its connectors, a spare
// one without a name, by the name the PLC module gives the variable at its address, as the
// Bits list declares it; the analogue channels by the name it gives analogue inputs (AI0
// without one) and outputs as AQ0; and the fast counters as Counter1.
func Signals(p model.ScenePLC) []Signal {
	var out []Signal
	out = append(out, bits(p, p.Inputs, true)...)
	for _, a := range p.Analog {
		name := cmpOr(p.Naming.AnalogInput(a.Channel), fmt.Sprintf("AI%d", a.Channel))
		out = append(out, Signal{Name: a.Name, Address: name, At: a.Address, Type: a.Type, Description: analogDescription(a), Input: true})
	}
	for _, c := range p.Counters {
		description := fmt.Sprintf("counts %s", c.A)
		if c.B != "" {
			description = fmt.Sprintf("counts %s and %s, four counts a pulse", c.A, c.B)
		}
		if c.Description != "" {
			description = c.Description + " (" + description + ")"
		}
		out = append(out, Signal{Name: c.Name, Address: fmt.Sprintf("Counter%d", c.Channel+1), At: c.Address, Type: "DINT", Variable: c.Variable, Description: description, Input: true})
	}
	out = append(out, bits(p, p.Outputs, false)...)
	for _, a := range p.AnalogOutputs {
		out = append(out, Signal{Name: a.Name, Address: fmt.Sprintf("AQ%d", a.Channel), At: a.Address, Type: a.Type, Description: analogDescription(a)})
	}
	return out
}

// bits are a PLC's input or output bits, in the order of their addresses, each with its signal
// if it has one. A station resolved without its channels has only its signals.
func bits(p model.ScenePLC, signals []model.SceneSignal, input bool) []Signal {
	name := p.Naming.Output
	if input {
		name = p.Naming.Input
	}
	of := func(s model.SceneSignal) Signal {
		return Signal{Name: s.Name, Address: name(plcio.Addr{Byte: s.Byte, Bit: s.Bit}), At: s.Address, Type: "BOOL", Variable: s.Variable, Description: s.Description, Input: input, Byte: int(s.Byte), Bit: int(s.Bit)}
	}
	var out []Signal
	at := map[string]int{}
	for _, c := range p.Channels {
		if c.Input != input {
			continue
		}
		at[c.Address] = len(out)
		out = append(out, Signal{Address: name(plcio.Addr{Byte: c.Byte, Bit: c.Bit}), At: c.Address, Type: "BOOL", Input: input, Byte: int(c.Byte), Bit: int(c.Bit), Connector: c.Connector, Pin: c.Pin})
	}
	for _, s := range signals {
		i, ok := at[s.Address]
		if !ok {
			out = append(out, of(s))
			continue
		}
		sig := of(s)
		sig.Connector, sig.Pin = out[i].Connector, out[i].Pin
		out[i] = sig
	}
	return out
}

// analogDescription says what an analogue channel holds.
func analogDescription(a model.SceneAnalog) string {
	what := fmt.Sprintf("%g to %g %s", a.Range[0], a.Range[1], a.Unit)
	if a.Type == "INT" {
		what += ", raw"
	}
	if a.Description == "" {
		return what
	}
	return a.Description + " (" + what + ")"
}
