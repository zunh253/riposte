package cli

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/zunh253/riposte/skills"
)

// The skills and the commands have to fit together, so every command in their text has to be one that exists.
func TestEveryCommandInTheSkillsExists(t *testing.T) {
	t.Parallel()
	for name, least := range map[string]int{"attack": 8, "defend": 8, "fleche": 8, "riposte": 10} {
		text, err := fs.ReadFile(skills.Content, name+"/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		found := regexp.MustCompile("(?m)(?:^|`|\\()riposte ([^`#)\n]+)").FindAllStringSubmatch(string(text), -1)
		if len(found) < least {
			t.Errorf("/%s mentions only %d commands, so this test may miss some", name, len(found))
		}
		for _, match := range found {
			line := strings.NewReplacer("'<PR url>'", "acme/web-app#95", "<full head sha from state>", "3f9c2ab", "<file>", "skilltext_internal_test.go", "<number>", "3",
				"…", "--head 3f9c2ab --text-file skilltext_internal_test.go", "[", "", "]", "", " *", " acme/web-app#95").Replace(match[1])
			args := strings.Fields(line)
			if args[0] == "ask" { // only hold is about a commit
				args = slices.DeleteFunc(args, func(arg string) bool { return arg == "--head" || arg == "3f9c2ab" })
			}
			if strings.HasSuffix(match[1], " *") {
				// A permission rule leaves the options open.
				switch args[0] {
				case "hold":
					args = append(args, "--head", "3f9c2ab", "--text-file", "skilltext_internal_test.go", "--role", "author")
				case "ask":
					args = append(args, "--text-file", "skilltext_internal_test.go", "--role", "author")
				case "state", "watch":
					args = append(args, "--role", "author")
				}
			}
			parser, err := kong.New(&commands{}, kong.Vars{"version": ""})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parser.Parse(args); err != nil {
				t.Errorf("/%s: %q doesn't work: %v", name, match[1], err)
			}
		}
	}
}
