package hark

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

type reply struct {
	status int
	header http.Header
}

type fakeService struct {
	replies []reply
	sent    int
	closed  int
}

func (f *fakeService) RoundTrip(*http.Request) (*http.Response, error) {
	r := reply{status: http.StatusOK}
	if f.sent < len(f.replies) {
		r = f.replies[f.sent]
	}
	f.sent++
	return &http.Response{StatusCode: r.status, Header: r.header, Body: closer{f}}, nil
}

type closer struct{ f *fakeService }

func (closer) Read([]byte) (int, error) { return 0, io.EOF }

func (c closer) Close() error {
	c.f.closed++
	return nil
}

type broken struct{}

func (broken) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func get(t *testing.T, l *Limiter, host string) error {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "https://"+host+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := l.RoundTrip(req)
	if err == nil {
		_ = res.Body.Close()
	}
	return err
}

func headers(kv ...string) http.Header {
	h := http.Header{}
	for i := 0; i < len(kv); i += 2 {
		h.Set(kv[i], kv[i+1])
	}
	return h
}

func TestLimiterWaitsAsTheServiceSays(t *testing.T) {
	for _, c := range []struct {
		name string
		r    reply
		wait time.Duration
	}{
		{"429 with Retry-After in seconds", reply{http.StatusTooManyRequests, headers("Retry-After", "120")}, 2 * time.Minute},
		{"429 with Retry-After as a date", reply{http.StatusTooManyRequests, headers("Retry-After", start.Add(5*time.Minute).Format(http.TimeFormat))}, 5 * time.Minute},
		{"429 with a reset in Unix seconds", reply{http.StatusTooManyRequests, headers("X-RateLimit-Remaining", "0", "X-RateLimit-Reset", strconv.FormatInt(start.Add(10*time.Minute).Unix(), 10))}, 10 * time.Minute},
		{"429 with a reset in Unix milliseconds", reply{http.StatusTooManyRequests, headers("X-RateLimit-Requests-Remaining", "0", "X-RateLimit-Requests-Reset", strconv.FormatInt(start.Add(3*time.Minute).UnixMilli(), 10))}, 3 * time.Minute},
		{"429 with a reset in seconds from now", reply{http.StatusTooManyRequests, headers("X-RateLimit-Remaining", "0", "X-RateLimit-Reset", "45")}, 45 * time.Second},
		{"429 without a wait", reply{http.StatusTooManyRequests, nil}, time.Minute},
		{"403 with no requests left", reply{http.StatusForbidden, headers("X-RateLimit-Remaining", "0", "X-RateLimit-Reset", strconv.FormatInt(start.Add(time.Hour).Unix(), 10))}, time.Hour},
		{"403 with Retry-After", reply{http.StatusForbidden, headers("Retry-After", "60")}, time.Minute},
		{"503 with Retry-After", reply{http.StatusServiceUnavailable, headers("Retry-After", "30")}, 30 * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := start
			f := &fakeService{replies: []reply{c.r}}
			l := &Limiter{Next: f, Now: func() time.Time { return now }}
			want := &RateLimited{Host: "api.example.com", Until: start.Add(c.wait)}
			var limited *RateLimited
			if err := get(t, l, "api.example.com"); !errors.As(err, &limited) || *limited != *want {
				t.Fatalf("first request: got %v, want %v", err, want)
			}
			if f.closed != 1 {
				t.Errorf("closed %d bodies, want 1", f.closed)
			}
			now = start.Add(c.wait - time.Second)
			if err := get(t, l, "api.example.com"); !errors.As(err, &limited) || *limited != *want {
				t.Fatalf("during the wait: got %v, want %v", err, want)
			}
			if err := get(t, l, "other.example.com"); err != nil {
				t.Fatalf("another host: %v", err)
			}
			if f.sent != 2 {
				t.Errorf("sent %d requests, want 2", f.sent)
			}
			now = start.Add(c.wait)
			if err := get(t, l, "api.example.com"); err != nil {
				t.Fatalf("after the wait: %v", err)
			}
		})
	}
}

