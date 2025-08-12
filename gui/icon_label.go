/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * IconLabel is a custom Fyne widget that acts like a checkbox, it
 * is tri-state but instead of a checkbox it allows the user to
 * use a Theme icon instead.
 *-----------------------------------------------------------------*/
package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	//"fyne.io/fyne/v2/resource"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var (
	iconUnset     = canvas.NewImageFromResource(theme.CheckButtonIcon())
	iconChecked   = canvas.NewImageFromResource(theme.ConfirmIcon())
	iconUnchecked = canvas.NewImageFromResource(theme.ContentClearIcon())
)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

/**
 * IconLabel is a custom widget that displays an icon and next to it a
 * label. It is a great and flexible replacement for cases where the
 * information is more than binary. Also a great replacement for instances
 * where you need a read-only CheckBox without the eye sore Fyne constrain
 * that would force the developer to use a hard-to-see disabled CheckBox.
 *   You can set your own icon. Or use a predefined set for TriState values
 * (unset, unchecked, checked) or just plain boolean (checked, unchecked).
 */
type IconLabel struct {
	widget.BaseWidget
	icon    *widget.Icon
	label   *widget.Label
	bgColor color.Color // actually Hover effect does not apply to Labels or Icons!
	border  *canvas.Rectangle
	state   TriState
}

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

// NewIconLabel creates a new IconLabel widget
func NewIconLabel(iconResource fyne.Resource, labelText string) *IconLabel {
	var icon *widget.Icon
	if iconResource == nil {
		icon = widget.NewIcon(iconUnset.Resource)
	} else {
		icon = widget.NewIcon(iconResource)
	}
	label := widget.NewLabel(labelText)

	il := &IconLabel{
		icon:   icon,
		label:  label,
		border: canvas.NewRectangle(theme.Color(theme.ColorNameSeparator)), // Create a rectangle for the border
		state:  IndicatorUnset,
	}
	il.ExtendBaseWidget(il)

	return il
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

// UpdateIcon updates the icon of the IconLabel
func (il *IconLabel) UpdateIcon(iconResource fyne.Resource) {
	il.icon.SetResource(iconResource)
	il.Refresh() // Refresh the widget to update the display
}

func (il *IconLabel) SetState(state TriState) *IconLabel {
	il.state = state
	il.refreshState()
	//il.Refresh()
	return il
}

func (il *IconLabel) SetChecked(checked bool) *IconLabel {
	if checked {
		il.SetState(IndicatorChecked)
	} else {
		il.SetState(IndicatorUnchecked)
	}

	return il
}

func (il *IconLabel) State() TriState {
	return il.state
}

func (il *IconLabel) Checked() bool {
	return il.state == IndicatorChecked
}

// CreateRenderer creates the renderer for the IconLabel
func (il *IconLabel) CreateRenderer() fyne.WidgetRenderer {
	il.bgColor = theme.Color(theme.ColorNameBackground) // Set initial background color
	il.border.SetMinSize(fyne.NewSize(0, 1))            // Set the height of the border
	hbox := container.NewHBox(il.icon, il.label)
	return widget.NewSimpleRenderer(container.NewVBox(hbox, il.border))
}

// MouseIn is called when the mouse enters the widget
func (il *IconLabel) MouseIn(event *desktop.MouseEvent) {
	il.bgColor = theme.Color(theme.ColorNameHover) // Change to hover color
	il.Refresh()
}

// MouseOut is called when the mouse leaves the widget
func (il *IconLabel) MouseOut() {
	il.bgColor = theme.Color(theme.ColorNameBackground) // Reset to original background color
	il.Refresh()
}

// Layout is called to layout the widget
func (il *IconLabel) Layout(size fyne.Size) {
	il.ExtendBaseWidget(il)
	il.CreateRenderer().Layout(size)
}

// MinSize returns the minimum size of the widget
func (il *IconLabel) MinSize() fyne.Size {
	return il.CreateRenderer().MinSize()
}

// BackgroundColor returns the background color of the widget
func (il *IconLabel) BackgroundColor() color.Color {
	return il.bgColor
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/

func (il *IconLabel) refreshState() {
	switch il.state {
	case IndicatorUnset:
		il.icon.SetResource(iconUnset.Resource)

	case IndicatorChecked:
		il.icon.SetResource(iconChecked.Resource)

	case IndicatorUnchecked:
		il.icon.SetResource(iconUnchecked.Resource)
	}
	il.Refresh()
}

/*
func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Custom IconLabel Widget")

	// Create an instance of IconLabel
	iconLabel := NewIconLabel(resource.NewStaticResource("icon1", []byte{ ...icon data... }), "Initial Label")
	iconLabel2 := NewIconLabel(iconUnset.Resource, "Touch me")
	// Update the icon after a delay (for demonstration)
	go func() {
		// Simulate icon update after some time
		// Replace with actual icon resource
		iconLabel.UpdateIcon(resource.NewStaticResource("icon2", []byte{ ...new icon data... }))
	}()

	myWindow.SetContent(container.NewVBox(iconLabel, iconLabel2))
	myWindow.Resize(fyne.NewSize(300, 100))
	myWindow.ShowAndRun()
}
*/
