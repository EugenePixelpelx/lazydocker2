package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrivateFiles(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "config.yml")
	f, err := OpenPrivateFile(name, os.O_WRONLY)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteString("private"); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %o", info.Mode().Perm())
	}
	if runtime.GOOS == "windows" {
		return
	}
	link := filepath.Join(dir, "link")
	if err = os.Symlink(name, link); err != nil {
		t.Fatal(err)
	}
	if f, err = OpenPrivateFile(link, os.O_WRONLY); err == nil {
		f.Close()
		t.Fatal("accepted symlink")
	}
	content, err := os.ReadFile(name)
	if err != nil || string(content) != "private" {
		t.Fatal("target modified")
	}
	if err = os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err = EnsurePrivateDirectory(dir); err == nil {
		t.Fatal("accepted shared writable directory")
	}
}
