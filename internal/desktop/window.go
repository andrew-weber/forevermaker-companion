package desktop

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"forevermaker.local/companion/internal/auth"
	"forevermaker.local/companion/internal/upload"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// Run opens the sign-in window and leaves the process in the tray.
func Run() error {
	dir, err := auth.ConfigDir()
	if err != nil {
		return err
	}

	origin, err := upload.Origin()
	if err != nil {
		return err
	}

	application := app.NewWithID("xyz.forevermaker.companion")
	view := newView(application, origin, dir, "")
	view.window.ShowAndRun()

	return nil
}

type view struct {
	window      fyne.Window
	status      *widget.Label
	folderName  *widget.Label
	folderLabel *widget.Label
	inbox       *widget.Label
	notice      *widget.Label
	signIn      *widget.Button
	signOut     *widget.Button
	choose      *widget.Button
	syncNow     *widget.Button
	syncLive    *widget.Button
	startup     *widget.Check
	origin      string
	dir         string
	startupRoot string
	startupLock bool
	wantLive    bool
	running     bool
	open        auth.Opener
	pick        func() (string, error)
	account     Account
	folder      string
	watchCancel context.CancelFunc
	watchGen    int
	watchFolder string
	syncCh      chan struct{}
}

func newView(application fyne.App, origin, dir, startupRoot string) *view {
	view := &view{
		origin:      origin,
		dir:         dir,
		startupRoot: startupRoot,
		status:      widget.NewLabel("Checking the saved sign-in."),
		folderName:  widget.NewLabel("No folder chosen."),
		folderLabel: widget.NewLabel("Choose the folder that contains _classic_era_ or _forever_."),
		inbox:       widget.NewLabel("No addon update yet."),
		notice:      widget.NewLabel(""),
	}
	view.status.Wrapping = fyne.TextWrapWord
	view.folderName.Wrapping = fyne.TextWrapWord
	view.folderLabel.Wrapping = fyne.TextWrapWord
	view.inbox.Wrapping = fyne.TextWrapWord
	view.notice.Wrapping = fyne.TextWrapWord

	view.signIn = widget.NewButton("Sign in", view.onSignIn)
	view.signOut = widget.NewButton("Sign out", view.onSignOut)
	view.choose = widget.NewButton("Choose folder", view.onChoose)
	view.syncNow = widget.NewButton("Sync now", view.onSync)
	view.syncLive = widget.NewButton("Sync Live", view.onSyncLive)
	view.signIn.Importance = widget.HighImportance
	view.syncLive.Importance = widget.HighImportance
	view.startup = widget.NewCheck("Start when I sign in", nil)
	view.signIn.Disable()
	view.signOut.Disable()
	view.syncNow.Disable()
	if on, err := upload.LoadWatch(); err == nil && on {
		view.wantLive = true
	}

	if on, err := StartupOn(startupRoot); err == nil && on {
		view.startup.SetChecked(true)
	}

	view.startup.OnChanged = view.onStartup

	hint := widget.NewLabel("")
	hint.Wrapping = fyne.TextWrapWord

	view.window = application.NewWindow("ForeverMaker")
	view.window.SetContent(container.NewPadded(container.NewVBox(
		heading("Account"),
		view.status,
		container.NewGridWithColumns(2, view.signIn, view.signOut),
		widget.NewSeparator(),
		heading("Game"),
		view.folderName,
		view.folderLabel,
		view.choose,
		widget.NewSeparator(),
		heading("Sync"),
		view.inbox,
		container.NewGridWithColumns(2, view.syncNow, view.syncLive),
		view.startup,
		view.notice,
		hint,
	)))
	view.window.Resize(fyne.NewSize(460, 520))

	icon := fyne.NewStaticResource("forevermaker.png", IconPNG())
	application.SetIcon(icon)
	if desk, ok := application.(desktop.App); ok {
		desk.SetSystemTrayIcon(icon)
		desk.SetSystemTrayMenu(fyne.NewMenu("ForeverMaker",
			fyne.NewMenuItem("Show", func() { view.window.Show() }),
			fyne.NewMenuItem("Sync now", view.onSync),
			fyne.NewMenuItem("Quit", func() { application.Quit() }),
		))
		desk.SetSystemTrayWindow(view.window)
		hint.SetText("Closing this window leaves ForeverMaker in the tray.")
	}

	go func() {
		account, err := Refresh(context.Background(), origin, dir)
		folder, folderErr := upload.LoadGame()
		if errors.Is(folderErr, upload.ErrNoFolder) {
			folder = ""
			folderErr = nil
		}

		fyne.Do(func() {
			if folder != "" {
				view.folder = folder
				view.showFolder()
			}

			if err != nil {
				view.apply(account, err)
				return
			}

			view.apply(account, folderErr)
		})
	}()

	return view
}

