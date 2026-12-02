package desktop

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"os"
	"runtime"
	"strings"
	"time"

	"forevermaker.local/companion/internal/auth"
	"forevermaker.local/companion/internal/update"
	"forevermaker.local/companion/internal/upload"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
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
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go view.watchUpdates(ctx)
	view.window.ShowAndRun()

	return nil
}

// updateEvery is how often the open window reads the companion release and the addon version.
var updateEvery = 30 * time.Second

type view struct {
	window        fyne.Window
	status        *widget.RichText
	folderName    *widget.Label
	folderLabel   *widget.Label
	inbox         *widget.Label
	notice        *widget.Label
	signIn        *widget.Button
	signOut       *widget.Button
	choose        *widget.Button
	syncNow       *widget.Button
	syncLive      *widget.Button
	syncHelp      *widget.RichText
	classicStatus *widget.Label
	classicButton *widget.Button
	foreverStatus *widget.Label
	foreverButton *widget.Button
	classicPod    *addonPod
	foreverPod    *addonPod
	startup       *widget.Check
	appUpdate     *widget.Button
	origin        string
	dir           string
	startupRoot   string
	startupLock   bool
	wantLive      bool
	running       bool
	installing    bool
	addonGen      int
	hintTaps      int
	hintTapAt     time.Time
	editSite      func()
	open          auth.Opener
	pick          func() (string, error)
	account       Account
	folder        string
	watchCancel   context.CancelFunc
	watchGen      int
	watchFolder   string
	syncCh        chan struct{}
}

func newView(application fyne.App, origin, dir, startupRoot string) *view {
	application.Settings().SetTheme(newLook())
	inboxText := "Not synced."
	if at, err := upload.LoadSynced(); err == nil && !at.IsZero() {
		inboxText = syncedLine(at)
	}
	view := &view{
		origin:      origin,
		dir:         dir,
		startupRoot: startupRoot,
		status:      richLine("Checking the saved sign-in.", theme.ColorNameForeground),
		folderName:  widget.NewLabelWithStyle("No folder chosen.", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		folderLabel: widget.NewLabel("Choose the folder that contains _classic_era_ or _forever_."),
		inbox:       widget.NewLabel(inboxText),
		notice:      widget.NewLabel(""),
	}
	view.editSite = view.showSiteDialog
	view.folderName.Wrapping = fyne.TextWrapOff
	view.inbox.Wrapping = fyne.TextWrapOff
	view.folderLabel.Wrapping = fyne.TextWrapWord
	view.notice.Wrapping = fyne.TextWrapWord

	view.signIn = widget.NewButton("Sign in", view.onSignIn)
	view.signOut = widget.NewButton("Sign out", view.onSignOut)
	view.choose = widget.NewButton("Choose folder", view.onChoose)
	view.syncNow = widget.NewButton("Sync now", view.onSync)
	view.syncLive = widget.NewButton("Sync Live", view.onSyncLive)
	view.signIn.Importance = widget.HighImportance
	view.syncLive.Importance = widget.HighImportance
	view.startup = widget.NewCheck("Start when I sign in", nil)
	view.appUpdate = widget.NewButton("Update ForeverMaker", view.onAppUpdate)
	view.appUpdate.Importance = widget.HighImportance
	view.appUpdate.Hide()
	view.signIn.Disable()
	view.signOut.Disable()
	view.syncNow.Disable()
	view.syncLive.Disable()
	if on, err := upload.LoadWatch(); err == nil && on {
		view.wantLive = true
	}

	if on, err := StartupOn(startupRoot); err == nil && on {
		view.startup.SetChecked(true)
	}

	view.startup.OnChanged = view.onStartup

	view.syncHelp = richLine("", theme.ColorNamePlaceHolder)
	view.syncHelp.Hide()
	view.notice.Hide()
	hint := newTapLine("Closing this window leaves ForeverMaker in the tray.", view.onHintTap)
	hint.Hide()

	view.window = application.NewWindow("ForeverMaker")
	view.window.SetContent(inset(16, container.NewVBox(
		wordmark(),
		gap(8),
		richStyled("Desktop companion", theme.ColorNameForeground, theme.SizeNameHeadingText, fyne.TextStyle{Bold: true}),
		richLine("Connect your account, choose your game folder, and keep in sync.", theme.ColorNamePlaceHolder),
		gap(14),
		card(sideBySide(
			container.NewVBox(sectionLabel("ACCOUNT"), view.status),
			container.NewHBox(view.signIn, view.signOut),
		)),
		gap(10),
		card(
			sideBySide(
				container.NewVBox(sectionLabel("GAME"), view.folderName),
				view.choose,
			),
			gap(4),
			insetH(8, pathBox(view.folderLabel)),
		),
		gap(10),
		card(
			sideBySide(
				container.NewVBox(sectionLabel("SYNC"), view.inbox),
				container.NewHBox(view.syncNow, view.syncLive),
			),
			view.syncHelp,
		),
		gap(10),
		view.addonCard(),
		gap(12),
		view.notice,
		view.startup,
		view.appUpdate,
		gap(10),
		widget.NewSeparator(),
		gap(6),
		hint,
		richLine(VersionCaption(), theme.ColorNamePlaceHolder),
	)))
	view.window.Resize(fyne.NewSize(740, 780))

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
		hint.Show()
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

	v.chooseFolder()
}

func (v *view) onSyncLive() {
	if v.running {
		if err := upload.SaveWatch(false); err != nil {
			v.setNotice(err.Error())
			return
		}

		v.wantLive = false
		v.ensureWatch()
		v.setNotice("Live sync is off.")
		return
	}

	if !v.account.SignedIn || v.folder == "" {
		v.setNotice("Sign in and choose the folder that contains _classic_era_ or _forever_.")
		return
	}

	if err := upload.SaveWatch(true); err != nil {
		v.setNotice(err.Error())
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
		v.setNotice("ForeverMaker will start when you sign in.")
		return
	}

	v.setNotice("ForeverMaker will not start when you sign in.")
}

func (v *view) rejectStartup(on bool, err error) {
	v.setNotice(err.Error())
	v.startupLock = true
	v.startup.SetChecked(on)
	v.startupLock = false
}

func (v *view) onSync() {
	if v.running {
		return
	}

	if !v.account.SignedIn || v.folder == "" {
		v.setNotice("Sign in and choose the folder that contains _classic_era_ or _forever_.")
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
				v.setNotice(err.Error())
			} else {
				v.readSyncLines(output.String())
				v.noteSynced(time.Now())
			}

			v.setControls()
		})
	}()
}

