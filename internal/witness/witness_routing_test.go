package witness

import (
	"crypto/ed25519"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Test that /add-checkpoint is reachable.
// Ie, make sure litewitness isn't built using legacy semantic for ServeMux.
// That can be the case when building in GOPATH with unset/too old
// DEB_GOMINCOMPAT, whihc leads to the httpmuxgo121=0 directive not being set.
func TestAddCheckpointRouteIsReachable(t *testing.T) {
	ss := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	w, err := NewWitness(":memory:", "example.com", ss, slog.New(testLogHandler(t)))
	fatalIfErr(t, err)
	t.Cleanup(func() { w.Close() })

	req := httptest.NewRequest(http.MethodPost, "/add-checkpoint", strings.NewReader(""))
	rec := httptest.NewRecorder()
	w.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound && strings.Contains(rec.Body.String(), "404 page not found") {
		t.Fatalf("The \"POST /add-checkpoint\" pattern was not recognized as method+path.")
	}
}
