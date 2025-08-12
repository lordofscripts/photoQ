/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * This Gadget manages both the Date & Time entry widgets of the
 * main application form.
 *-----------------------------------------------------------------*/
package main

import (
	"lordofscripts/photoQ/gui"
	"lordofscripts/photoQ/internal/logx"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var _ IGadget = (*DateTimeGadget)(nil)
var _ IUx = (*DateTimeUI)(nil)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type DateTimeGadget struct {
	eggs      *GadgetEgg
	validTime bool
	validDate bool
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * (Widgets) The 3 read-only LED indicators on Top Box
 */
type DateTimeUI struct {
	dateInput *widget.Entry
	timeInput *widget.Entry
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newDateTimeGadget(allWidgets *GadgetEgg) *DateTimeGadget {
	return &DateTimeGadget{
		eggs:      allWidgets,
		validTime: false,
		validDate: false}
}

func newDateTimeUI() *DateTimeUI {
	logx.Ctor()

	return &DateTimeUI{
		dateInput: nil,
		timeInput: nil,
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *DateTimeGadget) HasMenu() bool           { return false }
func (g *DateTimeGadget) ComposeMenu() *fyne.Menu { return nil }

/**
 * Widget creation
 */
func (g *DateTimeGadget) Define() IGadget {
	logx.Enter()
	// ======= Date & Time entries (no native pickers in Fyne) =======
	// @audit I think now there are native DateTime pickers in Fyne
	g.eggs.DateTime.dateInput = widget.NewEntry()
	g.eggs.DateTime.dateInput.SetPlaceHolder("YYYY-MM-DD")

	g.eggs.DateTime.timeInput = widget.NewEntry()
	g.eggs.DateTime.timeInput.SetPlaceHolder("HH:MM:SS")

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *DateTimeGadget) Refine() IGadget {
	logx.Enter()
	const RE_DATE = `^([12][90]\d{2}-[01]\d-[0123]\d)$` // YYYY-MM-DD
	g.eggs.DateTime.dateInput.Validator = validation.NewRegexp(RE_DATE, "YYYY-MM-DD")
	g.eggs.DateTime.dateInput.SetOnValidationChanged(g.onValidatedDateCB)

	// @note validation.NewTime() is triggered on every new rune. Regexp not.
	//g.eggs.DateTime.timeInput.Validator = validation.NewTime("15:04:05")
	const RE_TIME = `^([012]\d:[012345]\d:[012345]\d)$` // HH:MM:SS
	g.eggs.DateTime.timeInput.Validator = validation.NewRegexp(RE_TIME, "HH:MM:SS")
	g.eggs.DateTime.timeInput.SetOnValidationChanged(g.onValidatedTimeCB)

	logx.Leave()
	return g
}

/**
* Packs widgets into a container
 */
func (g *DateTimeGadget) Compose() *fyne.Container {
	logx.Enter()
	dateBox := container.NewVBox(
		widget.NewLabel("Date (YYYY-MM-DD)"),
		g.eggs.DateTime.dateInput,
	)
	timeBox := container.NewVBox(
		widget.NewLabel("Time (HH:MM:SS)"),
		g.eggs.DateTime.timeInput,
	)

	logx.Leave()
	return container.NewHBox(dateBox, layout.NewSpacer(), timeBox)
}

/**
 * Clear all gadget widgets
 */
func (g *DateTimeGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.DateTime.Clear()
}

func (u *DateTimeUI) Clear() {
	u.dateInput.SetText("")
	u.timeInput.SetText("")
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

// ºEntry        {Date}             [none]
//
//	    🛈  Date in YYYY-MM-DD format
//	    ⟫   None
//				🢰 Must be in HH:MM:SS format
//	    			🡆 Update TimeLED
func (g *DateTimeGadget) onValidatedDateCB(err error) {
	logx.EventEnter()
	logx.OnValidating()

	// update Fyne error indicator
	g.eggs.DateTime.dateInput.SetValidationError(err)
	// the state is shared Date & Time
	g.validDate = err == nil
	// Update LED indicator. Depends on both Date & Time inputs
	state := gui.IndicatorUnset
	if g.validDate && g.validTime {
		state = gui.IndicatorChecked
	} else if !g.validDate && !g.validTime {
		state = gui.IndicatorUnchecked
	}

	g.eggs.CascadeTri(WIDGET_LED_DATE, state)        // 🡆 Update TimeLED
	g.eggs.CascadeBool(WIDGET_FNP_DATE, g.validDate) // 🡆 Update DateFNP

	logx.EventLeave()
}

// ºEntry        {Time}             [none]
//
//	    🛈  Time in HH:MM:SS format
//	    ⟫   None
//				🢰 Must be in HH:MM:SS format
//	    			🡆 Update TimeLED
func (g *DateTimeGadget) onValidatedTimeCB(err error) {
	logx.EventEnter()
	logx.OnValidating()

	// update Fyne error indicator
	g.eggs.DateTime.timeInput.SetValidationError(err)
	// the state is shared Date & Time
	g.validTime = err == nil
	// Update LED indicator. Depends on both Date & Time inputs
	state := gui.IndicatorUnset
	if g.validDate && g.validTime {
		state = gui.IndicatorChecked
	} else if !g.validDate && !g.validTime {
		state = gui.IndicatorUnchecked
	}
	g.eggs.CascadeTri(WIDGET_LED_DATE, state)        // 🡆 Update TimeLED
	g.eggs.CascadeBool(WIDGET_FNP_TIME, g.validDate) // 🡆 Update TimeFNP

	logx.EventLeave()
}
