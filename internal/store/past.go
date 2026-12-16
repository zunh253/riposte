package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store/query"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// pastForm is how stories are written. Raise it when pull.Timeline or anything in it changes: a test tells you. Then the
// past is read again from GitHub.
const pastForm = 1

// together makes one text of the owners, whatever their order.
func together(owners []string) string {
	all := slices.Clone(owners)
	for i, owner := range all {
		all[i] = strings.ToLower(owner)
	}
	slices.Sort(all)
	return strings.Join(all, " ")
}

// PastKnown says from when to when everything is there for exactly these owners.
func (s *Store) PastKnown(ctx context.Context, owners []string) (weekly.Known, error) {
	row, err := s.queries.Past(ctx)
	if errors.Is(err, sql.ErrNoRows) || err == nil && (row.Owners != together(owners) || row.Form != pastForm) {
		return weekly.Known{}, nil
	}
	if err != nil {
		return weekly.Known{}, fmt.Errorf("read what's known about the past: %w", err)
	}
	return weekly.Known{From: moment(row.Since), To: moment(row.Until)}, nil
}

// Past returns what happened since some moment.
func (s *Store) Past(ctx context.Context, since time.Time) (weekly.Record, error) {
	var out weekly.Record
	err := s.inTransaction(ctx, func(queries *query.Queries) error {
		stories, err := queries.Stories(ctx, seconds(since))
		if err != nil {
			return err
		}
		for _, content := range stories {
			var timeline pull.Timeline
			if json.Unmarshal([]byte(content), &timeline) == nil { // it's only a copy, and GitHub has the original
				out.Stories = append(out.Stories, timeline)
			}
		}
		sessions, err := queries.AllSessions(ctx)
		if err != nil {
			return err
		}
		for _, row := range sessions {
			out.Shifts = append(out.Shifts, week.Shift{
				Ref:  pull.Ref{Owner: row.Owner, Repo: row.Repo, Number: int(row.Number)},
				Role: pull.Role(row.Role), From: moment(row.Started), To: moment(row.Ended),
			})
		}
		asked, err := queries.QuestionsAsked(ctx, seconds(since))
		if err != nil {
			return err
		}
		decided, err := queries.HoldsDecided(ctx, seconds(since))
		out.Questions, out.GoAheads = moments(asked), moments(decided)
		return err
	})
	if err != nil {
		return weekly.Record{}, fmt.Errorf("read the past: %w", err)
	}
	return out, nil
}

func moments(all []int64) []time.Time {
	var out []time.Time
	for _, at := range all {
		out = append(out, moment(at))
	}
	return out
}

// SavePast adds stories, or replaces them by newer ones. What's older than forget goes.
func (s *Store) SavePast(ctx context.Context, owners []string, stories []pull.Timeline, known weekly.Known, forget time.Time) error {
	if known.From.Before(forget) {
		known.From = forget
	}
	err := s.inTransaction(ctx, func(queries *query.Queries) error {
		if err := queries.DropStories(ctx, seconds(forget)); err != nil {
			return err
		}
		for _, story := range stories {
			content, err := json.Marshal(story.WithoutTexts())
			if err != nil {
				return fmt.Errorf("write %s: %w", story.Ref, err)
			}
			if err := queries.SaveStory(ctx, query.SaveStoryParams{
				Owner: story.Ref.Owner, Repo: story.Ref.Repo, Number: int64(story.Ref.Number), Last: seconds(story.Last()), Content: string(content),
			}); err != nil {
				return err
			}
		}
		return queries.SavePast(ctx, query.SavePastParams{Since: seconds(known.From), Until: seconds(known.To), Owners: together(owners), Form: pastForm})
	})
	if err != nil {
		return fmt.Errorf("save the past: %w", err)
	}
	return nil
}

// Reports returns the reports about a week, the newest first.
func (s *Store) Reports(ctx context.Context, w week.Week) ([]weekly.Report, error) {
	rows, err := s.queries.ReportsOf(ctx, w.String())
	if err != nil {
		return nil, fmt.Errorf("read which reports there are: %w", err)
	}
	var out []weekly.Report
	for _, row := range rows {
		out = append(out, weekly.Report{Week: w, Path: row.Path, Written: moment(row.Written), Hash: row.Hash})
	}
	return out, nil
}

// SaveReport remembers that a report was written.
func (s *Store) SaveReport(ctx context.Context, report weekly.Report) error {
	if err := s.queries.SaveReport(ctx, query.SaveReportParams{
		Path: report.Path, Week: report.Week.String(), Written: seconds(report.Written), Hash: report.Hash,
	}); err != nil {
		return fmt.Errorf("remember the report: %w", err)
	}
	return nil
}
