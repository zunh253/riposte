package host

import (
	"errors"
	"strings"
)

// Editor says how to open a text file for you.
type Editor struct {
	Env func(string) string
	// System is the operating system, the way Go calls it.
	System string
	// Remote says that you're connected from another computer, so a window here is of no use to you.
	Remote bool
}

// Command returns the program to start. Your own editor comes first, then whatever the system uses for text.
func (e Editor) Command(path string) ([]string, error) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		// It's often a command with options, such as `code --wait`.
		if command := strings.Fields(e.Env(name)); len(command) > 0 {
			return append(command, path), nil
		}
	}
	switch {
	case e.Remote:
		return nil, errors.New("set EDITOR to say what should open " + path)
	case e.System == "darwin":
		return []string{"open", "-t", path}, nil
	}
	return []string{"xdg-open", path}, nil
}
