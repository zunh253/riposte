package config

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

// file is the form of the file. A pointer tells a missing setting from an empty one.
type file struct {
	Owners     []string `toml:"owners"`
	UpdateBots []string `toml:"update_bots"`
	Me         struct {
		WorkDays      []string `toml:"work_days"`
		WorkHours     string   `toml:"work_hours"`
		RespondWithin string   `toml:"respond_within"`
		DaysOff       []string `toml:"days_off"`
	} `toml:"me"`
	Team []struct {
		Key    string   `toml:"key"`
		Repos  []string `toml:"repos"`
		Finish string   `toml:"finish"`
	} `toml:"team"`
	Repo []struct {
		Name       string `toml:"name"`
		Folder     string `toml:"folder"`
		RexSession string `toml:"rex_session"`
	} `toml:"repo"`
	Alerts struct {
		Notify *bool  `toml:"notify"`
		Sound  *bool  `toml:"sound"`
		Phone  bool   `toml:"phone"`
		Quiet  string `toml:"quiet"`
	} `toml:"alerts"`
	Look struct {
		Emoji  *bool `toml:"emoji"`
		Motion *bool `toml:"motion"`
	} `toml:"look"`
	Keys map[string]string `toml:"keys"`
}

// MistakeError is something wrong in the file.
type MistakeError struct {
	// Line is 0 when the mistake is something missing.
	Line int
	Text string
}

func (m *MistakeError) Error() string {
	if m.Line == 0 {
		return "  " + m.Text
	}
	return fmt.Sprintf("  line %d: %s", m.Line, m.Text)
}

// Parse checks the file and reports every mistake at once.
func Parse(data []byte, home string, zone *time.Location) (Config, error) {
	var raw file
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&raw); err != nil {
		return Config{}, explain(err)
	}
	r := reader{lines: lines(data), home: home}
	config := r.read(raw)
	config.Calendar.Zone = zone
	return config, errors.Join(r.mistakes...)
}

// explain turns the library's errors into ones that name the line and what was probably meant.
func explain(err error) error {
	if unknown, ok := errors.AsType[*toml.StrictMissingError](err); ok {
		var mistakes []error
		for _, field := range unknown.Errors {
			line, _ := field.Position()
			key := field.Key()
			name := key[len(key)-1]
			text := fmt.Sprintf("there's no setting %q", strings.Join(key, "."))
			if meant := closest(name, settings(reflect.TypeFor[file](), key[:len(key)-1])); meant != "" {
				text += fmt.Sprintf(". Did you mean %q?", meant)
			}
			mistakes = append(mistakes, &MistakeError{Line: line, Text: text})
		}
		return errors.Join(mistakes...)
	}
	if wrong, ok := errors.AsType[*toml.DecodeError](err); ok {
		line, _ := wrong.Position()
		text := strings.TrimPrefix(wrong.Error(), "toml: ")
		if key := wrong.Key(); len(key) > 0 {
			text = fmt.Sprintf("%q has the wrong kind of value", strings.Join(key, "."))
		}
		return &MistakeError{Line: line, Text: text}
	}
	return &MistakeError{Text: err.Error()}
}

// reader turns the raw file into a checked one and collects the mistakes.
type reader struct {
	lines    map[string]int
	home     string
	mistakes []error
}

func (r *reader) wrong(setting, format string, args ...any) {
	r.mistakes = append(r.mistakes, &MistakeError{Line: r.lines[setting], Text: fmt.Sprintf(format, args...)})
}

func (r *reader) read(raw file) Config {
	config := Config{
		Alerts: Alerts{Notify: orTrue(raw.Alerts.Notify), Sound: orTrue(raw.Alerts.Sound), Phone: raw.Alerts.Phone},
		Look:   Look{Emoji: orTrue(raw.Look.Emoji), Motion: orTrue(raw.Look.Motion)},
	}
	if len(raw.Owners) == 0 {
		r.wrong("owners", `"owners" is missing: say whose repositories to look at, such as owners = ["acme"]`)
	}
	for _, owner := range raw.Owners {
		if _, err := pull.NewRepository(owner, "any"); err != nil {
			r.wrong("owners", "%v", err)
			continue
		}
		config.Owners = append(config.Owners, owner)
	}
	for _, bot := range raw.UpdateBots {
		// An app's login ends in [bot] in some places, and the rule takes care of that.
		if _, err := pull.NewRepository(strings.TrimSuffix(bot, "[bot]"), "any"); err != nil {
			r.wrong("update_bots", "%q is no GitHub login", bot)
			continue
		}
		config.UpdateBots = append(config.UpdateBots, bot)
	}
	r.readMe(raw, &config)
	r.readTeams(raw, &config)
	r.readRepos(raw, &config)
	if raw.Alerts.Quiet != "" {
		span, err := week.ParseSpan(raw.Alerts.Quiet)
		if err != nil {
			r.wrong("alerts.quiet", "%v", err)
		}
		config.Alerts.Quiet = span
	}
	config.Keys = r.keys(raw.Keys)
	return config
}

