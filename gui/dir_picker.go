/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Utility functions for Fyne directory-related dialogs.
 *-----------------------------------------------------------------*/
package gui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Show a directory picker and if a directory is chosen, store it
 * in the label.
 *
 * @param w fyne.Window  Parent window
 * @param h widget.Label Label GUI element where the selected directory will be saved.
 */
func ShowDirectoryPicker(w fyne.Window, h *widget.Label) {
	dialog.ShowFolderOpen(func(dir fyne.ListableURI, err error) {
		chosenDir := "NoPathYet"
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if dir == nil {
			log.Print("No directory chosen")
		} else {
			log.Print("Chosen directory: ", dir.Path())
			chosenDir = dir.Path()
			if h != nil {
				h.SetText(chosenDir)
			}
		}

	}, w)
}
