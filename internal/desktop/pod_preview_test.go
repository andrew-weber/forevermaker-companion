package desktop

import (
	"image/png"
	"os"
	"testing"

	"forevermaker.local/companion/internal/addon"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestAddonPodPreview(t *testing.T) {
	if os.Getenv("FOREVERMAKER_PREVIEW") == "" {
		t.Skip()
	}

	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(newLook())

	content := container.NewVBox(
		previewCaption("Both up to date"),
		previewAddons("Up to date, 0.1.0.", "", addon.ToneReady, "Up to date, 0.1.0.", "", addon.ToneReady),
		gap(18),
		previewCaption("Classic needs the add-on. Forever needs an update."),
		previewAddons("Not installed.", "Install the add-on", addon.ToneMissing, "Installed 0.1.0. Latest is 0.2.0.", "Update the add-on", addon.ToneUpdate),
		gap(18),
		previewCaption("Classic is not detected. Forever is up to date."),
		previewAddons("Not detected.", "", addon.ToneAbsent, "Up to date, 0.1.0.", "", addon.ToneReady),
	)
	background := canvas.NewRectangle(newLook().Color(theme.ColorNameBackground, theme.VariantDark))
	frame := container.NewStack(background, container.New(widthLayout{width: 680}, inset(16, content)))

	window := application.NewWindow("Addons")
	window.SetContent(frame)
	window.Resize(frame.MinSize())
	file, err := os.Create("/tmp/forevermaker-addon-pods.png")
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()
	if err := png.Encode(file, window.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

func previewCaption(text string) fyne.CanvasObject {
	label := canvas.NewText(text, newLook().Color(theme.ColorNameForeground, theme.VariantDark))
	label.TextSize = newLook().Size(theme.SizeNameText)
	return label
}

func previewAddons(leftLine, leftAction, leftTone, rightLine, rightAction, rightTone string) fyne.CanvasObject {
	left := newAddonPod("Classic", func() {})
	right := newAddonPod("Forever", func() {})
	left.paint(leftLine, leftAction, leftTone)
	right.paint(rightLine, rightAction, rightTone)
	return card(sectionLabel("ADDONS"), container.New(pairLayout{gap: 10}, left.object, right.object))
}

type widthLayout struct {
	width float32
}

func (w widthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}

	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(w.width, size.Height))
}

func (w widthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := float32(0)
	if len(objects) > 0 {
		height = objects[0].MinSize().Height
	}

	return fyne.NewSize(w.width, height)
}
