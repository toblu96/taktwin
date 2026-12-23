package simapp

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"

	"github.com/toblu96/taktwin/internal/version"
)

// releases is the repository whose GitHub releases the app updates itself from.
const releases = "toblu96/taktwin"

// UpdateEvent carries the UpdateStatus to the page whenever it changes: after a check, also the one
// at the start, and once an update is installed, cancelled or has failed.
const UpdateEvent = "update:status"

// UpdateService keeps the app up to date from its GitHub releases, with Wails' updater: it
// checks for a newer release, downloads the file for this platform, verifies it against the
// release's SHA256SUMS, and swaps it in on a restart. Only a release build replaces itself;
// one run from the sources only checks.
type UpdateService struct {
	mu      sync.Mutex
	ctx     context.Context
	ready   bool
	latest  *UpdateRelease
	checked time.Time
	problem string
	// cancel stops the installation that is under way, and done is closed once it has ended.
	cancel context.CancelFunc
	done   chan struct{}
	// restarting is set once the update is being put in place, which needs its files.
	restarting bool
}

// UpdateStatus is what Settings shows about updates.
type UpdateStatus struct {
	// Version is the running app's version.
	Version string `json:"version"`
	// Installable says whether the app can replace itself: only a release build can.
	Installable bool `json:"installable"`
	// AutoCheck says whether the app looks for an update when it starts.
	AutoCheck bool `json:"autoCheck"`
	// State is the updater's: idle, checking, up-to-date, available, downloading, verifying,
	// installing, ready or error.
	State string `json:"state"`
	// Latest is the newer release, once a check found one.
	Latest *UpdateRelease `json:"latest,omitempty"`
	// Checked is when a check last went through since the app started, as RFC 3339.
	Checked string `json:"checked,omitempty"`
	// Ready says that the update is downloaded and verified, and takes effect on a restart.
	Ready bool `json:"ready"`
	// Problem is what went wrong last.
	Problem string `json:"problem,omitempty"`
}

// UpdateRelease is a newer release than the running one.
type UpdateRelease struct {
	Version string `json:"version"`
	// Notes say what is new, in Markdown.
	Notes string `json:"notes"`
	// Size is how much there is to download, in bytes, or 0 if the release does not say.
	Size int64 `json:"size"`
}

// NewUpdateService gives the update service.
func NewUpdateService() *UpdateService { return &UpdateService{} }

// ServiceStartup sets Wails' updater up, and looks for an update a little after the start
// when the settings say so.
func (s *UpdateService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	s.ctx = ctx
	app := application.Get()
	if app == nil || app.Updater == nil {
		return nil
	}
	provider, err := github.New(github.Config{Repository: releases, ChecksumAsset: "SHA256SUMS", AssetMatcher: matchAsset, HTTPClient: updateClient()})
	if err != nil {
		return err
	}
	// The app shows the update in its own Settings, not in a window of the updater's.
	if err := app.Updater.Init(updater.Config{CurrentVersion: version.Version, Providers: []updater.Provider{provider}, Window: updater.WindowNone}); err != nil {
		return err
	}
	if autoCheck() {
		go func() {
			select {
			case <-time.After(5 * time.Second):
				_, _ = s.Check()
			case <-ctx.Done():
			}
		}()
	}
	return nil
}

