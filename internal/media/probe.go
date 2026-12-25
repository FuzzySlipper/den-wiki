package media

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// probeWait bounds one health check of the store.
const probeWait = 2 * time.Second

// Probe checks that a store can be written to. The store is an NFS hard
// mount, so while the NAS is down a file call does not return. A Probe keeps
// at most one such call waiting, however often it is asked.
type Probe struct {
	check func() error
	wait  time.Duration
	slot  chan struct{}
}

// NewProbe returns a Probe of the store at dir. With the NAS not mounted,
// dir is a folder of the host's root that the service may not write to.
func NewProbe(dir string) *Probe {
	return newProbe(func() error {
		if err := writable(dir); err != nil {
			return fmt.Errorf("%s is not writable: %w", dir, err)
		}
		return nil
	}, probeWait)
}

func newProbe(check func() error, wait time.Duration) *Probe {
	return &Probe{check: check, wait: wait, slot: make(chan struct{}, 1)}
}

// Check returns nil when the store can be written to, and an error within
// the probe's wait when it cannot or does not answer.
func (p *Probe) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, p.wait)
	defer cancel()
	silent := errors.New("the media store does not answer")
	select {
	case p.slot <- struct{}{}:
	case <-ctx.Done():
		return silent
	}
	done := make(chan error, 1)
	go func() {
		defer func() { <-p.slot }()
		done <- p.check()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return silent
	}
}
