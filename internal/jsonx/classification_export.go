/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 * Exporting & Importing Taxonomy in JSON format
 *-----------------------------------------------------------------*/
package jsonx

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	dataq "lordofscripts/photoQ/internal/dataQ"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

const (
	JSON_FILE_EXT = ".json"
	schemaVersion = "1.0"
)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

type Classification struct {
	Version     string            `json:"version"`
	Description string            `json:"description"`
	CreatedOn   time.Time         `json:"created"`
	Defaults    DefaultKeys       `json:"defaults"`
	QSources    map[string]string `json:"sources"`
	QModifiers  map[string]string `json:"modifiers"`
	QExtras     map[string]string `json:"extras"`
	QCategories []Category        `json:"categories"`
}

type DefaultKeys struct {
	Source      string `json:"source_default"`
	Modifier    string `json:"modifier_default"`
	Extra       string `json:"extra_default"`
	Category    string `json:"category_default"`
	SubCategory string `json:"subcategory_default"`
	Variant     string `json:"variant_default"`
}

// Category represents a category with subcategories
type Category struct {
	Name          string        `json:"name"`
	Id            string        `json:"id"`
	Subcategories []Subcategory `json:"subcategories,omitempty"`
}

// Subcategory represents a subcategory with sub-subcategories
type Subcategory struct {
	Name     string    `json:"name"`
	Id       string    `json:"id"`
	Variants []Variant `json:"variants,omitempty"`
}

// Variant represents a sub-subcategory
type Variant struct {
	Name string `json:"name"`
	Id   string `json:"id"`
}

/* ----------------------------------------------------------------
 *					P u b l i c		F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Export the Entire QCode classification to a JSON file
 */
func ExportClassification(filename string) error {
	var inst *dataq.Classifier = dataq.GetClassifierInstance()
	var all = &Classification{}
	all.Version = "1.0"
	all.Description = "PhotoQ Photo Classification Hierarchy"
	all.CreatedOn = time.Now()
	all.QSources = inst.Sources.GetAll()
	all.QModifiers = inst.Modifiers.GetAll()
	all.QExtras = inst.Extras.GetAll()

	var def DefaultKeys
	def.Source = inst.Sources.DefaultKey
	def.Modifier = inst.Modifiers.DefaultKey
	def.Extra = inst.Extras.DefaultKey
	def.Category = inst.Categories.DefaultKey
	def.SubCategory = inst.SubCategories.DefaultKey
	def.Variant = inst.Variants.DefaultKey
	all.Defaults = def

	allCat := inst.Categories.GetAll()
	all.QCategories = make([]Category, 0)
	for kC, vC := range allCat {
		l1 := Category{Name: kC, Id: vC}
		// Any SubCategories for Category kC?
		if subMap, haveAny := inst.SubCategories.GetForParent(kC); haveAny {
			// create subCategory tree
			l1.Subcategories = make([]Subcategory, 0)
			idxS := 0
			for kS, vS := range subMap {
				l2 := Subcategory{Name: kS, Id: vS, Variants: nil}
				// Any Variants for SubCategory kS?
				if varMap, haveVariants := inst.Variants.GetForParent(kS); haveVariants {
					l2.Variants = make([]Variant, 0)
					for kV, vV := range varMap {
						l2.Variants = append(l2.Variants, Variant{Name: kV, Id: vV})
					}
				}
				idxS++
				l1.Subcategories = append(l1.Subcategories, l2)
			}
		} else {
			l1.Subcategories = nil
		}
		all.QCategories = append(all.QCategories, l1)
	}

	return exportClassification(filename, all)
}

