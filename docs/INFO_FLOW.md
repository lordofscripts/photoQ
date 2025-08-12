# PhotoQ Information Flow

This sketch complements the [Widgets](./WIDGETS.md) document by adding further
details. The *Widgets* document merely indicates which other widgets get
affected and in which manner (validator, change, click).

This document completes that information by adding concise details as to
which actions are performed as an effect of a user interaction. It is on
a separate document to avoid cluttering the first document.



# Application Workflow

Legend of Symbols
·           (Cause) Direct interaction of the user with a GUI widget
    · MENU menu item selection
    · SELECT    item selected in widget.Select
    · ENTRY     data entered in widget.Entry
🡆           (Effect) A composite reaction such as showing a dialog
🡢           (Effect) A simple, somewhat atomic reaction. May cause a trigger.
⯮           (Effect) Triggering of Widget built-in action (OnValidate, OnChange)
    ⯮ {WidgetName}.OnValidate
    ⯮ {WidgetName}.OnChange
🢰           (Effect) A named widget's OnValidate
    🢰 {WidgetName} description
🢱           (Effect) A named widget's OnChange
    🢱 {WidgetName} description
↯           (Effect) A widget got clicked (buttons, menus)
    ↯ {WidgetName} description
🢚           (Effect)
⮌           (Condition) condition that must be fulfilled for the rest of the workflow to be active
⥀           Refresh action



## Main Menu Workflow

· MENU Action | Export
    🛈 To export the current Classification taxonomy to a JSON file
    ⮌ Always enabled
    🡆 dialog.SaveFile (Filter: JSON)
        🡢 marshall classification JSON & save to selected filename

· MENU Action | Import
    🛈 To import a classification taxonomy from a JSON file to replace the current/default
    ⮌ Always enabled
    🡆 dialog.OpenFile (Filter: JSON)
        🡢 unmarshall JSON and load new classification
        🡢 disable OnChange for all selectors
        🡢 Set ALL classification selectors to default {Source, Category, SubCategory, Variant, Modifier, Extra}
        🡢 enable OnChange for all selectors

· MENU File | Open
    🛈 Select a file to examine its filename format against the Prefix/Date/Time/Sequence/QCode/Ext
    ⮌ Always enabled
    🡆 dialog.OpenFile (Filter: JPG,GIF,JPEG,TIFF,PNG)
        🡆 update dynamicLabel {CurrentFilename} ⯮ {CurrentFilename}.OnChange
            🢱 Parse to determine: prefix, date, time, sequence, QCode, extension
                🡢 update photoQ IconLabel group {PhotoQ}
                🡢 update {FileLED}
                🡢 update {QCodeLED}
                🡢 update {Source,Category,SubCategory,Variant,Modifier,Extra}
        🡆 update {DataEgg.ChosenFilepath}

· ENTRY Date
    🛈 The date entered by user or from the selected filename
    ⮌ Always enabled
    🢰 Must be in YYYY-MM-DD format
        🡆 Update Date/Time LED

· ENTRY Time
    🛈 The time entered by user or from the selected filename
    ⮌ Always enabled
    🢰 Must be in HH:MM:SS format
        🡆 Update Date/Time LED

## QCode Applicator
⭄⮱⮌⥀