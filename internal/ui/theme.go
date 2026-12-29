package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// arkTheme applies The ARK's own palette (the same tokens CoreVault itself
// uses -- see docs/design-system in the CoreVault repo) on top of Fyne's
// built-in dark theme, which supplies everything this doesn't override
// (fonts, icons, sizes, and any colour name not listed below). The goal is
// that this app, and every engineer app built after it, looks like it
// belongs to the same product family as CoreVault rather than looking like
// a generic desktop tool.
type arkTheme struct{}

// The ARK's palette. Kept as plain hex-derived values here rather than
// imported from anywhere, since this is a different codebase/language
// (Go/Fyne, not the web app's CSS) -- if CoreVault's tokens ever change,
// these should be updated to match by hand.
var (
	arkCyan     = color.NRGBA{R: 0x00, G: 0xe7, B: 0xf0, A: 0xff} // --cv-cyan
	arkBlue     = color.NRGBA{R: 0x08, G: 0x7c, B: 0xff, A: 0xff} // --cv-blue
	arkAction   = color.NRGBA{R: 0x0b, G: 0x5f, B: 0xd9, A: 0xff} // --cv-action / --cv-accent
	arkSidebar  = color.NRGBA{R: 0x07, G: 0x0c, B: 0x26, A: 0xff} // --cv-sidebar (deep navy background)
	arkRaised   = color.NRGBA{R: 0x0f, G: 0x1a, B: 0x45, A: 0xff} // --cv-sidebar-raised (panels, inputs)
	arkText     = color.NRGBA{R: 0xe8, G: 0xee, B: 0xff, A: 0xff} // --cv-sidebar-text
	arkMuted    = color.NRGBA{R: 0xa9, G: 0xb6, B: 0xdc, A: 0xff} // --cv-sidebar-muted
	arkOnAction = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff} // --cv-on-action
	arkHover    = color.NRGBA{R: 0x16, G: 0x2a, B: 0x66, A: 0xff} // a touch lighter than arkRaised
)

func (arkTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return arkSidebar
	case theme.ColorNameForeground:
		return arkText
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus, theme.ColorNameSelection:
		return arkAction
	case theme.ColorNameButton:
		return arkAction
	case theme.ColorNameForegroundOnPrimary:
		return arkOnAction
	case theme.ColorNameHover:
		return arkHover
	case theme.ColorNamePressed:
		return arkBlue
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground, theme.ColorNameHeaderBackground:
		return arkRaised
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return arkRaised
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return arkMuted
	case theme.ColorNameScrollBar:
		return arkCyan
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (arkTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (arkTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (arkTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
