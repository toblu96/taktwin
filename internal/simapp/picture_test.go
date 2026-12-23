package simapp

import "testing"

// A project asks for a new picture only when its station is another than the picture shows: not
// again once it is drawn, not because the station ran, but after a change in the builder, while the
// simulation still runs the station as it was.
func TestAProjectGetsANewPictureWhenItsStationChanges(t *testing.T) {
	const jpeg = "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQ=="
	s, _ := newService(t)
	first, err := s.StationToDraw()
	if err != nil || first == nil {
		t.Fatalf("a new project has no picture yet: %v %v", first, err)
	}
	if again, err := s.StationToDraw(); err != nil || again == nil || again.Of != first.Of {
		t.Fatalf("the same station twice is not the same: %v %v", again, err)
	}
	if err := s.SaveThumbnail(first.Project, first.Of, jpeg); err != nil {
		t.Fatal(err)
	}
	if d, err := s.StationToDraw(); err != nil || d != nil {
		t.Errorf("drawn again for nothing: %v", err)
	}
	file := s.Project().Path
	s.CloseProject()
	if _, err := s.OpenProjectFile(file, OpenOptions{}); err != nil {
		t.Fatal(err)
	}
	if d, err := s.StationToDraw(); err != nil || d != nil {
		t.Errorf("drawn again after opening it: %v", err)
	}
	b := NewBuilderService(s)
	t.Cleanup(b.Close)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remove("cartons"); err != nil {
		t.Fatal(err)
	}
	d, err := s.StationToDraw()
	if err != nil || d == nil || d.Of == first.Of {
		t.Errorf("not drawn again after a change: %v", err)
	}
}
