package lesson

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// "Show me where" can only frame what the page still has: every place a lesson can name is known to
// the page, and one that is not in the program is marked on it.
func TestThePageHasEveryPlaceALessonShows(t *testing.T) {
	src := "../../frontend/src"
	known, err := os.ReadFile(filepath.Join(src, "components/lesson/places.ts"))
	if err != nil {
		t.Fatal(err)
	}
	var pages strings.Builder
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(p) != ".vue" {
			return err
		}
		data, err := os.ReadFile(p)
		pages.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, place := range model.LessonPlaces {
		if !regexp.MustCompile(`(?m)^  ` + place + `: `).Match(known) {
			t.Errorf("places.ts does not know %q", place)
		}
		// A tab has its value as its place (UiTabs).
		marked := strings.Contains(pages.String(), `data-place="`+place+`"`) || strings.Contains(pages.String(), `value: '`+place+`', label:`)
		if place != "variables" && place != "program" && !marked {
			t.Errorf("nothing on the page is marked as %q", place)
		}
	}
}
