/* -----------------------------------------------------------------
 *					L o r d  O f   S c r i p t s (tm)
 *				  Copyright (C)2025 Dídimo Grimaldo T.
 *							   photoQ
 * - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
 *
 *-----------------------------------------------------------------*/
package photoq

import (
	"fmt"
	"lordofscripts/photoQ/internal/logx"
	"regexp"
	"slices" // @note Go v1.21
	"strings"
	"time"
)

/* ----------------------------------------------------------------
 *						G l o b a l s
 *-----------------------------------------------------------------*/

var (
	PhotoPrefixes               = []string{"DSCF", "DSC", "IMG", "PIC"}
	ImageFileExtensions         = []string{".jpg", ".jpeg", ".png", ".gif", ".tiff", ".bmp"}
	DocumentFileExtensions      = []string{".doc", ".docx", ".txt", ".rtf", ".pdf"}
	Separator              rune = '_'
)

/* ----------------------------------------------------------------
 *				P u b l i c		T y p e s
 *-----------------------------------------------------------------*/

/**
 * Represents all the parts of a standardized image collection photo filename
 */
type PhotoQ struct {
	Prefix   string
	Date     string // ISO Date YYYYMMDD
	Time     string // ISO Time HHMMSS
	Sequence string
	QCode    string // QCode Q*******
	Ext      string
	requires PhotoQFlag
}

/* ----------------------------------------------------------------
 *				C o n s t r u c t o r s
 *-----------------------------------------------------------------*/

/**
 * (Ctor) A PhotoQ instance with flex (Prefix,Sequence,Extension) validation, i.e.
 * some filename components are required. Else use NewPhotoQ().Requires().
 * The default set it Prefix, Sequence & Extension.
 */
func NewPhotoQ() *PhotoQ {
	p := new(PhotoQ)
	p.requires = PhotoQFlagPrefix | PhotoQFlagSequence | PhotoQFlagExt
	return p
}

/**
 * (Ctor) A PhotoQ instance in which ALL fields must be present and set to
 * a non-empty value.
 */
func NewPhotoQStrict(prefix, date, time, seq, qcode, ext string) *PhotoQ {
	p := new(PhotoQ)
	p.Prefix = prefix
	p.Date = date
	p.Time = time
	p.Sequence = seq
	p.QCode = qcode
	p.Ext = ext
	p.requires = PhotoQFlagStrict
	return p
}

/* ----------------------------------------------------------------
 *				P u b l i c		M e t h o d s
 *-----------------------------------------------------------------*/

func (p *PhotoQ) Requires(parts PhotoQFlag) *PhotoQ {
	p.requires = parts
	return p
}

func (p *PhotoQ) GetRequirement() PhotoQFlag {
	return p.requires
}

/**
 * Parses a standardized image filename and attempts to identify its naming components.
 * <Prefix>_<DateISO>_<TimeISO>_<SequenceNr>_<QCode>[-_]<Extension>
 */
func (p *PhotoQ) Parse(filename string) PhotoQFlag {
	logx.Enter()

	prefix, date, time, sequence, qcode, ext, pflags := PrepareFromFile(filename)
	p.Prefix = prefix
	p.Date = date
	p.Time = time
	p.Sequence = sequence
	p.QCode = qcode
	p.Ext = ext

	logx.Result("%s vs requires %s", pflags.NamedFlags(), p.requires.NamedFlags())

	logx.Leave()
	return pflags
}

/**
 * Checks if the retrieved file extension corresponds to any of the
 * supported image types. It only looks at the extension, not the
 * actual contents of the file.
 */
func (p *PhotoQ) IsImageFile() bool {
	return slices.Contains(ImageFileExtensions, p.Ext)
}

func (p *PhotoQ) IsDocumentFile() bool {
	return slices.Contains(DocumentFileExtensions, p.Ext)
}

/**
 * Convert a PhotoQ instance to a proper standardized filename
 */
