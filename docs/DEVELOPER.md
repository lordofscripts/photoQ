# photoQ DEVELOPER NOTES

![](./assets/photoQ-desktop.jpg)

# Graphical User Interface

· When `File|Open` **menu item** is successful the `currentFileLabel` at the top is updated and the
  `globalPhotoQ` is initialized. it is considered successful if `PhotoQ.Parse()` returns
  no error (parsed properly and file has an image file extension).
· The `Apply QCode` **button** is only enabled when all UI data has been entered and validated.
  These include: Prefix, Date, Time, Source, Category, SubCategory, Variant, Modifier and Extra.
  That is when `QCode.IsComplete()` returns `true`.

### GUI Philosophy

It is simple and intuitive. I had to develop two custom Fyne widgets, but every
widget has its purpose. They are described in [WIDGETS](./WIDGETS.md) describing their
purpose and conditions. But as in every GUI application, things work asynchronously
and many actions have a reaction. The information flow of how each widget interaction
affects the state or information in another widget is described in the
[INFO FLOW](./INFO_FLOW.md) document.

#### Custom Widgets

![](./assets/photoq-custom-widgets.jpg)

This application required the implementation of three (3) custom Fyne **widgets** as
shown in the image above. The top part has the *active filename* implemented with a
`gui.DynamicLabel` widget. The middle part contains the various *descriptive parts*
of the filename as an array of `gui.IconLabel` widgets. And at the bottom part we
see the three `gui.IconLed` widgets.

##### The Dynamic Label widget

The Dynamic Label has two constructors:

```
    NewDynamicLabel(text string, onChanged func(string)) *DynamicLabel
    NewDynamicLabelWithStyle(text string, alignment fyne.TextAlign, style fyne.TextStyle, onChanged func(string)) *DynamicLabel
```

Allowing for a plain dynamic label, or a dynamic label with a user-defined style.
Its value can be set the same way you use a `widget.Label`.

I created this because I needed to display a read-only value (currently-selected filename)
in a readable way. All other toolkits allow read-only widgets, Fyne does not. The issue
was that `widget.Label` did not allow me to respond to changes in its textual content.

```
    DynamicLabel.OnChanged func(text string)
```

It includes a handy callback mechanism so that if `SetText()` is called and the
callback is not nil, the callback is invoked. This allowed my application to
do validations and other cascaded operations based on the change of value.

##### The Icon Label widget

This handy widget displays a custom icon (preferably from the Theme) and next to
it a label.

```
    NewIconLabel(iconResource fyne.Resource, labelText string) *IconLabel 
```

You can use any icon that can be converted to a `fyne.Resource`. In this application
I used it to display a themed checkbox that could be tri-state: a checkmark, a
cross or an empty box. Whether it is checked, unchecked or unset can be controlled
by invoking the `SetState(state TriState)` method for tri-state values or simply
`SetChecked(checked bool)` for boolean values.

Why did I created it? I needed a read-only checkbox that I could set programmatically
but without allowing the user to interact with it. Sadly, Fyne does not know the
concept of read-only despite it being a valid use case. The alternative of displaying
a `widget.Checkbox` and disabling it simply did not display well, nor allowed for
the *unset* state.

##### The Icon LED widget

The visual is composed of a visual LED (Light Emitting Diode) look-alike with next
to it a label. It has two constructors:

```
    NewLedLabel(labelText string) *LedLabel
```

It is the default and recommended constructor. It displays the *label text* next to
a colored LED. The colored LED can be orange (unset or unknown value), red (unchecked)
or green (checked). Therefore, it is suitable for presenting both binary (yes/no) or
tri-state (yes/no/unknown) values.

```
    NewLedLabelWith(iconResource fyne.Resource, labelText string) *LedLabel
```

The alternative constructor lets the user specify a custom icon, although the spirit
of this custom control is for displaying an LED with a label.

The color of the led can be controlled using tri-state values (yes/no or true/false) with
the method `SetState()` method. Alternatively, if using the default LED, you can use
the `Red()`, `Green()` or `Yellow()` methods instead.

---

### Logging

I developed a new simple filter-based logger for this application, it is called `logx`
and you can read about it in the [LOGX](LOGX.md) document.

# Business Logic