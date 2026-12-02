package desktop

import (
	"context"
	"image/color"

	"forevermaker.local/companion/internal/addon"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type addonPod struct {
	status *widget.Label
	button *widget.Button
	mark   *canvas.Circle
	plate  *canvas.Rectangle
	object fyne.CanvasObject
}

func (v *view) addonCard() fyne.CanvasObject {
	v.classicPod = newAddonPod("Classic", func() { v.onInstall(addon.Classic) })
	v.foreverPod = newAddonPod("Forever", func() { v.onInstall(addon.Forever) })
	v.classicStatus = v.classicPod.status
	v.classicButton = v.classicPod.button
	v.foreverStatus = v.foreverPod.status
	v.foreverButton = v.foreverPod.button
	v.classicPod.paint("Choose a game folder first.", "", addon.ToneIdle)
	v.foreverPod.paint("Choose a game folder first.", "", addon.ToneIdle)

	return card(
		sectionLabel("ADDONS"),
		gap(4),
		container.New(pairLayout{gap: 8}, v.classicPod.object, v.foreverPod.object),
	)
}

func newAddonPod(name string, onTap func()) *addonPod {
	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord
	button := widget.NewButton("Install the add-on", onTap)
	button.Importance = widget.HighImportance
	button.Hide()

	mark := canvas.NewCircle(color.NRGBA{})
	mark.StrokeWidth = 0
	pip := container.New(fixedSize{12, 12}, mark)
	title := canvas.NewText(name, newLook().Color(theme.ColorNameForeground, theme.VariantDark))
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = newLook().Size(theme.SizeNameText)

	plate := canvas.NewRectangle(color.NRGBA{})
	plate.StrokeWidth = 1
	plate.CornerRadius = 8
	body := container.NewBorder(container.New(centerRow{}, pip, hspace(8), title), button, nil, nil, status)
	return &addonPod{
		status: status,
		button: button,
		mark:   mark,
		plate:  plate,
		object: container.NewStack(plate, inset(14, body)),
	}
}

func (pod *addonPod) paint(line, action, tone string) {
	pod.status.Importance = addonImportance(tone)
	pod.status.SetText(line)

	ink := addonInk(tone)
	pod.mark.FillColor = ink
	pod.mark.Refresh()
	pod.plate.FillColor = addonFill(tone, ink)
	pod.plate.StrokeColor = addonStroke(tone, ink)
	pod.plate.Refresh()

	if action == "" {
		pod.button.Hide()
		return
	}

	pod.button.SetText(action)
	pod.button.Show()
}

func (v *view) refreshAddons() {
	v.addonGen++
	gen := v.addonGen
	states := addon.Inspect(v.folder)
	v.showAddons(states, "", nil)
	v.setAddonControls()
	if v.folder == "" {
		return
	}

	go func() {
		latest, err := addon.Latest(context.Background())
		fyne.Do(func() {
			if v.addonGen != gen {
				return
			}

			v.showAddons(states, latest, err)
			v.setAddonControls()
		})
	}()
}

func (v *view) showAddons(states []addon.Status, latest string, latestErr error) {
	if v.folder == "" {
		v.classicPod.paint("Choose a game folder first.", "", addon.ToneIdle)
		v.foreverPod.paint("Choose a game folder first.", "", addon.ToneIdle)
		return
	}

	for _, status := range states {
		pod := v.classicPod
		if status.ID == addon.Forever {
			pod = v.foreverPod
		}

		if pod == nil {
			continue
		}

		pod.paint(addon.Line(status, latest, latestErr), addon.Action(status, latest, latestErr), addon.Tone(status, latest, latestErr))
	}
}

func (v *view) setAddonControls() {
	for _, button := range []*widget.Button{v.classicButton, v.foreverButton} {
		if button == nil || !button.Visible() {
			continue
		}

		if v.running || v.installing {
			button.Disable()
			continue
		}

		button.Enable()
	}
}

func (v *view) onInstall(id string) {
	if v.installing || v.running || v.folder == "" {
		return
	}

	v.installing = true
	v.setBusy("Installing the addon.")
	v.setAddonControls()
	folder := v.folder
	go func() {
		err := addon.Install(context.Background(), folder, id)
		fyne.Do(func() {
			v.installing = false
			if err != nil {
				v.setNotice(err.Error())
			} else {
				name := "Classic"
				if id == addon.Forever {
					name = "Forever"
				}

				v.setNotice("Installed ForeverMaker for " + name + ". A /reload loads it.")
			}

			v.refreshAddons()
			v.setControls()
		})
	}()
}

func addonImportance(tone string) widget.Importance {
	switch tone {
	case addon.ToneReady:
		return widget.SuccessImportance
	case addon.ToneUpdate:
		return widget.WarningImportance
	case addon.ToneMissing:
		return widget.DangerImportance
	default:
		return widget.MediumImportance
	}
}

func addonInk(tone string) color.Color {
	switch tone {
	case addon.ToneReady:
		return newLook().Color(theme.ColorNameSuccess, theme.VariantDark)
	case addon.ToneUpdate:
		return newLook().Color(theme.ColorNameWarning, theme.VariantDark)
	case addon.ToneMissing:
		return newLook().Color(theme.ColorNameError, theme.VariantDark)
	case addon.ToneAbsent:
		return nrgba(0x8e, 0xc4, 0xd4, 0xff)
	default:
		return newLook().Color(theme.ColorNamePlaceHolder, theme.VariantDark)
	}
}

func addonFill(tone string, ink color.Color) color.Color {
	if tone == addon.ToneIdle {
		return newLook().Color(theme.ColorNameInputBackground, theme.VariantDark)
	}

	tinted, ok := ink.(color.NRGBA)
	if !ok {
		return ink
	}

	tinted.A = 0x2e
	return tinted
}

func addonStroke(tone string, ink color.Color) color.Color {
	if tone == addon.ToneIdle {
		return newLook().Color(theme.ColorNameInputBorder, theme.VariantDark)
	}

	return ink
}

type pairLayout struct {
	gap float32
}

func (l pairLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}

	width := (size.Width - l.gap) / 2
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(width, size.Height))
	objects[1].Move(fyne.NewPos(width+l.gap, 0))
	objects[1].Resize(fyne.NewSize(size.Width-width-l.gap, size.Height))
}

func (l pairLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 2 {
		return fyne.NewSize(0, 0)
	}

	left, right := objects[0].MinSize(), objects[1].MinSize()
	return fyne.NewSize(left.Width+l.gap+right.Width, fyne.Max(left.Height, right.Height))
}

type fixedSize struct {
	width, height float32
}

func (s fixedSize) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}

	objects[0].Resize(size)
	objects[0].Move(fyne.NewPos(0, 0))
}

func (s fixedSize) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(s.width, s.height)
}

type centerRow struct{}

func (centerRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	x := float32(0)
	for _, object := range objects {
		if !object.Visible() {
			continue
		}

		min := object.MinSize()
		object.Resize(min)
		object.Move(fyne.NewPos(x, (size.Height-min.Height)/2))
		x += min.Width
	}
}

func (centerRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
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
