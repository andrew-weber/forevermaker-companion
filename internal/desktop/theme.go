package desktop

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const (
	colorNameSection fyne.ThemeColorName = "forevermakerSection"
	colorNameBrand   fyne.ThemeColorName = "forevermakerBrand"
	colorNameCard    fyne.ThemeColorName = "forevermakerCard"
)

// look is the dark green window from the desktop mockup.
type look struct{}

func newLook() fyne.Theme {
	return look{}
}

func (look) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return nrgba(0x0e, 0x17, 0x13, 0xff)
	case colorNameCard, theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return nrgba(0x17, 0x21, 0x1c, 0xff)
	case theme.ColorNameButton:
		return nrgba(0x24, 0x30, 0x2a, 0xff)
	case theme.ColorNameDisabledButton:
		return nrgba(0x1e, 0x29, 0x23, 0xff)
	case theme.ColorNameDisabled:
		return nrgba(0x7d, 0x87, 0x7d, 0xff)
	case theme.ColorNameForeground:
		return nrgba(0xe4, 0xe1, 0xd4, 0xff)
	case theme.ColorNameSuccess:
		return nrgba(0x3d, 0xd6, 0x86, 0xff)
	case theme.ColorNameWarning:
		return nrgba(0xf0, 0xc1, 0x4a, 0xff)
	case theme.ColorNameError:
		return nrgba(0xe2, 0x6d, 0x64, 0xff)
	case theme.ColorNamePlaceHolder:
		return nrgba(0x8f, 0x99, 0x8c, 0xff)
	case theme.ColorNamePrimary, colorNameSection:
		return nrgba(0xd9, 0xb8, 0x6e, 0xff)
	case theme.ColorNameForegroundOnPrimary:
		return nrgba(0x17, 0x21, 0x1c, 0xff)
	case colorNameBrand, theme.ColorNameHyperlink:
		return nrgba(0x2f, 0xa1, 0xce, 0xff)
	case theme.ColorNameInputBackground:
		return nrgba(0x13, 0x1c, 0x17, 0xff)
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return nrgba(0x3a, 0x4a, 0x40, 0xff)
	case theme.ColorNameFocus:
		return nrgba(0xd9, 0xb8, 0x6e, 0x66)
	case theme.ColorNameHover:
		return nrgba(0xff, 0xff, 0xff, 0x14)
	case theme.ColorNamePressed:
		return nrgba(0x00, 0x00, 0x00, 0x28)
	case theme.ColorNameSelection:
		return nrgba(0xd9, 0xb8, 0x6e, 0x55)
	case theme.ColorNameShadow:
		return nrgba(0x00, 0x00, 0x00, 0x66)
	case theme.ColorNameScrollBar:
		return nrgba(0xff, 0xff, 0xff, 0x55)
	case theme.ColorNameScrollBarBackground:
		return nrgba(0x13, 0x1c, 0x17, 0xff)
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (look) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (look) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (look) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 4
	case theme.SizeNameInputRadius:
		return 6
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameHeadingText:
		return 26
	case theme.SizeNameSubHeadingText:
		return 20
	default:
		return theme.DefaultTheme().Size(name)
	}
}

func nrgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}
