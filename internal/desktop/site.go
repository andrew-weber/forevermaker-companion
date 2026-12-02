package desktop

import (
	"context"
	"image/color"
	"time"

	"forevermaker.local/companion/internal/auth"
	"forevermaker.local/companion/internal/upload"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const hintTapsToEdit = 5

var _ fyne.Tappable = (*tapLine)(nil)

type tapLine struct {
	widget.BaseWidget
	text  *canvas.Text
	onTap func()
}

func newTapLine(text string, onTap func()) *tapLine {
	line := &tapLine{
		text:  canvas.NewText(text, newLook().Color(theme.ColorNamePlaceHolder, theme.VariantDark)),
		onTap: onTap,
	}
	line.text.TextSize = newLook().Size(theme.SizeNameText)
	line.ExtendBaseWidget(line)
	return line
}

func (t *tapLine) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *tapLine) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.text)
}

func (v *view) onHintTap() {
	now := time.Now()
	if !v.hintTapAt.IsZero() && now.Sub(v.hintTapAt) > 2*time.Second {
		v.hintTaps = 0
	}

	v.hintTapAt = now
	v.hintTaps++
	if v.hintTaps < hintTapsToEdit {
		return
	}

	v.hintTaps = 0
	if v.running {
		v.setNotice("Stop live sync before changing the website.")
		return
	}

	if v.editSite != nil {
		v.editSite()
	}
}

func (v *view) showSiteDialog() {
	entry := widget.NewEntry()
	entry.SetText(v.origin)
	entry.SetPlaceHolder(auth.PublicOrigin)
	problem := widget.NewLabel("")
	problem.Wrapping = fyne.TextWrapWord
	problem.Importance = widget.DangerImportance
	problem.Hide()

	var popup dialog.Dialog
	save := func() {
		if err := v.saveOrigin(entry.Text); err != nil {
			problem.SetText(err.Error())
			problem.Show()
			return
		}

		popup.Hide()
		v.refreshAccount("Website saved.")
	}

	entry.OnSubmitted = func(string) { save() }
	saveButton := widget.NewButton("Save", save)
	saveButton.Importance = widget.HighImportance
	cancel := widget.NewButton("Cancel", func() { popup.Hide() })
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(420, 1))
	fallback := widget.NewLabel("Default is " + auth.PublicOrigin)
	fallback.Importance = widget.LowImportance
	popup = dialog.NewCustomWithoutButtons("Website", container.NewVBox(
		widget.NewLabel("Address"),
		fallback,
		entry,
		problem,
		container.NewHBox(cancel, saveButton),
		width,
	), v.window)
	popup.Show()
}

func (v *view) saveOrigin(raw string) error {
	site, err := auth.ParseOrigin(raw)
	if err != nil {
		return err
	}

	if _, _, err := upload.Update(nil, &site); err != nil {
		return err
	}

	v.origin = site
	return nil
}

func (v *view) refreshAccount(saved string) {
	origin, dir := v.origin, v.dir
	go func() {
		account, err := Refresh(context.Background(), origin, dir)
		fyne.Do(func() {
			v.apply(account, err)
			if err == nil {
				v.setNotice(saved)
			}
		})
	}()
}
