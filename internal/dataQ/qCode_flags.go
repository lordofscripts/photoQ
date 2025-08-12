/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * QCode flags. Which QCode parts are required.
 *-----------------------------------------------------------------*/
package dataq

import "fmt"

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/
const (
	QCodeFlagExtra QCodeFlag = 1 << iota
	QCodeFlagModifier
	QCodeFlagVariant
	QCodeFlagSubCat
	QCodeFlagCategory
	QCodeFlagSource
)

var (
	QCodeFlagNone QCodeFlag = QCodeFlag(0)
	// All QCode parts are needed (Pictures)
	QCodeFlagAll QCodeFlag = QCodeFlagSource | QCodeFlagCategory | QCodeFlagSubCat | QCodeFlagVariant | QCodeFlagModifier | QCodeFlagExtra
)

/* ----------------------------------------------------------------
 *				I n t e r f a c e s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type QCodeFlag uint8

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * A binary representation of the PhotoQ filename components flags
 */
func (f QCodeFlag) Binary() string {
	return fmt.Sprintf("%08b", f)
}

func (f QCodeFlag) NamedFlags() string {
	const UnSet string = "-"
	names := []string{"E", "M", "V", "S", "C", "Z", UnSet, UnSet}
	allFlags := ""
	for shift := 0; shift <= 7; shift++ {
		fval := QCodeFlag(1 << shift)
		if f.IsSet(fval) {
			allFlags = names[shift] + allFlags
		} else {
			allFlags = UnSet + allFlags
		}
	}
	return allFlags
}

func (f QCodeFlag) String() string {
	return f.NamedFlags()
}

/**
 * true if ANY of the given flags is set in the value.
 * Note: passing PhotoQFlagNone (0x00) returns false.
 */
func (f QCodeFlag) IsSet(reqFlags QCodeFlag) bool {
	tst := (f & reqFlags)
	retval := tst == reqFlags
	if reqFlags == QCodeFlagNone {
		retval = false
	}

	return retval
}

func (f *QCodeFlag) Unset(bitFlag QCodeFlag) {
	*f = *f &^ bitFlag
}

/**
 * The length of a QCode can be obtained by taking its flag template,
 * i.e. QCodeFlagAll for Pictures and running this method on that value.
 */
func (f QCodeFlag) BitSize() int {
	count := 0
	for shift := 0; shift <= 7; shift++ {
		fval := QCodeFlag(1 << shift)
		if f.IsSet(fval) {
			count++
		}
	}

	return count
}
