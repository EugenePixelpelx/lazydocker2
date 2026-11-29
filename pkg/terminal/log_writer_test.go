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
		{"a\x1b[" + strings.Repeat("1", 256) + "mend", "aend"},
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