func (r *reader) readMe(raw file, config *Config) {
	days := map[string]time.Weekday{
		"mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday, "thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday, "sun": time.Sunday,
	}
	me := raw.Me
	if me.WorkDays == nil {
		me.WorkDays = []string{"mon", "tue", "wed", "thu", "fri"}
	}
	config.Calendar.Days = map[time.Weekday]bool{}
	for _, name := range me.WorkDays {
		day, ok := days[strings.ToLower(name)]
		if !ok {
			r.wrong("me.work_days", "%q is no day: use mon, tue, wed, thu, fri, sat or sun", name)
		}
		config.Calendar.Days[day] = true
	}

	hours, err := week.ParseSpan(or(me.WorkHours, "09:00-17:00"))
	switch {
	case err != nil:
		r.wrong("me.work_hours", "%v", err)
	case hours.PastMidnight():
		r.wrong("me.work_hours", "working hours can't go past midnight")
	}
	config.Calendar.Hours = hours

	config.RespondWithin, err = time.ParseDuration(or(me.RespondWithin, "8h"))
	if err != nil || config.RespondWithin <= 0 {
		r.wrong("me.respond_within", "%q is no length of time, such as 8h or 90m", me.RespondWithin)
	}

	config.Calendar.Off = map[week.Date]bool{}
	for _, text := range me.DaysOff {
		day, err := time.Parse(time.DateOnly, text)
		if err != nil {
			r.wrong("me.days_off", "%q is no date, such as 2026-12-24", text)
			continue
		}
		config.Calendar.Off[week.DateOf(day)] = true
	}
}

func (r *reader) readTeams(raw file, config *Config) {
	for i, team := range raw.Team {
		at := fmt.Sprintf("team[%d]", i)
		if board.IssueKey(team.Key+"-1") == "" {
			r.wrong(either(r.lines, at+".key", at), `a team needs a "key", such as WEB for issues like WEB-123`)
		}
		if slices.ContainsFunc(config.Teams, func(t board.Team) bool { return strings.EqualFold(t.Key, team.Key) }) {
			r.wrong(at+".key", "the team %q is here twice", team.Key)
		}
		finish := board.Finish(or(team.Finish, string(board.Hold)))
		if finish != board.Hold && finish != board.Auto {
			r.wrong(at+".finish", `"finish" is %q, but has to be "hold" or "auto"`, team.Finish)
		}
		clean := board.Team{Key: strings.ToUpper(team.Key), Finish: finish}
		for _, name := range team.Repos {
			repository, err := pull.ParseRepository(name)
			if err != nil {
				r.wrong(at+".repos", "%v", err)
				continue
			}
			clean.Repos = append(clean.Repos, repository)
		}
		config.Teams = append(config.Teams, clean)
	}
}

func (r *reader) readRepos(raw file, config *Config) {
	for i, repo := range raw.Repo {
		at := fmt.Sprintf("repo[%d]", i)
		name, err := pull.ParseRepository(repo.Name)
		if err != nil {
			r.wrong(either(r.lines, at+".name", at), `a repo needs a "name", such as acme/web-app`)
			continue
		}
		if _, twice := config.Repo(name); twice {
			r.wrong(at+".name", "the repo %q is here twice", repo.Name)
		}
		folder, err := expand(repo.Folder, r.home)
		if err != nil {
			r.wrong(either(r.lines, at+".folder", at), `the "folder" of %s: %v`, name, err)
		}
		config.Repos = append(config.Repos, Repo{Name: name, Folder: folder, RexSession: or(repo.RexSession, name.Name)})
	}
}

// lines finds the line of every setting. The names are like team[0].key, and team[0] is the line of [[team]].
func lines(data []byte) map[string]int {
	out, count := map[string]int{}, map[string]int{}
	parser := unstable.Parser{}
	parser.Reset(data)
	prefix := ""
	for parser.NextExpression() {
		expression := parser.Expression()
		var parts []string
		line := 0
		for key := expression.Key(); key.Next(); {
			parts = append(parts, string(key.Node().Data))
			line = parser.Shape(key.Node().Raw).Start.Line
		}
		name := strings.Join(parts, ".")
		switch expression.Kind { //nolint:exhaustive // the other kinds only occur inside these
		case unstable.ArrayTable:
			name = fmt.Sprintf("%s[%d]", name, count[name])
			count[strings.Join(parts, ".")]++
			prefix = name + "."
		case unstable.Table:
			prefix = name + "."
		default:
			name = prefix + name
		}
		out[name] = line
	}
	return out
}

// settings lists what can stand in a table.
func settings(form reflect.Type, table []string) []string {
	for _, name := range table {
		for field := range form.Fields() {
			if field.Tag.Get("toml") == name {
				form = field.Type
				break
			}
		}
		if form.Kind() == reflect.Slice {
			form = form.Elem()
		}
		if form.Kind() != reflect.Struct {
			return nil
		}
	}
	var names []string
	for field := range form.Fields() {
		names = append(names, field.Tag.Get("toml"))
	}
	return names
}

// closest finds the name that was probably meant, or nothing if none is close.
func closest(typed string, names []string) string {
	best, distance := "", max(1, len(typed)/3)+1
	for _, name := range names {
		if d := edits(typed, name); d < distance {
			best, distance = name, d
		}
	}
	return best
}

// edits counts the letters to add, remove or change to get from one word to the other.
func edits(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diagonal := row[0]
		row[0] = i + 1
		for j := range len(b) {
			change := diagonal
			if a[i] != b[j] {
				change++
			}
			diagonal = row[j+1]
			row[j+1] = min(change, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

func either(lines map[string]int, first, second string) string {
	if _, ok := lines[first]; ok {
		return first
	}
	return second
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func orTrue(value *bool) bool { return value == nil || *value }
