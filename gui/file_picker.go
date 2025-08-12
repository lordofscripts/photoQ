/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Utility functions to deal with Fyne File-related dialogs.
 *-----------------------------------------------------------------*/
package gui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

func ShowFilePickerAsync(w fyne.Window, h *widget.Label) string {
	var chosenFile string
	log.Print("ENTER gui.ShowFilePicker")
	dialog.ShowFileOpen(func(f fyne.URIReadCloser, err error) {
		chosenFile = "NoFileYet"
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if f == nil { // user cancelled or selected nothing
			return
		}

		chosenFile = f.URI().Path()
		if h != nil {
			h.SetText(f.URI().Name())
		}
	}, w)

	log.Print("LEFT gui.ShowFilePicker ", chosenFile)
	return chosenFile
}

/**
 * @note ShowFileOpen() is async, so upon exit of this function the chosen filename is
 * NOT known. But asynchronously, IF the dialog.ShowFileOpen() is not cancelled, we
 * set the text on the provided DynamicLabel{} which is supposedly rigged by the caller
 * with a DynamicLabel.OnChange() callback. That's how the calling application gets
 * notified of the change of filename.
 */
func ShowFilePickerAsyncExt(w fyne.Window, h *DynamicLabel) {
	log.Print("ENTER gui.ShowFilePickerExt")
	dialog.ShowFileOpen(func(f fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if f == nil { // user cancelled or selected nothing
			return
		}

		if h != nil {
			h.SetText(f.URI().Name()) // triggers DynamicLabel.OnChanged
		}
	}, w)

	log.Print("LEFT gui.ShowFilePickerExt")
}

/**
 * File | Open
 * Show a File Open dialog on the selected window with the specified file extension filter,
 * and if the user selects any file (no cancellation), invoke the onFileSelected callback
 * with the URI of the selected file.
 */
func FilePickerAsync(window fyne.Window, extFilter []string, title string, onFileSelected func(fyne.URI)) {
	filter := storage.NewExtensionFileFilter(extFilter)
	dlg := dialog.NewFileOpen(
		func(uc fyne.URIReadCloser, err error) {
			if err != nil {
				log.Println("Error:", err)
				return
			}
			if uc != nil {
				// Get the file name without opening it
				uri := uc.URI()
				uc.Close() // Close the URIReadCloser

				if onFileSelected != nil {
					onFileSelected(uri)
				} else {
					log.Print("FilePickerAsync without notifier is senseless")
				}
			}
		},
		window)
	dlg.SetFilter(filter) // Set filter to only show JSON files
	dlg.SetTitleText(title)
	dlg.Show()
}

/**
 * File | Save
 * Show a File Open dialog on the selected window with the specified file extension filter,
 * and if the user selects any file (no cancellation), invoke the onFileSelected callback
 * with the URI of the selected file.
 */
func FileSaveAsync(window fyne.Window, extFilter []string, title string, onFileSelected func(fyne.URI)) {
	filter := storage.NewExtensionFileFilter(extFilter)
	dlg := dialog.NewFileSave(
		func(uc fyne.URIWriteCloser, err error) {
			if err != nil {
				log.Println("Error:", err)
				return
			}
			if uc != nil {
				filename := uc.URI()
				uc.Close() // Close the URIWriteCloser

				if onFileSelected != nil {
					onFileSelected(filename)
				}
			}
		},
		window)
	dlg.SetFilter(filter) // Set filter to only show JSON files
	dlg.SetTitleText(title)
	dlg.Show()

}
