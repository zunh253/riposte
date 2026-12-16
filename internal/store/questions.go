package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/store/query"
)

// Ask writes a question down and returns its number.
func (s *Store) Ask(ctx context.Context, q question.Question) (int64, error) {
	id, err := s.queries.AskQuestion(ctx, query.AskQuestionParams{
		Owner: q.Ref.Owner, Repo: q.Ref.Repo, Number: int64(q.Ref.Number), Role: string(q.Role),
		Text: q.Text, Context: q.Context, Options: strings.Join(q.Options, "\n"), Asked: q.Asked.Unix(),
	})
	if err != nil {
		return 0, fmt.Errorf("ask about %s: %w", q.Ref, err)
	}
	return id, nil
}

// OpenQuestions returns everything that waits for your answer, the oldest first.
func (s *Store) OpenQuestions(ctx context.Context) ([]question.Question, error) {
	rows, err := s.queries.OpenQuestions(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the open questions: %w", err)
	}
	return toQuestions(rows), nil
}

// QuestionsOf returns every question that a pull request ever had, in the order of time.
func (s *Store) QuestionsOf(ctx context.Context, ref pull.Ref) ([]question.Question, error) {
	rows, err := s.queries.QuestionsOf(ctx, query.QuestionsOfParams{Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number)})
	if err != nil {
		return nil, fmt.Errorf("read the questions of %s: %w", ref, err)
	}
	return toQuestions(rows), nil
}

// NewAnswers returns what you've answered and Claude hasn't been told yet.
func (s *Store) NewAnswers(ctx context.Context, ref pull.Ref, role pull.Role) ([]question.Question, error) {
	rows, err := s.queries.NewAnswers(ctx, query.NewAnswersParams{Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number), Role: string(role)})
	if err != nil {
		return nil, fmt.Errorf("look for answers on %s: %w", ref, err)
	}
	return toQuestions(rows), nil
}

// EndQuestion closes one question. It returns question.ErrEnded when it was closed before.
func (s *Store) EndQuestion(ctx context.Context, id int64, outcome question.Outcome, answer string, now time.Time) error {
	changed, err := s.queries.EndQuestion(ctx, query.EndQuestionParams{Outcome: string(outcome), Answer: answer, Ended: now.Unix(), ID: id})
	if err != nil {
		return fmt.Errorf("close question %d: %w", id, err)
	}
	if changed == 0 {
		return question.ErrEnded
	}
	return nil
}

// EndQuestionsOf closes everything that's still open on a pull request that's merged or closed.
func (s *Store) EndQuestionsOf(ctx context.Context, ref pull.Ref, now time.Time) error {
	if err := s.queries.EndQuestionsOf(ctx, query.EndQuestionsOfParams{Ended: now.Unix(), Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number)}); err != nil {
		return fmt.Errorf("close the questions of %s: %w", ref, err)
	}
	return nil
}

// Told notes that Claude knows these answers.
func (s *Store) Told(ctx context.Context, answers []question.Question) error {
	for _, q := range answers {
		if err := s.queries.TellAnswer(ctx, q.ID); err != nil {
			return fmt.Errorf("note that answer %d arrived: %w", q.ID, err)
		}
	}
	return nil
}

func toQuestions(rows []query.Question) []question.Question {
	var out []question.Question
	for _, row := range rows {
		out = append(out, question.Question{
			ID: row.ID, Ref: pull.Ref{Owner: row.Owner, Repo: row.Repo, Number: int(row.Number)}, Role: pull.Role(row.Role),
			Text: row.Text, Context: row.Context, Options: strings.Split(row.Options, "\n"), Asked: moment(row.Asked),
			Outcome: question.Outcome(row.Outcome), Answer: row.Answer, Ended: moment(row.Ended),
		})
	}
	return out
}
