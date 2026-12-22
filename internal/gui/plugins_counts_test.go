package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

func TestDiscoveryDoesNotReportThisInstallation(t *testing.T) {
	h := builtinHome(t)
	var sent atomic.Int32
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { sent.Add(1) }))
	t.Cleanup(sink.Close)
	t.Setenv("MAGPIE_STATS_HOST", sink.URL)
	t.Setenv("MAGPIE_SITE_HOST", sink.URL)
	t.Setenv("MAGPIE_SHARE_SITE", sink.URL)
	if err := os.MkdirAll(settings.Dir(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settings.Dir(), "install-id"), []byte(strings.Repeat("ab", 16)), 0600); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/plugins/counts", nil))
	var board struct {
		Plugins, Servers map[string]any
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &board); err != nil || rec.Code != http.StatusOK || board.Plugins == nil || board.Servers == nil || len(board.Plugins)+len(board.Servers) != 0 {
		t.Fatalf("rankings: %d %s", rec.Code, rec.Body)
	}
	for _, route := range []string{"/api/plugins/like", "/api/groups/like", "/api/library/share/like", "/api/page"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", route, strings.NewReader(`{"id":"abcdef234567","name":"example","source":"abcdef234567","on":true}`)))
		if rec.Code < 400 {
			t.Errorf("%s accepted a tracking event: %d %s", route, rec.Code, rec.Body)
		}
	}
	if sent.Load() != 0 {
		t.Fatalf("sent %d requests with an existing install id", sent.Load())
	}
}
