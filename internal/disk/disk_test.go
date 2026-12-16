package disk_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zunh253/riposte/internal/disk"
)

func TestWrite(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	path, link := filepath.Join(folder, "deep", "down", "file.toml"), filepath.Join(folder, "link.toml")
	write := func(path, text string) {
		t.Helper()
		if err := disk.Write(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "one")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	write(link, "two")
	if target, err := os.Readlink(link); err != nil || target != path {
		t.Errorf("the link is gone: %s, %v", target, err)
	}
	if text, err := os.ReadFile(path); err != nil || string(text) != "two" {
		t.Errorf("got %q, %v", text, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("got %v, %v", info.Mode(), err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Errorf("left %v behind, %v", entries, err)
	}
	if err := disk.Write(filepath.Join(path, "below-a-file"), nil); err == nil {
		t.Error("a file can't be a folder")
	}
}