func (v *view) useFolder(path string, err error) {
	if err != nil {
		v.setNotice(err.Error())
		return
	}

	if path == "" {
		return
	}

	if err := upload.SaveGame(path); err != nil {
		v.setNotice(err.Error())
		return
	}

	saved, err := upload.LoadGame()
	if err != nil {
		v.setNotice(err.Error())
		return
	}

	v.folder = saved
	v.showFolder()
	v.ensureWatch()
}

func (v *view) showFolder() {
	if v.folder == "" {
		v.folderName.SetText("No folder chosen.")
		v.folderLabel.TextStyle = fyne.TextStyle{}
		v.folderLabel.SetText("Choose the folder that contains _classic_era_ or _forever_.")
		v.refreshAddons()
		return
	}

	v.folderName.SetText(filepathBase(v.folder))
	v.folderLabel.TextStyle = fyne.TextStyle{Monospace: true}
	v.folderLabel.SetText(v.folder)
	v.refreshAddons()
}

func (v *view) setBusy(text string) {
	v.setNotice(text)
	v.signIn.Disable()
	v.signOut.Disable()
	v.syncNow.Disable()
}

func (v *view) apply(account Account, err error) {
	v.account = account
	if err != nil {
		v.setNotice(err.Error())
	} else {
		v.setNotice("")
	}

	v.ensureWatch()
	v.status.Segments = statusSegments(account, v.origin)
	v.status.Refresh()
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
		v.setAddonControls()
		v.setHelp()
		return
	}

	v.syncLive.SetText("Sync Live")
	v.choose.Enable()
	v.startup.Enable()
	if v.account.SignedIn {
		v.syncLive.Enable()
		v.signIn.Disable()
		v.signOut.Enable()
	} else {
		v.syncLive.Disable()
		v.signIn.Enable()
		v.signOut.Disable()
	}

	if v.account.SignedIn && v.folder != "" {
		v.syncNow.Enable()
	} else {
		v.syncNow.Disable()
	}

	v.setAddonControls()
	v.setHelp()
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
				v.setNotice(err.Error())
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

func (v *view) setNotice(text string) {
	v.notice.SetText(text)
	if text == "" {
		v.notice.Hide()
	} else {
		v.notice.Show()
	}

	v.relayout()
}

