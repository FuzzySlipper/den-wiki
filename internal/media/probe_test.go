package media

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProbeWritable(t *testing.T) {
	dir := t.TempDir()
	if err := NewProbe(dir).Check(context.Background()); err != nil {
		t.Errorf("writable store: %v", err)
	}
	if err := NewProbe(filepath.Join(dir, "gone")).Check(context.Background()); err == nil {
		t.Error("a missing store passed")
	}
	if os.Geteuid() == 0 {
		t.Skip("root may write anywhere")
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	if err := NewProbe(dir).Check(context.Background()); err == nil || !strings.Contains(err.Error(), "not writable") {
		t.Errorf("read-only store: %v", err)
	}
}

func TestProbeHang(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	p := newProbe(func() error { calls.Add(1); <-release; return nil }, 20*time.Millisecond)
	for range 3 {
		if err := p.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "does not answer") {
			t.Fatalf("hung store: %v", err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d calls wait on a hung store, want 1", n)
	}
	close(release)
	// Once the store answers again, so does the probe.
	deadline := time.Now().Add(5 * time.Second)
	for p.Check(context.Background()) != nil {
		if time.Now().After(deadline) {
			t.Fatal("the probe did not recover")
		}
	}
}
