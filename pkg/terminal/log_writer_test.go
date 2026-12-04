package terminal

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestLogWriterAcrossEveryBoundary(t *testing.T) {
	cases := []struct{ input, want string }{
		{"hello\tмир\n🙂", "hello\tмир\n🙂"},
		{"\x1b[31mred\x1b[0m\x1b[m", "\x1b[31mred\x1b[0m\x1b[m"},
		{"a\x1b[2Jb\x1b[1;1Hc", "abc"},
		{"a\x1b]0;title\ab\x1b]52;c;text\x1b\\c", "abc"},
		{"a\x1bPignored\x1b\\b\x1b_hidden\x1b\\c", "abc"},
		{"a\u009d0;title\u009cb\u009b2Jc", "abc"},
		{"a\r\b\x00\x7fb\u202ec\u2066d", "abcd"},
		{"a\x1b[" + strings.Repeat("1", 128) + "mend", "a\x1b[" + strings.Repeat("1", 128) + "mend"},
		{"a\x1b[" + strings.Repeat("1", 256) + "mend", "a" + strings.Repeat("1", 256) + "mend"},
		{"a\x1b[?25lend", "aend"},
		{"a\x1b(Bend", "aend"},
		{"a\xffb", "a\uFFFDb"},
	}
	for _, tc := range cases {
		for split := 0; split <= len(tc.input); split++ {
			var out bytes.Buffer
			w := NewLogWriter(&out)
			for _, part := range []string{tc.input[:split], tc.input[split:]} {
				n, err := w.Write([]byte(part))
				if err != nil || n != len(part) {
					t.Fatalf("write: %d %v", n, err)
				}
			}
			if out.String() != tc.want {
				t.Fatalf("input %q split %d: got %q want %q", tc.input, split, out.String(), tc.want)
			}
		}
	}
}

func TestLogWriterUnfinishedSequenceCannotHideLaterOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"a\x1b]\nvisible\nnext\n", "a\nvisible\nnext\n"},
		{"a\x1b]0;title\nvisible\n", "a0;title\nvisible\n"},
		{"a\x1bP\r\nvisible\n", "a\nvisible\n"},
		{"a\u009d\nvisible\n", "a\nvisible\n"},
		{"a\x1b]0;title\x1b\nvisible\n", "a0;title\nvisible\n"},
		{"a\x1b]0;title\x1b[31mred", "a0;title\x1b[31mred"},
		{"a\x1b[\nошибка: вторжение\n", "a\nошибка: вторжение\n"},
		{"a\x1b[ошибка\n", "aошибка\n"},
		{"a\x1b[2026-12-05 12:30 ERROR\n", "a2026-12-05 12:30 ERROR\n"},
		{"a\x1b[12;34\nvisible\n", "a12;34\nvisible\n"},
		{"a\x1b[1\x1b[32mgreen", "a1\x1b[32mgreen"},
		{"a\x1b(\nошибка\n", "a(\nошибка\n"},
		{"a\x1b(ошибка\n", "a(ошибка\n"},
		{"a\x1b\nvisible\n", "a\nvisible\n"},
		{"a\x1bошибка\n", "aошибка\n"},
		{"a\x1b]" + strings.Repeat("x", 5000) + "\avisible", "a" + strings.Repeat("x", 5000) + "visible"},
		{"a\x1b " + strings.Repeat("#", 40) + "Bvisible", "a " + strings.Repeat("#", 40) + "Bvisible"},
	}
	for _, tc := range cases {
		for split := 0; split <= len(tc.input); split++ {
			var out bytes.Buffer
			w := NewLogWriter(&out)
			_, _ = w.Write([]byte(tc.input[:split]))
			_, _ = w.Write([]byte(tc.input[split:]))
			if out.String() != tc.want {
				t.Fatalf("input %q split %d: got %q want %q", tc.input, split, out.String(), tc.want)
			}
		}
	}
}

func TestLogWriterColorsEndWithTheirLine(t *testing.T) {
	cases := []struct{ input, want string }{
		{"\x1b[30;40mhidden\nvisible\n", "\x1b[30;40mhidden\x1b[0m\nvisible\n"},
		{"\x1b[8m\n\nvisible", "\x1b[8m\x1b[0m\n\nvisible"},
		{"\x1b[31mred\x1b[0m\nplain\n", "\x1b[31mred\x1b[0m\nplain\n"},
		{"\x1b[31mred\x1b[m\nplain\n", "\x1b[31mred\x1b[m\nplain\n"},
		{"\x1b[0;31mred\nplain", "\x1b[0;31mred\x1b[0m\nplain"},
		{"\x1b[30m\x1b]0;title\nvisible", "\x1b[30m0;title\x1b[0m\nvisible"},
		{"\u009b30mhidden\r\nvisible", "\x1b[30mhidden\x1b[0m\nvisible"},
	}
	for _, tc := range cases {
		for split := 0; split <= len(tc.input); split++ {
			var out bytes.Buffer
			w := NewLogWriter(&out)
			_, _ = w.Write([]byte(tc.input[:split]))
			_, _ = w.Write([]byte(tc.input[split:]))
			if out.String() != tc.want {
				t.Fatalf("input %q split %d: got %q want %q", tc.input, split, out.String(), tc.want)
			}
		}
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return 0, nil }
func TestLogWriterPropagatesShortWrites(t *testing.T) {
	if _, err := NewLogWriter(shortWriter{}).Write([]byte("hello")); err != io.ErrShortWrite {
		t.Fatal(err)
	}
}

func FuzzLogWriterPlainOutput(f *testing.F) {
	f.Add([]byte("hello\x1b]0;title\a world"))
	f.Fuzz(func(t *testing.T, p []byte) {
		var out bytes.Buffer
		w := NewLogWriter(&out)
		for _, b := range p {
			if _, err := w.Write([]byte{b}); err != nil {
				t.Fatal(err)
			}
		}
		// Every emitted ESC must introduce an SGR; no other terminal controls survive.
		s := out.Bytes()
		for i := 0; i < len(s); i++ {
			if s[i] != 0x1b {
				continue
			}
			i++
			if i >= len(s) || s[i] != '[' {
				t.Fatal("unfiltered escape")
			}
			for i++; i < len(s) && s[i] != 'm'; i++ {
				if !(s[i] >= '0' && s[i] <= '9' || s[i] == ';' || s[i] == ':') {
					t.Fatal("unsafe CSI")
				}
			}
			if i >= len(s) {
				t.Fatal("unfinished CSI")
			}
		}
	})
}

func FuzzLogWriterNewlineEndsEverySequence(f *testing.F) {
	f.Add([]byte("hello\x1b]0;title"))
	f.Add([]byte("\x1b[38;5"))
	f.Add([]byte("\x1bP\x1b"))
	f.Add([]byte("\x1b(\xd0"))
	f.Fuzz(func(t *testing.T, p []byte) {
		var out bytes.Buffer
		w := NewLogWriter(&out)
		_, _ = w.Write(p)
		_, _ = w.Write([]byte("\n"))
		out.Reset()
		_, _ = w.Write([]byte("visible line\n"))
		if out.String() != "visible line\n" {
			t.Fatalf("input %q changed the following line: %q", p, out.String())
		}
	})
}
