package simapp

import (
	"testing"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/modhelp"
)

// The help of a module in the station has the settings the station gives it, is worked out once,
// and is none without a project.
func TestAModuleOfTheStationHasHelp(t *testing.T) {
	s, _ := newService(t)
	h, err := s.ModuleHelp("gantry")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Parts) != 5 || h.Parts[0].Name != "Together" || h.Parts[1].Name != "Bridge" || h.Parts[1].Table.Rows[0].Text != "0 · 1500 mm" {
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
	if len(h.Parts) != 5 || h.Parts[0].Name != "Together" || h.Parts[1].Name != "Rollers" {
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

// The examples of the built-in modules hold with the settings their stations give them, and a
// module that works in several ways shows the one for how it stands there.
func TestTheExamplesFitTheirStations(t *testing.T) {
	s, _ := newService(t)
	pickPlace := map[string]string{"load": "Turn a housing over into the nest", "insert": "Put a bushing into a housing", "unload": "Set a housing out onto a carrier"}
	for _, station := range []string{"pallet-loading", "assembly-cell", "dosing-line"} {
		if _, err := s.NewProject("Help "+station, Base{Station: station}); err != nil {
			t.Fatal(err)
		}
		for _, in := range s.Scene().Instances {
			if in.Parent != "" {
				continue
			}
			h, err := s.ModuleHelp(in.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(h.Problems) > 0 {
				t.Errorf("%s in %s: %+v", in.ID, station, h.Problems)
			}
			if want := pickPlace[in.ID]; want != "" && station == "assembly-cell" {
				if len(h.Parts) == 0 || len(h.Parts[0].Examples) != 1 || h.Parts[0].Examples[0].Name != want {
					t.Errorf("%s does not show how to %q first", in.ID, want)
				}
			}
		}
	}
}

// Each version of the pick and place has the example for it in the library, and an example that a
// changed setting does not suit is said to be not for it, rather than wrong, until it is set back.
func TestAnExampleThatASettingDoesNotSuit(t *testing.T) {
	newService(t)
	s := NewLibraryService()
	s.emit = func(engine.Snapshot) {}
	if _, err := s.Open("module", "pick-place"); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	set := func(id string, value float64) *modhelp.Help {
		t.Helper()
		if _, err := s.SetParameter(id, value); err != nil {
			t.Fatal(err)
		}
		h, err := s.ModuleHelp("pick-place")
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	for _, way := range []struct{ setting, example string }{{"unload", "Set a housing out onto a carrier"}, {"turn", "Turn a housing over into the nest"}} {
		h := set(way.setting, 1)
		if len(h.Problems) > 0 || len(h.Parts[0].Examples) != 1 || h.Parts[0].Examples[0].Name != way.example {
			t.Errorf("with %s: problems %+v, first page %q", way.setting, h.Problems, h.Parts[0].Name)
		}
		set(way.setting, 0)
	}
	h := set("zStroke", 40)
	if len(h.Problems) != 1 || !h.Problems[0].Settings || h.Problems[0].Title != "The example “Put a bushing into a housing” is not for these settings" {
		t.Errorf("with a short lift: %+v", h.Problems)
	}
	if h = set("zStroke", 70); len(h.Problems) > 0 {
		t.Errorf("set back: %+v", h.Problems)
	}
	if len(s.own) > 0 {
		t.Errorf("settings still count as changed: %v", s.own)
	}
}
