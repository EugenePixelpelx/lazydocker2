//go:build !windows

package utils

import (
	"os"
	"syscall"
	"testing"
)

type ownedInfo struct {
	os.FileInfo
	uid uint32
}

func (i ownedInfo) Sys() any { return &syscall.Stat_t{Uid: i.uid} }

func TestPrivateFilesRejectForeignOwners(t *testing.T) {
	dir := t.TempDir()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = checkPrivateOwner(dir, info); err != nil {
		t.Fatal(err)
	}
	foreign := uint32(os.Geteuid() + 4242)
	if checkPrivateOwner(dir, ownedInfo{info, foreign}) == nil {
		t.Fatal("accepted configuration owned by another user")
	}
	if err = checkPrivateOwner(dir, ownedInfo{info, 0}); err != nil {
		t.Fatal(err)
	}
}

func TestTrustedOwner(t *testing.T) {
	for _, tc := range []struct {
		owner, euid int
		sudoUID     string
		want        bool
	}{
		{1000, 1000, "", true},
		{0, 1000, "", true},
		{1001, 1000, "", false},
		{1001, 1000, "1001", false},
		{1000, 0, "1000", true},
		{1000, 0, "", false},
		{1000, 0, "1001", false},
		{1000, 0, "not-a-number", false},
	} {
		if got := trustedOwner(tc.owner, tc.euid, tc.sudoUID); got != tc.want {
			t.Errorf("owner %d euid %d SUDO_UID %q: got %v", tc.owner, tc.euid, tc.sudoUID, got)
		}
	}
}
