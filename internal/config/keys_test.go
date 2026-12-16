package config_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/config"
)

func TestKeys(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		keys  string
		wrong string
	}{
		"another one":      {"browser = \"b\"", ""},
		"a swap":           {"browser = \"t\"\nclaude = \"o\"", ""},
		"a word":           {"main = \"space\"", ""},
		"unknown name":     {"browsr = \"b\"", `line 3: nothing in the dashboard is called "browsr". Did you mean browser?`},
		"nothing like it":  {"teleport = \"b\"", `Possible are browser, claude, down`},
		"two letters":      {"browser = \"ob\"", `line 3: "ob" is no key`},
		"no letter":        {"browser = \"\"", `line 3: "" is no key`},
		"a number":         {"browser = \"4\"", `line 3: "4" is taken: numbers are for teams and answers`},
		"taken":            {"browser = \"x\"", `line 3: "x" is the key for "stop" already`},
		"taken the other":  {"stop = \"o\"", `line 3: "o" is the key for "browser" already`},
		"two new ones":     {"stop = \"e\"\nfind = \"e\"", `"e" is the key for "find" already`},
		"kind of a number": {"browser = 4", `line 3: "keys.browser" has the wrong kind of value`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := config.Parse([]byte("owners = [\"acme\"]\n[keys]\n"+test.keys+"\n"), "/home/me", time.UTC)
			if (err == nil) != (test.wrong == "") || (err != nil && !strings.Contains(err.Error(), test.wrong)) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestOwnKeyReplacesTheOthers(t *testing.T) {
	t.Parallel()
	got, err := config.Parse([]byte("owners = [\"acme\"]\n[keys]\nstart = \"s\""), "/home/me", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Keys["start"], []string{"s"}) || !slices.Equal(got.Keys["up"], []string{"up", "k"}) {
		t.Errorf("got %v", got.Keys)
	}
}
