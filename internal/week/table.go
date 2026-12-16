package week

import (
	"fmt"
	"strconv"
	"strings"
)

// Part is a group of numbers.
type Part string

// The parts.
const (
	YourPRs     Part = "Your PRs"
	YourReviews Part = "Your reviews"
	ClaudeShare Part = "Claude's share"
)

// Row is one number in words.
type Row struct {
	Part    Part
	Label   string
	Value   string
	Word    string
	Verdict Verdict
	// Heights are the bars of the trend, from 0 for no number to 8.
	Heights []int
	// Detail is what else there is to say. It's often empty.
	Detail string
}

const unknown = "–"

// Table puts the numbers into words.
func (c Calendar) Table(n Numbers) []Row {
	row := func(part Part, label, value string, f Figure) Row {
		if f.Now().Of == 0 && value == "" {
			value = unknown
		}
		return Row{Part: part, Label: label, Value: value, Word: f.Word, Verdict: f.Verdict, Heights: f.Heights()}
	}
	count := func(f Figure) string { return strconv.FormatFloat(f.Now().Number, 'f', -1, 64) }
	ifAny := func(f Figure, text string) string {
		if f.Now().Of == 0 {
			return ""
		}
		return text
	}

	merged := row(YourPRs, "Merged", count(n.Merged), n.Merged)
	merged.Detail = n.teams()
	claude := row(ClaudeShare, "Rounds it handled", count(n.Handled), n.Handled)
	claude.Detail = "It needed you for " + plural(n.Questions, "question") + " and " + plural(n.GoAheads, "go-ahead")
	if n.NoClaude {
		claude.Value, claude.Detail = unknown, "There's no data from before Riposte"
	}
	return []Row{
		merged,
		row(YourPRs, "From ready to merged, median", ifAny(n.ToMerge, c.Took(n.ToMerge.Took())), n.ToMerge),
		row(YourPRs, "Wait for the first review, median", ifAny(n.ToReview, c.Took(n.ToReview.Took())), n.ToReview),
		row(YourPRs, "Rounds until merged, median", ifAny(n.Rounds, count(n.Rounds)), n.Rounds),
		row(YourReviews, "Given", count(n.Given), n.Given),
		row(YourReviews, "Your response, median", ifAny(n.Response, c.Took(n.Response.Took())), n.Response),
		claude,
	}
}

// teams says how many were merged in each team: WEB 4, API 2. It's empty if there's only one team.
func (n Numbers) teams() string {
	if len(n.PerTeam) < 2 {
		return ""
	}
	parts := make([]string, len(n.PerTeam))
	for i, team := range n.PerTeam {
		parts[i] = fmt.Sprintf("%s %d", teamName(team.Team), team.N)
	}
	return strings.Join(parts, ", ")
}

func teamName(key string) string {
	if key == "" {
		return "Other"
	}
	return key
}

func times(n int) string {
	if n == 1 {
		return "once"
	}
	return fmt.Sprintf("%d times", n)
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
