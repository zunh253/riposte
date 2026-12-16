// Riposte shows whose move it is on your pull requests, and starts the Claude Code skills that deal with them.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

func main() {
	if err := run(os.Stdout, buildVersion()); err != nil {
		fmt.Fprintln(os.Stderr, "riposte:", err)
		os.Exit(1)
	}
}

func run(out io.Writer, version string) error {
	_, err := fmt.Fprintf(out, "riposte %s\nEn garde! The specs are ready, the code is next.\n", version)
	return err
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(unknown version)"
	}
	return info.Main.Version
}
