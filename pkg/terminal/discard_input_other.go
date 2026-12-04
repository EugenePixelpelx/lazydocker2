//go:build !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd

package terminal

import "os"

// DiscardInput is only implemented for POSIX terminals.
func DiscardInput(*os.File) {}
