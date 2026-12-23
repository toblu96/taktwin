package simapp

import (
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// quietHost is an app for the updater that shows nothing.
type quietHost struct{}

func (quietHost) Emit(string, ...any) bool                              { return true }
func (quietHost) OnEvent(string, func(any)) func()                      { return func() {} }
func (quietHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (quietHost) Quit()                                                 {}

// A release with an update file is found and downloaded without a single request to GitHub's API.
// Without the file, or when it cannot be read, the API is asked as before, also by a repository
// that has none yet. A file that says there is nothing newer is enough.
func TestTheUpdateFileComesBeforeTheAPI(t *testing.T) {
	const app = "the new app"
	sum := sha512.Sum512([]byte(app))
	manifest := func(version string) string {
		return fmt.Sprintf(`{"schemaVersion":1,"version":%q,"notes":"New","artifacts":[{"url":"app.exe","platform":"windows","arch":"amd64","size":%d,"digestAlgo":"sha512","digest":%q}]}`,
			version, len(app), base64.StdEncoding.EncodeToString(sum[:]))
	}
	for name, c := range map[string]struct {
		status         int
		file           string
		version, asked string
	}{
		"a newer release":         {200, manifest("0.8.0"), "0.8.0", "endpoint"},
		"nothing newer":           {200, manifest("0.7.0"), "", ""},
		"no file":                 {404, "Not Found", "0.9.0", "github"},
		"a server in trouble":     {500, "", "0.9.0", "github"},
		"not an update file":      {200, "<html>Sign in to the network</html>", "0.9.0", "github"},
		"nothing for this system": {200, `{"schemaVersion":1,"version":"0.8.0","artifacts":[]}`, "0.9.0", "github"},
	} {
		t.Run(name, func(t *testing.T) {
			api := 0
			mux := http.NewServeMux()
			mux.HandleFunc("/files/update.json", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				fmt.Fprint(w, c.file)
			})
			mux.HandleFunc("/files/app.exe", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, app) })
			mux.HandleFunc("/repos/"+releases+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
				api++
				fmt.Fprint(w, `{"tag_name":"v0.9.0","assets":[{"name":"Taktwin-0.9.0-windows-x64.exe","url":"unused"}]}`)
			})
			web := httptest.NewServer(mux)
			defer web.Close()
			sources, err := updateSources(web.URL+"/files/", web.URL, newReleaseServer())
			if err != nil {
				t.Fatal(err)
			}
			u := updater.New(quietHost{})
			if err := u.Init(updater.Config{CurrentVersion: "0.7.0", Platform: "windows", Arch: "amd64", Providers: sources, Window: updater.WindowNone}); err != nil {
				t.Fatal(err)
			}
			rel, err := u.Check(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if c.version == "" {
				if rel != nil || api != 0 {
					t.Fatalf("found %v, with %d requests to the API", rel, api)
				}
				return
			}
			if rel == nil || rel.Version != c.version || rel.Provider != c.asked || (api == 0) != (c.asked == "endpoint") {
				t.Fatalf("found %+v, with %d requests to the API", rel, api)
			}
			if c.asked == "endpoint" {
				var got strings.Builder
				if err := sources[0].Download(t.Context(), rel, &got, nil); err != nil || got.String() != app {
					t.Errorf("downloaded %q, %v", got.String(), err)
				}
				if rel.Verification == nil || string(rel.Verification.Digest) != string(sum[:]) {
					t.Error("the download is not checked against the file's checksum")
				}
			}
		})
	}
}

// When GitHub's API has had too many requests, the app knows when it answers again. Another
// refusal is not taken for that.
func TestARefusedCheckSaysWhenToTryAgain(t *testing.T) {
	reset := time.Now().Add(20 * time.Minute).Truncate(time.Second)
	left := "0"
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", left)
		w.Header().Set("X-RateLimit-Reset", fmt.Sprint(reset.Unix()))
		w.WriteHeader(http.StatusForbidden)
	}))
	defer web.Close()
	for _, c := range []struct {
		left string
		want time.Time
	}{{"0", reset}, {"12", time.Time{}}} {
		left = c.left
		server := newReleaseServer()
		resp, err := (&http.Client{Transport: server}).Get(web.URL)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if got := server.refusedUntil(); !got.Equal(c.want) {
			t.Errorf("with %s requests left: %v, want %v", c.left, got, c.want)
		}
	}
}

// A slow network may take longer than the updater's own client allows for a whole download, so
// the app's has a limit only for the server's answer.
func TestADownloadMayTakeItsTime(t *testing.T) {
	server := newReleaseServer()
	if tr, ok := server.RoundTripper.(*http.Transport); !ok || tr.ResponseHeaderTimeout == 0 {
		t.Error("a server that never answers is waited for without a limit")
	}
}
