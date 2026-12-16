package cli

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/zunh253/riposte/skills"
)

// The skills and the commands have to fit together, so every command in their text has to be one that exists.
func TestEveryCommandInTheSkillsExists(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"attack", "defend"} {
		text, err := fs.ReadFile(skills.Content, name+"/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		found := regexp.MustCompile("(?m)(?:^|`|\\()riposte ([^`#)\n]+)").FindAllStringSubmatch(string(text), -1)
		if len(found) < 8 {
			t.Errorf("/%s mentions only %d commands, so this test may miss some", name, len(found))
		}
		for _, match := range found {
			line := strings.NewReplacer("'<PR url>'", "acme/web-app#95", "[", "", "]", "", " *", " acme/web-app#95").Replace(match[1])
			args := strings.Fields(line)
			if args[0] == "state" || args[0] == "watch" {
				if !strings.Contains(line, "--role") {
					if !strings.Contains(match[1], "*") {
						t.Errorf("/%s: %q needs a role", name, match[1])
					}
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
