/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * A QCode R/O entry that displays the currently composed QCode based
 * on the Taxonomy selectors, and a Button to apply that QCode to
 * the currently selected file. The apply button is only enabled IF
 * a file is selected.
 *-----------------------------------------------------------------*/
package main

import (
	"fmt"
	photoq "lordofscripts/photoQ"
	"lordofscripts/photoQ/internal/logx"
	"os"
	"path"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var _ IGadget = (*QApplyGadget)(nil)
var _ IUx = (*QApplyUI)(nil)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type QApplyGadget struct {
	eggs   *GadgetEgg
	parent fyne.Window
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * (Widgets) The 3 read-only LED indicators on Top Box
 */
type QApplyUI struct {
	qCodeRO     *widget.Entry
	applyButton *widget.Button
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newQApplyGadget(allWidgets *GadgetEgg, window fyne.Window) *QApplyGadget {
	return &QApplyGadget{eggs: allWidgets, parent: window}
}

func newQApplyUI() *QApplyUI {
	logx.Ctor()

	return &QApplyUI{
		qCodeRO:     nil,
		applyButton: nil,
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *QApplyGadget) HasMenu() bool           { return false }
func (g *QApplyGadget) ComposeMenu() *fyne.Menu { return nil }

/**
 * DESCR
 * @params a (type):
 * @returns
 */
/**
 * Widget creation
 */
func (g *QApplyGadget) Define() IGadget {
	logx.Enter()

	// ======= Apply QCode ========
	// The next is for the built-in Photo Taxonomy only
	//const RE_QCODE = `(?i)^(Q[ACDMPCZ][DFGHLNPT][A-Za-z]\d[EHLSTZ][DNAX])$` // @note must be the same as in PhotoQ.Parse!
	// @note If we have user-imported taxonomy then we cannot be too specific.
	const RE_QCODE = `(?i)^(Q[A-Z][A-Z][A-Z]\d[A-Z][A-Z])$` // @note must be the same as in PhotoQ.Parse!
	g.eggs.QApply.qCodeRO = widget.NewEntry()
	g.eggs.QApply.qCodeRO.Validator = validation.NewRegexp(RE_QCODE, "Invalid format")
	g.eggs.QApply.qCodeRO.SetPlaceHolder("Qxxxxxx")
	g.eggs.QApply.qCodeRO.SetText("")

	g.eggs.QApply.applyButton = widget.NewButtonWithIcon("Apply QCode",
		fyne.NewStaticResource("apply", theme.ContentAddIcon().Content()),
		g.onApplyCB)

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *QApplyGadget) Refine() IGadget {
	logx.Enter()

	g.eggs.QApply.qCodeRO.Disable()
	g.eggs.QApply.qCodeRO.SetOnValidationChanged(g.onValidatedQCodeCB)

	g.eggs.QApply.applyButton.Disable() // until que QCode is complete and valid

	logx.Leave()
	return g
}

/**
* Packs widgets into a container
 */
func (g *QApplyGadget) Compose() *fyne.Container {
	logx.Enter()

	applyBox := container.NewGridWithColumns(2,
		g.eggs.QApply.qCodeRO,
		g.eggs.QApply.applyButton)

	logx.Leave()
	return applyBox
}

/**
 * Clear all gadget widgets
 */
func (g *QApplyGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.QApply.Clear()
}

func (u *QApplyUI) Clear() {
	u.qCodeRO.SetText("")
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * Trigger   : QCode (read-only) data entry Validation
 * Condition : QCode must have valid format
 * Action    : update global flag vier
 */
func (g *QApplyGadget) onValidatedQCodeCB(err error) { //@audit Never gets called!
	logx.EventEnter()
	logx.OnValidating()

	// set/clear the widget's error indicator
	g.eggs.QApply.qCodeRO.SetValidationError(err)

	if g.eggs.Data.ChosenFilepath == "" {
		// no known file, the QCodeVisual indicator is ours
		g.eggs.CascadeBool(WIDGET_FNP_CODE, err == nil)
		g.eggs.CascadeBool(WIDGET_APPLY_BUTTON, false)
	} else {
		g.eggs.CascadeBool(WIDGET_APPLY_BUTTON, err == nil)
	}

	// the LED indicator is always updated
	g.eggs.CascadeBool(WIDGET_LED_CODE, err == nil)

	logx.EventLeave()
}

/**
 * Trigger   :
 * Condition :  · "ApplyQ" button is enabled which only happens when...
 *				· associated "QCode" R/O entry has positive validation.
 *				· CurrentFilename is known.
 * Action    : update Concat or display error icon
 */
func (g *QApplyGadget) onApplyCB() {
	logx.EventEnter()
	logx.OnClick()

	var noWayToHaveSequence bool = false
	oldFilePath := g.eggs.File.currentFile.Text
	if g.eggs.Data.ChosenFilepath != "" {
		// can only apply if there is a known file to apply it to.
		newQCode := g.eggs.QApply.qCodeRO.Text
		logx.Printf("applyQCode %s to %s", newQCode, oldFilePath)
	} else {
		noWayToHaveSequence = true // no filename, no sequence
	}

	// (b) compose a filename per the user input
	candidate := photoq.NewPhotoQ() // non-strict version
	var have photoq.PhotoQFlag = photoq.PhotoQFlagNone

	// (b.1) FN.Prefix
	if g.eggs.Prefix.selector.Selected != CUSTOM_PREFIX {
		candidate.Prefix = g.eggs.Prefix.selector.Selected
		g.eggs.Data.NameItems.Prefix = g.eggs.Prefix.selector.Selected //@audit needed?
	} else {
		candidate.Prefix = g.eggs.Prefix.customEntry.Text
		g.eggs.Data.NameItems.Prefix = g.eggs.Prefix.customEntry.Text
	}
	if candidate.Prefix != "" {
		have |= photoq.PhotoQFlagPrefix
	}

	// @todo (would be nice to have inter-gadget queries)
	// (b.2) FN.Date
	if g.eggs.DateTime.dateInput.Validate().Error() == "" {
		have |= photoq.PhotoQFlagDate
		candidate.Date = g.eggs.DateTime.dateInput.Text
	}

	// (b.3) FN.Time
	if g.eggs.DateTime.timeInput.Validate().Error() == "" {
		have |= photoq.PhotoQFlagTime
		candidate.Date = g.eggs.DateTime.timeInput.Text
	}

	// (b.4) FN.Sequence @note we don't have input, derive from filename
	if !noWayToHaveSequence {
		if g.eggs.Data.NameItems.Sequence != "" {
			have |= photoq.PhotoQFlagSequence
			candidate.Sequence = g.eggs.Data.NameItems.Sequence
		}
	}

	// (b.5) QCode composed rather than from filename (if any).
	//		 Since we are here, it must be valid.
	have |= photoq.PhotoQFlagQCode
	candidate.QCode = g.eggs.QApply.qCodeRO.Text

	// (b.6) Extension
	if !noWayToHaveSequence {
		if g.eggs.Data.NameItems.Ext != "" {
			have |= photoq.PhotoQFlagExt
			candidate.Ext = g.eggs.Data.NameItems.Ext
		}
	}

	genFilename := candidate.SmartFilename()
	logx.Printf("Generated smart filename: %s", genFilename)

	// (c) Confirm this is what they want
	var yesDoIt bool = false
	dialog.ShowConfirm("Apply QCode?",
		fmt.Sprintf("Change filename to %s", genFilename),
		func(yes bool) { yesDoIt = yes },
		g.parent)

	logx.Printf("user chose to apply Q and change filename: %t", yesDoIt)

	// (d) Perform filesystem operation
	if yesDoIt {
		fileDir := path.Dir(oldFilePath)
		newFQFN := path.Join(fileDir, genFilename)
		logx.Print("applying new name ", newFQFN)

		if err := os.Rename(oldFilePath, newFQFN); err != nil {
			dialog.ShowError(err, g.parent)
		} else {
			baseName := path.Base(oldFilePath)
			message := fmt.Sprintf("Applied QCode '%s'\nto file %s\nbecame %s", candidate.QCode, baseName, newFQFN)
			dialog.ShowInformation("Success", message, g.parent)
		}
	}

	logx.EventLeave()
}

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/