func (v *view) onSignIn() {
	v.setBusy("Waiting for the browser.")
	go func() {
		account, err := SignIn(context.Background(), v.origin, v.dir, v.open)
		fyne.Do(func() {
			v.apply(account, err)
		})
	}()
}

func (v *view) onSignOut() {
	v.setBusy("Signing out.")
	go func() {
		account, err := SignOut(context.Background(), v.origin, v.dir)
		fyne.Do(func() {
			v.apply(account, err)
		})
	}()
}

func (v *view) onChoose() {
	if v.pick != nil {
		path, err := v.pick()
		v.useFolder(path, err)
		return
	}

	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			v.notice.SetText(err.Error())
			return
		}

		if uri == nil {
			return
		}

		v.useFolder(uri.Path(), nil)
	}, v.window)
}

func (v *view) onSyncLive() {
	if v.running {
		if err := upload.SaveWatch(false); err != nil {
			v.notice.SetText(err.Error())
			return
		}

		v.wantLive = false
		v.ensureWatch()
		v.notice.SetText("Live sync is off.")
		return
	}

	if !v.account.SignedIn || v.folder == "" {
		v.notice.SetText("Sign in and choose the folder that contains _classic_era_ or _forever_.")
		return
	}

	if err := upload.SaveWatch(true); err != nil {
		v.notice.SetText(err.Error())
		return
	}

	v.wantLive = true
	v.ensureWatch()
}

func (v *view) onStartup(on bool) {
	if v.startupLock {
		return
	}

	exe, err := os.Executable()
	if err != nil {
		v.rejectStartup(!on, err)
		return
	}

	if err := SetStartup(on, exe, v.startupRoot); err != nil {
		v.rejectStartup(!on, err)
		return
	}

	if on {
		v.notice.SetText("ForeverMaker will start when you sign in.")
		return
	}

	v.notice.SetText("ForeverMaker will not start when you sign in.")
}

func (v *view) rejectStartup(on bool, err error) {
	v.notice.SetText(err.Error())
	v.startupLock = true
	v.startup.SetChecked(on)
	v.startupLock = false
}

func (v *view) onSync() {
	if v.running {
		return
	}

	if !v.account.SignedIn || v.folder == "" {
		v.notice.SetText("Sign in and choose the folder that contains _classic_era_ or _forever_.")
		return
	}

	v.setBusy("Syncing.")
	v.syncLive.Disable()
	v.choose.Disable()
	v.startup.Disable()
	origin, dir, folder := v.origin, v.dir, v.folder
	go func() {
		var output bytes.Buffer
		saves, err := upload.CharacterFiles(folder)
		if err == nil {
			err = upload.Send(context.Background(), origin, dir, saves, &output)
		}

		if err == nil {
			err = upload.Download(context.Background(), origin, dir, folder, &output)
		}

		fyne.Do(func() {
			if err != nil {
				v.notice.SetText(err.Error())
			} else {
				v.readSyncLines(output.String())
			}

			v.setControls()
		})
	}()
}

func (v *view) useFolder(path string, err error) {
	if err != nil {
		v.notice.SetText(err.Error())
		return
	}

	if path == "" {
		return
	}

	if err := upload.SaveGame(path); err != nil {
		v.notice.SetText(err.Error())
		return
	}

	saved, err := upload.LoadGame()
	if err != nil {
		v.notice.SetText(err.Error())
		return
	}

	v.folder = saved
	v.showFolder()
	v.ensureWatch()
}

func (v *view) showFolder() {
	if v.folder == "" {
		v.folderName.SetText("No folder chosen.")
		v.folderLabel.SetText("Choose the folder that contains _classic_era_ or _forever_.")
		return
	}

	v.folderName.SetText(filepathBase(v.folder))
	v.folderLabel.SetText(v.folder)
}

