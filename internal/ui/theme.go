package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// arkTheme applies The ARK's own palette (the same tokens CoreVault itself
// uses -- see docs/design-system in the CoreVault repo) on top of Fyne's
// built-in theme, which supplies everything this doesn't override (fonts,
// icons, sizes, and any colour name not listed below). The goal is that
// this app, and every engineer app built after it, looks like it belongs
// to the same product family as CoreVault rather than looking like a
// generic desktop tool.
//
// light switches between The ARK's dark palette (the original, and still
// the default) and a light counterpart -- deliberately picked by the user
// via Settings rather than following the OS's own light/dark setting, so
// it stays put across launches and doesn't depend on the machine's own
// theme setting.
type arkTheme struct {
	light bool
}

// The ARK's palette. Kept as plain hex-derived values here rather than
// imported from anywhere, since this is a different codebase/language
// (Go/Fyne, not the web app's CSS) -- if CoreVault's tokens ever change,
// these should be updated to match by hand.
var (
	// Brand/accent colors -- the same in both light and dark, so the app
	// still reads as The ARK regardless of which mode is active.
	arkCyan     = color.NRGBA{R: 0x00, G: 0xe7, B: 0xf0, A: 0xff} // --cv-cyan
	arkBlue     = color.NRGBA{R: 0x08, G: 0x7c, B: 0xff, A: 0xff} // --cv-blue
	arkAction   = color.NRGBA{R: 0x0b, G: 0x5f, B: 0xd9, A: 0xff} // --cv-action / --cv-accent
	arkOnAction = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff} // --cv-on-action

	// Dark palette (the original default).
	arkSidebar = color.NRGBA{R: 0x07, G: 0x0c, B: 0x26, A: 0xff} // --cv-sidebar (deep navy background)
	arkRaised  = color.NRGBA{R: 0x0f, G: 0x1a, B: 0x45, A: 0xff} // --cv-sidebar-raised (panels, inputs)
	arkText    = color.NRGBA{R: 0xe8, G: 0xee, B: 0xff, A: 0xff} // --cv-sidebar-text
	arkMuted   = color.NRGBA{R: 0xa9, G: 0xb6, B: 0xdc, A: 0xff} // --cv-sidebar-muted
	arkHover   = color.NRGBA{R: 0x16, G: 0x2a, B: 0x66, A: 0xff} // a touch lighter than arkRaised

	// Light palette -- a plain, high-contrast counterpart. Not yet backed
	// by a CoreVault-published light token set, so these are a reasonable
	// baseline (white/near-white surfaces, dark text, the same accent
	// blue) rather than a design-approved palette; worth revisiting if
	// CoreVault defines its own light tokens later. Kept identical across
	// every ARK Toolbox app so switching apps doesn't change the look.
	arkBgLight     = color.NRGBA{R: 0xf7, G: 0xf8, B: 0xfc, A: 0xff}
	arkRaisedLight = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	arkTextLight   = color.NRGBA{R: 0x12, G: 0x16, B: 0x2b, A: 0xff}
	arkMutedLight  = color.NRGBA{R: 0x5c, G: 0x64, B: 0x80, A: 0xff}
	arkHoverLight  = color.NRGBA{R: 0xe6, G: 0xea, B: 0xf5, A: 0xff}
	arkBorderLight = color.NRGBA{R: 0xdc, G: 0xe0, B: 0xec, A: 0xff}
)

func (t arkTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		if t.light {
			return arkBgLight
		}
		return arkSidebar
	case theme.ColorNameForeground:
		if t.light {
			return arkTextLight
		}
		return arkText
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus, theme.ColorNameSelection:
		return arkAction
	case theme.ColorNameButton:
		return arkAction
	case theme.ColorNameForegroundOnPrimary:
		return arkOnAction
	case theme.ColorNameHover:
		if t.light {
			return arkHoverLight
		}
		return arkHover
	case theme.ColorNamePressed:
		return arkBlue
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground, theme.ColorNameHeaderBackground:
		if t.light {
			return arkRaisedLight
		}
		return arkRaised
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		if t.light {
			return arkBorderLight
		}
		return arkRaised
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		if t.light {
			return arkMutedLight
		}
		return arkMuted
	case theme.ColorNameScrollBar:
		return arkCyan
	default:
		if t.light {
			return theme.DefaultTheme().Color(name, theme.VariantLight)
		}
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
