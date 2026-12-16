package setup

import (
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/pull"
)

// file writes a whole configuration, with every setting that people are likely to change.
func (g guess) file(home string) string {
	var b strings.Builder
	b.WriteString("# Riposte's settings. Everything apart from owners is optional.\n\n")
	fmt.Fprintf(&b, "# Whose repositories to look at.\nowners = [%s]\n", quoteAll(g.owners))
	b.WriteString(`
[me]
work_days = ["mon", "tue", "wed", "thu", "fri"]
work_hours = "09:00-17:00"
respond_within = "8h"   # in working hours. Later it's overdue.
days_off = []           # such as "2026-12-24"
`)
	if len(g.teams) > 0 {
		b.WriteString("\n# Teams go by the issue key in the title, and by repository when there's none.\n" +
			"# finish = \"hold\" asks you before a merge or an approval, \"auto\" doesn't.\n")
	}
	for i, team := range g.teams {
		if i > 0 {
			b.WriteString("\n")
		}
		writeTeam(&b, team)
	}
	if len(g.repos)+len(g.missing) > 0 {
		b.WriteString("\n# Where Claude works on each repository.\n")
	}
	for i, repo := range g.repos {
		if i > 0 {
			b.WriteString("\n")
		}
		writeRepo(&b, repo, home)
	}
	if len(g.missing) > 0 {
		if len(g.repos) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("# No folder found for these. Fill it in and remove the # to start sessions there.\n")
	}
	for _, repository := range g.missing {
		fmt.Fprintf(&b, "# [[repo]]\n# name = %s\n# folder = \"~/\"\n", quote(repository.String()))
	}
	b.WriteString(`
[alerts]
notify = true
sound = true
# quiet = "18:00-08:30"

[look]
emoji = true
motion = true
`)
	return b.String()
}

// additions writes only what the current configuration doesn't have. It's empty when there's nothing to add.
func (g guess) additions(current config.Config, home string) string {
	var b strings.Builder
	for _, team := range g.teams {
		if _, known := current.Teams.Of(team.Key+"-1", pull.Repository{}); !known {
			b.WriteString("\n")
			writeTeam(&b, team)
		}
	}
	for _, repo := range g.repos {
		if _, known := current.Repo(repo.Name); !known {
			b.WriteString("\n")
			writeRepo(&b, repo, home)
		}
	}
	return b.String()
}

func writeTeam(b *strings.Builder, team board.Team) {
	fmt.Fprintf(b, "[[team]]\nkey = %s\n", quote(team.Key))
	if len(team.Repos) > 0 {
		var names []string
		for _, repository := range team.Repos {
			names = append(names, repository.String())
		}
		fmt.Fprintf(b, "repos = [%s]\n", quoteAll(names))
	}
	fmt.Fprintf(b, "finish = %s\n", quote(string(team.Finish)))
}

func writeRepo(b *strings.Builder, repo config.Repo, home string) {
	folder := repo.Folder
	if inside, found := strings.CutPrefix(folder, home+"/"); found {
		folder = "~/" + inside
	}
	fmt.Fprintf(b, "[[repo]]\nname = %s\nfolder = %s\n", quote(repo.Name.String()), quote(folder))
	if repo.RexSession != repo.Name.Name {
		fmt.Fprintf(b, "rex_session = %s\n", quote(repo.RexSession))
	}
}

func quoteAll(texts []string) string {
	quoted := make([]string, 0, len(texts))
	for _, text := range texts {
		quoted = append(quoted, quote(text))
	}
	return strings.Join(quoted, ", ")
}

// quote writes a TOML string. Go's own quoting knows escapes that TOML doesn't.
func quote(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range text {
		switch {
		case r == '"' || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		case r < ' ' || r == 0x7f:
			fmt.Fprintf(&b, "\\u%04X", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
