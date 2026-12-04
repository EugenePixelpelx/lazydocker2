package terminal

import (
	"os"

	"golang.org/x/sys/unix"
)

// DiscardInput drops what the terminal has received and the program has not
// read yet.
func DiscardInput(tty *os.File) {
	_ = unix.IoctlSetInt(int(tty.Fd()), unix.TCFLSH, unix.TCIFLUSH)
}
