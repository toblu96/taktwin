// Command taktwin-licences keeps the licences of the Go modules that Taktwin is built with in
// licences/, one file for each module, for Settings › About to show. The frontend's build adds
// the ones of its own packages, which it finds in node_modules. Run it after a change of the
// modules; a test says when that is due:
//
//	go run ./cmd/taktwin-licences
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ours is where the app's own modules are.
const ours = "github.com/toblu96/taktwin"

// systems are what the app is released for. Each links modules of its own.
var systems = []string{"darwin", "windows"}

var licenceFile = regexp.MustCompile(`(?i)^(licen[cs]e|copying|notice)(\.md|\.txt)?$`)

func main() {
	log.SetFlags(0)
	files, err := collect(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.RemoveAll("licences"); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll("licences", 0o755); err != nil {
		log.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join("licences", name), text, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("wrote the licences of %d modules\n", len(files))
}

// collect gives a file for each module linked into the app at root: its path with + for /, and
// in it the licences of the module and of any of its folders that are used and have their own.
func collect(root string) (map[string][]byte, error) {
	folders := map[string]map[string]bool{}
	for _, system := range systems {
		cmd := exec.Command("go", "list", "-e", "-deps", "-tags", "production",
			"-f", "{{with .Module}}{{.Path}}\t{{.Dir}}\t{{end}}{{.Dir}}\t{{.Standard}}", ".")
		cmd.Dir = root
		// Without cgo the modules are the same, and no compiler for the other system is needed.
		cmd.Env = append(os.Environ(), "GOOS="+system, "GOARCH=amd64", "CGO_ENABLED=0", "GOFLAGS=")
		out, err := cmd.Output()
		if err != nil {
			if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
				return nil, fmt.Errorf("go list for %s: %s", system, exit.Stderr)
			}
			return nil, err
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			f := strings.Split(line, "\t")
			if len(f) != 4 || f[1] == "" || strings.HasPrefix(f[0], ours) {
				continue
			}
			if folders[f[0]] == nil {
				folders[f[0]] = map[string]bool{}
			}
			// The package's folder and those over it, up to the module's.
			for dir := f[2]; strings.HasPrefix(dir, f[1]); dir = filepath.Dir(dir) {
				folders[f[0]][dir] = true
			}
		}
	}
	files := map[string][]byte{}
	for module, dirs := range folders {
		sorted := make([]string, 0, len(dirs))
		for dir := range dirs {
			sorted = append(sorted, dir)
		}
		sort.Strings(sorted)
		var texts [][]byte
		for _, dir := range sorted {
			found, err := licencesIn(dir)
			if err != nil {
				return nil, err
			}
			texts = append(texts, found...)
		}
		if len(texts) == 0 {
			return nil, fmt.Errorf("%s has no licence", module)
		}
		files[strings.ReplaceAll(module, "/", "+")+".txt"] = append(bytes.Join(texts, []byte("\n\n----\n\n")), '\n')
	}
	return files, nil
}

func licencesIn(dir string) ([][]byte, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var texts [][]byte
	for _, e := range entries {
		if e.IsDir() || !licenceFile.MatchString(e.Name()) {
			continue
		}
		text, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		texts = append(texts, bytes.TrimSpace(bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))))
	}
	return texts, nil
}
