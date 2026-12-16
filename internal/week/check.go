package week

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// doubt is written behind everything in a draft that isn't in the facts.
const doubt = " **(check this)**"

// Report turns Claude's draft into the report. Everything in it that doesn't come from the facts is marked, and links to
// anywhere else are taken out. It returns the number of marks too.
func (f Facts) Report(draft string) (text string, doubts int) {
	checked, doubts := f.check(draft)
	var b strings.Builder
	b.WriteString(f.Title() + "\n\n")
	if doubts > 0 {
		places := "places are"
		if doubts == 1 {
			places = "place is"
		}
		fmt.Fprintf(&b, "> ⚠️ %d %s marked with \"check this\", because Riposte can't find that in the week's facts.\n\n", doubts, places)
	}
	b.WriteString(strings.TrimSpace(checked) + "\n\n")
	if missing := f.missing(draft); len(missing) > 0 {
		b.WriteString("## Also this week\n\n" + list(missing) + "\n")
	}
	b.WriteString(f.numbers())
	return b.String(), doubts
}

// missing are the pull requests that the draft leaves out.
func (f Facts) missing(draft string) []Entry {
	var out []Entry
	for _, entry := range slices.Concat(f.Shipped, f.Reviewed, f.Stuck) {
		if !strings.Contains(draft, entry.Ref.URL()) && !slices.ContainsFunc(out, func(e Entry) bool { return e.Ref.Same(entry.Ref) }) {
			out = append(out, entry)
		}
	}
	return out
}

func (f Facts) entries() []Entry { return slices.Concat(f.Shipped, f.Reviewed, f.Stuck, f.Next) }

// check marks what isn't in the facts, line by line.
func (f Facts) check(draft string) (string, int) {
	c := checker{entries: f.entries(), numbers: f.allNumbers()}
	lines := strings.Split(draft, "\n")
	for i, line := range lines {
		lines[i] = c.line(line)
	}
	return strings.Join(lines, "\n"), c.doubts
}

// allNumbers are those in the facts, without the ones in titles: "Fix 3 typos" doesn't mean that three of anything were
// merged.
func (f Facts) allNumbers() map[string]bool {
	texts := slices.Concat([]string{strconv.Itoa(f.Week.Year), strconv.Itoa(f.Week.Number)}, f.Numbers)
	for i := range 7 {
		day := f.Week.Start(time.UTC).AddDate(0, 0, i)
		texts = append(texts, strconv.Itoa(day.Year()), strconv.Itoa(day.Day()))
	}
	for _, entries := range [][]Entry{f.Shipped, f.Reviewed, f.Stuck, f.Next} {
		perTeam := make(map[string]int)
		for _, entry := range entries {
			perTeam[entry.Team]++
			texts = append(texts, entry.Note)
		}
		texts = append(texts, strconv.Itoa(len(entries)))
		for _, n := range perTeam {
			texts = append(texts, strconv.Itoa(n))
		}
	}
	out := make(map[string]bool)
	for _, text := range texts {
		for _, n := range digits().FindAllString(text, -1) {
			out[n] = true
		}
	}
	return out
}

func digits() *regexp.Regexp { return regexp.MustCompile(`\d+(?:[.,:]\d+)*`) }

// tokens finds everything in a line that has to be checked: links, addresses, pull requests, numbers, and numbers in words.
func tokens() *regexp.Regexp {
	return regexp.MustCompile(`(?i)!?\[(?P<text>[^\]]*)\](?:\((?P<target>[^)]*)\)|:\s*(?P<reference>\S+))` +
		`|(?P<address>(?:[a-z][a-z0-9+.-]*://|www\.)[^\s)>\]]+)` +
		`|(?P<pr>[\w.-]+(?:/[\w.-]+)?#\d+)` +
		`|(?P<number>\d+(?:[.,:]\d+)*)` +
		`|\b(?P<word>` + strings.Join(words(), "|") + `)\b`)
}

// words are the numbers that people write out. "One" isn't there, because it's rarely a number.
func words() []string {
	return []string{"two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
}

type checker struct {
	entries []Entry
	numbers map[string]bool
	doubts  int
}

func (c *checker) line(line string) string {
	// The titles of the pull requests on this line may have numbers of their own.
	titles := make(map[string]bool)
	for _, entry := range c.entries {
		if strings.Contains(line, entry.Ref.URL()) || strings.Contains(line, entry.Ref.Short()) {
			for _, n := range digits().FindAllString(entry.Title, -1) {
				titles[n] = true
			}
			for word := range strings.FieldsSeq(strings.ToLower(entry.Title)) {
				if i := slices.Index(words(), word); i >= 0 {
					titles[strconv.Itoa(i+2)] = true
				}
			}
		}
	}
	var b strings.Builder
	rest := regexp.MustCompile(`^\s*\d+[.)]\s`).FindString(line) // the number of a list
	b.WriteString(rest)
	line = line[len(rest):]
	find := tokens()
	at := 0
	for _, match := range find.FindAllStringSubmatchIndex(line, -1) {
		part := func(name string) string {
			i := 2 * find.SubexpIndex(name)
			if match[i] < 0 {
				return ""
			}
			return line[match[i]:match[i+1]]
		}
		b.WriteString(escape(line[at:match[0]]))
		at = match[1]
		b.WriteString(c.token(line[match[0]:match[1]], part, titles))
	}
	b.WriteString(escape(line[at:]))
	return b.String()
}

// token returns what's written instead of something that had to be checked.
func (c *checker) token(whole string, part func(string) string, titles map[string]bool) string {
	doubtful := func(text string) string {
		c.doubts++
		return escape(text) + doubt
	}
	switch {
	case strings.Contains(whole, "["):
		text, target := part("text"), strings.TrimSpace(part("target")+part("reference"))
		i := slices.IndexFunc(c.entries, func(e Entry) bool { return e.Ref.URL() == target })
		other := regexp.MustCompile(`#\d+`).FindString(text)
		if i < 0 || strings.HasPrefix(whole, "!") || other != "" && !strings.HasSuffix(c.entries[i].Ref.Short(), other) {
			// Nothing in the facts leads there, so the address goes: it may come from a title that somebody else wrote.
			return doubtful(text)
		}
		return "[" + escape(text) + "](" + target + ")"
	case part("address") != "":
		if slices.ContainsFunc(c.entries, func(e Entry) bool { return e.Ref.URL() == whole }) {
			return whole
		}
		return doubtful("an address")
	case part("pr") != "":
		if slices.ContainsFunc(c.entries, func(e Entry) bool { return e.Ref.Short() == whole || e.Ref.String() == whole }) {
			return whole
		}
	case part("number") != "":
		if c.numbers[whole] || titles[whole] {
			return whole
		}
	case part("word") != "":
		n := strconv.Itoa(2 + slices.Index(words(), strings.ToLower(whole)))
		if c.numbers[n] || titles[n] {
			return whole
		}
	}
	return doubtful(whole)
}

// escape keeps HTML from being any.
func escape(text string) string { return strings.ReplaceAll(text, "<", `\<`) }
