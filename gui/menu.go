/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * MainMenu, Menu & MenuItem manager.
 *-----------------------------------------------------------------*/
package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

/**
 * MenuNest is a small nest of menus (main menu, top-level menus and
 * menu items) belonging to a window. Typically the main window, but
 * it can be used for child windows.
 */
type MenuNest struct {
	AppMenu *fyne.MainMenu // main application window's main menu

	Menus map[string]*fyne.Menu // top-level menus of the window
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

func NewMenuNest() *MenuNest {
	return &MenuNest{nil, make(map[string]*fyne.Menu, 0)}
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * Find a Top-Level menu by its name/label. Useful if the caller plans
 * to operate on it somehow.
 * @see DisableTopLevel() , EnableTopLevel()
 */
func (m *MenuNest) FindTopLevelMenu(name string) *fyne.Menu {
	if tlm, exists := m.Menus[name]; exists {
		return tlm
	}
	return nil
}

/**
 * @note Fyne has a flaw in which this only works if ALL the child MenuItems
 * share the same enable/disable state. If not (as it is often the case),
 * Fyne forces the programmer to write even more code to manage those states.
 */
func (m *MenuNest) DisableTopLevel(name string) {
	tlm := m.FindTopLevelMenu(name)
	if tlm != nil {
		for _, item := range tlm.Items {
			item.Disabled = true
		}
	}
}

/**
 * @note Fyne has a flaw in which this only works if ALL the child MenuItems
 * share the same enable/disable state. If not (as it is often the case),
 * Fyne forces the programmer to write even more code to manage those states.
 */
func (m *MenuNest) EnableTopLevel(name string) {
	tlm := m.FindTopLevelMenu(name)
	if tlm != nil {
		//tlm.Disable = false // not possible in Fyne!
		for _, item := range tlm.Items {
			item.Disabled = false
		}
	}
}

/**
 * Create a window's Top-Level Menu and add to it these menu items.
 * If you already have created a top-level menu, then
 * @see AttachTopLevelMenu()
 */
func (m *MenuNest) NewTopLevelMenuWith(menuTitle string, menuItems ...*fyne.MenuItem) *fyne.Menu {
	topMenuItem := fyne.NewMenu(menuTitle, menuItems...)
	m.Menus[menuTitle] = topMenuItem
	return topMenuItem
}

/**
 * Attach another Top-Level menu to an existing window's Main Menu.
 */
func (m *MenuNest) AttachTopLevelMenu(menu *fyne.Menu, window fyne.Window) {
	// append to the existing list of top-level menus
	updatedTopLevel := append(m.AppMenu.Items, menu)
	// @note Fyne quirkiness...
	// in Fyne we need to re-create the main menu with the updated top-levels
	updatedMainMenu := fyne.NewMainMenu(updatedTopLevel...)
	// again, in Fyne we can't just add, we need to set a new main menu
	m.AppMenu = updatedMainMenu
	window.SetMainMenu(m.AppMenu)
}

/**
 * Attach a new Menu Item to a window's top-level menu. If the menu item
 * is nil, a separator is added.
 */
func (m *MenuNest) AttachMenuItem(target string, menuItem *fyne.MenuItem) error {
	if tlm, exists := m.Menus[target]; exists {
		if menuItem == nil {
			menuItem = fyne.NewMenuItemSeparator()
		}

		tlm.Items = append(tlm.Items, menuItem)
		return nil
	}

	return fmt.Errorf("no such top-level menu '%s'", target)
}

/**
 * Attach a Menu Item collection to a window's top-level menu. If a menu item
 * is nil, a separator is added.
 */
func (m *MenuNest) AttachMenuItems(target string, menuItems ...*fyne.MenuItem) error {
	if len(menuItems) == 0 {
		return fmt.Errorf("no menu item collection given")
	}

	if tlm, exists := m.Menus[target]; exists {
		// convert to separators if needed (nil items)
		for i, item := range menuItems {
			if item == nil {
				menuItems[i] = fyne.NewMenuItemSeparator()
			}
		}

		tlm.Items = append(tlm.Items, menuItems...)
		return nil
	}

	return fmt.Errorf("no such top-level menu '%s'", target)
}

/**
 * Compose the application's Main Menu from the registered Menus
 * @params w (fyne.Window):
 * @returns
 */
func (m *MenuNest) Compose(w fyne.Window) {
	// create a slice with all the top-level menus
	topLevelMenus := make([]*fyne.Menu, 0)
	for _, v := range m.Menus {
		topLevelMenus = append(topLevelMenus, v)
	}

	// create the window's main menu out of the top-level menus
	mainMenu := fyne.NewMainMenu(topLevelMenus...)
	w.SetMainMenu(mainMenu)
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *					M A I N    |     D E M O
 *-----------------------------------------------------------------*/
/*
 func demoMenuNest() {
	a := app.New()
	w := a.NewWindow("Example")

	menuOpenFile := fyne.NewMenuItem("Open...", openCB)
	menuQuitFile := fyne.NewMenuItem("Quit", func() { a.Quit() })

	// create the menu nest
	menus := NewMenuNest()

	// add the usual top-level menu with menu items that are already
	// defined in the current context
	menus.CreateTopLevelMenu("File", menuOpenFile, menuQuitFile)

	// add another top-level menu but let the itesm be added later
	menus.AddTopLevelMenu("Actions", nil)
	   :
	menus.AttachMenuItems("Actions", exportMenuItem, importMenuItem)

	menus.Compose(w)
}
*/
