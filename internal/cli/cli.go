package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"time"

	"forevermaker.local/companion/internal/auth"
	"forevermaker.local/companion/internal/update"
	"forevermaker.local/companion/internal/upload"
	"github.com/spf13/cobra"
)

// publicOrigin is the website a player reaches with no extra flag.
const publicOrigin = "https://forevermaker.xyz"

// version is the release tag. Local builds stay "dev".
// A release build sets it with -X forevermaker.local/companion/internal/cli.version.
var version = "dev"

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
	} else if saved, err := upload.LoadSite(); err != nil {
		return err
	} else if saved != "" {
		origin = saved
	}

	root := &cobra.Command{
		Use:           "forevermaker",
		Short:         "Move ForeverMaker quests between the game and the website",
		Long:          "forevermaker signs this computer in and sends finished quests from the game to the website.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.PersistentFlags().StringVar(&origin, "origin", origin, "Website address. Defaults to https://forevermaker.xyz")

	root.AddCommand(setupCommand(stdout))
	root.AddCommand(loginCommand(dir, &origin, stdout, open))
	root.AddCommand(whoamiCommand(dir, &origin, stdout))
	root.AddCommand(uploadCommand(dir, &origin, stdout))
	root.AddCommand(downloadCommand(dir, &origin, stdout))
	root.AddCommand(watchCommand(dir, &origin, stdout))
	root.AddCommand(logoutCommand(dir, stdout))
	root.AddCommand(updateCommand(stdout))
	root.SetArgs(args)

	return root.ExecuteContext(context.Background())
}

func setupCommand(stdout io.Writer) *cobra.Command {
	var folder string
	var site string
	command := &cobra.Command{
		Use:   "setup",
		Short: "Save the game folder and the website",
		Long: `Save the World of Warcraft folder, the website, or both beside the session.

That directory is %AppData%\forevermaker on Windows, ~/Library/Application Support/forevermaker on Mac, and ~/.config/forevermaker on Linux. Either flag can be set on its own. Upload needs a saved World of Warcraft folder.`,
		Example: "forevermaker setup --wow ~/Games/wow\nforevermaker setup --url http://localhost:3000",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("wow") && !cmd.Flags().Changed("url") {
				fmt.Fprintln(stdout, "Pass --wow, --url, or both.")
				return nil
			}

			var game *string
			var website *string
			if cmd.Flags().Changed("wow") {
				game = &folder
			}

			if cmd.Flags().Changed("url") {
				website = &site
			}

			savedFolder, savedSite, err := upload.Update(game, website)
			if err != nil {
				return err
			}

			path, err := upload.ConfigPath()
			if err != nil {
				return err
			}

			fmt.Fprintf(stdout, "Saved %s\n", path)
			if savedFolder != "" {
				fmt.Fprintf(stdout, "World of Warcraft: %s\n", savedFolder)
			}

			if savedSite != "" {
				fmt.Fprintf(stdout, "Website: %s\n", savedSite)
			}

			return nil
		},
	}
	command.Flags().StringVar(&folder, "wow", "", "World of Warcraft folder")
	command.Flags().StringVar(&site, "url", publicOrigin, "Website address")

	return command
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

func uploadCommand(dir string, origin *string, stdout io.Writer) *cobra.Command {
	var folder string
	command := &cobra.Command{
		Use:   "upload [file]",
		Short: "Send finished quests from the game to the website",
		Long: `Read each character's ForeverMaker.lua and send it to the website.

The World of Warcraft folder comes from setup. A character file can be named instead. A file already accepted for this sign-in and website is left unchanged until its bytes change.`,
		Example: "forevermaker upload --wow ~/Games/wow",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			saves, err := uploadSaves(folder, args)
			if err == upload.ErrNoFolder {
				fmt.Fprintln(stdout, "No World of Warcraft folder is saved. Run forevermaker setup --wow.")
				return nil
			}

			if err != nil {
				return err
			}

			err = upload.Send(cmd.Context(), *origin, dir, saves, stdout)
			if err == auth.ErrNotSignedIn {
				fmt.Fprintln(stdout, "You are not authenticated.")
				return nil
			}

			return err
		},
	}
	command.Flags().StringVar(&folder, "wow", "", "World of Warcraft folder")

	return command
}

func uploadSaves(folder string, args []string) ([]upload.Save, error) {
	if len(args) == 1 {
		save, err := upload.OneFile(args[0])
		if err != nil {
			return nil, err
		}

		return []upload.Save{save}, nil
	}

	if folder != "" {
		if err := upload.SaveGame(folder); err != nil {
			return nil, err
		}
	} else {
		saved, err := upload.LoadGame()
		if err != nil {
			return nil, err
		}

		folder = saved
	}

	return upload.CharacterFiles(folder)
}

func downloadCommand(dir string, origin *string, stdout io.Writer) *cobra.Command {
	var folder string
	command := &cobra.Command{
		Use:   "download",
		Short: "Write accepted quests into the addon",
		Long: `Read the quests this account accepted on the website and write them into the ForeverMaker addon.

A /reload loads that file into the quest log. The World of Warcraft folder comes from setup.`,
		Example: "forevermaker download",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if folder != "" {
				if err := upload.SaveGame(folder); err != nil {
					return err
				}
			} else {
				saved, err := upload.LoadGame()
				if err == upload.ErrNoFolder {
					fmt.Fprintln(stdout, "No World of Warcraft folder is saved. Run forevermaker setup --wow.")
					return nil
				}

				if err != nil {
					return err
				}

				folder = saved
			}

			err := upload.Download(cmd.Context(), *origin, dir, folder, stdout)
			if err == auth.ErrNotSignedIn {
				fmt.Fprintln(stdout, "You are not authenticated.")
				return nil
			}

			return err
		},
	}
	command.Flags().StringVar(&folder, "wow", "", "World of Warcraft folder")

	return command
}

func watchCommand(dir string, origin *string, stdout io.Writer) *cobra.Command {
	var folder string
	command := &cobra.Command{
		Use:   "watch",
		Short: "Upload character files when they change",
		Long: `Watch the World of Warcraft folder and send a character file when its bytes change.

Accepted quests are written into the addon when watch starts, every five minutes, and when you press R in this terminal. A /reload loads that file. Stop with Ctrl+C.`,
		Example: "forevermaker watch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if folder != "" {
				if err := upload.SaveGame(folder); err != nil {
					return err
				}
			} else {
				saved, err := upload.LoadGame()
				if err == upload.ErrNoFolder {
					fmt.Fprintln(stdout, "No World of Warcraft folder is saved. Run forevermaker setup --wow.")
					return nil
				}

				if err != nil {
					return err
				}

				folder = saved
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()

			restore, err := upload.PrepareKeys(os.Stdin)
			if err != nil {
				return err
			}
			defer restore()

			err = upload.Watch(ctx, *origin, dir, folder, 2*time.Second, os.Stdin, stdout)
			if err == auth.ErrNotSignedIn {
				fmt.Fprintln(stdout, "You are not authenticated.")
				return nil
			}

			return err
		},
	}
	command.Flags().StringVar(&folder, "wow", "", "World of Warcraft folder")

	return command
}

func updateCommand(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Replace this program with the latest release",
		Long:  "Download the latest release for this computer and replace this program. A build that is already current is left in place.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return update.Apply(cmd.Context(), version, runtime.GOOS, runtime.GOARCH, stdout)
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
