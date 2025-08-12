/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * A custom Fyne light theme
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
var _ fyne.Theme = (*PhotoQLightTheme)(nil)

type PhotoQLightTheme struct{}

func (m PhotoQLightTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantLight {
		switch name {
		// add more to customize theme
		case theme.ColorNameBackground:
			return color.RGBA{255, 200, 165, 1}

		case theme.ColorNamePrimary:
			return color.RGBA{R: 0x80, G: 0x80, B: 0xFF, A: 0xFF} // custom primary color

		case theme.ColorNameDisabled:
			return color.RGBA{R: 0x6c, G: 0xb8, B: 0xff, A: 0xFA}

		case theme.ColorNamePlaceHolder:
			return color.RGBA{R: 0x6c, G: 0xb8, B: 0xff, A: 0xFb}

		//case theme.ColorNameFocus:
		//case theme.ColorNameForegroundOnWarning:
		//return color.RGBA{R: 0xff, G: 0x6b, B: 0xd8, A: 0xFA}

		default:
			//return theme.DarkTheme().Color(name, variant) // fallback to dark colors
			return color.Black
		}
	}

	/*
		if name == theme.ColorNameBackground {
			if variant == theme.VariantLight {
				//return color.White
				return color.RGBA{255, 200, 165, 1}
			}
			return color.Black
			//return color.White
		}
	*/
	return theme.DefaultTheme().Color(name, variant)
}
func (m PhotoQLightTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	if name == theme.IconNameHome {
		return fyne.NewStaticResource("myHome", theme.BrokenImageIcon().Content())
	}

	return theme.DefaultTheme().Icon(name)
}
func (m PhotoQLightTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m PhotoQLightTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
