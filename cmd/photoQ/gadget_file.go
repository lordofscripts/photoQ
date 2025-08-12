/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * This Gadget manages the DynamicLabel{} widget holding the currently
 * selected filename, and a visual composed of an array of IconLabel{}
 * widgets that indicate which filename parts checked okay.
 *-----------------------------------------------------------------*/
package main

import (
	photoq "lordofscripts/photoQ"
	"lordofscripts/photoQ/gui"
	dataq "lordofscripts/photoQ/internal/dataQ"
	"lordofscripts/photoQ/internal/logx"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/
const (
	UnknownFileItem ItemType = iota
	PhotoFileItem
	DocumentFileItem
)

var _ IGadget = (*FileGadget)(nil)
var _ IUx = (*FileUI)(nil)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type ItemType uint8

type FileGadget struct {
	eggs       *GadgetEgg
	TargetType ItemType // what we are inspecting (photos for now)
}

/**
 * Graphical representation of the currently selected Filename
 */
type FileUI struct {
	// ·DynamicLabel {CurrentFilename}  [none]
	// 🛈  Displays the currently selected filename (if any)
	// ⟫   None
	//    🢱 PhotoQ
	//    🢰 FileLED
	currentFile *gui.DynamicLabel
	nameVisual  *photoQVisual
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

type photoQVisual struct {
	Prefix *gui.IconLabel
	Date   *gui.IconLabel
	Time   *gui.IconLabel
	Seq    *gui.IconLabel
	Code   *gui.IconLabel
	Ext    *gui.IconLabel
}

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/
func newFileGadget(allWidgets *GadgetEgg) *FileGadget {
	return &FileGadget{eggs: allWidgets, TargetType: PhotoFileItem}
}

func newFileUI() *FileUI {
	logx.Ctor()

	return &FileUI{
		currentFile: nil,
		nameVisual:  &photoQVisual{},
	}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (g *FileGadget) HasMenu() bool {
	return true
}

func (g *FileGadget) ComposeMenu() *fyne.Menu {
	logx.Enter()

	menuQuit := fyne.NewMenuItem("Quit", func() {
		App.Quit()
	})
	menuOpen := fyne.NewMenuItem("Open...", func() {
		gui.FilePickerAsync(MainWindow, photoq.ImageFileExtensions, "Select File", func(uri fyne.URI) {
			g.eggs.ClearAll()

			// NOTE: we are only interested in the basename
			// 🢱 Parse to determine: prefix, date, time, sequence, QCode, extension (analyze done)
			if state, itype, err := g.analyzeFilename(uri.Name()); err == nil {
				if itype == PhotoFileItem {
					// 🢰 {FileLED}
					g.eggs.CascadeBool(WIDGET_LED_FILE, true)
					// · Update DataEgg with full filepath
					g.eggs.Data.ChosenFilepath = uri.Path()
					// · update the File description (PhotoQ)
					g.eggs.Data.NameItems = state
					// · set filename on the DynamicLabel widget. It has an OnChange callback
					// 🢰   {CurrentFilename}
					g.eggs.Cascade(WIDGET_FILENAME, uri.Name())
				} else {
					// 🢰 {FileLED}
					g.eggs.CascadeBool(WIDGET_LED_FILE, false)
					logx.Printf("%c not a supported file type", logx.UC_CROSS) //@todo Documents
				}
			}
		})
	})

	g.eggs.AllMenus.AttachMenuItems(MENU_TOP_FILE, menuOpen, nil, menuQuit)

	logx.Leave()
	/*
		return fyne.NewMenu("File",
			menuOpen,
			fyne.NewMenuItemSeparator(),
			menuQuit)
	*/
	return nil
}

/**
 * DESCR
 * @params a (type):
 * @returns
 */
/**
 * Widget creation
 */
func (g *FileGadget) Define() IGadget {
	logx.Enter()

	// (a) The CurrentFile DynamicLabel holds the currently selected filename
	g.eggs.File.currentFile = gui.NewDynamicLabelWithStyle("",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true, Monospace: true},
		g.onChangedFilenameCB)

	// (b) The visual indicator of the standardized filename components
	// create the checkbox array
	g.eggs.File.nameVisual.Prefix = gui.NewIconLabel(nil, "Prefix") //.SetState(gui.IndicatorChecked)
	g.eggs.File.nameVisual.Date = gui.NewIconLabel(nil, "Date")
	g.eggs.File.nameVisual.Time = gui.NewIconLabel(nil, "Time")
	g.eggs.File.nameVisual.Seq = gui.NewIconLabel(nil, "Seq#")
	g.eggs.File.nameVisual.Code = gui.NewIconLabel(nil, "QCode")
	g.eggs.File.nameVisual.Ext = gui.NewIconLabel(nil, "Ext")

	g.eggs.RegisterGadget(g) // ready for programmatic interaction

	logx.Leave()
	return g
}

/**
* Further widget refinements for their initial state such as
* Enable/Disable or wiring up events such as OnValidate, OnChange,
* OnClick, etc.
 */
func (g *FileGadget) Refine() IGadget {
	return g
}

/**
* Packs widgets into a container
 */
func (g *FileGadget) Compose() *fyne.Container {
	logx.Enter()
	// (a) The checkbox group to visualize the named file components
	// pack them horizontally
	hbox := container.NewHBox(
		g.eggs.File.nameVisual.Prefix,
		g.eggs.File.nameVisual.Date,
		g.eggs.File.nameVisual.Time,
		g.eggs.File.nameVisual.Seq,
		g.eggs.File.nameVisual.Code,
		g.eggs.File.nameVisual.Ext,
	)

	vbox := container.NewVBox( // @todo use ColumnGrid? so that it resizes well?
		g.eggs.File.currentFile,
		hbox,
	)

	logx.Leave()
	return vbox
}

/**
 * Clear all gadget widgets
 */
func (g *FileGadget) ClearAll() {
	logx.Visit()
	logx.OnChanged()

	g.eggs.File.Clear()

	g.eggs.Data.ChosenFilepath = ""
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/
func (u *FileUI) Clear() {
	u.currentFile.SetText("")
	u.nameVisual.Clear()
}

func (p *photoQVisual) Clear() {
	p.Prefix.SetState(gui.IndicatorUnset)
	p.Date.SetState(gui.IndicatorUnset)
	p.Time.SetState(gui.IndicatorUnset)
	p.Seq.SetState(gui.IndicatorUnset)
	p.Code.SetState(gui.IndicatorUnset)
	p.Ext.SetState(gui.IndicatorUnset)
}

func (g *FileGadget) analyzeFilename(basename string) (*photoq.PhotoQ, ItemType, error) {
	logx.Enter()

	// (1) use a separate instance with the same current requirements.
	// we don't want to taint the state if validation fails.
	pq := photoq.NewPhotoQ().Requires(g.eggs.Data.NameItems.GetRequirement())

	// (2) Parse and get which file name components are present from the naming convention
	fulfills := pq.Parse(basename)
	logx.Printf("fulfills: %s", fulfills.NamedFlags())

	// (3) File type
	var targetIs ItemType = UnknownFileItem
	if pq.IsImageFile() {
		targetIs = PhotoFileItem
	} else if pq.IsDocumentFile() {
		targetIs = DocumentFileItem
	}

	// (4) Validate
	err := pq.Validate()
	if err != nil {
		logx.Step("WARN: " + err.Error())
	}

	logx.Leave()
	return pq, targetIs, err
}

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

// ⯮ {CurrentFilename}.OnChange
//
//	[filename parsed OK & isPhotoFile]
//	 	🡢 update photoQ IconLabel group {PhotoQ}
//	    🡢 update {FileLED}
//	    🡢 update {QCodeLED}
//		🡢 update {Source,Category,SubCategory,Variant,Modifier,Extra}
//		🡢 update ChosenFilepath (DataEgg)
func (g *FileGadget) onChangedFilenameCB(fn string) { //@todo CurrentFilenameChangedCB
	logx.EventEnter()
	logx.OnChanged()

	// · update the PhotoQ visual (checkbox array, read-only)
	fulfills := g.eggs.Data.NameItems.GetRequirement()

	// 🢱 {PhotoQ.Prefix}
	ok := fulfills.IsSet(photoq.PhotoQFlagPrefix)
	g.eggs.CascadeBool(WIDGET_FNP_PREFIX, ok)
	g.eggs.Data.NameItems.Prefix = strings.ToUpper(g.eggs.Data.NameItems.Prefix)
	if photoq.IsImagePrefix(g.eggs.Data.NameItems.Prefix) {
		// predefined so we must update Select
		g.eggs.Cascade(WIDGET_PFX_SELECT, g.eggs.Data.NameItems.Prefix)
		g.eggs.Cascade(WIDGET_PFX_ENTRY, "")
	} else {
		// not predefined; therefore, it must be custom. Update custom entry instead
		g.eggs.Cascade(WIDGET_PFX_SELECT, CUSTOM_PREFIX) // triggers customEntry.Disable()
	}

	g.eggs.Prefix.selector.Refresh() // @note somehow it only refreshes when one hovers

	// 🢱 {PhotoQ.Date}
	ok = fulfills.IsSet(photoq.PhotoQFlagDate)
	g.eggs.CascadeBool(WIDGET_FNP_DATE, ok)
	if ok {
		g.eggs.Cascade(WIDGET_DATE, g.eggs.Data.NameItems.Date)
	} else {
		g.eggs.Cascade(WIDGET_DATE, "") // @audit will flag entry as invalid
	}

	// 🢱 {PhotoQ.Time}
	ok = fulfills.IsSet(photoq.PhotoQFlagTime)
	g.eggs.CascadeBool(WIDGET_FNP_TIME, ok)
	if ok {
		g.eggs.Cascade(WIDGET_TIME, g.eggs.Data.NameItems.Time)
	} else {
		g.eggs.Cascade(WIDGET_TIME, "") // @audit will flag entry as invalid
	}

	// 🢱 {PhotoQ.Sequence}
	g.eggs.CascadeBool(WIDGET_FNP_SEQN, fulfills.IsSet(photoq.PhotoQFlagSequence))

	// 🢱 {PhotoQ.QCode}
	ok = fulfills.IsSet(photoq.PhotoQFlagQCode)
	g.eggs.CascadeBool(WIDGET_FNP_CODE, ok)
	// update QCode selectors
	if fulfills.IsSet(photoq.PhotoQFlagQCode) {
		g.setTaxonomy(g.eggs.Data.NameItems.QCode, false) // This propagates to the Classification selectors
	} else {
		// (6) Reset Classification Sectors @audit configure as per QCode
		g.eggs.Taxonomy.Clear()
	}

	// 🢱 {PhotoQ.Ext}
	g.eggs.CascadeBool(WIDGET_FNP_EXT, fulfills.IsSet(photoq.PhotoQFlagExt))

	logx.EventLeave()
}

/**
 * When we load a file(name) which has a QCode, we  parse it
 * and set the selectors accordingly.
 */
func (g *FileGadget) setTaxonomy(qcodeStr string, updateIndicator bool) {
	logx.Enter()

	// a new instance with the same current requirements
	//q := photoq.NewPhotoQ().Requires(g.eggs.Data.NameItems.GetRequirement())
	var q photoq.PhotoQ = *g.eggs.Data.NameItems

	if err := q.Validate(); err != nil {
		if updateIndicator {
			g.eggs.CascadeBool(WIDGET_LED_CODE, false)
		}
		logx.Printf("aborting setTaxonomy: %s", err.Error())
		return
	}

	if updateIndicator {
		g.eggs.CascadeBool(WIDGET_LED_CODE, false)
	}

	// QCode: Qscsvme
	// Index: 0123456
	var cls *dataq.ClassificationEntry

	// (b.1) Source
	cls = singlClassifier.Sources.ReverseLookup(string(qcodeStr[1]))
	g.eggs.Cascade(WIDGET_TAX_SOURCE, cls.Name)

	// (b.2) Category
	cls = singlClassifier.Categories.ReverseLookup(string(qcodeStr[2]))
	g.eggs.Cascade(WIDGET_TAX_CATEGORY, cls.Name)

	// (b.3) Subcategory
	cls = singlClassifier.SubCategories.ReverseLookup(string(qcodeStr[3]), cls.Name)
	g.eggs.Cascade(WIDGET_TAX_SUBCATEGORY, cls.Name)

	// (b.4) Variant
	cls = singlClassifier.Variants.ReverseLookup(string(qcodeStr[4]), cls.Name)
	g.eggs.Cascade(WIDGET_TAX_VARIANT, cls.Name)

	// (b.5) Modifier
	cls = singlClassifier.Modifiers.ReverseLookup(string(qcodeStr[5]))
	g.eggs.Cascade(WIDGET_TAX_MODIFIER, cls.Name)

	// (b.6) Extra
	cls = singlClassifier.Extras.ReverseLookup(string(qcodeStr[6]))
	g.eggs.Cascade(WIDGET_TAX_EXTRA, cls.Name)

	logx.Leave()
}
