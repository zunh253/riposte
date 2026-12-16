package program_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zunh253/riposte/internal/program"
)

func TestLasting(t *testing.T) {
	home := t.TempDir()
	path := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	for _, file := range []string{path("mise", "1.0.0", "riposte"), path("mise", "1.1.0", "riposte"), path("brew", "1.0.0", "bin", "riposte"), path("own", "riposte")} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		path("mise", "latest"): path("mise", "1.1.0"), path("bin", "riposte"): path("brew", "1.0.0", "bin", "riposte"),
	} {
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", path("bin"))

	for name, test := range map[string]struct{ from, want string }{
		"the newest has a neighbour":         {path("mise", "1.1.0", "riposte"), path("mise", "latest", "riposte")},
		"but that's another version":         {path("mise", "1.0.0", "riposte"), path("mise", "1.0.0", "riposte")},
		"a link in your PATH":                {path("brew", "1.0.0", "bin", "riposte"), path("bin", "riposte")},
		"a file of your own":                 {path("own", "riposte"), path("own", "riposte")},
		"deleted by an update in the middle": {path("gone", "riposte"), path("gone", "riposte")},
	} {
		if got := program.Lasting(test.from); got != test.want {
			t.Errorf("%s: got %s", name, got)
		}
	}
}
