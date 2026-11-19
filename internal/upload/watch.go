package upload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"forevermaker.local/companion/internal/auth"
)

const acceptedEvery = 5 * time.Minute

// Watch uploads character files when they change. It returns when ctx is cancelled.
// Accepted quests are checked at the start, every five minutes, and when R is read from stdin.
func Watch(ctx context.Context, origin, dir, root string, every time.Duration, stdin io.Reader, stdout io.Writer) error {
	if every <= 0 {
		every = 2 * time.Second
	}

	fmt.Fprintf(stdout, "Watching %s\n", root)
	fmt.Fprintln(stdout, "Press R to check for accepted quests. Stop with Ctrl+C.")

	keys := make(chan struct{}, 1)
	if stdin != nil {
		go readKeys(stdin, keys)
	}

	announce := true
	if stop, err := uploadOnce(ctx, origin, dir, root, stdout, &announce); stop || err != nil {
		return err
	}

	if stop, err := noteAccepted(ctx, origin, dir, root, stdout, true); stop || err != nil {
		return err
	}

	fileTimer := time.NewTimer(every)
	questTimer := time.NewTimer(acceptedEvery)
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

			restart(questTimer, acceptedEvery)
		case <-questTimer.C:
			if stop, err := noteAccepted(ctx, origin, dir, root, stdout, false); stop || err != nil {
				return err
			}

			questTimer.Reset(acceptedEvery)
		case <-fileTimer.C:
			if stop, err := uploadOnce(ctx, origin, dir, root, stdout, &announce); stop || err != nil {
				return err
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
