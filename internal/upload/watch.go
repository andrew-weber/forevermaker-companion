package upload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"forevermaker.local/companion/internal/auth"
)

// Watch uploads character files when they change. It returns when ctx is cancelled.
// Accepted quests are checked at the start, on the same interval as the file check, and when R is read from stdin.
// A failed upload is reported and does not stop those checks. A value on sync uploads and checks accepted quests immediately. A nil sync is ignored.
func Watch(ctx context.Context, origin, dir, root string, every time.Duration, stdin io.Reader, stdout io.Writer, sync <-chan struct{}) error {
	if every <= 0 {
		every = 2 * time.Second
	}

	fmt.Fprintf(stdout, "Watching %s\n", root)
	if stdin != nil {
		fmt.Fprintln(stdout, "Press R to check for accepted quests. Stop with Ctrl+C.")
	}

	keys := make(chan struct{}, 1)
	if stdin != nil {
		go readKeys(stdin, keys)
	}

	announce := true
	if stop, err := noteAccepted(ctx, origin, dir, root, stdout, true); stop || err != nil {
		return err
	}

	if stop, err := uploadOnce(ctx, origin, dir, root, stdout, &announce); stop || err != nil {
		if stop {
			return err
		}

		fmt.Fprintln(stdout, err.Error())
	}

	fileTimer := time.NewTimer(every)
	questTimer := time.NewTimer(every)
	defer fileTimer.Stop()
	defer questTimer.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Fprintln(stdout, "Stopped.")
			return nil
		case <-keys:
			if stop, err := noteAccepted(ctx, origin, dir, root, stdout, true); stop || err != nil {
				return err
			}

			restart(questTimer, every)
		case <-sync:
			if stop, err := noteAccepted(ctx, origin, dir, root, stdout, true); stop || err != nil {
				return err
			}

			announceNow := true
			if stop, err := uploadOnce(ctx, origin, dir, root, stdout, &announceNow); stop || err != nil {
				if stop {
					return err
				}

				fmt.Fprintln(stdout, err.Error())
			}

			restart(fileTimer, every)
			restart(questTimer, every)
		case <-questTimer.C:
			if stop, err := noteAccepted(ctx, origin, dir, root, stdout, false); stop || err != nil {
				return err
			}

			questTimer.Reset(every)
		case <-fileTimer.C:
			if stop, err := uploadOnce(ctx, origin, dir, root, stdout, &announce); stop || err != nil {
				if stop {
					return err
				}

				fmt.Fprintln(stdout, err.Error())
			}

			fileTimer.Reset(every)
		}
	}
}

func uploadOnce(ctx context.Context, origin, dir, root string, stdout io.Writer, announce *bool) (bool, error) {
	if ctx.Err() != nil {
		fmt.Fprintln(stdout, "Stopped.")
		return true, nil
	}

	saves, err := CharacterFiles(root)
	if err != nil {
		return false, err
	}

	if err := deliver(ctx, origin, dir, saves, stdout, *announce); err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(stdout, "Stopped.")
			return true, nil
		}

		return false, err
	}

	*announce = false
	return false, nil
}

func noteAccepted(ctx context.Context, origin, dir, root string, stdout io.Writer, announce bool) (bool, error) {
	err := syncAccepted(ctx, origin, dir, root, stdout, announce)
	if ctx.Err() != nil {
		fmt.Fprintln(stdout, "Stopped.")
		return true, nil
	}

	if err == nil || errors.Is(err, auth.ErrNotSignedIn) {
		return false, err
	}

	fmt.Fprintln(stdout, err.Error())
	return false, nil
}

func restart(timer *time.Timer, after time.Duration) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}

	timer.Reset(after)
}

func readKeys(stdin io.Reader, keys chan<- struct{}) {
	buf := make([]byte, 1)
	for {
		n, err := stdin.Read(buf)
		if n == 1 && (buf[0] == 'r' || buf[0] == 'R') {
			select {
			case keys <- struct{}{}:
			default:
			}
		}

		if err != nil {
			return
		}
	}
}