func TestLimiterDoublesTheWaitWhenTheServiceDoesNotSay(t *testing.T) {
	now := start
	limit := reply{status: http.StatusTooManyRequests}
	f := &fakeService{replies: []reply{limit, limit, limit, limit, limit, limit, {status: http.StatusOK}, limit}}
	l := &Limiter{Next: f, Now: func() time.Time { return now }}
	for _, wait := range []time.Duration{1, 2, 4, 8, 16, 16, 0, 1} {
		err := get(t, l, "api.example.com")
		var limited *RateLimited
		switch {
		case wait == 0 && err != nil:
			t.Fatalf("got %v, want a response", err)
		case wait != 0 && (!errors.As(err, &limited) || limited.Until != now.Add(wait*time.Minute)):
			t.Fatalf("got %v, want a wait of %d minutes", err, wait)
		}
		now = now.Add(wait * time.Minute)
	}
}

func TestLimiterWaitsForTheResetWhenNoRequestsAreLeft(t *testing.T) {
	now := start
	f := &fakeService{replies: []reply{{http.StatusOK, headers("X-RateLimit-Remaining", "0", "X-RateLimit-Reset", "90")}}}
	l := &Limiter{Next: f, Now: func() time.Time { return now }}
	if err := get(t, l, "api.example.com"); err != nil {
		t.Fatalf("the last allowed request: %v", err)
	}
	var limited *RateLimited
	if err := get(t, l, "api.example.com"); !errors.As(err, &limited) || limited.Until != start.Add(90*time.Second) {
		t.Fatalf("got %v, want a wait until the reset", err)
	}
	now = start.Add(90 * time.Second)
	if err := get(t, l, "api.example.com"); err != nil {
		t.Fatalf("after the reset: %v", err)
	}
}

func TestLimiterPassesOtherResponsesAndErrors(t *testing.T) {
	f := &fakeService{replies: []reply{
		{http.StatusForbidden, nil},
		{http.StatusServiceUnavailable, nil},
		{http.StatusOK, headers("X-RateLimit-Remaining", "0", "X-RateLimit-Reset", "soon")},
		{http.StatusOK, headers("X-RateLimit-Remaining", "4", "X-RateLimit-Reset", "90")},
		{http.StatusTooManyRequests, headers("Retry-After", "later")},
	}}
	l := &Limiter{Next: f, Now: func() time.Time { return start }}
	for i := range 4 {
		if err := get(t, l, "api.example.com"); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	var limited *RateLimited
	if err := get(t, l, "api.example.com"); !errors.As(err, &limited) || limited.Until != start.Add(time.Minute) {
		t.Fatalf("an unreadable Retry-After: got %v, want a minute", err)
	}
	if err := get(t, &Limiter{Next: broken{}, Now: time.Now}, "api.example.com"); err == nil || err.Error() != "connection refused" {
		t.Fatalf("got %v, want the transport error", err)
	}
}

func TestRateLimitedSaysWhenTheNextRequestGoes(t *testing.T) {
	err := &RateLimited{Host: "api.github.com", Until: start.In(time.FixedZone("BRT", -3*3600))}
	if got := err.Error(); got != "api.github.com asked to slow down, the next request goes at 2026-12-21T10:00:00Z" {
		t.Errorf("got %q", got)
	}
}

func TestRejectedTokens(t *testing.T) {
	cause := errors.New("GET /user: 401 Unauthorized")
	for _, c := range []struct {
		err      error
		rejected bool
	}{
		{Rejected(cause), true},
		{StatusError(http.StatusUnauthorized, cause), true},
		{fmt.Errorf("poll: %w", StatusError(http.StatusUnauthorized, cause)), true},
		{StatusError(http.StatusForbidden, cause), false},
		{cause, false},
	} {
		if got := errors.Is(c.err, ErrTokenRejected); got != c.rejected {
			t.Errorf("%v: rejected %v, want %v", c.err, got, c.rejected)
		}
		if c.err.Error() != cause.Error() && !strings.HasSuffix(c.err.Error(), cause.Error()) {
			t.Errorf("message changed to %q", c.err)
		}
		if c.rejected && !errors.Is(c.err, cause) {
			t.Errorf("%v no longer wraps its cause", c.err)
		}
	}
}
