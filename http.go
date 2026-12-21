package hark

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// ErrTokenRejected matches an error from a service that refused the token hark sent.
var ErrTokenRejected = errors.New("token rejected")

type rejected struct{ error }

func (r rejected) Is(target error) bool { return target == ErrTokenRejected }

func (r rejected) Unwrap() error { return r.error }

// Rejected marks err as a service refusing the token, keeping its message.
func Rejected(err error) error {
	return rejected{err}
}

// StatusError is err, marked as a refused token when status is 401 Unauthorized.
func StatusError(status int, err error) error {
	if status == http.StatusUnauthorized {
		return Rejected(err)
	}
	return err
}

// RateLimited is the error of a request hark held back, or that the service
// answered with a rate limit, until Until.
type RateLimited struct {
	Host  string
	Until time.Time
}

func (e *RateLimited) Error() string {
	return fmt.Sprintf("%s asked to slow down, the next request goes at %s", e.Host, e.Until.UTC().Format(time.RFC3339))
}

const maxBackoff = 16 * time.Minute

// Limiter is an http.RoundTripper that follows the rate limits a service
// announces. After a 429, a 503 with Retry-After, or a 403 with Retry-After
// or no requests remaining, it fails requests to that host with
// *RateLimited until the service says to try again, without sending them.
// When a successful response says no requests remain, it waits for the
// window to reset before the next one.
//
// The wait comes from Retry-After, in seconds or as a date. Without it, it
// comes from the remaining and reset headers: X-RateLimit-Remaining and
// X-RateLimit-Reset (GitHub, Datadog) or X-RateLimit-Requests-Remaining and
// X-RateLimit-Requests-Reset (Linear), where the reset is a Unix time in
// milliseconds or seconds, or a number of seconds from now. Without either,
// it waits a minute, doubling on each limit in a row up to 16 minutes.
type Limiter struct {
	Next http.RoundTripper
	Now  func() time.Time

	mu      sync.Mutex
	until   map[string]time.Time
	strikes map[string]int
}

func (l *Limiter) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Host
	l.mu.Lock()
	until := l.until[host]
	l.mu.Unlock()
	if l.Now().Before(until) {
		return nil, &RateLimited{Host: host, Until: until}
	}
	res, err := l.Next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	now := l.Now()
	wait, told := retryAfter(res.Header, now)
	exhausted, reset := remaining(res.Header, now)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.until == nil {
		l.until, l.strikes = map[string]time.Time{}, map[string]int{}
	}
	if !refused(res.StatusCode, told, exhausted) {
		delete(l.strikes, host)
		if exhausted {
			l.until[host] = now.Add(reset)
		}
		return res, nil
	}
	_ = res.Body.Close()
	switch {
	case told:
	case exhausted:
		wait = reset
	case l.strikes[host] < 4:
		wait = time.Minute << l.strikes[host]
	default:
		wait = maxBackoff
	}
	l.strikes[host]++
	l.until[host] = now.Add(wait)
	return nil, &RateLimited{Host: host, Until: l.until[host]}
}

func refused(status int, told, exhausted bool) bool {
	switch status {
	case http.StatusTooManyRequests:
		return true
	case http.StatusServiceUnavailable:
		return told
	case http.StatusForbidden:
		return told || exhausted
	}
	return false
}

func retryAfter(h http.Header, now time.Time) (time.Duration, bool) {
	v := h.Get("Retry-After")
	if s, err := strconv.ParseFloat(v, 64); err == nil {
		return time.Duration(s * float64(time.Second)), true
	}
	if t, err := http.ParseTime(v); err == nil {
		return t.Sub(now), true
	}
	return 0, false
}

func remaining(h http.Header, now time.Time) (bool, time.Duration) {
	for _, prefix := range []string{"X-RateLimit-", "X-RateLimit-Requests-"} {
		if h.Get(prefix+"Remaining") != "0" {
			continue
		}
		reset, err := strconv.ParseInt(h.Get(prefix+"Reset"), 10, 64)
		if err != nil {
			continue
		}
		switch {
		case reset > 1e12:
			return true, time.UnixMilli(reset).Sub(now)
		case reset > 1e9:
			return true, time.Unix(reset, 0).Sub(now)
		}
		return true, time.Duration(reset) * time.Second
	}
	return false, 0
}