// Status gives what Settings shows about updates.
func (s *UpdateService) Status() UpdateStatus {
	st := UpdateStatus{Version: version.Version, Installable: releaseBuild, AutoCheck: autoCheck(), State: string(updater.StateUnconfigured)}
	if app := application.Get(); app != nil && app.Updater != nil {
		st.State = string(app.Updater.State())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st.Latest, st.Ready, st.Problem = s.latest, s.ready, s.problem
	if !s.checked.IsZero() {
		st.Checked = s.checked.Format(time.RFC3339)
	}
	return st
}

// Check looks for a newer release.
func (s *UpdateService) Check() (UpdateStatus, error) {
	u, err := s.updater()
	if err != nil {
		return s.Status(), err
	}
	rel, err := u.Check(s.context())
	s.mu.Lock()
	s.problem = ""
	if err != nil {
		s.problem = "The check for updates failed: " + err.Error()
	}
	if rel != nil {
		s.latest = &UpdateRelease{Version: rel.Version, Notes: whatsNew(rel.Notes), Size: rel.Artifact.Size}
	} else if err == nil {
		s.latest = nil
	}
	if err == nil {
		s.checked = time.Now()
	}
	s.mu.Unlock()
	return s.changed(), err
}

// Install downloads the newer release that Check found and verifies it, ready to take
// effect on Restart. How far it is comes as Wails' updater events. Cancelled, it is no error: the
// update is there to install as before. One that is ready is not downloaded again.
func (s *UpdateService) Install() (UpdateStatus, error) {
	if !releaseBuild {
		return s.Status(), errors.New("only an installed release of Taktwin updates itself; this one runs from the sources")
	}
	u, err := s.updater()
	if err != nil {
		return s.Status(), err
	}
	ctx, cancel := context.WithCancel(s.context())
	defer cancel()
	s.mu.Lock()
	if s.ready {
		s.mu.Unlock()
		return s.Status(), nil
	}
	if s.cancel != nil {
		s.mu.Unlock()
		return s.Status(), errors.New("the update is being installed already")
	}
	done := make(chan struct{})
	defer close(done)
	s.cancel, s.done, s.problem = cancel, done, ""
	s.mu.Unlock()
	err = u.DownloadAndInstall(ctx)
	cancelled := err != nil && ctx.Err() != nil
	if cancelled {
		err = nil
	}
	s.mu.Lock()
	s.cancel = nil
	s.ready = err == nil && !cancelled
	if err != nil {
		s.problem = "The update could not be installed: " + err.Error()
	}
	s.mu.Unlock()
	return s.changed(), err
}

// CancelInstall stops the download of an update. What was downloaded is thrown away.
func (s *UpdateService) CancelInstall() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

// changed tells the page how things stand, and gives it.
func (s *UpdateService) changed() UpdateStatus {
	st := s.Status()
	if app := application.Get(); app != nil {
		app.Event.Emit(UpdateEvent, st)
	}
	return st
}

// Restart quits the app, swaps the update in and starts it again. Only this puts an update in
// place: an app that is closed otherwise starts as the version it was.
func (s *UpdateService) Restart() error {
	u, err := s.updater()
	if err != nil {
		return err
	}
	s.setRestarting(true)
	if err := u.Restart(s.context()); err != nil {
		s.setRestarting(false)
		return err
	}
	return nil
}

func (s *UpdateService) setRestarting(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restarting = on
}

// ServiceShutdown throws a downloaded update away that is not being put in place: its folder lies
// beside the app, and the next start would not know of it.
func (s *UpdateService) ServiceShutdown() error {
	s.mu.Lock()
	cancel, done := s.cancel, s.done
	s.mu.Unlock()
	if cancel != nil {
		// The updater removes what it has downloaded so far.
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if u, err := s.updater(); err == nil && s.ready && !s.restarting {
		return removeStaged(u.DownloadedPath())
	}
	return nil
}

// removeStaged removes the updater's folder that a downloaded update is in, and nothing if the
// path is in none.
func removeStaged(path string) error {
	for dir := path; dir != "" && filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		if strings.HasPrefix(filepath.Base(dir), "wails-update-") {
			return os.RemoveAll(dir)
		}
	}
	return nil
}

// SetAutoCheck says whether the app looks for an update when it starts.
func (s *UpdateService) SetAutoCheck(on bool) error {
	set := readSettings()
	set.CheckUpdates = &on
	return writeSettings(set)
}

func (s *UpdateService) updater() (*updater.Updater, error) {
	app := application.Get()
	if app == nil || app.Updater == nil {
		return nil, errors.New("the updater is not running")
	}
	return app.Updater, nil
}

func (s *UpdateService) context() context.Context {
	if s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

// autoCheck is the setting for checking at the start, on unless switched off.
func autoCheck() bool {
	set := readSettings()
	return set.CheckUpdates == nil || *set.CheckUpdates
}

// updateClient fetches releases. A server has to answer within half a minute, but the download may
// take as long as it needs, which the updater's own client would cut off after 30 seconds: too
// little for a slow network. A download that hangs can be cancelled.
func updateClient() *http.Client {
	const wait = 30 * time.Second
	return &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: wait, KeepAlive: wait}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   wait,
		ResponseHeaderTimeout: wait,
	}}
}

var (
	notesLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	notesPull = regexp.MustCompile(` \(#\d+\)`)
)

// whatsNew gives the part of a release's notes that says what is new, for the app to show: the
// highlights, or the changelog of a release without any. How to install it, pictures, links and
// the numbers of pull requests are for the release's page.
func whatsNew(notes string) string {
	var highlights, changelog []string
	part := &highlights
	for _, line := range strings.Split(strings.ReplaceAll(notes, "\r\n", "\n"), "\n") {
		if title, ok := strings.CutPrefix(line, "## "); ok {
			switch {
			case strings.HasSuffix(title, "Changelog"):
				part = &changelog
			case strings.HasSuffix(title, "Installing"):
				part = nil
			default:
				part = &highlights
			}
			// The dialog has a title of its own.
			continue
		}
		text := strings.TrimSpace(line)
		if part == nil || strings.HasPrefix(text, "![") || strings.HasPrefix(text, "[compare changes]") {
			continue
		}
		line = notesLink.ReplaceAllString(line, "$1")
		*part = append(*part, notesPull.ReplaceAllString(line, ""))
	}
	if text := strings.TrimSpace(strings.Join(highlights, "\n")); text != "" {
		return text
	}
	return strings.TrimSpace(strings.Join(changelog, "\n"))
}

// matchAsset picks the file of a release that replaces the running app: the zipped app for
// macOS (one for both architectures), the portable exe for 64-bit Windows. The disk image and
// the installer are for people, not for the updater. The names are the release workflow's.
func matchAsset(req updater.CheckRequest, assets []github.ReleaseAsset) int {
	for i, a := range assets {
		name := strings.ToLower(a.Name)
		switch req.Platform {
		case "darwin":
			if strings.Contains(name, "-macos-") && strings.HasSuffix(name, ".zip") {
				return i
			}
		case "windows":
			if req.Arch == "amd64" && strings.Contains(name, "-windows-x64") && strings.HasSuffix(name, ".exe") &&
				!strings.Contains(name, "setup") && !strings.Contains(name, "installer") {
				return i
			}
		}
	}
	return -1
}
