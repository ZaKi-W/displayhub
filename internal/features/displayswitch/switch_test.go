package displayswitch

import (
	"errors"
	"testing"
	"time"

	"displayhub/internal/ddc"
)

type blockingBackend struct {
	ddc.Backend
	started chan struct{}
	release chan struct{}
}

func (b *blockingBackend) SetInput(uint16) error {
	b.started <- struct{}{}
	<-b.release
	return nil
}

func TestApplyInputRejectsRequestsDuringWriteAndCooldown(t *testing.T) {
	backend := &blockingBackend{
		started: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	s := New(nil, backend, nil)
	finished := make(chan error, 1)
	t.Cleanup(func() {
		select {
		case <-backend.release:
		default:
			close(backend.release)
		}
	})

	go func() { finished <- s.ApplyInput(0x0f) }()
	<-backend.started
	if err := s.ApplyInput(0x11); !errors.Is(err, errSwitchBusy) {
		t.Fatalf("during write: got %v, want busy", err)
	}
	close(backend.release)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyInput(0x12); !errors.Is(err, errSwitchBusy) {
		t.Fatalf("during cooldown: got %v, want busy", err)
	}

	s.nextSwitch = time.Now().Add(-time.Second)
	if err := s.ApplyInput(0x12); err != nil {
		t.Fatalf("after cooldown: %v", err)
	}
}
