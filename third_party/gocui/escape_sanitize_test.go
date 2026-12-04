package gocui

import (
	"strings"
	"testing"
)

func viewText(v *View) string {
	var text strings.Builder
	for i, line := range v.lines {
		if i > 0 {
			text.WriteByte('\n')
		}
		for _, c := range line {
			if c.chr != 0 {
				text.WriteRune(c.chr)
			}
		}
	}
	return text.String()
}

func TestUntrustedTextKeepsNoControlRunes(t *testing.T) {
	cases := []struct{ input, want string }{
		{"a\x1bPq$q\x1b\\b", "aPq$q\\b"},
		{"a\x1bcb", "acb"},
		{"a\a\b\x00\x7fb", "ab"},
		{"a\u009b2Jb\u009d0;x", "a2Jb0;x"},
		{"a\u202eb\u2066c\u200fd", "abcd"},
		{"a\x1b[2Jb", "a[2;Jb"},
		{"\x1b[31mred\x1b[0m", "red"},
		{"tab\tend", "tab end"},
	}
	for _, tc := range cases {
		v := newView("main", 0, 0, 80, 8, OutputNormal)
		v.WriteString(tc.input)
		if got := viewText(v); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestUnterminatedStringSequenceCannotHideFollowingLines(t *testing.T) {
	for _, input := range []string{
		"label=\x1b]0;title\x07visible\nnext line",
		"label=\x1b]0;title\u009cvisible\nnext line",
		"label=\x1b]0;title never terminated\nvisible\nnext line",
	} {
		v := newView("main", 0, 0, 80, 8, OutputNormal)
		v.WriteString(input)
		got := viewText(v)
		if !strings.Contains(got, "visible") || !strings.HasSuffix(got, "next line") {
			t.Errorf("%q: content hidden: %q", input, got)
		}
	}
}
