package facade

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FuzzySlipper/den-wiki/internal/media"
)

// A missing media store is named, and the service still counts as up.
func TestHealthNamesMediaStore(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct{ name, store, want string }{
		{"writable", dir, "ok"},
		{"missing", filepath.Join(dir, "gone"), "unavailable: "},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarnessDeps(t, &countingWiki{}, "", func(d *Deps) { d.Media = &media.Store{Dir: c.store} })
			resp, err := http.Get(h.srv.URL + "/healthz")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var got struct {
				Status string            `json:"status"`
				Checks map[string]string `json:"checks"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK || got.Status != "ok" || !strings.HasPrefix(got.Checks["media"], c.want) {
				t.Errorf("healthz %d %+v", resp.StatusCode, got)
			}
		})
	}
}
