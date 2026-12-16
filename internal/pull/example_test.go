package pull_test

import (
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// The cast: you are Aiko. Mina and Jonas are teammates.
var (
	aiko  = pull.Person{Login: "aiko", Name: "Aiko"}
	mina  = pull.Person{Login: "mina", Name: "Mina"}
	jonas = pull.Person{Login: "jonas"}
	robot = pull.Person{Login: "coverage", Bot: true}

	noon = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
)

const head = "3f9c2ab000000000000000000000000000000000"

func minutes(n int) time.Time { return noon.Add(time.Duration(n) * time.Minute) }

// ready is a pull request by this author that could be merged right now. Tests change one thing about it.
func ready(author pull.Person, change ...func(*pull.PR)) pull.PR {
	pr := pull.PR{
		Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}, Title: "WEB-311 Mark months held at the floor",
		State: pull.Open, Me: aiko, Author: author, Pusher: author,
		Head: head, HeadBranch: "web-311", Base: "main", DefaultBranch: "main", PushedAt: noon,
		Mergeable: pull.MergeableYes, Status: pull.StatusClean, Decision: pull.DecisionApproved, Methods: []string{"squash"},
		Opinions: []pull.Review{{ID: 1, Author: mina, Verdict: pull.Approved, At: noon, Commit: head}},
		Checks:   []pull.Check{{Name: "Build", Result: pull.Passed, Required: true}},
	}
	for _, c := range change {
		c(&pr)
	}
	return pr
}

func thread(id string, resolved bool, comments ...pull.Comment) pull.Thread {
	return pull.Thread{ID: id, Path: "src/months.ts", Line: 12, Resolved: resolved, Comments: comments}
}

func says(id int64, who pull.Person, at time.Time) pull.Comment {
	return pull.Comment{ID: id, Author: who, Body: "About this.", At: at}
}
