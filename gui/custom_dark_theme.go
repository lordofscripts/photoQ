/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * A customized Fyne Dark Theme
 *-----------------------------------------------------------------*/
package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

/* ----------------------------------------------------------------
 *					C U S T O M   T H E M E
 * ----------------------------------------------------------------*/
var _ fyne.Theme = (*PhotoQDarkTheme)(nil)

type PhotoQDarkTheme struct{}

/**
 * Check the color and the variant (Light|Dark) and return an appropriate color.
 */
func (m PhotoQDarkTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantDark {
		switch name {
		// add more to customize theme
		case theme.ColorNameBackground:
			//return color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xFF} // darker background
			return color.RGBA{R: 0x00, G: 0x30, B: 0x39, A: 0xFF}

		case theme.ColorNamePrimary:
			return color.RGBA{R: 0x80, G: 0x80, B: 0xFF, A: 0xFF} // custom primary color

		default:
			return theme.DarkTheme().Color(name, variant) // fallback to dark colors
		}
	}

	// VariantLight or any other then fallback
	return theme.DefaultTheme().Color(name, variant)
}
func (m PhotoQDarkTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	if name == theme.IconNameHome {
		return fyne.NewStaticResource("myHome", theme.BrokenImageIcon().Content())
	}

	return theme.DefaultTheme().Icon(name)
}
func (m PhotoQDarkTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m PhotoQDarkTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
