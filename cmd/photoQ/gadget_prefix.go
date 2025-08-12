/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Prefix gadget is composed of a Prefix Selector (dropdown) &
 * custom Prefix Entry.
 *-----------------------------------------------------------------*/
package main

import (
	photoq "lordofscripts/photoQ"
	"lordofscripts/photoQ/internal/logx"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

const CUSTOM_PREFIX = "CUSTOM"

var _ IGadget = (*PrefixGadget)(nil)
var _ IUx = (*PrefixUI)(nil)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type PrefixGadget struct {
	eggs *GadgetEgg
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * (Widgets) The 3 read-only LED indicators on Top Box
 */
type PrefixUI struct {
	selector    *widget.Select
	customEntry *widget.Entry
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newPrefixGadget(allWidgets *GadgetEgg) *PrefixGadget {
	return &PrefixGadget{eggs: allWidgets}
}

func newPrefixUI() *PrefixUI {
	logx.Ctor()

	return &PrefixUI{
		selector:    nil,
		customEntry: nil,
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *PrefixGadget) HasMenu() bool           { return false }
func (g *PrefixGadget) ComposeMenu() *fyne.Menu { return nil }

/**
 * Widget creation
 */
func (g *PrefixGadget) Define() IGadget {
	logx.Enter()

	// ======= Photo prefix: Selection or Custom =======
	g.eggs.Prefix.selector = widget.NewSelect(photoq.PhotoPrefixes, g.onSelectedPrefixCB)
	g.eggs.Prefix.selector.PlaceHolder = "Select prefix"

	g.eggs.Prefix.customEntry = widget.NewEntry()
	g.eggs.Prefix.customEntry.Disable() // disabled until CUSTOM selected
	g.eggs.Prefix.customEntry.SetPlaceHolder("Enter custom prefix")

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *PrefixGadget) Refine() IGadget {
	return g
}

/**
* Packs widgets into a container
 */
func (g *PrefixGadget) Compose() *fyne.Container {
	logx.Enter()

	prefixBox := container.NewVBox(
		widget.NewLabel("Photo Prefix"),
		g.eggs.Prefix.selector,
		g.eggs.Prefix.customEntry,
	)

	logx.Leave()
	return prefixBox
}

/**
 * Clear all gadget widgets
 */
func (g *PrefixGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.Prefix.Clear()
}

func (u *PrefixUI) Clear() {
	u.customEntry.SetText("")
	u.selector.ClearSelected()
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * Trigger   : Prefix selected index changed
 * Condition : value changed
 * Action    : Update QCode entry
 */
func (g *PrefixGadget) onSelectedPrefixCB(s string) {
	logx.EventEnter()
	logx.OnChanged()

	if s == CUSTOM_PREFIX {
		g.eggs.Prefix.customEntry.Enable()
	} else {
		g.eggs.Prefix.customEntry.Disable()
	}

	// @note If there is a file chosen in CurrentFile then the indicator
	// is for THAT only. If no file is chosen, then the indicator
	// is for the user input from the form.
	if g.eggs.Data.ChosenFilepath == "" {
		// even if empty because the prefix can be ""
		g.eggs.File.nameVisual.Prefix.SetChecked(true)
	}

	logx.EventLeave()
}