func (v *view) setHelp() {
	switch {
	case !v.account.SignedIn:
		setRich(v.syncHelp, "Sign in to enable manual sync.")
	case v.folder == "":
		setRich(v.syncHelp, "Choose a game folder to enable manual sync.")
	default:
		setRich(v.syncHelp, "")
	}

	v.relayout()
}

func (v *view) relayout() {
	if v.window == nil || v.window.Content() == nil {
		return
	}

	v.window.Content().Refresh()
}

func setRich(text *widget.RichText, line string) {
	if line == "" {
		text.Hide()
		return
	}

	text.Segments = []widget.RichTextSegment{
		&widget.TextSegment{
			Text: line,
			Style: widget.RichTextStyle{
				ColorName: theme.ColorNamePlaceHolder,
				SizeName:  theme.SizeNameText,
			},
		},
	}
	text.Show()
	text.Refresh()
}

func wordmark() fyne.CanvasObject {
	colors := newLook()
	forever := canvas.NewText("Forever", colors.Color(theme.ColorNameForeground, theme.VariantDark))
	forever.TextStyle = fyne.TextStyle{Bold: true}
	forever.TextSize = colors.Size(theme.SizeNameSubHeadingText)
	maker := canvas.NewText("Maker", colors.Color(colorNameBrand, theme.VariantDark))
	maker.TextStyle = fyne.TextStyle{Bold: true}
	maker.TextSize = forever.TextSize
	companion := canvas.NewText("COMPANION", colors.Color(theme.ColorNamePlaceHolder, theme.VariantDark))
	companion.TextSize = colors.Size(theme.SizeNameCaptionText)
	return container.New(baselineRow{}, forever, maker, hspace(12), companion)
}

func sectionLabel(text string) fyne.CanvasObject {
	label := canvas.NewText(text, newLook().Color(colorNameSection, theme.VariantDark))
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.TextSize = newLook().Size(theme.SizeNameCaptionText)
	return label
}

func richLine(text string, color fyne.ThemeColorName) *widget.RichText {
	return richStyled(text, color, theme.SizeNameText, fyne.TextStyle{})
}

func richStyled(text string, color fyne.ThemeColorName, size fyne.ThemeSizeName, style fyne.TextStyle) *widget.RichText {
	line := widget.NewRichText(&widget.TextSegment{
		Text: text,
		Style: widget.RichTextStyle{
			ColorName: color,
			SizeName:  size,
			TextStyle: style,
		},
	})
	line.Wrapping = fyne.TextWrapOff
	line.ExtendBaseWidget(line)
	return line
}

func card(objects ...fyne.CanvasObject) fyne.CanvasObject {
	plate := canvas.NewRectangle(newLook().Color(colorNameCard, theme.VariantDark))
	plate.StrokeColor = newLook().Color(theme.ColorNameInputBorder, theme.VariantDark)
	plate.StrokeWidth = 1
	plate.CornerRadius = 8
	return container.NewStack(plate, inset(14, container.NewVBox(objects...)))
}

func pathBox(label fyne.CanvasObject) fyne.CanvasObject {
	well := canvas.NewRectangle(newLook().Color(theme.ColorNameInputBackground, theme.VariantDark))
	well.StrokeColor = newLook().Color(theme.ColorNameInputBorder, theme.VariantDark)
	well.StrokeWidth = 1
	well.CornerRadius = 6
	return container.NewStack(well, inset(10, label))
}

func gap(height float32) fyne.CanvasObject {
	space := canvas.NewRectangle(color.Transparent)
	space.SetMinSize(fyne.NewSize(0, height))
	return space
}

func hspace(width float32) fyne.CanvasObject {
	space := canvas.NewRectangle(color.Transparent)
	space.SetMinSize(fyne.NewSize(width, 1))
	return space
}

func inset(pad float32, object fyne.CanvasObject) fyne.CanvasObject {
	return container.New(insetLayout{pad: pad}, object)
}

func insetH(pad float32, object fyne.CanvasObject) fyne.CanvasObject {
	return container.New(insetHLayout{pad: pad}, object)
}

func sideBySide(left, right fyne.CanvasObject) fyne.CanvasObject {
	return container.New(sideRowLayout{}, left, right)
}

type insetLayout struct {
	pad float32
}

func (l insetLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}

	objects[0].Move(fyne.NewPos(l.pad, l.pad))
	objects[0].Resize(fyne.NewSize(size.Width-l.pad*2, size.Height-l.pad*2))
}

func (l insetLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	inner := fyne.NewSize(0, 0)
	if len(objects) > 0 {
		inner = objects[0].MinSize()
	}

	return fyne.NewSize(inner.Width+l.pad*2, inner.Height+l.pad*2)
}