func (v *view) setBusy(text string) {
	v.notice.SetText(text)
	v.signIn.Disable()
	v.signOut.Disable()
	v.syncNow.Disable()
}

func (v *view) apply(account Account, err error) {
	v.account = account
	v.status.SetText(account.Line())
	if err != nil {
		v.notice.SetText(err.Error())
	} else {
		v.notice.SetText("")
	}

	v.ensureWatch()
}

func (v *view) setControls() {
	if v.running {
		v.syncLive.SetText("Stop Live Sync")
		v.syncLive.Enable()
		v.signIn.Disable()
		v.signOut.Disable()
		v.choose.Disable()
		v.syncNow.Disable()
		v.startup.Disable()
		return
	}

	v.syncLive.SetText("Sync Live")
	v.syncLive.Enable()
	v.choose.Enable()
	v.startup.Enable()
	if v.account.SignedIn {
		v.signIn.Disable()
		v.signOut.Enable()
	} else {
		v.signIn.Enable()
		v.signOut.Disable()
	}

	if v.account.SignedIn && v.folder != "" {
		v.syncNow.Enable()
		return
	}

	v.syncNow.Disable()
}

func (v *view) ensureWatch() {
	if !v.wantLive || !v.account.SignedIn || v.folder == "" {
		v.stopWatch()
		v.running = false
		v.setControls()
		return
	}

	if v.watchCancel != nil && v.watchFolder == v.folder {
		v.running = true
		v.setControls()
		return
	}

	v.stopWatch()
	v.watchFolder = v.folder
	ctx, cancel := context.WithCancel(context.Background())
	v.watchCancel = cancel
	gen := v.watchGen
	syncCh := make(chan struct{}, 1)
	v.syncCh = syncCh
	v.running = true
	v.setControls()
	folder := v.folder
	writer := &lineWriter{onLine: func(line string) {
		fyne.Do(func() {
			if v.watchGen != gen {
				return
			}

			v.showWatchLine(line)
		})
	}}

	go func() {
		err := upload.Watch(ctx, v.origin, v.dir, folder, 2*time.Second, nil, writer, syncCh)
		fyne.Do(func() {
			if v.watchGen != gen {
				return
			}

			v.watchCancel = nil
			v.syncCh = nil
			v.running = false
			v.wantLive = false
			_ = upload.SaveWatch(false)
			v.setControls()
			if err != nil {
				v.notice.SetText(err.Error())
			}
		})
	}()
}

func (v *view) stopWatch() {
	v.watchGen++
	if v.watchCancel != nil {
		v.watchCancel()
		v.watchCancel = nil
	}

	v.syncCh = nil
}

type lineWriter struct {
	buf    []byte
	onLine func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}

		line := string(w.buf[:i])
		w.buf = w.buf[i+1:]
		if line != "" && w.onLine != nil {
			w.onLine(line)
		}
	}

	return len(p), nil
}

func heading(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func filepathBase(path string) string {
	name := path
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			name = path[i+1:]
			break
		}
	}

	if name == "" {
		return path
	}

	return name
}

func (v *view) showWatchLine(line string) {
	switch watchLineKind(line) {
	case watchLineInbox:
		v.inbox.SetText(updatedAddonLine(time.Now()))
	case watchLineNotice:
		v.notice.SetText(line)
	}
}

func (v *view) readSyncLines(text string) {
	notice := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		switch watchLineKind(line) {
		case watchLineInbox:
			v.inbox.SetText(updatedAddonLine(time.Now()))
		case watchLineNotice:
			notice = line
		}
	}

	v.notice.SetText(notice)
}

type lineKind int

const (
	watchLineQuiet lineKind = iota
	watchLineInbox
	watchLineNotice
)

func watchLineKind(line string) lineKind {
	if strings.Contains(line, "stored ") && strings.Contains(line, "left out ") {
		return watchLineQuiet
	}

	if strings.HasPrefix(line, "Wrote ") && strings.Contains(line, "quest") {
		return watchLineInbox
	}

	switch {
	case strings.HasPrefix(line, "Watching "),
		strings.HasPrefix(line, "No character files"),
		strings.HasPrefix(line, "Press R"),
		line == "No quests are accepted.",
		line == "Stopped.":
		return watchLineQuiet
	}

	return watchLineNotice
}

func updatedAddonLine(at time.Time) string {
	return "Updated addon at " + at.Format("3:04:05 PM") + "."
}
