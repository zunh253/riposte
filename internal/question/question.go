// Package question lets Claude call you in when a person is really needed, and brings back your answer.
package question

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

// Outcome is how a question ended.
type Outcome string

// The outcomes. Left means that you leave the decision to Claude, Settled that it's answered without the dashboard, and
// Over that the pull request is merged or closed.
const (
	StillOpen Outcome = ""
	Answered  Outcome = "answered"
	Left      Outcome = "left"
	Settled   Outcome = "settled"
	Over      Outcome = "over"
)

// ErrEnded says that an answer came too late.
var ErrEnded = errors.New("this question isn't open any more")

// Question is something that only a person can decide.
type Question struct {
	ID   int64
	Ref  pull.Ref
	Role pull.Role
	// Text is the question itself, in one line.
	Text string
	// Context is what you need to know to answer it. It can be empty.
	Context string
	// Options are the possible answers. The first is the one that Claude recommends.
	Options []string
	Asked   time.Time

	Outcome Outcome
	// Answer is yours for Answered, and says how it came about for Settled.
	Answer string
	Ended  time.Time
}

const (
	fewestOptions, mostOptions = 2, 4
	longestLine                = 200
	longestContext             = 1500
)

// Parse reads a question as Claude writes it: the question in the first line, then what one needs to know, then the
// options as a list with the recommended one on top.
func Parse(text string) (Question, error) {
	first, rest, _ := strings.Cut(strings.TrimSpace(clean.Text(text)), "\n")
	q := Question{Text: strings.TrimSpace(strings.TrimLeft(first, "# "))}
	var about []string
	for line := range strings.Lines(rest) {
		option, isOption := strings.CutPrefix(strings.TrimSpace(line), "- ")
		switch {
		case isOption:
			q.Options = append(q.Options, strings.TrimSpace(option))
		case len(q.Options) == 0:
			about = append(about, strings.TrimRight(line, " \t\n"))
		case strings.TrimSpace(line) != "":
			return Question{}, fmt.Errorf("nothing can follow the options, but there's %q", strings.TrimSpace(line))
		}
	}
	q.Context = strings.TrimSpace(strings.Join(about, "\n"))
	return q, q.check()
}

func (q Question) check() error {
	if q.Text == "" || strings.HasPrefix(q.Text, "- ") {
		return errors.New("the first line has to be the question")
	}
	if n := len(q.Options); n < fewestOptions || n > mostOptions {
		return fmt.Errorf("it needs %d to %d options, as lines that start with \"- \", and has %d", fewestOptions, mostOptions, n)
	}
	for _, line := range append([]string{q.Text}, q.Options...) {
		if line == "" {
			return errors.New("an option is empty")
		}
		if utf8.RuneCountInString(line) > longestLine {
			return fmt.Errorf("the question and each option can have %d characters. Details belong between them", longestLine)
		}
	}
	if utf8.RuneCountInString(q.Context) > longestContext {
		return fmt.Errorf("that's too much to read: say what matters in %d characters", longestContext)
	}
	return nil
}

// Lines puts questions and answers into words, for the history of a pull request. You're called by the name that GitHub
// has for you.
func Lines(questions []Question, you pull.Person) []pull.Line {
	var out []pull.Line
	add := func(at time.Time, who, text string) { out = append(out, pull.Line{At: at, Who: who, Text: text}) }
	for _, q := range questions {
		add(q.Asked, "Claude", "asked: "+q.Text)
		switch q.Outcome {
		case Answered:
			add(q.Ended, you.String(), "answered: "+clean.Line(q.Answer))
		case Left:
			add(q.Ended, you.String(), "left it to Claude: "+q.Options[0])
		case Settled:
			add(q.Ended, "Claude", "closed the question: "+clean.Line(q.Answer))
		case StillOpen, Over:
		}
	}
	return out
}