type insetHLayout struct {
	pad float32
}

func (l insetHLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}

	objects[0].Move(fyne.NewPos(l.pad, 0))
	objects[0].Resize(fyne.NewSize(size.Width-l.pad*2, size.Height))
}

func (l insetHLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	inner := fyne.NewSize(0, 0)
	if len(objects) > 0 {
		inner = objects[0].MinSize()
	}

	return fyne.NewSize(inner.Width+l.pad*2, inner.Height)
}

type baselineRow struct{}

func (baselineRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	x := float32(0)
	for _, object := range objects {
		if !object.Visible() {
			continue
		}

		min := object.MinSize()
		object.Resize(min)
		object.Move(fyne.NewPos(x, size.Height-min.Height))
		x += min.Width
	}
}

func (baselineRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	width := float32(0)
	height := float32(0)
	for _, object := range objects {
		if !object.Visible() {
			continue
		}

		min := object.MinSize()
		width += min.Width
		height = fyne.Max(height, min.Height)
	}

	return fyne.NewSize(width, height)
}

type sideRowLayout struct{}

func (sideRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}

	left, right := objects[0], objects[1]
	pad := float32(0)
	rightSize := fyne.NewSize(0, 0)
	if right.Visible() {
		rightSize = right.MinSize()
		pad = theme.Padding()
	}
	leftWidth := size.Width - rightSize.Width - pad
	if leftWidth < 1 {
		leftWidth = 1
	}

	leftHeight := left.MinSize().Height
	left.Resize(fyne.NewSize(leftWidth, leftHeight))
	right.Resize(rightSize)
	left.Move(fyne.NewPos(0, (size.Height-leftHeight)/2))
	right.Move(fyne.NewPos(size.Width-rightSize.Width, (size.Height-rightSize.Height)/2))
}

func (sideRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 2 {
		return fyne.NewSize(0, 0)
	}

	left := objects[0].MinSize()
	right := fyne.NewSize(0, 0)
	if objects[1].Visible() {
		right = objects[1].MinSize()
	}
	width := left.Width
	if right.Width > 0 {
		width += theme.Padding() + right.Width
	}
	return fyne.NewSize(width, fyne.Max(left.Height, right.Height))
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

func (v *view) watchUpdates(ctx context.Context) {
	v.pollUpdates()
	ticker := time.NewTicker(updateEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			v.pollUpdates()
		}
	}
}

func (v *view) pollUpdates() {
	v.checkAppUpdate()
	fyne.Do(v.refreshAddons)
}

func (v *view) checkAppUpdate() {
	latest, newer, err := update.Available(context.Background(), Version, runtime.GOOS, runtime.GOARCH, true)
	if err != nil || !newer {
		return
	}

	fyne.Do(func() {
		v.appUpdate.SetText("Update to " + latest)
		v.appUpdate.Show()
	})
}

func (v *view) onAppUpdate() {
	v.appUpdate.Disable()
	go func() {
		var output bytes.Buffer
		err := update.ApplyDesktop(context.Background(), Version, runtime.GOOS, runtime.GOARCH, &output)
		fyne.Do(func() {
			if err != nil {
				v.setNotice(err.Error())
				v.appUpdate.Enable()
				return
			}

			v.setNotice(strings.TrimSpace(output.String()) + " Quit and open ForeverMaker again.")
			v.appUpdate.Hide()
		})
	}()
}

func (v *view) showWatchLine(line string) {
	switch watchLineKind(line) {
	case watchLineInbox:
		v.noteSynced(time.Now())
	case watchLineNotice:
		v.setNotice(line)
	default:
		if syncEvent(line) {
			v.noteSynced(time.Now())
		}
	}
}

func (v *view) noteSynced(at time.Time) {
	v.inbox.SetText(syncedLine(at))
	if err := upload.SaveSynced(at); err != nil {
		v.setNotice(err.Error())
	}
}

func (v *view) readSyncLines(text string) {
	notice := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if watchLineKind(line) == watchLineNotice {
			notice = line
		}
	}

	v.setNotice(notice)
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

func syncEvent(line string) bool {
	if watchLineKind(line) == watchLineInbox {
		return true
	}

	switch line {
	case "No quests are accepted.", "No character files have changed.", "No character files were found.":
		return true
	}

	return strings.Contains(line, "stored ") && strings.Contains(line, "left out ")
}

func syncedLine(at time.Time) string {
	return "Last synced at " + at.Format("3:04:05 PM") + "."
}
