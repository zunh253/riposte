package tui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zunh253/riposte/internal/config"
)

// binding connects a key with what it does.
type binding struct {
	keys  []string
	does  action
	about string // in the help
}

// bindings are all keys that can be changed, in the order of the help.
func bindings(keys config.Keys) []binding {
	if keys == nil {
		keys = config.DefaultKeys()
	}
	return []binding{
		{keys["up"], action{verb: move, n: -1}, "Up"},
		{keys["down"], action{verb: move, n: 1}, "Down"},
		{keys["previous_team"], action{verb: turnTeam, n: -1}, "The previous team"},
		{keys["next_team"], action{verb: turnTeam, n: 1}, "The next team"},
		{keys["main"], action{verb: mainStep}, "The main button, never \"go ahead\""},
		{keys["go_ahead"], action{verb: goAhead}, "Go ahead: merge, approve, or both"},
		{keys["not_yet"], action{verb: notYet}, "Not yet, send it back"},
		{keys["start"], action{verb: start}, "Start Claude: attack or defend"},
		{keys["start_auto"], action{verb: startAuto}, "The same, and Claude finishes by itself"},
		{keys["fleche"], action{verb: fleche}, "Flèche: approve and merge a package update"},
		{keys["fleche_auto"], action{verb: flecheAuto}, "The same, and Claude finishes by itself"},
		{keys["claude"], action{verb: goThere}, "Go to Claude"},
		{keys["browser"], action{verb: browse}, "Open in the browser"},
		{keys["stop"], action{verb: stop}, "Stop Claude"},
		{keys["find"], action{verb: find}, "Find"},
		{keys["more"], action{verb: showMore}, "All that's done today"},
		{keys["week"], action{verb: showWeek}, "The week, and its report"},
		{keys["refresh"], action{verb: refresh}, "Refresh"},
		{keys["help"], action{verb: help}, "All keys"},
		{keys["quit"], action{verb: quit}, "Quit"},
	}
}

// press finds what a key does.
func (d *Dashboard) press(key string) (action, bool) {
	switch key {
	case "esc":
		if d.escConfirms {
			return action{verb: seenUnasked}, true
		}
		return action{verb: back}, true
	case "left", "right":
		if d.week != nil {
			return action{verb: otherWeek, n: map[string]int{"left": -1, "right": 1}[key]}, true
		}
	case "pgup", "ctrl+u":
		return action{verb: scrollDetails, n: -5}, true
	case "pgdown", "ctrl+d":
		return action{verb: scrollDetails, n: 5}, true
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return action{verb: showTeam, n: int(key[0] - '0')}, true
	}
	i := slices.IndexFunc(d.bindings, func(b binding) bool { return slices.Contains(b.keys, key) })
	if i < 0 {
		return action{}, false
	}
	return d.bindings[i].does, true
}

// keyOf returns the key to show for a verb on a pull request. Attack and defend are the same verb with a key each.
func (d *Dashboard) keyOf(v verb, label string) string {
	for _, b := range d.bindings {
		if b.does.verb != v {
			continue
		}
		if len(b.keys) == 2 && (v == start || v == startAuto) && label != "" && label[0] == 'D' {
			return b.keys[1]
		}
		return cmp.Or(short()[b.keys[0]], b.keys[0])
	}
	return ""
}

// keysOf returns the keys for a verb that goes in two directions.
func (d *Dashboard) keysOf(v verb) string {
	var keys []string
	for _, b := range d.bindings {
		if b.does.verb == v {
			keys = append(keys, cmp.Or(short()[b.keys[0]], b.keys[0]))
		}
	}
	return strings.Join(keys, " ")
}

func short() map[string]string {
	return map[string]string{"enter": "⏎", "up": "↑", "down": "↓", "left": "←", "right": "→", "tab": "⇥", "shift+tab": "⇧⇥"}
}