func (p *PhotoQ) FilenameString() string {
	if !strings.HasPrefix(p.Ext, ".") {
		p.Ext = "." + p.Ext
	}
	// @todo different format needed when date and/or time are not present
	return fmt.Sprintf("%4s%c%06s%c%06s%c%06s%c%07s%5s",
		p.Prefix, Separator,
		p.Date, Separator,
		p.Time, Separator,
		p.Sequence, Separator,
		p.QCode, p.Ext)
}

/**
 * Rather than blindly composing the filename out of the expected standard
 * (as FilenameString() does), it produces a proper filename with only the
 * parts that have been supplied.
 */
func (p *PhotoQ) SmartFilename() string {
	const SEP = "_"
	smart := p.FilenameString()
	// replace multiple ocurrances of separator for ONE
	regex := regexp.MustCompile(`_{2,}`)
	smart = regex.ReplaceAllString(smart, SEP)
	// no prefix? we should eliminate the leading separator
	if strings.HasPrefix(smart, SEP) {
		smart = smart[1:]
	}
	// no extension? remove trailing dot
	smart = strings.TrimSuffix(smart, ".")

	return smart
}

func (p *PhotoQ) String() string {
	return fmt.Sprintf(" %4s %6s %6s %6s %7s %5s", p.Prefix, p.Date, p.Time, p.Sequence, p.QCode, p.Ext)
}

/**
 * Validate the instance as per the fields given in PhotoQ.Requires()
 */
func (p *PhotoQ) Validate() error {
	logx.OnValidating()

	if p.requires.IsSet(PhotoQFlagPrefix) && !slices.Contains(PhotoPrefixes, p.Prefix) {
		return fmt.Errorf("prefix unknown")
	}
	if p.requires.IsSet(PhotoQFlagDate) || p.Date != "" {
		_, err1 := time.Parse("2006-01-02", p.Date)
		_, err2 := time.Parse("20060102", p.Date)
		if err1 != nil && err2 != nil {
			return fmt.Errorf("date must be YYYY-MM-DD or YYYYMMDD")
		}
	}
	if p.requires.IsSet(PhotoQFlagTime) || p.Time != "" {
		_, err1 := time.Parse("15:04:05", p.Time)
		_, err2 := time.Parse("150405", p.Time)
		if err1 != nil && err2 != nil {
			return fmt.Errorf("time must be HH:MM:SS or HHMMSS")
		}
	}
	if p.requires.IsSet(PhotoQFlagSequence) && p.Sequence == "" {
		return fmt.Errorf("sequence absent")
	}
	if p.requires.IsSet(PhotoQFlagQCode) && p.QCode == "" {
		return fmt.Errorf("qCode absent")
	}
	if p.requires.IsSet(PhotoQFlagExt) && p.Ext == "" {
		return fmt.Errorf("extension absent")
	}

	return nil
}

/**
 * Validate bit for bit the instance PhotoQ.Requires() against other
 */
func (p *PhotoQ) ValidateAgainst(other PhotoQFlag) bool {
	for shift := 0; shift <= 7; shift++ {
		fval := PhotoQFlag(1 << shift)
		if p.requires.IsSet(fval) && other.IsSet(fval) {
			continue
		} else {
			return false
		}
	}

	return true
}

func (p *PhotoQ) Clear() {
	logx.Enter()

	p.Prefix = ""
	p.Date = ""
	p.Time = ""
	p.Sequence = ""
	p.QCode = ""
	p.Ext = ""

	logx.Leave()
}

/* ----------------------------------------------------------------
 *					F u n c t i o n s
 *-----------------------------------------------------------------*/

/**
 * Given a fully-qualified filename, we attempt to parse it to obtain the
 * initial data: Prefix, Date, Time, QCode assuming the file has
 * a valid format: PREFIX_DATE_TIME_SEQUENCE_QCODE.EXT
 * Notes:
 *	1. Works with Full spec: DSCF_20253112_151846_0025_QCPM1ZX.jpg
 *	2. Works if sequence is missing: IMG_20253112_151846_QCPM1ZX.png
 *	3. Works if Qcode is missing: IMG_20253112_151846_0025.jpg
 *	4. Works if sequence and Qcode are missing: IMG_20253112_151846.gif
 *	5. Works if only prefix/Date/sequence present: IMG_20253112_0025.jpg
 *	-	Breaks with only prefix and date: IMG_20253112.jpg
 */
