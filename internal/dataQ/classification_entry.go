/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   PhotoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Manages the categorization hierarchy (default or imported). There
 * is an internal sub-package to do import/export.
 *-----------------------------------------------------------------*/
package dataq

import "fmt"

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type ClassificationEntry struct {
	Name string
	ID   string
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (c ClassificationEntry) String() string {
	return fmt.Sprintf("%s:%s", c.Name, c.ID)
}

func (c ClassificationEntry) IsEmpty() bool {
	return c.ID == " " || c.ID == "" || c.Name == ""
}

func (c ClassificationEntry) PlaceHolder() rune {
	var ph rune = '_'
	if c.ID != "" {
		ph = rune(c.ID[0])
	}
	return ph
}
