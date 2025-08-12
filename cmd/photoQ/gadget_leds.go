/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * This Gadget manages the 3 tri-state LEDs at the top of the form
 * which are visual indicators of the validity of the file, date/time
 * and Q-Code.
 *-----------------------------------------------------------------*/
package main

import (
	"lordofscripts/photoQ/gui"
	"lordofscripts/photoQ/internal/logx"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var _ IGadget = (*LedsGadget)(nil)
var _ IUx = (*LedUI)(nil)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type LedsGadget struct {
	eggs *GadgetEgg
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * (Widgets) The 3 read-only LED indicators on Top Box
 */
type LedUI struct {
	fileLED      *gui.LedLabel
	timestampLED *gui.LedLabel
	qcodeLED     *gui.LedLabel
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newLedGadget(allWidgets *GadgetEgg) *LedsGadget {
	return &LedsGadget{eggs: allWidgets}
}

func newLedsUI() *LedUI {
	logx.Ctor()

	return &LedUI{
		fileLED:      nil,
		timestampLED: nil,
		qcodeLED:     nil,
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *LedsGadget) HasMenu() bool           { return false }
func (g *LedsGadget) ComposeMenu() *fyne.Menu { return nil }

/**
 * DESCR
 * @params a (type):
 * @returns
 */
/**
 * Widget creation
 */
func (g *LedsGadget) Define() IGadget {
	logx.Enter()

	g.eggs.LEDS.fileLED = gui.NewLedLabel("File")
	g.eggs.LEDS.timestampLED = gui.NewLedLabel("Date/Time")
	g.eggs.LEDS.qcodeLED = gui.NewLedLabel("QCode")

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *LedsGadget) Refine() IGadget {
	return g
}

/**
* Packs widgets into a container
 */
func (g *LedsGadget) Compose() *fyne.Container {
	logx.Enter()
	// (a) The checkbox group to visualize the named file components
	// pack them horizontally
	hbox := container.NewHBox(
		g.eggs.LEDS.fileLED,
		layout.NewSpacer(),
		g.eggs.LEDS.timestampLED,
		layout.NewSpacer(),
		g.eggs.LEDS.qcodeLED)

	logx.Leave()
	return hbox
}

/**
 * Clear all gadget widgets
 */
func (g *LedsGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.LEDS.Clear()
}

func (u *LedUI) Clear() {
	u.fileLED.SetState(gui.IndicatorUnset)
	u.timestampLED.SetState(gui.IndicatorUnset)
	u.qcodeLED.SetState(gui.IndicatorUnset)
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/
