package upload

import (
	"context"
	"fmt"
	"io"
	"time"
)

// Watch uploads character files when they change. It returns when ctx is cancelled.
// Download is later, because a file written while the game is open is replaced on logout.
func Watch(ctx context.Context, origin, dir, root string, every time.Duration, stdout io.Writer) error {
	if every <= 0 {
		every = 2 * time.Second
	}

	fmt.Fprintf(stdout, "Watching %s\n", root)
	announce := true

	for {
		if ctx.Err() != nil {
			fmt.Fprintln(stdout, "Stopped.")
			return nil
		}

		saves, err := CharacterFiles(root)
		if err != nil {
			return err
		}

		if err := deliver(ctx, origin, dir, saves, stdout, announce); err != nil {
			if ctx.Err() != nil {
				fmt.Fprintln(stdout, "Stopped.")
				return nil
			}

			return err
		}

		announce = false
		timer := time.NewTimer(every)
		select {
		case <-ctx.Done():
			timer.Stop()
			fmt.Fprintln(stdout, "Stopped.")
			return nil
		case <-timer.C:
		}
	}
}
