package simapp

import (
	"errors"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// releases is the repository whose GitHub releases the app updates itself from.
const releases = "toblu96/taktwin"

// updateFile is the file of a release that describes it to the app, in Wails' update manifest
// format. scripts/update-file.sh writes it for the release workflow.
const updateFile = "update.json"

// The two ways to the newest release: its plain files, and GitHub's API.
const (
	releaseFiles = "https://github.com/" + releases + "/releases/latest/download/"
	releaseAPI   = "https://api.github.com"
)

// updateSources are where the app looks for a newer release, in this order. The first is the
// release's own update file, a plain download. The second is GitHub's API, which answers only 60
// requests an hour for everyone behind one internet connection, too few for a class. The updater
// asks it only when the first fails: a release without the file, or one that cannot be read.
func updateSources(files, api string, server *releaseServer) ([]updater.Provider, error) {
	client := &http.Client{Transport: server}
	file, err := endpoint.New(endpoint.Config{URL: files + updateFile, HTTPClient: client})
	if err != nil {
		return nil, err
	}
	hub, err := github.New(github.Config{Repository: releases, BaseURL: api, ChecksumAsset: "SHA256SUMS", AssetMatcher: matchAsset, HTTPClient: client})
	if err != nil {
		return nil, err
	}
	return []updater.Provider{file, hub}, nil
}

// releaseServer is the connection to GitHub, which notes two of its answers that the updater does
// not tell apart from others.
type releaseServer struct {
	http.RoundTripper
	mu      sync.Mutex
	refused time.Time
}

// newReleaseServer gives the connection. A server has to answer within half a minute, but the
// download may take as long as it needs, which the updater's own client would cut off after 30
// seconds: too little for a slow network. A download that hangs can be cancelled.
func newReleaseServer() *releaseServer {
	const wait = 30 * time.Second
	return &releaseServer{RoundTripper: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: wait, KeepAlive: wait}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   wait,
		ResponseHeaderTimeout: wait,
	}}
}

// RoundTrip makes a missing update file an error, as the updater would take it for "up to date"
// and not ask the next source. It also notes until when GitHub's API refuses to answer.
func (r *releaseServer) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.RoundTripper.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusNotFound:
		if path.Base(req.URL.Path) == updateFile {
			_ = resp.Body.Close()
			return nil, errors.New("the release has no " + updateFile)
		}
	case http.StatusForbidden, http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") != "0" {
			break
		}
		if at, err := strconv.ParseInt(strings.TrimSpace(resp.Header.Get("X-RateLimit-Reset")), 10, 64); err == nil {
			r.mu.Lock()
			r.refused = time.Unix(at, 0)
			r.mu.Unlock()
		}
	}
	return resp, nil
}

// refusedUntil is when GitHub's API answers again, or the zero time when it does not refuse to.
func (r *releaseServer) refusedUntil() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Now().After(r.refused) {
		return time.Time{}
	}
	return r.refused
}
