package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"forevermaker.local/companion/internal/auth"
	"github.com/spf13/cobra"
)

// publicOrigin is the website a player reaches with no extra flag.
const publicOrigin = "https://forevermaker.xyz"

// Run executes the companion command line.
// dir is the session directory. An empty dir uses the per-user config directory.
// open replaces the system browser. A nil open uses the system browser.
func Run(args []string, stdout, stderr io.Writer, dir string, open auth.Opener) error {
	if dir == "" {
		resolved, err := auth.ConfigDir()
		if err != nil {
			return err
		}

		dir = resolved
	}

	origin := publicOrigin
	if env := os.Getenv("FOREVERMAKER_ORIGIN"); env != "" {
		origin = env
	}

	root := &cobra.Command{
		Use:           "forevermaker",
		Short:         "Move ForeverMaker quests between the game and the website",
		Long:          "forevermaker signs this computer in to the ForeverMaker website. Upload and download come later.",
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.PersistentFlags().StringVar(&origin, "origin", origin, "Website address. Defaults to https://forevermaker.xyz")

	root.AddCommand(loginCommand(dir, &origin, stdout, open))
	root.AddCommand(whoamiCommand(dir, &origin, stdout))
	root.AddCommand(logoutCommand(dir, stdout))
	root.SetArgs(args)

	return root.ExecuteContext(context.Background())
}

func loginCommand(dir string, origin *string, stdout io.Writer, open auth.Opener) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Sign in through the website",
		Long: `Open the ForeverMaker website so you can approve this computer.

The website sends a one-time code back to this computer. The command trades that code for a session and saves it for later commands. Your password stays on the website.`,
		Example: "forevermaker login\nforevermaker login --origin http://localhost:3000",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return auth.Login(cmd.Context(), auth.LoginOptions{
				Origin: *origin,
				Dir:    dir,
				Open:   open,
				Stdout: stdout,
			})
		},
	}
}

func whoamiCommand(dir string, origin *string, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Ask the website whether this computer is signed in",
		Long:  "Send the saved session to the website and print whether it was accepted.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			err := auth.Whoami(cmd.Context(), *origin, dir, stdout)
			if err == auth.ErrNotSignedIn {
				fmt.Fprintln(stdout, "You are not authenticated.")
				return nil
			}

			return err
		},
	}
}

func logoutCommand(dir string, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the saved session from this computer",
		Long:  "Delete the session saved by login. This does not yet revoke that session on the website.",
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := auth.Clear(dir); err != nil {
				return err
			}

			fmt.Fprintln(stdout, "You are signed out on this computer.")

			return nil
		},
	}
}
