package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/dukex/hark"
)

type stopsOnStart struct{ err error }

func (s stopsOnStart) Watch(context.Context, func(hark.Event)) error { return s.err }

func (stopsOnStart) Doctor(context.Context) []hark.Check { return nil }

func runWith(t *testing.T, p hark.Provider, args ...string) (int, string, string) {
	t.Helper()
	old, oldVersion := providers, version
	t.Cleanup(func() { providers, version = old, oldVersion })
	version = "dev"
	providers = map[string]constructor{
		"slack": func(func(string) string, options) (hark.Provider, error) { return p, nil },
	}
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), append([]string{"slack"}, args...), env(nil), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestARejectedTokenStopsHark(t *testing.T) {
	cause := hark.Rejected(errors.New("search.messages: token_revoked"))
	rejected := hark.Event{Provider: "slack", Kind: "error", Text: cause.Error(), Err: cause}
	mention := hark.Event{Provider: "slack", Kind: "slack.mentioned", Text: "same poll"}
	code, stdout, stderr := runWith(t, scripted{rejected, mention, rejected})
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	wantOut := `0001-01-01T00:00:00Z slack error "search.messages: token_revoked"
0001-01-01T00:00:00Z slack slack.mentioned "same poll"
0001-01-01T00:00:00Z slack error "search.messages: token_revoked"
`
	if stdout != wantOut {
		t.Errorf("stdout:\n%s\nwant:\n%s", stdout, wantOut)
	}
	if want := "hark: slack rejected the token (search.messages: token_revoked): run `hark login slack` in your own terminal, then start hark again\n"; stderr != want {
		t.Errorf("stderr %q, want %q", stderr, want)
	}
}

func TestARejectedTokenOnStartSaysHowToFixIt(t *testing.T) {
	code, _, stderr := runWith(t, stopsOnStart{hark.Rejected(errors.New("auth.test: invalid_auth"))})
	if want := "hark: slack rejected the token (auth.test: invalid_auth): run `hark login slack` in your own terminal, then start hark again\n"; code != 1 || stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", code, stderr, want)
	}
}

func TestARateLimitOnStartSaysWhenToStartAgain(t *testing.T) {
	until := time.Date(2026, 12, 21, 10, 5, 0, 0, time.UTC)
	err := &url.Error{Op: "Get", URL: "https://slack.com/api/auth.test", Err: &hark.RateLimited{Host: "slack.com", Until: until}}
	code, _, stderr := runWith(t, stopsOnStart{err})
	if want := "hark: slack.com asked to slow down, the next request goes at 2026-12-21T10:05:00Z, start hark again after that\n"; code != 1 || stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", code, stderr, want)
	}
}

func TestARateLimitIsPrintedOnceForAllItsRequests(t *testing.T) {
	limited := func(path string) hark.Event {
		err := fmt.Errorf("poll: %w", &url.Error{Op: "Get", URL: "https://slack.com/api" + path, Err: &hark.RateLimited{Host: "slack.com", Until: time.Date(2026, 12, 21, 10, 5, 0, 0, time.UTC)}})
		return hark.Event{Provider: "slack", Kind: "error", Text: err.Error(), Err: err}
	}
	code, stdout, _ := runWith(t, scripted{limited("/search.messages?page=1"), limited("/search.messages?page=2"), limited("/auth.test")})
	want := `0001-01-01T00:00:00Z slack error "slack.com asked to slow down, the next request goes at 2026-12-21T10:05:00Z"
`
	if code != 0 || stdout != want {
		t.Errorf("exit %d, stdout:\n%s\nwant:\n%s", code, stdout, want)
	}
}

func TestRequestsGoThroughTheLimiter(t *testing.T) {
	runWith(t, scripted{})
	if _, ok := http.DefaultClient.Transport.(*hark.Limiter); !ok {
		t.Errorf("transport is %T, want *hark.Limiter", http.DefaultClient.Transport)
	}
}
