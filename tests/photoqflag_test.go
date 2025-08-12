package tests

import (
	"fmt"
	photoq "lordofscripts/photoQ"
	"testing"
)

func Test_IsSet(t *testing.T) {
	var value photoq.PhotoQFlag = photoq.PhotoQFlagPrefix | photoq.PhotoQFlagDate | photoq.PhotoQFlagTime

	fmt.Println("Flag.Or test value: ", value.Binary()) // 00000111

	// we will do a boolean table on the two least-significant bit
	testCases := []struct {
		expect bool
		set    photoq.PhotoQFlag
	}{
		{false, photoq.PhotoQFlagNone},
		{true, photoq.PhotoQFlagPrefix},
		{true, photoq.PhotoQFlagDate},
		{true, photoq.PhotoQFlagDate | photoq.PhotoQFlagPrefix},
		{false, photoq.PhotoQFlagExt},
		{false, photoq.PhotoQFlagExt | photoq.PhotoQFlagQCode},
	}

	for i, tc := range testCases {
		got := value.IsSet(tc.set)
		if got != tc.expect {
			t.Errorf("#%d fail isSet(%s) on %s", i+1, tc.set.Binary(), value.Binary())
		}
	}
}

func Test_Unset(t *testing.T) {
	var value photoq.PhotoQFlag = photoq.PhotoQFlagPrefix | photoq.PhotoQFlagDate
	if !value.IsSet(photoq.PhotoQFlagDate) {
		t.Errorf("fail isSet(%08b) on %s", photoq.PhotoQFlagDate, value.Binary())
	}

	value.Unset(photoq.PhotoQFlagDate)
	if value.IsSet(photoq.PhotoQFlagDate) {
		t.Errorf("fail isSet(%08b) after Unset on %s", photoq.PhotoQFlagDate, value.Binary())
	}
}
