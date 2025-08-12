/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 *
 *-----------------------------------------------------------------*/
package main

import (
	"flag"
	photoq "lordofscripts/photoQ"
	"lordofscripts/photoQ/gui"
	"lordofscripts/photoQ/internal/logx"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/
const (
	LOG_WELCOME = ">>>>>> Welcome to PhotoQ <<<<<<"
	CALL_TREE   = "/tmp/photoQ_call_tree.log"
)

var (
	App        fyne.App
	MainWindow fyne.Window
)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

func verifyReadiness() {
	photoq.AssertOrDie(logx.SingLogGate == nil, "Missing LogGate", 10)

	logx.SingLogGate.WithCallTree(CALL_TREE)

	photoq.AssertOrDie(globalEggs == nil, "Global GadgetEgg not initialized!", 10)
	photoq.AssertOrDie(globalEggs.File == nil, "FileUI missing", 10)
	photoq.AssertOrDie(globalEggs.LEDS == nil, "LedsUI missing", 10)
	photoq.AssertOrDie(globalEggs.Prefix == nil, "PrefixUI missing", 10)
	photoq.AssertOrDie(globalEggs.DateTime == nil, "DateTimeUI missing", 10)
	photoq.AssertOrDie(globalEggs.Taxonomy == nil, "TaxonomyUI missing", 10)
	photoq.AssertOrDie(globalEggs.QApply == nil, "QApplyUI missing", 10)

	//photoq.AssertOrDie(allGagdets == nil, "Gadgets not ready!", 11)
	photoq.AssertOrDie(singlClassifier == nil, "Missing Taxonomy classifier", 12)
}

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * DESCR
 * @params a (type):
 * @returns
 */

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				F u n c t i o n s :: R e g u l a r
 *-----------------------------------------------------------------*/

func Help() {
	photoq.Copyright(photoq.CO1, true)
	photoq.BuyMeCoffee("lostinwriting")

	flag.PrintDefaults()
}

/* ----------------------------------------------------------------
 *				F u n c t i o n s :: C a l l b a c k s
 *-----------------------------------------------------------------*/
func onApplicationStartCB() {
	//App.Settings().SetTheme(theme.DarkTheme())
}

/* ----------------------------------------------------------------
 *					M A I N    |     D E M O
 *-----------------------------------------------------------------*/
func main() {
	photoq.Copyright(photoq.CO1, true)
	photoq.BuyMeCoffee("lostinwriting")

	// I. Setup
	const APPNAME = "photoQ"
	const APPGROUP = "coralys"
	const APPTITLE = "Photo Q-Code Composer"
	logx.SingLogGate = logx.GetLogGateInstance(APPNAME, APPGROUP)
	logx.SingLogGate.WithConfigSubdirectory(APPGROUP).SetAppName(APPNAME).LoadFilters()
	globalEggs = newGadgetEgg()

	verifyReadiness()

	// ======== 1.1 CLI Flags ========
	var appCfgInit, help bool
	var themeN, logMode string
	flag.StringVar(&themeN, "theme", "", "Theme (dark|light|green|orange) ")
	flag.StringVar(&logMode, "log", "", "Log output to: none|term|DIRECTORY")
	flag.BoolVar(&appCfgInit, "init", false, "Create app config file")
	flag.BoolVar(&help, "help", false, "Cry for help")
	flag.Parse()

	// ======== 1.2 (de)Configure Logging ========
	logx.SingLogGate.Setup(logMode)
	defer logx.SingLogGate.Close()

	if appCfgInit {
		logx.SingLogGate.SaveFilters()
	}

	// II. Fyne GUI is it really fine?
	// ======== 2.1 Fyne Application ========
	a := app.NewWithID("com.coralys.photoQ")
	App = a
	w := a.NewWindow(APPTITLE + " " + photoq.ShortVersion)
	w.Resize(fyne.NewSize(450, 690))
	MainWindow = w
	a.Lifecycle().SetOnStarted(onApplicationStartCB)

	// ======== 2.2 Fyne Application Theme ========
	switch strings.ToLower(themeN) {
	case "light":
		a.Settings().SetTheme(gui.PhotoQLightTheme{})

	case "green":
		a.Settings().SetTheme(gui.PastelGreenTheme{})

	case "orange":
		a.Settings().SetTheme(gui.OrangeTheme{})

	case "dark":
		a.Settings().SetTheme(gui.PhotoQDarkForceTheme{})
	}

	// ======== 2.2 Fyne Menu ========

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ File Action  Mode                             │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤

	// 2.2.1 File
	globalEggs.AllMenus.NewTopLevelMenuWith(MENU_TOP_FILE)

	gadgetFile := newFileGadget(globalEggs)
	gadgetFile.ComposeMenu() // IGadget.HasMenu() == true

	// 2.2.2 Actions
	globalEggs.AllMenus.NewTopLevelMenuWith(MENU_TOP_ACTIONS)

	gadgetTaxonomy := newTaxonomyGadget(globalEggs, w)
	gadgetTaxonomy.ComposeMenu() // IGadget.HasMenu() == true

	//mainMenu := fyne.NewMainMenu(fileMenu, actionMenu)
	//w.SetMainMenu(mainMenu)
	globalEggs.AllMenus.Compose(w)

	// @note globalEggs holds ALL widgets we need to pass around!

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ [DSC_20250109.jpg                       ]     │
	// │ 🗹 Prefix 🗹 Date ☒ Time ☒ Seq# ☒ QCode ☒ Ext │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetFile.Define().Refine()
	fileContainer := gadgetFile.Compose()

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ 🟢 File          🟠 Date/Time      🔴 QCode   │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetLeds := newLedGadget(globalEggs).Define()
	ledContainer := gadgetLeds.Compose()

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ [ Select Prefix               🡇 ]            │
	// │ [Enter custom prefix             ]            │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetPrefix := newPrefixGadget(globalEggs).Define()
	prefixContainer := gadgetPrefix.Compose()

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ Date                         Time             │
	// │ [YYYY-MM-DD]                 [HH:MM:SS]       │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetDateTime := newDateTimeGadget(globalEggs).Define().Refine()
	dateTimeContainer := gadgetDateTime.Compose()

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ Classification/Taxonomy                       │
	// │ Source                   [ Please select 🡇 ] │
	// │ Category                 [ Please select 🡇 ] │
	// │ Subcategory              [ Please select 🡇 ] │
	// │ Variant                  [ Please select 🡇 ] │
	// │ Modifier                 [ Please select 🡇 ] │
	// │ Extra                    [ Please select 🡇 ] │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetTaxonomy.Define().Refine()
	taxonomyContainer := gadgetTaxonomy.Compose()

	// ┍━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┑
	// │ [QabcNxy   ]                 ⟪Apply QCode⟫    │
	// ├╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┤
	gadgetApply := newQApplyGadget(globalEggs, w).Define().Refine()
	qapplyContainer := gadgetApply.Compose()

	mainContent := container.NewVBox(
		fileContainer,
		ledContainer,
		widget.NewSeparator(),
		prefixContainer,
		dateTimeContainer,
		taxonomyContainer,
		qapplyContainer,
		widget.NewButton("Quit", func() { logx.OnClick(); a.Quit() }),
	)

	// ======== 2.5 Fyne Run ========
	w.SetContent(container.NewVScroll(mainContent))
	w.ShowAndRun()
}
