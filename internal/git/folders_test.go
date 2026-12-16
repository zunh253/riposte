package git_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/git"
)

func TestFolders(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for _, name := range []string{"stuff/web-app/.git", "stuff/api/.git", "stuff/notes", "code/acme/design-kit/.git", "code/tool/.git", "code/.hidden/.git", "other/ignored/.git"} {
		if err := os.MkdirAll(filepath.Join(home, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(home, "stuff", "web-app-web-311"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "stuff", "web-app-web-311", ".git"), []byte("gitdir: …"), 0o600); err != nil {
		t.Fatal(err)
	}
	checkout := git.Checkout{Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
		folder := args[1]
		switch {
		case args[2] == "rev-parse" && filepath.Base(folder) == "web-app-web-311":
			return []byte(folder + "\n"), nil
		case args[2] == "remote" && filepath.Base(folder) != "tool":
			return []byte("git@github.com:acme/" + filepath.Base(folder) + ".git\n"), nil
		}
		return nil, errors.New("no repository")
	}}
	find := func(here string) []string {
		var got []string
		for _, folder := range checkout.Folders(t.Context(), here, home) {
			path, err := filepath.Rel(home, folder.Path)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, path+" "+folder.Repository.String())
		}
		return got
	}
	// From a worktree, its neighbours count, but worktrees themselves don't.
	want := []string{"stuff/api acme/api", "stuff/web-app acme/web-app", "code/acme/design-kit acme/design-kit"}
	if diff := cmp.Diff(want, find(filepath.Join(home, "stuff", "web-app-web-311"))); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff(want, find(filepath.Join(home, "stuff"))); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff(want[2:], find(home)); diff != "" {
		t.Error(diff)
	}
}
