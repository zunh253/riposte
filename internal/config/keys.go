package config

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Keys are the keys of the dashboard, by the name of what they do.
type Keys map[string][]string

// DefaultKeys are the ones that you don't have to set.
func DefaultKeys() Keys {
	return Keys{
		"up": {"up", "k"}, "down": {"down", "j"}, "main": {"enter"},
		"next_team": {"right", "tab"}, "previous_team": {"left", "shift+tab"},
		"go_ahead": {"g"}, "not_yet": {"n"}, "start": {"a", "d"}, "start_auto": {"A", "D"},
		"fleche": {"f"}, "fleche_auto": {"F"},
		"claude": {"t"}, "browser": {"o"}, "stop": {"x"},
		"find": {"/"}, "more": {"m"}, "week": {"w"}, "refresh": {"r"}, "help": {"?"}, "quit": {"q"},
	}
}

// keys puts your own keys over the default ones. One key can't do two things.
func (r *reader) keys(own map[string]string) Keys {
	keys := DefaultKeys()
	for _, name := range slices.Sorted(maps.Keys(own)) {
		key, at := own[name], "keys."+name
		if _, known := keys[name]; !known {
			r.wrong(at, "nothing in the dashboard is called %q. %s", name, suggestion(name, slices.Sorted(maps.Keys(keys))))
			continue
		}
		switch {
		case utf8.RuneCountInString(key) != 1 && !slices.Contains([]string{"enter", "space", "tab", "up", "down", "left", "right"}, key):
			r.wrong(at, "%q is no key. Use a single character, or one of enter, space, tab, up, down, left and right", key)
		case strings.ContainsAny(key, "0123456789"):
			r.wrong(at, "%q is taken: numbers are for teams and answers", key)
		default:
			keys[name] = []string{key}
		}
	}
	used := make(map[string]string)
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		for _, key := range keys[name] {
			if other, twice := used[key]; twice {
				mine := name
				if _, changed := own[name]; !changed {
					mine, other = other, name
				}
				r.wrong("keys."+mine, "%q is the key for %q already. Give that one another key too", key, other)
				continue
			}
			used[key] = name
		}
	}
	return keys
}

func suggestion(typed string, names []string) string {
	if near := closest(typed, names); near != "" {
		return "Did you mean " + near + "?"
	}
	return "Possible are " + strings.Join(names, ", ")
}
