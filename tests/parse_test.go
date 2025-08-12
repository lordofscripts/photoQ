package tests

import (
	"fmt"
	"log"
	photoq "lordofscripts/photoQ"
	"testing"
)

const (
	UC_CHECK_COL rune = '\u2705'
	UC_CHECK_BW  rune = '\u2714'
	UC_CROSS_COL rune = '\u274c'
	UC_CROSS_BW  rune = '\u2718'
)

func init() {
	log.SetPrefix("TST::")
}

func Test_PrepareFromFile(t *testing.T) {
	fns := []struct {
		input  string
		expect *photoq.PhotoQ
	}{
		{"DSC_20253112_151846_0025_QCPM1ZX.jpg", photoq.NewPhotoQStrict("DSC", "20253112", "151846", "0025", "QCPM1ZX", ".jpg")},
		{"DSCF_20253112_151846_0025_QCPM1ZX.jpg", photoq.NewPhotoQStrict("DSCF", "20253112", "151846", "0025", "QCPM1ZX", ".jpg")},
		{"IMG_20253112_151846_QCPM1ZX.jpg", photoq.NewPhotoQStrict("IMG", "20253112", "151846", "", "QCPM1ZX", ".jpg")},
		{"IMG20253112_151846_QCPM1ZX.jpg", photoq.NewPhotoQStrict("IMG", "20253112", "151846", "", "QCPM1ZX", ".jpg")},
		{"IMG_20253112_151846.jpg", photoq.NewPhotoQStrict("IMG", "20253112", "151846", "", "", ".jpg")},
		{"PIC_20253112_151846_0025.jpg", photoq.NewPhotoQStrict("PIC", "20253112", "151846", "0025", "", ".jpg")},
		{"PIC_20253112_0025.jpg", photoq.NewPhotoQStrict("PIC", "20253112", "", "0025", "", ".jpg")},
		{"IMG_20253112.jpg", photoq.NewPhotoQStrict("IMG", "20253112", "", "", "", ".jpg")},
		{"DSC_151846.jpg", photoq.NewPhotoQStrict("DSC", "", "151846", "", "", ".jpg")},
	}

	//var prefix, date, time, sequence, qcode string
	for i, fn := range fns {
		pq := new(photoq.PhotoQ)
		pq.Parse(fn.input)
		//prefix, date, time, sequence, qcode = photoq.PrepareFromFile(fn.input)
		if pq.Prefix != fn.expect.Prefix {
			t.Errorf("#%d Prefix %s\n\texp:%s\n\tgot:%s", i+1, fn.input, fn.expect.Prefix, pq.Prefix)
		}
		if pq.Date != fn.expect.Date {
			t.Errorf("#%d Date %s\n\texp:%s\n\tgot:%s", i+1, fn.input, fn.expect.Date, pq.Date)
		}
		if pq.Time != fn.expect.Time {
			t.Errorf("#%d Time %s\n\texp:%s\n\tgot:%s", i+1, fn.input, fn.expect.Time, pq.Time)
		}
		if pq.Sequence != fn.expect.Sequence {
			t.Errorf("#%d Seq %s\n\texp:%s\n\tgot:%s", i+1, fn.input, fn.expect.Sequence, pq.Sequence)
		}
		if pq.QCode != fn.expect.QCode {
			t.Errorf("#%d QCode %s\n\texp:%s\n\tgot:%s", i+1, fn.input, fn.expect.QCode, pq.QCode)
		}

		icon := UC_CHECK_COL
		if t.Failed() {
			icon = UC_CROSS_COL
		}
		fmt.Printf("%c#%02d %40s %s\n", icon, i+1, fn.input, pq)
	}
}