func PrepareFromFile(filename string) (prefix, date, time, sequence, qcode, ext string, items PhotoQFlag) {
	logx.Enter()

	haystack := filename
	prefix, date, time, sequence, qcode = "", "", "", "", ""
	var isValid bool
	items = PhotoQFlagNone

	// 0. Examine the input and extract the match, the remnant and the length of the separator
	funcExamine := func(expression, s string) (data, rest string, sepLen int, valid bool) {
		re := regexp.MustCompile(expression)
		matches := re.FindStringSubmatch(s)
		sepLen = 0
		data = ""
		rest = s
		valid = false
		if len(matches) >= 2 { // Main RE group 1
			data = re.FindStringSubmatch(s)[1]
			valid = true
		}
		if len(matches) == 3 { // RE group 2 (separator)
			sepLen = len(matches[2])
		}

		loc := re.FindIndex([]byte(s))
		if len(loc) == 2 {
			rest = s[loc[1]:]
		}
		return
	}

	// 1. Discriminate by prefix
	const RE_PREFIX = `(?i)^(DSCF|DSC|IMG|PIC|DSCX|DSCZ)(_?)` // Match-1:DSC_ Group-1:DSC
	prefix, haystack, _, isValid = funcExamine(RE_PREFIX, filename)
	if prefix == "" {
		return
	}
	if isValid {
		items |= PhotoQFlagPrefix
	}

	// 2. Date
	//log.Print("Date haystack: ", haystack)
	const RE_DATE = `^([12][90]\d{2}[0123]\d[012]\d)(_?)` // YYYYMMDD_
	date, haystack, _, isValid = funcExamine(RE_DATE, haystack)
	if isValid {
		items |= PhotoQFlagDate
	}

	// 3. Time
	//haystack = haystack[len(date)+sepLen:]
	//log.Print("Time haystack: ", haystack)
	const RE_TIME = `^([012]\d[012345]\d[012345]\d)(_?)` // HHMMSS_
	time, haystack, _, isValid = funcExamine(RE_TIME, haystack)
	if isValid {
		items |= PhotoQFlagTime
	}

	// 4. Sequence
	//log.Print("Sequence haystack: ", haystack)
	const RE_SEQUENCE = `^(\d+)_?` // nnnnn(n)_
	sequence, haystack, _, isValid = funcExamine(RE_SEQUENCE, haystack)
	if isValid {
		items |= PhotoQFlagSequence
	}

	//log.Print("QCode haystack: ", haystack)
	//const RE_QCODE = `(?i)^(Q[ACDMPCZ][DFGHLNPT][A-Za-z]\d[EHLSTZ][DNAX])([-_]?)` //@note use the same in main!
	const RE_QCODE = `(?i)^(Q[A-Z][A-Z][A-Z]\d[A-Z][A-Z])([-_]?)` //@note use the same in main!
	qcode, haystack, _, isValid = funcExamine(RE_QCODE, haystack)
	if isValid {
		items |= PhotoQFlagQCode
	}
	//log.Printf("\tPrepareFF QCode: %s %t", qcode, isValid)

	// 5. Extension
	// https://regex101.com/r/xgpBZH/1
	//log.Print("Ext haystack: ", haystack)
	const RE_EXTENSION = `(?i)(\.(?:jpg|jpeg|png|gif|bmp|tiff))$`
	ext, _, _, isValid = funcExamine(RE_EXTENSION, haystack)
	if isValid {
		items |= PhotoQFlagExt
	}

	logx.Result("PhotoQ: %s : %s", items.NamedFlags(), filename)

	logx.Leave()
	return
}

/**
 * Check if the given prefix matches any of the known Image file
 * prefixes (DSCF, DSC, IMG, PIC)
 */
func IsImagePrefix(prefix string) bool {
	prefix = strings.Trim(strings.ToUpper(prefix), " ")
	for _, pfx := range PhotoPrefixes {
		if pfx == prefix {
			return true
		}
	}

	return false
}
