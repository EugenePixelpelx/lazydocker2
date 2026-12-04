//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package terminal

import (
	"os"

	"golang.org/x/sys/unix"
)

// TIOCFLUSH takes the FREAD and FWRITE flags of <sys/fcntl.h>.
const flushRead = 0x1

// DiscardInput drops what the terminal has received and the program has not
// read yet.
func DiscardInput(tty *os.File) {
	_ = unix.IoctlSetPointerInt(int(tty.Fd()), unix.TIOCFLUSH, flushRead)
}
