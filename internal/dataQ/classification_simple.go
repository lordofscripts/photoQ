/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * IClassifier and simpleClassification{}
 *-----------------------------------------------------------------*/
package dataq

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var (
	// enforce interface compliance
	_ IClassifier = (*simpleClassification)(nil)
)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

// IClassifier holds for all simpleClassification{}
type IClassifier interface {
	Clear()
	GetAll() ClassificationMap
	SetAll(ClassificationMap)
	GetItem(string) *ClassificationEntry
	ReverseLookup(id string) *ClassificationEntry

	SetDefaultKey(string)
	GetDefaultKey() string
}

/* ----------------------------------------------------------------
 *				P r i v a t e	T y p e s
 *-----------------------------------------------------------------*/

/**
 * A flat key:value classification that knows no hierarchy. It has
 * no children.
 */
type simpleClassification struct {
	DefaultKey string
	opts       ClassificationMap
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * @implements IClassifier
 */
func (s *simpleClassification) Clear() {
	s.opts = make(map[string]string, 0)
}

/**
 * @implements IClassifier
 */
func (s *simpleClassification) GetAll() ClassificationMap {
	return s.opts
}

/**
 * @implements IClassifier
 */

func (s *simpleClassification) SetAll(all ClassificationMap) {
	s.opts = all
}

/**
 * @implements IClassifier
 */
func (s *simpleClassification) GetItem(name string) *ClassificationEntry {
	if id, ok := s.opts[name]; ok {
		return &ClassificationEntry{Name: name, ID: id}
	}

	//return ClassificationEntry{DEFAULT_CLASS_KEY, DEFAULT_CLASS_VAL}
	return nil
}

/**
 * @implements IClassifier
 */
func (s *simpleClassification) ReverseLookup(id string) *ClassificationEntry {
	for k, v := range s.opts {
		if v == id {
			return &ClassificationEntry{k, v}
		}
	}

	return nil
}

func (s *simpleClassification) SetDefaultKey(defkey string) {
	s.DefaultKey = defkey //@todo check that it is actually defined
}

func (s *simpleClassification) GetDefaultKey() string {
	return s.DefaultKey
}

/* ----------------------------------------------------------------
 *				P r i v a t e	M e t h o d s
 *-----------------------------------------------------------------*/