func ImportClassification(filename string) error {
	if all, err := importClassification(filename); err != nil {
		return err
	} else {
		if !validateSchemaVersion(all) {
			return fmt.Errorf("incompatible JSON schema v%s, needed v%s", all.Version, schemaVersion)
		}

		if err := validateHierarchy(all); err != nil {
			return err
		}

		inst := dataq.GetClassifierInstance()

		// all is well in PhotoQ land...
		inst.Sources.SetAll(all.QSources)
		inst.Modifiers.SetAll(all.QModifiers)
		inst.Extras.SetAll(all.QExtras)

		log.Printf("Importing %d categories", len(all.QCategories))
		allCat := make(map[string]string, 0)
		allCat[dataq.DEFAULT_UNCLASSIFIED_KEY] = dataq.DEFAULT_CLASS_VAL

		var allSubCat map[string]map[string]string = make(map[string]map[string]string, 0)
		allSubCat[dataq.DEFAULT_UNCLASSIFIED_KEY] = dataq.UnclassifiedLet

		var allVariants map[string]map[string]string = make(map[string]map[string]string, 0)
		allVariants[dataq.DEFAULT_UNCLASSIFIED_KEY] = dataq.UnclassifiedNum

		for _, cat := range all.QCategories {
			if cat.Name != dataq.DEFAULT_UNCLASSIFIED_KEY {
				allCat[cat.Name] = cat.Id
				// Does it have SubCategories?
				if len(cat.Subcategories) > 0 {
					var partialSubCat map[string]string = make(map[string]string)
					for _, sub := range cat.Subcategories {
						partialSubCat[sub.Name] = sub.Id
						// Does this SubCategory has Variants?
						if len(sub.Variants) > 0 {
							var partialVariants map[string]string = make(map[string]string)
							for _, variant := range sub.Variants {
								partialVariants[variant.Name] = variant.Id
							}
							allVariants[sub.Name] = partialVariants
						}
					}
					allSubCat[cat.Name] = partialSubCat
				}
			}
		}

		inst.Categories.SetAll(allCat)
		inst.SubCategories.SetAll(allSubCat)
		inst.Variants.SetAll(allVariants)

		// now set the advertised defaults
		inst.Sources.SetDefaultKey(all.Defaults.Source)
		inst.Modifiers.SetDefaultKey(all.Defaults.Modifier)
		inst.Extras.SetDefaultKey(all.Defaults.Extra)
		inst.Categories.SetDefaultKey(all.Defaults.Category)
		inst.SubCategories.SetDefaultKey(all.Defaults.SubCategory)
		inst.Variants.SetDefaultKey(all.Defaults.Variant)

		log.Printf("imported %d categories", len(allCat))
		log.Printf("imported %d subCategories", len(allSubCat))
		log.Printf("imported %d variants", len(allVariants))
	}

	return nil
}

/* ----------------------------------------------------------------
 *					P r i v a t e 	F u n c t i o n s
 *-----------------------------------------------------------------*/

func exportClassification(filename string, all *Classification) error {
	jsonData, err := json.MarshalIndent(all, "", "\t")
	if err != nil {
		fmt.Println("Error marshaling to JSON:", err)
		return err
	}

	if !strings.HasSuffix(filename, JSON_FILE_EXT) {
		filename = filename + JSON_FILE_EXT
	}

	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
	}

	return err
}

/**
 * Import the Entire QCode classification from a JSON file
 */
func importClassification(filename string) (*Classification, error) {
	var all Classification
	jsonDataBytes, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return nil, err
	}

	err = json.Unmarshal(jsonDataBytes, &all)
	if err != nil {
		fmt.Println("Error marshaling to JSON:", err)
		return nil, err
	}

	return &all, nil
}

/**
 * Checks that the major version of the imported schema matches ours
 */
func validateSchemaVersion(data *Classification) bool {
	return data.Version == schemaVersion // @todo check incompatibility of MAJOR version
}

/**
 * Validate the Category->SubCategory->Variant lists to ensure there
 * are no orphan nodes.
 */
func validateHierarchy(data *Classification) error {
	var err error = nil
	/*
		appendError := func(err1 error) {
			if err == nil {
				err = err1
			} else {
				err = errors.Join(err, err1)
			}
		}

		for k := range data.QVariants.Items {
			if _, exists := data.QSubCategories.Items[k]; !exists {
				appendError(fmt.Errorf("variant '%s' does not exist in subcategories", k))
			}
		}

		for k := range data.QSubCategories.Items {
			if _, exists := data.QCategories.Items[k]; !exists {
				appendError(fmt.Errorf("subcategory '%s' does not exist in categories", k))
			}
		}
	*/
	return err
}
