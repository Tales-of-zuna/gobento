package generate

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// TestInterruptReachesCommandFirst covers Ctrl-C in a terminal, which
// interrupts the go command and gobento alike: go may fail before gobento's
// context is cancelled, and that is still an interrupt, not a failed command.
func TestInterruptReachesCommandFirst(t *testing.T) {
	t.Parallel()

	log := filepath.Join(t.TempDir(), "log")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		waitForFile(t, log)
		time.Sleep(100 * time.Millisecond) // by now the fake go command has failed
		cancel()
	}()
	err := runGo(ctx, fakeGoPath, t.TempDir(), fakeEnv("FAKE_GO_GET=fail", "FAKE_GO_LOG="+log), "get")
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrGoCommand) {
		t.Errorf("runGo() error = %v, want context.Canceled", err)
	}
}
