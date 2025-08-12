/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * A Gadget is a composite widget with integrated actions and events.
 * A GadgetEgg is a holder of native & custom widgets used by Gadgets.
 *-----------------------------------------------------------------*/
package main

import (
	"log"
	photoq "lordofscripts/photoQ"
	"lordofscripts/photoQ/gui"
	dataq "lordofscripts/photoQ/internal/dataQ"
	"lordofscripts/photoQ/internal/logx"
	"strings"

	"fyne.io/fyne/v2"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

const ( // @note This block declares the IDs of the Global widgets used in Cascade operations.
	MENU_TOP_FILE    = "File"
	MENU_TOP_ACTIONS = "Actions"

	// string types
	WIDGET_FILENAME = "filename"
	WIDGET_DATE     = "date"
	WIDGET_TIME     = "time"
	// TriState types
	WIDGET_LED_FILE = "fileLED"
	WIDGET_LED_DATE = "dateLED"
	WIDGET_LED_CODE = "codeLED"

	WIDGET_FNP_PREFIX = "prefixFNP"
	WIDGET_FNP_DATE   = "dateFNP"
	WIDGET_FNP_TIME   = "timeFNP"
	WIDGET_FNP_SEQN   = "seqFNP"
	WIDGET_FNP_CODE   = "codeFNP"
	WIDGET_FNP_EXT    = "extFNP"

	WIDGET_PFX_SELECT = "selectPFX" // predefined Prefix
	WIDGET_PFX_ENTRY  = "entryPFX"  // custom Prefix

	WIDGET_TAX_SOURCE      = "sourceTAX"
	WIDGET_TAX_CATEGORY    = "categoryTAX"
	WIDGET_TAX_SUBCATEGORY = "subcategoryTAX"
	WIDGET_TAX_VARIANT     = "variantTAX"
	WIDGET_TAX_MODIFIER    = "modifierTAX"
	WIDGET_TAX_EXTRA       = "extraTAX"

	WIDGET_APPLY_QCODE  = "entryAPLY"  // R/O QCode reflecting chosen Taxonomy
	WIDGET_APPLY_BUTTON = "buttonAPLY" // [filenameChosen] to apply the QCode to filename
)

var globalEggs *GadgetEgg

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/**
 * This interface is implemented by all Gadgets and used in GUI operations.
 * A Gadget is a Composite Widget (not a custom widget!) that are related
 * to each other by application logic. It helps compartabelize responsability.
 */
type IGadget interface {
	/**
	 * Whether the gadget has or manages a Top-Level menu or Menu Items.
	 * If this returns true, make sure to call ComposeMenu()
	 */
	HasMenu() bool

	/**
	 * Composes a Top-Level menu managed by the gadget with its child
	 * menu items. Either the gadget inserts them into the Egg's AllMenu
	 * in which case it must return null, or it doesn't use the AllMenu
	 * and simply returns the composed top-level menu for the application
	 * to add them elsewhere.
	 */
	ComposeMenu() *fyne.Menu

	/**
	 * Widget creation
	 */
	Define() IGadget

	/**
	 * Further widget refinements for their initial state such as
	 * Enable/Disable or wiring up events such as OnValidate, OnChange,
	 * OnClick, etc.
	 */
	Refine() IGadget

	/**
	 * Packs widgets into a composite container that will be used by
	 * the caller during final window layout.
	 */
	Compose() *fyne.Container

	/**
	 * Clear all gadget widgets
	 */
	ClearAll()
}

type IUx interface {
	Clear()
}

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type GadgetEgg struct {
	// GUI Menus
	AllMenus *gui.MenuNest

	// GUI-related objects : Status
	File *FileUI
	LEDS *LedUI
	// GUI-related objects : User Input
	Prefix   *PrefixUI
	DateTime *DateTimeUI
	Taxonomy *TaxonomyUI
	QApply   *QApplyUI

	allGagdets []IGadget

	// Global data objects
	Data *DataEgg
}

/**
 * All global data objects needed across application
 */
type DataEgg struct {
	NameItems      *photoq.PhotoQ // the decomposed filename
	ChosenFilepath string         // set only through File|Open
	ComposedQ      *dataq.QCode
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

/**
 *   A GadgetEgg is a nest where all Widgets are declared for use
 * across the application. Widgets that are not accessed in other
 * parts of the application should not be here.
 *	 It also contains a Data egg which contain global GUI data.
 * @note Update this constructor accordingly!
 */
func newGadgetEgg() *GadgetEgg {
	egg := &GadgetEgg{
		AllMenus: gui.NewMenuNest(),
		// GUI Widgets only
		File:     newFileUI(),
		LEDS:     newLedsUI(),
		Prefix:   newPrefixUI(),
		DateTime: newDateTimeUI(),
		Taxonomy: newTaxonomyUI(),
		QApply:   newQApplyUI(),

		allGagdets: make([]IGadget, 0), // once registered in IGadget.Define()

		// Data only
		Data: newDataEgg(),
	}
	return egg
}

func newDataEgg() *DataEgg {
	return &DataEgg{
		NameItems:      photoq.NewPhotoQ().Requires(photoq.PhotoQFlagStrict),
		ChosenFilepath: "",
		ComposedQ:      dataq.NewQCode(), //@audit depends on QCode template (Pic, Doc, Folder)
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * Reset the entire form to a clean slate
 */
func (e *GadgetEgg) ClearAll() {
	logx.Enter()

	// iterate through gadgets and propagate the ClearAll() call
	for _, gadget := range e.allGagdets {
		gadget.ClearAll()
	}

	// @audit Data clear should always be completed
	e.Data.NameItems.Clear()
	e.Data.ChosenFilepath = ""

	logx.Leave()
}

/**
 * Register each gadget so that when Actions|Clear menu item is clicked,
 * we can iterate through the gadgets to let them clear their children.
 */
func (e *GadgetEgg) RegisterGadget(gadget IGadget) {
	e.allGagdets = append(e.allGagdets, gadget)
}

/**
 * Cascades a string value to
 * the named widget. A cascade operation is a cause-effect thing
 * where in response to an event in one widget, data is produced
 * or transformed and passed on to another widget as a result.
 * This also decouples the caller from the target in a way that
 * makes it agnostic to the target widget's update method.
 *
 * @param item (string) Target widget where value would be updated.
 * @param value (string) The value to be passed
 */
func (e *GadgetEgg) Cascade(item, value string) {
	//logx.Printf("⯮ ❴%s❵ = %s", item, value)
	logx.OnCascade(item, value)

	switch item {
	case WIDGET_FILENAME:
		e.File.currentFile.SetText(value)

	case WIDGET_DATE:
		if !strings.Contains(value, "-") { // @todo not foolproof
			value = value[0:4] + "-" + value[4:6] + "-" + value[6:]
		}
		e.DateTime.dateInput.SetText(value)

	case WIDGET_TIME:
		if !strings.Contains(value, ":") { // @todo not foolproof
			value = value[0:2] + ":" + value[2:4] + ":" + value[4:]
		}
		e.DateTime.timeInput.SetText(value)

	case WIDGET_PFX_SELECT:
		e.Prefix.selector.SetSelected(value)

	case WIDGET_PFX_ENTRY:
		e.Prefix.customEntry.SetText(value)

	case WIDGET_APPLY_QCODE:
		e.QApply.qCodeRO.SetText(value)

	case WIDGET_TAX_SOURCE:
		e.Taxonomy.sourceSel.Select.SetSelected(value)

	case WIDGET_TAX_CATEGORY:
		e.Taxonomy.categorySel.Select.SetSelected(value)

	case WIDGET_TAX_SUBCATEGORY:
		e.Taxonomy.subcategorySel.Select.SetSelected(value)

	case WIDGET_TAX_VARIANT:
		e.Taxonomy.variantSel.Select.SetSelected(value)

	case WIDGET_TAX_MODIFIER:
		e.Taxonomy.modifierSel.Select.SetSelected(value)

	case WIDGET_TAX_EXTRA:
		e.Taxonomy.extraSel.Select.SetSelected(value)

	default:
		log.Printf("Invalid value '%s' (string) for widget %s", value, item)
	}
}

/**
 * Cascades a Boolean (checked, unchecked) value to
 * the named widget. A cascade operation is a cause-effect thing
 * where in response to an event in one widget, data is produced
 * or transformed and passed on to another widget as a result.
 * This also decouples the caller from the target in a way that
 * makes it agnostic to the target widget's update method.
 *
 * @param item (string) Target widget where value would be updated.
 * @param value (bool) The value to be passed
 */
func (e *GadgetEgg) CascadeBool(item string, value bool) {
	//logx.Printf("⯮ ❴%s❵ = %t", item, value)
	logx.OnCascade(item, value)

	switch item {
	case WIDGET_LED_FILE:
		if value {
			e.LEDS.fileLED.Green()
		} else {
			e.LEDS.fileLED.Red()
		}

	case WIDGET_LED_DATE:
		if value {
			e.LEDS.timestampLED.Green()
		} else {
			e.LEDS.timestampLED.Red()
		}

	case WIDGET_LED_CODE:
		if value {
			e.LEDS.qcodeLED.Green()
		} else {
			e.LEDS.qcodeLED.Red()
		}

	case WIDGET_FNP_PREFIX:
		e.File.nameVisual.Prefix.SetChecked(value)

	case WIDGET_FNP_DATE:
		e.File.nameVisual.Date.SetChecked(value)

	case WIDGET_FNP_TIME:
		e.File.nameVisual.Time.SetChecked(value)

	case WIDGET_FNP_SEQN:
		e.File.nameVisual.Seq.SetChecked(value)

	case WIDGET_FNP_CODE:
		e.File.nameVisual.Code.SetChecked(value)

	case WIDGET_FNP_EXT:
		e.File.nameVisual.Ext.SetChecked(value)

	case WIDGET_APPLY_BUTTON:
		if value {
			e.QApply.applyButton.Enable()
		} else {
			e.QApply.applyButton.Disable()
		}

	case MENU_TOP_FILE:
		fallthrough
	case MENU_TOP_ACTIONS:
		if value {
			e.AllMenus.EnableTopLevel(item)
		} else {
			e.AllMenus.DisableTopLevel(item)
		}

	default:
		log.Printf("Invalid value '%t' (string) for widget %s", value, item)
	}
}

/**
 * Cascades a tri-state (unset, checked, unchecked) value to
 * the named widget. A cascade operation is a cause-effect thing
 * where in response to an event in one widget, data is produced
 * or transformed and passed on to another widget as a result.
 * This also decouples the caller from the target in a way that
 * makes it agnostic to the target widget's update method.
 *
 * @param item (string) Target widget where value would be updated.
 * @param value (TriState) The value to be passed
 */
func (e *GadgetEgg) CascadeTri(item string, value gui.TriState) {
	//logx.Printf("⯮ ❴%s❵ = %s", item, value)
	logx.OnCascade(item, value)

	switch item {
	case WIDGET_LED_FILE:
		e.LEDS.fileLED.SetState(value)

	case WIDGET_LED_DATE:
		e.LEDS.timestampLED.SetState(value)

	case WIDGET_LED_CODE:
		e.LEDS.qcodeLED.SetState(value)

	case WIDGET_FNP_PREFIX:
		e.File.nameVisual.Prefix.SetState(value)

	case WIDGET_FNP_DATE:
		e.File.nameVisual.Date.SetState(value)

	case WIDGET_FNP_TIME:
		e.File.nameVisual.Time.SetState(value)

	case WIDGET_FNP_SEQN:
		e.File.nameVisual.Seq.SetState(value)

	case WIDGET_FNP_CODE:
		e.File.nameVisual.Code.SetState(value)

	case WIDGET_FNP_EXT:
		e.File.nameVisual.Ext.SetState(value)

	default:
		log.Printf("Invalid value '%s' (string) for widget %s", value, item)
	}
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/
