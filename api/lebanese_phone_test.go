package api

import (
	"github.com/mhdna/kashi/internal/phone"
	"testing"
)

func TestParseLebanesePhone(t *testing.T) {
	cases := []struct {
		in   string
		want phone.PhoneKind
	}{
		{"03 123 456", phone.PhoneMobile},
		{"3123456", phone.PhoneMobile},
		{"+961 3 123 456", phone.PhoneMobile},
		{"00961-71-123-456", phone.PhoneMobile},
		{"71123456", phone.PhoneMobile},
		{"081 123 456", phone.PhoneMobile},
		{"76123456", phone.PhoneMobile},
		{"01 234 567", phone.PhoneLandline},
		{"+961 1 234 567", phone.PhoneLandline},
		{"09 123 456", phone.PhoneLandline},
		{"٠٣١٢٣٤٥٦", phone.PhoneMobile},
		{"", phone.PhoneInvalid},
		{"123", phone.PhoneInvalid},
		{"0312345", phone.PhoneInvalid},
		{"031234567", phone.PhoneInvalid},
		{"72123456", phone.PhoneInvalid},
		{"02 123 456", phone.PhoneInvalid},
		{"+44 7911 123456", phone.PhoneInvalid},
		{"03-abc-456", phone.PhoneInvalid},
	}
	for _, c := range cases {
		if _, got := phone.ParseLebanesePhone(c.in); got != c.want {
			t.Errorf("parseLebanesePhone(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	if phone.PhoneIdentity("+961 3 123 456") != phone.PhoneIdentity("03123456") {
		t.Error("same number written two ways should share an identity")
	}
}

func TestDedupeClientExportFiles(t *testing.T) {
	row := func(id int64, phone string, spent int64) clientExportRow {
		return clientExportRow{ID: id, Phone: phone, TotalSpent: spent}
	}
	files := []clientExportFile{
		{name: "a", rows: []clientExportRow{row(1, "03 123 456", 10), row(2, "71 111 111", 5), row(3, "71111111", 9), row(4, "", 1), row(5, "", 1)}},
		{name: "b", rows: []clientExportRow{row(6, "+961 3 123 456", 7), row(7, "70 222 222", 2)}},
	}
	dedupeClientExportFiles(files)

	ids := func(f clientExportFile) []int64 {
		var out []int64
		for _, r := range f.rows {
			out = append(out, r.ID)
		}
		return out
	}
	// 03123456 is in both files, so it is gone from both; 71111111 appears
	// twice in a, so only the bigger spender (3) stays; blank phones stay.
	if got := ids(files[0]); len(got) != 3 || got[0] != 3 || got[1] != 4 || got[2] != 5 {
		t.Errorf("file a = %v, want [3 4 5]", got)
	}
	if got := ids(files[1]); len(got) != 1 || got[0] != 7 {
		t.Errorf("file b = %v, want [7]", got)
	}
}
