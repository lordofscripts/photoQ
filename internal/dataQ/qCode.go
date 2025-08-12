/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * The QCode describes a file or directory classification.
 *-----------------------------------------------------------------*/
package dataq

import (
	"fmt"
	"strings"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

const (
	QCODE_PLACEHOLDER rune = '_'
)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type QCode struct {
	Source      *ClassificationEntry
	Category    *ClassificationEntry
	SubCategory *ClassificationEntry
	Variant     *ClassificationEntry
	Modifier    *ClassificationEntry
	Extra       *ClassificationEntry
	template    QCodeFlag
}

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

/**
 * A new QCode register that assumes ALL 6 sections are required.
 * In other words with template QCodeFlagAll
 */
func NewQCode() *QCode {
	me := new(QCode)
	me.template = QCodeFlagAll
	return me
}

/**
 * Same as the default constructor except the template is
 * given for shorter QCodes from other classfication schemas.
 */
func NewQCodeWithTemplate(template QCodeFlag) *QCode {
	me := new(QCode)
	me.template = template
	return me
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * Parses a QCode by doing a reverse lookup. It takes into account
 * the QCode template (the required QCode sections)
 */
func (q *QCode) Parse(s string) error {
	s = strings.ToUpper(strings.Trim(s, " "))
	if !strings.HasPrefix(s, "Q") {
		return fmt.Errorf("not a QCode: %s", s)
	} else {
		s = s[1:] // strip out leading Q
	}

	// validate length based on the current template
	if len(s)+1 != q.RequiredLength() {
		return fmt.Errorf("qCodes are 6 letters long: %s is %d needs %d", s, len(s), q.RequiredLength())
	}

	inst := GetClassifierInstance()

	q.Source = nil
	if q.template.IsSet(QCodeFlagSource) {
		if cm := inst.Sources.ReverseLookup(string(s[0])); cm != nil {
			q.Source = cm
		}
	}

	q.Category = nil
	if q.template.IsSet(QCodeFlagCategory) {
		if cm := inst.Categories.ReverseLookup(string(s[1])); cm != nil {
			q.Category = cm
		}
	}

	q.SubCategory = nil
	if q.template.IsSet(QCodeFlagSubCat) {
		if cm := inst.SubCategories.ReverseLookup(string(s[2]), q.Category.Name); cm != nil {
			q.SubCategory = cm
		}
	}

	q.Variant = nil
	if q.template.IsSet(QCodeFlagVariant) {
		if cm := inst.Variants.ReverseLookup(string(s[3]), q.SubCategory.Name); cm != nil {
			q.SubCategory = cm
		}
	}

	q.Modifier = nil
	if q.template.IsSet(QCodeFlagModifier) {
		if cm := inst.Modifiers.ReverseLookup(string(s[4])); cm != nil {
			q.Modifier = cm
		}
	}

	q.Extra = nil
	if q.template.IsSet(QCodeFlagExtra) {
		if cm := inst.Extras.ReverseLookup(string(s[5])); cm != nil {
			q.Extra = cm
		}
	}

	return nil
}

/**
 * When all the members of the QCode are set
 */
func (q *QCode) IsComplete() bool {
	return !strings.Contains(q.String(), string(QCODE_PLACEHOLDER))
}

/**
 * @returns (int) The length of the QCode (including Q prefix) for a given template.
 */
func (q *QCode) RequiredLength() int {
	return q.template.BitSize() + 1
}

func (q *QCode) String() string {
	funcRender := func(e *ClassificationEntry) rune {
		if e != nil {
			return e.PlaceHolder()
		}

		return QCODE_PLACEHOLDER
	}

	var bld strings.Builder = strings.Builder{}
	bld.WriteRune('Q')
	bld.WriteRune(funcRender(q.Source))
	bld.WriteRune(funcRender(q.Category))
	bld.WriteRune(funcRender(q.SubCategory))
	bld.WriteRune(funcRender(q.Variant))
	bld.WriteRune(funcRender(q.Modifier))
	bld.WriteRune(funcRender(q.Extra))
	return bld.String()
}
