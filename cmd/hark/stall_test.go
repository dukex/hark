package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAProviderThatStopsAnsweringBecomesAnErrorLine(t *testing.T) {
	release := make(chan struct{})
	api := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer api.Close()
	defer close(release)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	defer func(d time.Duration) { requestTimeout = d }(requestTimeout)
	requestTimeout = 100 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stdout := &linesUntil{want: 1, cancel: cancel}
	run(ctx, []string{"todoist"}, env(map[string]string{"TODOIST_API_TOKEN": "tok", "HARK_TODOIST_API": api.URL}), stdout, nil)

	if line := stdout.String(); !strings.Contains(line, " todoist error ") || !strings.Contains(line, "Client.Timeout exceeded") {
		t.Errorf("stdout %q, want an error line once the request times out", line)
	}
	if http.DefaultTransport.(*http.Transport).HTTP2 == nil || http.DefaultTransport.(*http.Transport).HTTP2.SendPingTimeout == 0 {
		t.Error("HTTP/2 connections that stop answering should be pinged and dropped")
	}
}
