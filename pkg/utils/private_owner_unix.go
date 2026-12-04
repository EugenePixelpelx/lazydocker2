//go:build !windows

package utils

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
)

// checkPrivateOwner rejects configuration owned by another account: its
// owner could make lazydocker run arbitrary commands as the current user.
func checkPrivateOwner(path string, info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	owner, euid := int(stat.Uid), os.Geteuid()
	if trustedOwner(owner, euid, os.Getenv("SUDO_UID")) {
		return nil
	}
	return fmt.Errorf("refusing %s: it is owned by uid %d, not by the current user (uid %d)", path, owner, euid)
}

// Under `sudo -E` root keeps the invoking user's HOME. That user already
// controls the root session, so their files are accepted there too.
func trustedOwner(owner, euid int, sudoUID string) bool {
	if owner == euid || owner == 0 {
		return true
	}
	invoker, err := strconv.Atoi(sudoUID)
	return euid == 0 && err == nil && invoker == owner
}
