package utils

import (
	"fmt"
	"os"
	"runtime"
)

// OpenPrivateFile never truncates a target or follows a configured file symlink.
// Directories containing executable configuration must not be writable by other
// users. Existing ordinary files have their permissions tightened as well.
func OpenPrivateFile(name string, flags int) (*os.File, error) {
	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		f, createErr := os.OpenFile(name, flags|os.O_CREATE|os.O_EXCL, 0o600)
		if createErr == nil {
			return f, nil
		}
		if !os.IsExist(createErr) {
			return nil, createErr
		}
		info, err = os.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("refusing non-regular private file: %s", name)
	}
	f, err := os.OpenFile(name, flags, 0o600)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		_ = f.Close()
		return nil, fmt.Errorf("private file changed while opening: %s", name)
	}
	if err = checkPrivateOwner(name, actual); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err = f.Chmod(0o600); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

func EnsurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("configuration path is not a directory: %s", path)
	}
	if err := checkPrivateOwner(path, info); err != nil {
		return err
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("configuration directory is writable by other users: %s", path)
	}
	return nil
}
