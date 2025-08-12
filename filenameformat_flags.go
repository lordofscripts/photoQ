/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Defines the standard filename format and its filename components.
 *-----------------------------------------------------------------*/
package photoq

import (
	"fmt"
)

const (
	PhotoQFlagExt      PhotoQFlag = 1 << iota // E
	PhotoQFlagQCode                           // Q
	PhotoQFlagSequence                        // S
	PhotoQFlagTime                            // T
	PhotoQFlagDate                            // D
	PhotoQFlagPrefix                          // P
)

const PhotoQFlagDefault = PhotoQFlagPrefix | PhotoQFlagDate | PhotoQFlagTime | PhotoQFlagSequence | PhotoQFlagQCode | PhotoQFlagExt
const PhotoQFlagStrict = PhotoQFlagDefault
const PhotoQFlagNone = PhotoQFlag(0)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type PhotoQFlag uint8

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

/**
 * A binary representation of the PhotoQ filename components flags
 */
func (f PhotoQFlag) Binary() string {
	return fmt.Sprintf("%08b", f)
}

func (f PhotoQFlag) NamedFlags() string {
	const UnSet string = "-"
	names := []string{"E", "Q", "S", "T", "D", "P", UnSet, UnSet}
	allFlags := ""
	for shift := 0; shift <= 7; shift++ {
		fval := PhotoQFlag(1 << shift)
		if f.IsSet(fval) {
			allFlags = names[shift] + allFlags
		} else {
			allFlags = UnSet + allFlags
		}
	}
	return allFlags
}

func (f PhotoQFlag) String() string {
	return f.NamedFlags()
}

/**
 * true if ANY of the given flags is set in the value.
 * Note: passing PhotoQFlagNone (0x00) returns false.
 */
func (f PhotoQFlag) IsSet(reqFlags PhotoQFlag) bool {
	tst := (f & reqFlags)
	retval := tst == reqFlags
	if reqFlags == PhotoQFlagNone {
		retval = false
	}
	//log.Printf("Flag.IsSet %s | %s = %s (%t)\n", f.Binary(), reqFlags.Binary(), tst.Binary(), retval)
	return retval
}

func (f *PhotoQFlag) Unset(bitFlag PhotoQFlag) {
	*f = *f &^ bitFlag
}
