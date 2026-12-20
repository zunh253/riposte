package config

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Everybody copies from the docs, so what's there has to work, and nothing may be missing.
func TestDocs(t *testing.T) {
	t.Parallel()
	page := readDoc(t, "docs", "configuration.md")
	complete := ""
	for name, text := range map[string]string{"the README": readDoc(t, "README.md"), "the page": page} {
		blocks := regexp.MustCompile("(?s)```toml\n(.*?)```").FindAllStringSubmatch(text, -1)
		if len(blocks) == 0 {
			t.Errorf("%s has no example", name)
		}
		for _, block := range blocks {
			example := block[1]
			if len(example) > len(complete) {
				complete = example
			}
			if !strings.Contains(example, "owners") { // only a part of the file
				example = "owners = [\"acme\"]\n" + example
			}
			if _, err := Parse([]byte(example), "/home/aiko", time.UTC); err != nil {
				t.Errorf("an example in %s doesn't work: %v\n%s", name, err, example)
			}
		}
	}

	shown := map[string]bool{}
	for name := range lines([]byte(complete)) {
		shown[regexp.MustCompile(`\[\d+\]`).ReplaceAllString(name, "")] = true
	}
	for _, table := range settings(reflect.TypeFor[file](), nil) {
		if table == "keys" { // these have names of their own, see below
			continue
		}
		names := settings(reflect.TypeFor[file](), []string{table})
		if len(names) == 0 { // a setting of its own, not a table
			names = []string{table}
		}
		for _, name := range names {
			if !strings.Contains(page, "\n| `"+name+"` |") {
				t.Errorf("%s isn't explained in %s", name, table)
			}
			if !shown[name] && !shown[table+"."+name] {
				t.Errorf("%s isn't in the complete example in %s", name, table)
			}
		}
	}

	signs := map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→", "tab": "Tab", "shift+tab": "Shift+Tab", "enter": "Enter"}
	for name, keys := range DefaultKeys() {
		signed := make([]string, len(keys))
		for i, key := range keys {
			signed[i] = "`" + cmp.Or(signs[key], key) + "`"
		}
		row := fmt.Sprintf("| `%s` | %s", name, strings.Join(signed, " "))
		if !strings.Contains(page, row+" |") {
			t.Errorf("the key isn't explained, or is another one: %s", row)
		}
	}
}

func readDoc(t *testing.T, path ...string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}
