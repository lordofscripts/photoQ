/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * IHierarchyClassifier and hierachyClassification{}
 *-----------------------------------------------------------------*/
package dataq

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var (
	// enforce interface compliance
	_ IHierarchyClassifier = (*hierachyClassification)(nil)
)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

// IClassifier holds for all hierarchyClassification{}
type IHierarchyClassifier interface {
	Clear()
	GetAll() map[string]ClassificationMap
	SetAll(map[string]ClassificationMap)
	GetItem(child, parent string) *ClassificationEntry
	ReverseLookup(childID string, parentName string) *ClassificationEntry
	GetForParent(parentName string) (ClassificationMap, bool)

	SetDefaultKey(string)
	GetDefaultKey() string
}

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * A classification that maps a parent classification (by its name)
 * and a map of children key:value pairs.
 */
type hierachyClassification struct {
	DefaultKey  string
	opts        map[string]ClassificationMap
	isNumericID bool // variants: true, subcategories: false
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * @implements IHierarchyClassifier
 */
func (s *hierachyClassification) Clear() {
	s.opts = make(map[string]ClassificationMap, 0)
}

/**
 * @implements IHierarchyClassifier
 */
func (h *hierachyClassification) GetAll() map[string]ClassificationMap {
	return h.opts
}

/**
 * @implements IHierarchyClassifier
 */

func (h *hierachyClassification) SetAll(all map[string]ClassificationMap) {
	h.opts = all
}

/**
 * @implements IHierarchyClassifier
 */
func (h *hierachyClassification) GetItem(child, parent string) *ClassificationEntry {
	if hmap, ok := h.opts[parent]; ok {
		if val, ok := hmap[child]; ok {
			return &ClassificationEntry{Name: child, ID: val}
		}
	}

	return nil
}

/**
 * @implements IHierarchyClassifier
 */
func (h *hierachyClassification) ReverseLookup(childID string, parentName string) *ClassificationEntry {
	if vmap, ok := h.opts[parentName]; ok {
		for k, v := range vmap {
			if v == childID {
				return &ClassificationEntry{k, v}
			}
		}
	}

	return nil
}

/**
 * @implements IHierarchyClassifier
 */
func (h *hierachyClassification) GetForParent(parentName string) (ClassificationMap, bool) {
	if opts, ok := h.opts[parentName]; ok {
		return opts, true
	}

	if h.isNumericID {
		return UnclassifiedNum, false
	}

	return UnclassifiedLet, false
}

func (h *hierachyClassification) SetDefaultKey(defkey string) {
	h.DefaultKey = defkey //@todo check that it is actually defined
}

func (h *hierachyClassification) GetDefaultKey() string {
	return h.DefaultKey
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/
