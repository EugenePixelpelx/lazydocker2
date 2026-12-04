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
//
// Nothing a container writes may affect how later lines are shown, otherwise
// one short write could hide all following log output. Only complete
// sequences of bounded length are removed: when a sequence is cut short by a
// newline, by a byte that cannot belong to it or by its length limit, the
// printable text read so far is written out as ordinary text. Colors end with
// the line that set them, so text cannot be left in an unreadable color.
type LogWriter struct {
	mu           sync.Mutex
	dst          io.Writer
	state        byte
	held         []byte
	sgr          bool
	intermediate bool
	styled       bool
	pending      []byte
}

func NewLogWriter(dst io.Writer) *LogWriter { return &LogWriter{dst: dst} }

const (
	textState byte = iota
	escapeState
	intermediateState
	csiState
	stringState
	stringEscapeState
)

const (
	maxIntermediateLength = 16
	maxCSILength          = 128
	maxStringLength       = 4096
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
		output = w.filter(output, r)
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

func (w *LogWriter) filter(output []byte, r rune) []byte {
	switch w.state {
	case escapeState:
		switch {
		case r == '[':
			w.startCSI()
		case r == ']' || r == 'P' || r == 'X' || r == '^' || r == '_':
			w.state = stringState
		case r == 0x1b:
		case r >= 0x20 && r <= 0x2f:
			w.state = intermediateState
			w.held = append(w.held, byte(r))
		case r >= 0x30 && r <= 0x7e:
			w.state = textState
		default:
			w.state = textState
			return w.text(output, r)
		}
		return output
	case intermediateState:
		switch {
		case r >= 0x20 && r <= 0x2f && len(w.held) < maxIntermediateLength:
			w.held = append(w.held, byte(r))
		case r >= 0x30 && r <= 0x7e:
			w.held = nil
			w.state = textState
		default:
			return w.text(w.abandon(output), r)
		}
		return output
	case csiState:
		switch {
		case r >= 0x30 && r <= 0x3f && !w.intermediate && len(w.held) < maxCSILength:
			w.sgr = w.sgr && (r >= '0' && r <= '9' || r == ';' || r == ':')
			w.held = append(w.held, byte(r))
		case r >= 0x20 && r <= 0x2f && len(w.held) < maxCSILength:
			w.sgr = false
			w.intermediate = true
			w.held = append(w.held, byte(r))
		case r >= 0x40 && r <= 0x7e:
			if r == 'm' && w.sgr {
				output = append(output, 0x1b, '[')
				output = append(output, w.held...)
				output = append(output, 'm')
				w.styled = len(w.held) > 0 && string(w.held) != "0"
			}
			w.held = nil
			w.state = textState
		default:
			return w.text(w.abandon(output), r)
		}
		return output
	case stringState:
		switch {
		case r == '\a' || r == 0x9c:
			w.held = nil
			w.state = textState
		case r == 0x1b:
			w.state = stringEscapeState
		case r == '\n':
			return w.text(w.abandon(output), r)
		case r == '\t' || printable(r):
			if len(w.held)+utf8.RuneLen(r) > maxStringLength {
				return w.text(w.abandon(output), r)
			}
			w.held = utf8.AppendRune(w.held, r)
		}
		return output
	case stringEscapeState:
		switch r {
		case '\\', '\a', 0x9c:
			w.held = nil
			w.state = textState
		case 0x1b:
		default:
			// ESC followed by anything but a backslash cancels the string and
			// starts a new escape sequence.
			output = w.abandon(output)
			w.state = escapeState
			return w.filter(output, r)
		}
		return output
	}
	return w.text(output, r)
}

func (w *LogWriter) text(output []byte, r rune) []byte {
	switch r {
	case 0x1b:
		w.state = escapeState
	case 0x9b:
		w.startCSI()
	case 0x90, 0x98, 0x9d, 0x9e, 0x9f:
		w.state = stringState
	case '\n':
		if w.styled {
			output = append(output, "\x1b[0m"...)
			w.styled = false
		}
		output = append(output, '\n')
	case '\t':
		output = append(output, '\t')
	default:
		if printable(r) {
			output = utf8.AppendRune(output, r)
		}
	}
	return output
}

func (w *LogWriter) startCSI() {
	w.state = csiState
	w.sgr = true
	w.intermediate = false
}

func (w *LogWriter) abandon(output []byte) []byte {
	output = append(output, w.held...)
	w.held = nil
	w.state = textState
	return output
}

func printable(r rune) bool {
	return r >= 0x20 && !(r >= 0x7f && r <= 0x9f) && !(r >= 0x202a && r <= 0x202e) && !(r >= 0x2066 && r <= 0x2069) && r != 0x200e && r != 0x200f && r != 0x061c
}
