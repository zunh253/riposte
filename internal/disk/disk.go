// Package disk writes files so that nobody ever reads half of one.
package disk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Write replaces a file in one step and creates its folder if needed. Only you can read the file. A link stays a link,
// because many people keep their settings in a repository and link to them.
func Write(path string, data []byte) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	draft, err := os.CreateTemp(folder, "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	defer func() { _ = os.Remove(draft.Name()) }() // does nothing after the rename
	_, err = draft.Write(data)
	if err := errors.Join(err, draft.Sync(), draft.Close()); err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	if err := os.Rename(draft.Name(), path); err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	return nil
}
