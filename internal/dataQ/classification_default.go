/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Default (built-in) Photo file taxonomy
 *-----------------------------------------------------------------*/
package dataq

import "lordofscripts/photoQ/internal/logx"

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var (
	EmptyClassificationLet = ClassificationEntry{Name: DEFAULT_CLASS_KEY, ID: DEFAULT_CLASS_VAL}
	EmptyClassificationNum = ClassificationEntry{Name: DEFAULT_CLASS_KEY, ID: DEFAULT_CLASS_VAL_NUM}
	// These are the default categorizations. The user can
	// replace them by importing a JSON file.
	defaultSourceOpts = map[string]string{
		DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL,
		"AI":              "A",
		"Camera":          "C",
		"Drone":           "D",
		"Medical":         "M",
		"Phone":           "P",
		"Scanner":         "S",
	}
	// Modifier options
	defaultModifierOpts = map[string]string{ // Was B&W, Color, HDR, Panorama, None
		DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL,
		"Event":           "E",
		"Holiday":         "H",
		"Place":           "P",
		"Sensitive":       "S",
		"Trip":            "T",
	}
	// Extra options
	defaultExtraOpts = map[string]string{
		DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL,
		"Day":             "D",
		"Night":           "N",
		"Auto":            "A",
	}
	// Category options
	defaultCategoryOpts = map[string]string{
		DEFAULT_UNCLASSIFIED_KEY: DEFAULT_CLASS_VAL,
		"Document":               "D",
		"Evidence":               "E",
		"Food and Drinks":        "F",
		"Graphics":               "G",
		"Health":                 "H",
		"Photography":            "L",
		"Nature":                 "N",
		"People":                 "P",
		"Things":                 "T",
		"Abstract":               "A",
	}
	// Subcategory options depend on selected category:
	defaultSubCategoryOpts = map[string]map[string]string{
		DEFAULT_UNCLASSIFIED_KEY: {
			DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL,
		},
		"Document": {
			"Other":          "O",
			"Legal":          "L",
			"Warranty":       "W",
			"Identification": "I",
		},
		"Evidence": {
			"Other":     "O",
			"Work Done": "W",
			"Damages":   "D",
		},
		"Food and Drinks": {
			DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL,
		},
		"Graphics": {
			"Other":          "O",
			"Logos":          "L",
			"Drawings":       "D",
			"Social Network": "S",
		},
		"Health": {
			"Other":           "O",
			"Body":            "B",
			"Health Document": "C",
		},
		"Nature": {
			"Other":           "O",
			"Animals":         "A", // has variant
			"Plants":          "P", // has variant
			"Mountain/Forest": "M",
			"Desert":          "D",
			"Beach/Sea":       "S",
		},
		"People": {
			"Myself":                    "M", // has variant
			"Family":                    "F", // has variant
			"Friends and Acquaintances": "A", // has variant
			"Former Relationships":      "R",
			"Strangers/Candid":          "C",
		},
		"Photography": {
			"Urban":    "U",
			"Abstract": "A",
			"Road":     "R",
		},
		"Things": {
			"Other":             "O",
			"Vehicles":          "V",
			"Equipment/Devices": "E",
		},
		"Abstract": {
			"Pattern": "P",
			"Macro":   "M",
			"None":    "N",
		},
	}
	// Variant options depend on selected SubCategory: @note IDs are NUMERIC!
	defaultVariantOpts = map[string]map[string]string{
		DEFAULT_UNCLASSIFIED_KEY: {
			DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL_NUM,
		},
		// @todo what is there is collission betwen subcategories mentioning a variant with the same name?
		"Animals": {
			"Birds":       "1",
			"Terrestrial": "2",
			"Acquatic":    "3",
		},
		"Plants": {
			"Flowers":             "1",
			"Trees":               "2",
			"Fruits & Vegetables": "3",
		},
		"Myself": {
			"Portraits":  "1",
			"General":    "2",
			"Body Parts": "3",
		},
		"Family": {
			"Immediate Family": "1",
			"Extended Family":  "2",
		},
		"Friends and Acquaintances": {
			"Friends":       "1",
			"Acquaintances": "2",
			"Colleagues":    "3",
		},
	}
)

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Loads the entire default QCode hierarchy as defined by me (the author).
 * End-users can create their own JSON file with their own hiearchy.
 */
func PreLoadDefaultPictureClassification() {
	logx.Enter()

	inst := GetClassifierInstance()
	inst.Clear()

	inst.Sources.SetAll(defaultSourceOpts)
	inst.Sources.SetDefaultKey(DEFAULT_CLASS_KEY)
	logx.Printf("Sources with %d items", len(defaultSourceOpts))

	inst.Modifiers.SetAll(defaultModifierOpts)
	inst.Modifiers.SetDefaultKey(DEFAULT_CLASS_KEY)
	logx.Printf("Modifier with %d items", len(defaultModifierOpts))

	inst.Extras.SetAll(defaultExtraOpts)
	inst.Extras.SetDefaultKey(DEFAULT_CLASS_KEY)
	logx.Printf("Extra with %d items", len(defaultExtraOpts))

	inst.Categories.SetAll(defaultCategoryOpts)
	inst.Categories.SetDefaultKey(DEFAULT_UNCLASSIFIED_KEY)
	logx.Printf("Category with %d items", len(defaultCategoryOpts))

	inst.SubCategories.SetAll(defaultSubCategoryOpts)
	inst.SubCategories.SetDefaultKey(DEFAULT_CLASS_KEY)
	logx.Printf("Subcategory with %d items", len(defaultSubCategoryOpts))

	inst.Variants.SetAll(defaultVariantOpts)
	inst.Variants.SetDefaultKey(DEFAULT_CLASS_KEY)
	logx.Printf("Variant with %d items", len(defaultVariantOpts))

	logx.Leave()
}
