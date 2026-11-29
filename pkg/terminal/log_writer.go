// Package terminal handles untrusted text displayed outside the TUI renderer.
package terminal

import (
	"io"
	"sync"
	"unicode/utf8"
)

// LogWriter allows printable UTF-8, tabs, newlines, and bounded SGR colors.
// Other terminal controls (including OSC, DCS, C1 and bidi overrides) are
// removed. State survives Write boundaries; stdout and stderr can share it.
// Interactive attach/exec sessions intentionally do not use this text filter.
type LogWriter struct {
	mu       sync.Mutex
	dst      io.Writer
	state    byte
	sequence []byte
	pending  []byte
}

func NewLogWriter(dst io.Writer) *LogWriter { return &LogWriter{dst: dst} }

const (
	textState byte = iota
	escapeState
	csiState
	stringState
	stringEscapeState
	ignoreEscapeState
)

func (w *LogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	input := p
	if len(w.pending) > 0 {
		input = append(w.pending, p...)
		w.pending = nil
	}
	output := make([]byte, 0, len(input))
	for len(input) > 0 {
		if !utf8.FullRune(input) {
			w.pending = append([]byte(nil), input...)
			break
		}
		r, size := utf8.DecodeRune(input)
		input = input[size:]
		// A raw C1 byte is invalid UTF-8, but some terminals still interpret it.
		// Never forward invalid bytes verbatim.
		if r == utf8.RuneError && size == 1 {
			r = '\uFFFD'
		}
		switch w.state {
		case stringState:
			if r == '\a' || r == 0x9c {
				w.state = textState
			} else if r == 0x1b {
				w.state = stringEscapeState
			}
			continue
		case stringEscapeState:
			if r == '\\' || r == '\a' || r == 0x9c {
				w.state = textState
			} else if r != 0x1b {
				w.state = stringState
			}
			continue
		case escapeState:
			switch r {
			case '[':
				w.state = csiState
				w.sequence = make([]byte, 0, 16)
			case ']', 'P', 'X', '^', '_':
				w.state = stringState
			case 0x1b: // continue waiting for an escape final byte
			default:
				if r >= 0x20 && r <= 0x2f {
					w.state = ignoreEscapeState
				} else {
					w.state = textState
				}
			}
			continue
		case ignoreEscapeState:
			if r >= 0x30 && r <= 0x7e {
				w.state = textState
			} else if r == 0x1b {
				w.state = escapeState
			}
			continue
		case csiState:
			if r >= 0x40 && r <= 0x7e {
				if r == 'm' && w.sequence != nil {
					output = append(output, 0x1b, '[')
					output = append(output, w.sequence...)
					output = append(output, 'm')
				}
				w.sequence = nil
				w.state = textState
			} else if r == 0x1b {
				w.sequence = nil
				w.state = escapeState
			} else if (r >= '0' && r <= '9' || r == ';' || r == ':') && len(w.sequence) < 128 {
				// nil also marks a rejected sequence; start it explicitly on entering CSI.
				if w.sequence != nil {
					w.sequence = append(w.sequence, byte(r))
				}
			} else {
				w.sequence = nil
			}
			continue
		}
		switch r {
		case 0x1b:
			w.state = escapeState
		case 0x9b:
			w.state = csiState
			w.sequence = make([]byte, 0, 16)
		case 0x90, 0x98, 0x9d, 0x9e, 0x9f:
			w.state = stringState
		case '\n', '\t':
			output = utf8.AppendRune(output, r)
		default:
			if r >= 0x20 && !(r >= 0x7f && r <= 0x9f) && !(r >= 0x202a && r <= 0x202e) && !(r >= 0x2066 && r <= 0x2069) && r != 0x200e && r != 0x200f && r != 0x061c {
				output = utf8.AppendRune(output, r)
			}
		}
	}
	if len(output) > 0 {
		n, err := w.dst.Write(output)
		if err != nil {
			return 0, err
		}
		if n != len(output) {
			return 0, io.ErrShortWrite
		}
	}
	return len(p), nil
}
