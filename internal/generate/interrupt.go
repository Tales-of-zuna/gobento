package generate

import (
	"context"
	"time"
)

// interruptGrace is how long a failed command waits for an interrupt.
const interruptGrace = 500 * time.Millisecond

// interrupted returns ctx's error after a command failed, or nil if the
// command failed by itself. Ctrl-C in a terminal interrupts the command and
// gobento at the same time, so the command may end before ctx is cancelled.
func interrupted(ctx context.Context) error {
	select {
	case <-ctx.Done():
	case <-time.After(interruptGrace):
	}
	return ctx.Err()
}
