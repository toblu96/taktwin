package simapp

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
)

// A project is listed with a picture of its station. The frontend draws it, always from the same
// side and with the station at rest, so that it shows the station and not where the user's camera
// was or how far the station had run. It needs a new one only when the station is another.

// pictureLook counts the ways the frontend has drawn the pictures. Raise it when they are drawn
// in another way, and each project gets a new one the next time it is open.
const pictureLook = 1

// StationToDraw is the open project's station at rest, for the frontend to draw its picture.
type StationToDraw struct {
	// Project is the project's id, and Of sums the station. Both go back with the picture.
	Project  string          `json:"project"`
	Of       string          `json:"of"`
	Scene    model.Scene     `json:"scene"`
	Snapshot engine.Snapshot `json:"snapshot"`
}

// StationToDraw loads the open project's station as its files have it now, also while it is being
// built and the simulation still runs the one before. It gives none when the project's picture
// shows that station already, or when its file cannot be written: a new picture would then be a
// change to ask about.
func (s *Service) StationToDraw() (*StationToDraw, error) {
	s.mu.Lock()
	p := s.proj
	def, dir := p.def, p.dir()
	s.mu.Unlock()
	if dir == "" {
		return nil, errNoProject
	}
	p.doc.mu.Lock()
	readOnly := p.doc.readOnly
	p.doc.mu.Unlock()
	if readOnly {
		return nil, nil
	}
	_, e, _, err := loadBase(libraryOf(p), def.Base)
	if err != nil {
		return nil, err
	}
	defer e.Close()
	d := &StationToDraw{Project: def.ID, Scene: e.Scene(), Snapshot: e.Snapshot()}
	data, err := json.Marshal([]any{pictureLook, d.Scene, d.Snapshot.States, d.Snapshot.Workpieces})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	d.Of = hex.EncodeToString(sum[:16])
	if d.Of == def.PictureOf && exists(filepath.Join(dir, ThumbnailFile)) {
		return nil, nil
	}
	return d, nil
}

// SaveThumbnail keeps a picture of a project's station, a JPEG as a data URL, to show the project
// by. The project is the one StationToDraw gave the station of, which has to be open still, and of
// is what it said the picture is of.
func (s *Service) SaveThumbnail(project, of, dataURL string) error {
	data, ok := strings.CutPrefix(dataURL, "data:image/jpeg;base64,")
	if !ok {
		return errors.New("a thumbnail is a JPEG data URL")
	}
	img, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	if len(img) > maxThumbnailBytes {
		return errors.New("the thumbnail is too large")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.proj.dir()
	if dir == "" {
		return errNoProject
	}
	if s.proj.def.ID != project {
		return errors.New("the project was closed")
	}
	if err := os.WriteFile(filepath.Join(dir, ThumbnailFile), img, 0o644); err != nil {
		return err
	}
	s.proj.def.PictureOf = of
	return s.saveProject()
}
