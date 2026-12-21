package linear

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/dukex/hark"
)

func TestARefusedTokenIsRejected(t *testing.T) {
	for _, c := range []struct {
		name   string
		status int
		body   string
		reject bool
	}{
		{"401 with errors", http.StatusUnauthorized, `{"errors":[{"message":"Authentication required, not authenticated"}]}`, true},
		{"401", http.StatusUnauthorized, ``, true},
		{"400 with errors", http.StatusBadRequest, `{"errors":[{"message":"bad query"}]}`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			}))
			defer s.Close()
			err := New(s.URL, "bad", filepath.Join(t.TempDir(), "linear.json")).Doctor(context.Background())[0].Err
			if err == nil || errors.Is(err, hark.ErrTokenRejected) != c.reject {
				t.Errorf("got %v, rejected should be %v", err, c.reject)
			}
		})
	}
}
