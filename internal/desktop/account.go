package desktop

import (
	"context"
	"io"

	"forevermaker.local/companion/internal/auth"
)

// Account is the sign-in the window shows.
type Account struct {
	SignedIn bool
	Name     string
}

// Line is the sentence the window shows for this account.
func (a Account) Line() string {
	if !a.SignedIn {
		return "You are not signed in."
	}

	if a.Name != "" {
		return "You are signed in as " + a.Name + "."
	}

	return "You are signed in."
}

// Refresh reads the saved session and asks the website who it belongs to.
func Refresh(ctx context.Context, origin, dir string) (Account, error) {
	name, err := auth.Current(ctx, origin, dir)
	if err == auth.ErrNotSignedIn {
		return Account{}, nil
	}

	if err != nil {
		return Account{}, err
	}

	return Account{SignedIn: true, Name: name}, nil
}

// SignIn opens the website and stores the session from the one-time code.
func SignIn(ctx context.Context, origin, dir string, open auth.Opener) (Account, error) {
	err := auth.Login(ctx, auth.LoginOptions{
		Origin: origin,
		Dir:    dir,
		Open:   open,
		Stdout: io.Discard,
	})
	account, refreshErr := Refresh(ctx, origin, dir)
	if err != nil {
		if refreshErr != nil {
			return Account{}, err
		}

		return account, err
	}

	return account, refreshErr
}

// SignOut removes the saved session on this computer.
func SignOut(ctx context.Context, origin, dir string) (Account, error) {
	if err := auth.Clear(dir); err != nil {
		return Account{}, err
	}

	return Refresh(ctx, origin, dir)
}
