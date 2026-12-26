// Command taktwin-cli checks stations without a window.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/modhelp"
	"github.com/toblu96/taktwin/internal/sim"
	"github.com/toblu96/taktwin/internal/version"
)

func main() {
	pkg := flag.String("validate", "", "validate the stations and modules of a "+model.PackageExtension+" package, or of a folder, and exit")
	collections := flag.String("collections", os.Getenv("TAKTWIN_COLLECTIONS"), "collections the stations build on besides the built-in ones, folders or "+model.PackageExtension+" files as a path list")
	flag.Parse()
	if *pkg == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := validate(os.Stdout, *pkg, filepath.SplitList(*collections)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// validate loads every station and module in a package or folder against the modules of the
// given collections and the built-in ones. It prints what the station checks find, and runs the
// examples in the help of the modules. A mistake in one of those is an error, as is anything
// that does not load, and a field that Taktwin does not know: the app leaves it out without a
// word where the file is used, so one that is misspelt has to show here.
func validate(out io.Writer, path string, collections []string) error {
	layer, err := open(path)
	if err != nil {
		return err
	}
	alone := model.NewLibrary(layer)
	stations := alone.Stations()
	layers := []fs.FS{layer}
	for _, p := range collections {
		if p == "" {
			continue
		}
		c, err := open(p)
		if err != nil {
			return err
		}
		layers = append(layers, c)
	}
	lib := model.NewLibrary(append(layers, catalog.Reference, catalog.Base)...)
	for _, id := range stations {
		bundle, err := lib.Load(id)
		if err != nil {
			return err
		}
		plan, err := bundle.Resolve(nil)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "ok    %s: %d modules\n", id, len(bundle.Station.Modules))
		for _, c := range sim.Check(plan) {
			fmt.Fprintf(out, "check %s: %s\n", id, c.Text)
		}
	}
	if err := modules(out, path, lib, alone, len(stations) > 0); err != nil {
		return err
	}
	unknown := model.UnknownFields(layer)
	for _, f := range unknown {
		fmt.Fprintf(out, "field %s: Taktwin does not know %s\n", f.File, strings.Join(f.Fields, ", "))
	}
	if len(unknown) > 0 {
		return fmt.Errorf("files with fields that Taktwin %s does not know: %d", version.Version, len(unknown))
	}
	return nil
}

// modules tries each module that a package or folder brings on its own, with its help.
func modules(out io.Writer, path string, lib, alone *model.Library, stations bool) error {
	own := ""
	if all := alone.Collections(); len(all) > 0 {
		own = all[0].ID
	}
	found, wrong := 0, 0
	for _, e := range lib.Entries() {
		if e.Collection != own || e.Level != model.LevelModule && e.Level != model.LevelAccessory {
			continue
		}
		found++
		help, err := helpOf(lib, e)
		if err != nil {
			fmt.Fprintf(out, "error %s: %v\n", e.ID, err)
			wrong++
			continue
		}
		for _, p := range help.Problems {
			fmt.Fprintf(out, "help  %s: %s. %s\n", e.ID, p.Title, p.Text)
		}
		if len(help.Problems) > 0 {
			wrong++
			continue
		}
		tables, examples := 0, 0
		for _, p := range help.Parts {
			tables, examples = tables+len(p.Tables), examples+len(p.Examples)
		}
		if tables+examples > 0 {
			fmt.Fprintf(out, "ok    %s: its help holds, tables: %d, examples run: %d\n", e.ID, tables, examples)
		}
	}
	switch {
	case found == 0 && !stations:
		return fmt.Errorf("%s contains no stations and no modules", path)
	case wrong > 0:
		return fmt.Errorf("modules with mistakes: %d of %d", wrong, found)
	case found == 1:
		fmt.Fprintln(out, "ok    1 module loads")
	case found > 0:
		fmt.Fprintf(out, "ok    %d modules load\n", found)
	}
	return nil
}

// helpOf loads a module on its own, and works out its help.
func helpOf(lib *model.Library, e model.Entry) (*modhelp.Help, error) {
	if e.Error != "" {
		return nil, errors.New(e.Error)
	}
	b, err := lib.Preview(e.Level, e.Ref)
	if err != nil {
		return nil, err
	}
	return modhelp.Make(b)
}

// open opens a folder, or a package file, as a library layer.
func open(path string) (fs.FS, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return os.DirFS(path), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return model.ReadPackage(bytes.NewReader(data), int64(len(data)))
}
