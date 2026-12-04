//go:build windows

package utils

import "os"

func checkPrivateOwner(string, os.FileInfo) error {
	return nil
}
