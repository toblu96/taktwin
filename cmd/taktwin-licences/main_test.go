package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Every Go module that is linked into the app has its licence in licences/, as the app shows
// them, and no other is there.
func TestTheLicencesAreUpToDate(t *testing.T) {
	const run = "run go run ./cmd/taktwin-licences"
	root := filepath.Join("..", "..")
	want, err := collect(root)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadDir(filepath.Join(root, "licences"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range have {
		if _, ok := want[e.Name()]; !ok {
			t.Errorf("%s is of a module the app does not use: %s", e.Name(), run)
		}
	}
	for name, text := range want {
		got, err := os.ReadFile(filepath.Join(root, "licences", name))
		if err != nil || string(got) != string(text) {
			t.Errorf("%s is not the module's licence: %s", name, run)
		}
	}
}
