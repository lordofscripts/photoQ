/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * This Gadget manages the entire taxonomy that defines how picture
 * files are classified into a (generated) Q-Code. It is composed of
 * six (6) select widgets, some of which are chained in master-slave
 * relationship.
 *-----------------------------------------------------------------*/
package main

import (
	"lordofscripts/photoQ/gui"
	dataq "lordofscripts/photoQ/internal/dataQ"
	"lordofscripts/photoQ/internal/jsonx"
	"lordofscripts/photoQ/internal/logx"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/
const (
	SELECTOR_SOURCE      = "Source"
	SELECTOR_CATEGORY    = "Category"
	SELECTOR_SUBCATEGORY = "Subcategory"
	SELECTOR_VARIANT     = "Variant"
	SELECTOR_MODIFIER    = "Modifier"
	SELECTOR_EXTRA       = "Extra"
)

var _ IGadget = (*TaxonomyGadget)(nil)
var _ IUx = (*TaxonomyUI)(nil)
var singlClassifier *dataq.Classifier // classifier singleton, manages all hierarchy

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type TaxonomyGadget struct {
	eggs   *GadgetEgg
	parent fyne.Window
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * (Widgets) The 3 read-only LED indicators on Top Box
 */
type TaxonomyUI struct {
	sourceSel      *selectorInfo
	categorySel    *selectorInfo
	subcategorySel *selectorInfo
	variantSel     *selectorInfo
	modifierSel    *selectorInfo
	extraSel       *selectorInfo
}

// selectorInfo holds info for each classification selector
type selectorInfo struct {
	Label string
	//Options *dataq.ClassificationMap // display value => letter code
	Select *widget.Select
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newTaxonomyGadget(allWidgets *GadgetEgg, parentWindow fyne.Window) *TaxonomyGadget {
	return &TaxonomyGadget{eggs: allWidgets, parent: parentWindow}
}

func newTaxonomyUI() *TaxonomyUI {
	logx.Ctor()

	if singlClassifier == nil {
		// get a thread-safe classification manager instance
		singlClassifier = dataq.GetClassifierInstance()
		logx.Print("TaxonomyGadget acquired singlClassifier Singleton")
	}

	return &TaxonomyUI{
		sourceSel:      &selectorInfo{Label: SELECTOR_SOURCE},
		categorySel:    &selectorInfo{Label: SELECTOR_CATEGORY},
		subcategorySel: &selectorInfo{Label: SELECTOR_SUBCATEGORY},
		variantSel:     &selectorInfo{Label: SELECTOR_VARIANT},
		modifierSel:    &selectorInfo{Label: SELECTOR_MODIFIER},
		extraSel:       &selectorInfo{Label: SELECTOR_EXTRA},
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *TaxonomyGadget) HasMenu() bool {
	return false
}

func (g *TaxonomyGadget) ComposeMenu() *fyne.Menu {
	logx.Enter()

	menuExport := fyne.NewMenuItem("Export...", func() {
		gui.FileSaveAsync(MainWindow, []string{jsonx.JSON_FILE_EXT}, "Export File", g.onFileExportCB)
	})
	menuImport := fyne.NewMenuItem("Import...", func() {
		gui.FilePickerAsync(MainWindow, []string{jsonx.JSON_FILE_EXT}, "Import File", g.onFileImportCB)
	})
	menuClear := fyne.NewMenuItem("Clear selectors", func() {
		g.eggs.ClearAll() //@todo better way to append to menu
	})

	g.eggs.AllMenus.AttachMenuItems(MENU_TOP_ACTIONS, menuExport, menuImport, nil, menuClear)

	logx.Leave()
	return nil
	/*
		return fyne.NewMenu(MENU_TOP_ACTIONS,
			menuExport,
			menuImport,
			fyne.NewMenuItemSeparator(),
			menuClear)
	*/
}

/**
 * DESCR
 * @params a (type):
 * @returns
 */
/**
 * Widget creation
 */
func (g *TaxonomyGadget) Define() IGadget {
	logx.Enter()

	g.initializeTaxonomyDB()

	all := []*selectorInfo{
		g.eggs.Taxonomy.sourceSel,
		g.eggs.Taxonomy.categorySel,
		g.eggs.Taxonomy.subcategorySel,
		g.eggs.Taxonomy.variantSel,
		g.eggs.Taxonomy.modifierSel,
		g.eggs.Taxonomy.extraSel,
	}

	getKeysFor := func(m dataq.ClassificationMap) []string {
		opts := make([]string, 0)
		for k := range m {
			opts = append(opts, k)
		}
		return opts
	}

	for _, sel := range all {
		var callback func(string) = nil
		var options []string

		switch sel.Label {
		case SELECTOR_SOURCE:
			options = getKeysFor(singlClassifier.Sources.GetAll())
			callback = g.onSelectedSourceCB

		case SELECTOR_CATEGORY:
			options = getKeysFor(singlClassifier.Categories.GetAll())
			callback = g.onSelectedCategoryCB

		case SELECTOR_SUBCATEGORY:
			options = getKeysFor(dataq.UnclassifiedLet)
			callback = g.onSelectedSubCategoryCB

		case SELECTOR_VARIANT:
			options = getKeysFor(dataq.UnclassifiedNum)
			callback = g.onSelectedVariantCB

		case SELECTOR_MODIFIER:
			options = getKeysFor(singlClassifier.Modifiers.GetAll())
			callback = g.onSelectedModifierCB

		case SELECTOR_EXTRA:
			options = getKeysFor(singlClassifier.Extras.GetAll())
			callback = g.onSelectedExtraCB

		default:
			panic("invalid selector")
		}

		sel.Select = widget.NewSelect(options, callback)
		// set the default placeholder when nothing selected
		sel.Select.PlaceHolder = "Select " + sel.Label
	}

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *TaxonomyGadget) Refine() IGadget {
	logx.Enter()

	logx.Leave()
	return g
}

/**
* Packs widgets into a container
 */
func (g *TaxonomyGadget) Compose() *fyne.Container {
	logx.Enter()

	taxonomyBox := container.NewVBox()
	taxonomyBox.Add(widget.NewLabelWithStyle("Classification", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))

	all := []*selectorInfo{
		g.eggs.Taxonomy.sourceSel,
		g.eggs.Taxonomy.categorySel,
		g.eggs.Taxonomy.subcategorySel,
		g.eggs.Taxonomy.variantSel,
		g.eggs.Taxonomy.modifierSel,
		g.eggs.Taxonomy.extraSel,
	}

	for _, sel := range all {
		label := widget.NewLabel(sel.Label)
		row := container.NewHBox(
			label,
			layout.NewSpacer(),
			sel.Select,
		)

		label.Resize(fyne.NewSize(0, 0))      // Initial size
		sel.Select.Resize(fyne.NewSize(0, 0)) // Initial size @todo make it wider

		taxonomyBox.Add(row)
	}

	logx.Leave()
	return taxonomyBox
}

/**
 * Clear all gadget widgets
 */
func (g *TaxonomyGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.Taxonomy.Clear()
}

func (u *TaxonomyUI) Clear() {
	u.sourceSel.Select.ClearSelected()
	u.categorySel.Select.ClearSelected()
	u.subcategorySel.Select.ClearSelected()
	u.variantSel.Select.ClearSelected()
	u.modifierSel.Select.ClearSelected()
	u.extraSel.Select.ClearSelected()
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

func (g *TaxonomyGadget) initializeTaxonomyDB() IGadget {
	logx.Enter()

	dataq.PreLoadDefaultPictureClassification()

	logx.Leave()
	return g
}

/**
 * Trigger: MENU Actions | Export
 * Action : Export current taxonomy to JSON file
 */
func (g *TaxonomyGadget) onFileExportCB(uri fyne.URI) {
	logx.OnClick()

	filename := uri.Path()
	if !strings.HasSuffix(filename, jsonx.JSON_FILE_EXT) {
		// silly Fyne thing creates a file we don't want to open yet
		// First we must delete the current file with old name without extension
		os.Remove(filename)
		filename = filename + jsonx.JSON_FILE_EXT
	}

	if err := jsonx.ExportClassification(filename); err != nil {
		dialog.ShowError(err, g.parent)
	}
}

/**
 * Trigger: MENU Actions | Import
 * Action : Import user-defined taxonomy from JSON file
 */
func (g *TaxonomyGadget) onFileImportCB(uri fyne.URI) {
	logx.OnClick()

	fileName := uri.Path()
	logx.Println("Selected import file:", fileName)

	if err := jsonx.ImportClassification(fileName); err != nil {
		dialog.ShowError(err, g.parent)
	}
}

/**
 * Trigger: TaxonomyGadget.SourceSelect selected index changed.
 * Action: Update QCode R/O Entry
 */
func (g *TaxonomyGadget) onSelectedSourceCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	// update the data egg with the new taxonomy genus
	g.eggs.Data.ComposedQ.Source = singlClassifier.Sources.GetItem(displayValue)
	logx.Print("Selected SRC ", g.eggs.Data.ComposedQ.Source)
	// ºSelect       {SourceSelect}    [none]
	//     🛈  List of document sources
	//     ⟫   None
	//         🢱 QCode
	// cascade to R/O entry in QApplyGadget
	g.onChangedQCodeData()

	logx.EventLeave()
}

func (g *TaxonomyGadget) onSelectedCategoryCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	g.eggs.Data.ComposedQ.Category = singlClassifier.Categories.GetItem(displayValue)
	logx.Print("Selected CATG ", g.eggs.Data.ComposedQ.Category)
	g.onChangedQCodeData()

	// Load SubCategories (if any) for selected Category
	getKeysFor := func(m dataq.ClassificationMap) []string {
		opts := make([]string, 0)
		for k := range m {
			opts = append(opts, k)
		}
		return opts
	}

	g.eggs.Taxonomy.subcategorySel.Select.ClearSelected()
	if mapping, exists := singlClassifier.SubCategories.GetForParent(displayValue); exists {
		options := getKeysFor(mapping)
		g.eggs.Taxonomy.subcategorySel.Select.Options = options
		logx.Printf("reloaded SubCategories for CAT='%s'", displayValue)
	}

	logx.EventLeave()
}

func (g *TaxonomyGadget) onSelectedSubCategoryCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	parentKey := g.eggs.Taxonomy.categorySel.Select.Selected
	g.eggs.Data.ComposedQ.SubCategory = singlClassifier.SubCategories.GetItem(displayValue, parentKey)
	logx.Print("Selected SCAT ", g.eggs.Data.ComposedQ.SubCategory)
	g.onChangedQCodeData()

	// Load Variants (if any) for selected SubCategory
	getKeysFor := func(m dataq.ClassificationMap) []string {
		opts := make([]string, 0)
		for k := range m {
			opts = append(opts, k)
		}
		return opts
	}

	g.eggs.Taxonomy.variantSel.Select.ClearSelected()
	if mapping, exists := singlClassifier.Variants.GetForParent(displayValue); exists {
		options := getKeysFor(mapping)
		g.eggs.Taxonomy.variantSel.Select.Options = options
		logx.Printf("reloaded Variants for SUBCAT='%s'", displayValue)
	}

	logx.EventLeave()
}

func (g *TaxonomyGadget) onSelectedVariantCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	parentKey := g.eggs.Taxonomy.subcategorySel.Select.Selected
	g.eggs.Data.ComposedQ.Variant = singlClassifier.Variants.GetItem(displayValue, parentKey)
	logx.Print("Selected VARN ", g.eggs.Data.ComposedQ.Variant)
	g.onChangedQCodeData()

	logx.EventLeave()
}

/**
 * Trigger: TaxonomyGadget.ModifierSelect selected index changed.
 * Action: Update QCode R/O Entry
 */
func (g *TaxonomyGadget) onSelectedModifierCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	g.eggs.Data.ComposedQ.Modifier = singlClassifier.Modifiers.GetItem(displayValue)
	logx.Print("Selected MODF ", g.eggs.Data.ComposedQ.Modifier)
	g.onChangedQCodeData()

	logx.EventLeave()
}

/**
 * Trigger: TaxonomyGadget.ExtraSelect selected index changed.
 * Action: Update QCode R/O Entry
 */
func (g *TaxonomyGadget) onSelectedExtraCB(displayValue string) {
	logx.EventEnter()
	logx.OnChanged()

	g.eggs.Data.ComposedQ.Extra = singlClassifier.Extras.GetItem(displayValue)
	logx.Print("Selected XTRA ", g.eggs.Data.ComposedQ.Extra)
	g.onChangedQCodeData()

	logx.EventLeave()
}

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Condition: The ComposedQ QCode has been modified.
 * Actions:
 *	· Update QApplyGadget's QCode R/O entry with new composed string
 */
func (g *TaxonomyGadget) onChangedQCodeData() {
	logx.EventEnter()
	logx.OnChanged()

	// convert QCode object to its equivalent QCode string
	newQStr := g.eggs.Data.ComposedQ.String()
	logx.Print("QCode is ", newQStr)
	// communicate the value to the target widget. As per my WIDGETS
	// spec, that in turn will validate QCode & update QCode LED;
	// therefore, we do not need to do that here.
	g.eggs.Cascade(WIDGET_APPLY_QCODE, newQStr)

	logx.EventLeave()
}
