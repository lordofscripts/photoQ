/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   PhotoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Manages the categorization hierarchy (default or imported). There
 * is an internal sub-package to do import/export.
 *-----------------------------------------------------------------*/
package dataq

import (
	"sync"
	"sync/atomic"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/
const (
	DEFAULT_UNCLASSIFIED_KEY = "Unclassified"
	DEFAULT_CLASS_KEY        = "None" // the key for ALL default entries in ALL maps
	DEFAULT_CLASS_VAL        = "X"    // the value for ALL DEFAULT_CLASS_KEY with alpha value
	DEFAULT_CLASS_VAL_NUM    = "0"    // same as DEFAULT_CLASS_VAL but for numeric value
)

var (
	initializedClassifier atomic.Uint32 // singleton management
	instanceClassifier    *Classifier   // singleton management
	onceClassifier        sync.Mutex    // singleton management

	// Defaults of Classifier elements when there are no child options.
	UnclassifiedNum ClassificationMap = map[string]string{DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL_NUM}
	UnclassifiedLet ClassificationMap = map[string]string{DEFAULT_CLASS_KEY: DEFAULT_CLASS_VAL}
)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

// an alias of a keyed map (map[string]string)
type ClassificationMap = map[string]string

/**
 * Holds and administers the entire hierarchy of classifications.
 * Note: The hierarchie is flattened and limited to 3 levels: category, subcategory & variant
 */
type Classifier struct {
	Sources   *simpleClassification
	Modifiers *simpleClassification
	Extras    *simpleClassification

	Categories    *simpleClassification
	SubCategories *hierachyClassification
	Variants      *hierachyClassification
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				I n i t i a l i z e r
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

func newClassifier() *Classifier {
	// sources
	optsS := make(map[string]string, 0)
	optsS[DEFAULT_CLASS_KEY] = DEFAULT_CLASS_VAL
	clasS := &simpleClassification{DEFAULT_CLASS_KEY, optsS}
	// modifiers
	optsM := make(map[string]string, 0)
	optsM[DEFAULT_CLASS_KEY] = DEFAULT_CLASS_VAL
	clasM := &simpleClassification{DEFAULT_CLASS_KEY, optsM}
	// extras
	optsE := make(map[string]string, 0)
	optsE[DEFAULT_CLASS_KEY] = DEFAULT_CLASS_VAL
	clasE := &simpleClassification{DEFAULT_CLASS_KEY, optsE}

	// categories
	optsC := make(map[string]string, 0)
	optsC[DEFAULT_CLASS_KEY] = DEFAULT_CLASS_VAL
	clasC := &simpleClassification{DEFAULT_UNCLASSIFIED_KEY, optsC}
	// subcategories
	optsU := make(map[string]ClassificationMap, 0)
	optsU[DEFAULT_UNCLASSIFIED_KEY] = UnclassifiedLet
	clasU := &hierachyClassification{DEFAULT_UNCLASSIFIED_KEY, optsU, false}
	// variants
	optsV := make(map[string]ClassificationMap, 0)
	optsV[DEFAULT_UNCLASSIFIED_KEY] = UnclassifiedNum
	clasV := &hierachyClassification{DEFAULT_UNCLASSIFIED_KEY, optsV, true}

	me := &Classifier{
		clasS,
		clasM,
		clasE,
		clasC,
		clasU,
		clasV,
	}

	return me
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (c *Classifier) Clear() {
	c.Sources.Clear()
	c.Modifiers.Clear()
	c.Extras.Clear()
	c.Variants.Clear()
	c.SubCategories.Clear()
	c.Categories.Clear()
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Manages the entire classification hiearchy for the application.
 *
 * @returns Classifier{} singleton
 */
func GetClassifierInstance() *Classifier {
	if initializedClassifier.Load() == 1 {
		return instanceClassifier
	}

	onceClassifier.Lock()
	defer onceClassifier.Unlock()

	if initializedClassifier.Load() == 0 && instanceClassifier == nil {
		instanceClassifier = newClassifier()
		initializedClassifier.Store(1)
	}

	return instanceClassifier
}
