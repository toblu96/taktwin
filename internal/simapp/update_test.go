package simapp

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// The updater takes the zipped app on macOS and the portable exe on Windows, from the files
// the release workflow publishes, never the disk image, the installer or the checksums.
func TestTheUpdaterPicksTheRightFile(t *testing.T) {
	var assets []github.ReleaseAsset
	for _, name := range []string{"SHA256SUMS", "Taktwin-0.2.0-macos-universal.dmg", "Taktwin-0.2.0-macos-universal.zip",
		"Taktwin-0.2.0-windows-x64-setup.exe", "Taktwin-0.2.0-windows-x64.exe"} {
		assets = append(assets, github.ReleaseAsset{Name: name})
	}
	for _, c := range []struct {
		platform, arch, want string
	}{
		{"darwin", "arm64", "Taktwin-0.2.0-macos-universal.zip"},
		{"darwin", "amd64", "Taktwin-0.2.0-macos-universal.zip"},
		{"windows", "amd64", "Taktwin-0.2.0-windows-x64.exe"},
		{"windows", "arm64", ""},
		{"linux", "amd64", ""},
	} {
		got := ""
		if i := matchAsset(updater.CheckRequest{Platform: c.platform, Arch: c.arch}, assets); i >= 0 {
			got = assets[i].Name
		}
		if got != c.want {
			t.Errorf("%s/%s: %q, want %q", c.platform, c.arch, got, c.want)
		}
	}
}

// The app shows what is new in a release: its highlights without pictures and links, or, for a
// release without highlights, the changelog. How to install it is not repeated in either.
func TestTheNotesSayWhatIsNew(t *testing.T) {
	const rest = "## 👉 Changelog\n\n[compare changes](https://example.com/a...b)\n\n### 🩹 Fixes\n\n- **ui:** A fix (#12)\n\n## 📦 Installing\n\nRun the installer.\n"
	if got, want := whatsNew("## 👀 Highlights\r\n\r\n### Exercises\n\nSee [the guide](https://example.com).\n\n![A picture](https://example.com/a.png)\n\n"+rest), "### Exercises\n\nSee the guide."; got != want {
		t.Errorf("with highlights: %q, want %q", got, want)
	}
	if got, want := whatsNew(rest), "### 🩹 Fixes\n\n- **ui:** A fix"; got != want {
		t.Errorf("without highlights: %q, want %q", got, want)
	}
	if got := whatsNew(""); got != "" {
		t.Errorf("without notes: %q", got)
	}
}

// A slow network may take longer than the updater's own client allows for a whole download, so
// the app's has a limit only for the server's answer.
func TestADownloadMayTakeItsTime(t *testing.T) {
	c := updateClient()
	if c.Timeout != 0 {
		t.Errorf("a download is cut off after %v", c.Timeout)
	}
	if tr, ok := c.Transport.(*http.Transport); !ok || tr.ResponseHeaderTimeout == 0 {
		t.Error("a server that never answers is waited for without a limit")
	}
}

// An update that is not put in place is thrown away with the folder the updater made for it, and
// nothing beside that folder.
func TestAnUnusedUpdateIsThrownAway(t *testing.T) {
	apps := t.TempDir()
	app := filepath.Join(apps, "Taktwin")
	staged := filepath.Join(apps, "wails-update-123", "unpacked", "Taktwin")
	for _, dir := range []string{app, staged} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"", app, staged} {
		if err := removeStaged(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(app); err != nil {
		t.Errorf("the app is gone: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(filepath.Dir(staged))); !os.IsNotExist(err) {
		t.Errorf("the updater's folder is still there: %v", err)
	}
}
