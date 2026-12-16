package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
)

// Questions is where questions and answers meet. They're in different processes.
type Questions interface {
	question.Answers
	Ask(ctx context.Context, q question.Question) (int64, error)
	OpenQuestions(ctx context.Context) ([]question.Question, error)
	QuestionsOf(ctx context.Context, ref pull.Ref) ([]question.Question, error)
	EndQuestion(ctx context.Context, id int64, outcome question.Outcome, answer string, now time.Time) error
	EndQuestionsOf(ctx context.Context, ref pull.Ref, now time.Time) error
	Told(ctx context.Context, answers []question.Question) error
}

type askCommand struct {
	target
	side

	TextFile string `required:"" type:"existingfile" help:"The question in the first line, then what one needs to know, then 2 to 4 options that start with \"- \", the recommended one first."`
	Settled  int64  `help:"The number of a question that doesn't need an answer any more. The file then says how it was settled."`
}

// Run writes the question down, or closes one, and returns right away.
func (c askCommand) Run(ctx context.Context, world World) (err error) {
	text, err := readText(c.TextFile)
	if err != nil {
		return &usageError{err}
	}
	var q question.Question
	if c.Settled == 0 {
		if q, err = question.Parse(text); err != nil {
			return &usageError{fmt.Errorf("that's no question yet: %w", err)}
		}
	}
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	stop, err := world.link(ctx, memory, ref, c.Role)
	if err != nil {
		return err
	}
	defer stop()

	if c.Settled != 0 {
		return world.settle(ctx, memory, ref, c.Settled, text)
	}
	q.Ref, q.Role, q.Asked = ref, c.Role, world.Now()
	id, err := memory.Ask(ctx, q)
	if err != nil {
		return err
	}
	return world.print(fmt.Sprintf("ASKED question %d. Go on with everything that doesn't depend on it, then `watch`: it ends when the answer arrives.\n%s", id, world.whoTells(ctx, memory)))
}

func (w World) settle(ctx context.Context, memory Memory, ref pull.Ref, id int64, how string) error {
	questions, err := memory.QuestionsOf(ctx, ref)
	if err != nil {
		return err
	}
	for _, q := range questions {
		if q.ID != id {
			continue
		}
		if err := memory.EndQuestion(ctx, id, question.Settled, how, w.Now()); err != nil {
			return err
		}
		return w.print(fmt.Sprintf("Question %d is closed.\n", id))
	}
	return &usageError{fmt.Errorf("%s has no question %d", ref, id)}
}

// answersText comes before everything else, because it changes what Claude does next.
func answersText(answers []question.Question) string {
	p := &page{}
	for _, q := range answers {
		p.line("ANSWER to question %d: %s", q.ID, q.Text)
		if q.Outcome == question.Left {
			p.line("The user leaves it to you. Go with your recommendation: %s", q.Options[0])
		} else {
			p.line("The user says: %s", q.Answer)
		}
		p.line("")
	}
	return p.String()
}

// openText reminds Claude of what it asked, for instance after its context was summarized.
func openText(p *page, questions []question.Question) {
	first := true
	for _, q := range questions {
		if q.Outcome != question.StillOpen {
			continue
		}
		if first {
			p.line("\nWaiting for the user's answer:")
			first = false
		}
		p.line("  - question %d, asked %s: %s", q.ID, p.at(q.Asked), q.Text)
	}
}
