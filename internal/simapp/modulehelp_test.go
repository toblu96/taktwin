package simapp

import (
	"testing"

	"github.com/toblu96/taktwin/internal/engine"
)

// The help of a module in the station has the settings the station gives it, is worked out once,
// and is none without a project.
func TestAModuleOfTheStationHasHelp(t *testing.T) {
	s, _ := newService(t)
	h, err := s.ModuleHelp("gantry")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Parts) != 4 || h.Parts[0].Name != "Bridge" || h.Parts[0].Table.Rows[0].Text != "0 · 1500 mm" {
		t.Errorf("the gantry's help is %+v", h.Parts)
	}
	if again, _ := s.ModuleHelp("gantry"); again != h {
		t.Error("the help is worked out again")
	}
	if _, err := s.ModuleHelp("nobody"); err == nil {
		t.Error("a module that is not there has help")
	}
	s.CloseProject()
	if _, err := s.ModuleHelp("gantry"); err == nil {
		t.Error("a module has help with no project open")
	}
}

// The library has the same help for a module on its own, with the settings chosen there.
func TestAModuleInTheLibraryHasHelp(t *testing.T) {
	newService(t)
	s := NewLibraryService()
	s.emit = func(engine.Snapshot) {}
	if _, err := s.Open("module", "pallet-conveyor"); err != nil {
		t.Fatal(err)
	}
	h, err := s.ModuleHelp("pallet-conveyor")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Parts) != 4 || h.Parts[0].Name != "Rollers" {
		t.Errorf("the conveyor's help is %+v", h.Parts)
	}
	s.Close()
	if _, err := s.ModuleHelp("pallet-conveyor"); err == nil {
		t.Error("a module has help with nothing open")
	}
}

// The library runs through a long wait of an example faster, and is back at its own speed when
// it goes back to its start, or without anything open says so.
func TestTheLibraryRunsFasterThroughAWait(t *testing.T) {
	newService(t)
	s := NewLibraryService()
	s.emit = func(engine.Snapshot) {}
	if err := s.SetSpeed(8); err == nil {
		t.Error("a speed is set with nothing open")
	}
	if _, err := s.Open("module", "pallet-conveyor"); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	e, err := s.running()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSpeed(8); err != nil || e.Snapshot().Speed != 8 {
		t.Errorf("the speed is %v, %v", e.Snapshot().Speed, err)
	}
	if err := s.Reset(); err != nil || e.Snapshot().Speed != 1 {
		t.Errorf("after going back to its start the speed is %v, %v", e.Snapshot().Speed, err)
	}
}
