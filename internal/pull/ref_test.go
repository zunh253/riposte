package pull_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func TestParseRef(t *testing.T) {
	t.Parallel()
	want := pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
	for _, text := range []string{
		"https://github.com/acme/web-app/pull/95",
		"  https://github.com/acme/web-app/pull/95\n",
		"https://github.com/acme/web-app/pull/95/files#diff-1",
		"https://github.com/acme/web-app/pull/95?notification=1",
		"github.com/acme/web-app/pull/95",
		"acme/web-app#95",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			got, err := pull.ParseRef(text)
			if err != nil || got != want {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
	if want.URL() != "https://github.com/acme/web-app/pull/95" || want.String() != "acme/web-app#95" {
		t.Errorf("got %s and %s", want.URL(), want)
	}
	if diff := cmp.Diff(pull.Repository{Owner: "acme", Name: "web-app"}, want.Repository()); diff != "" {
		t.Error(diff)
	}
}

func TestParseRefRefuses(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"", "95", "web-app#95", "acme/web-app", "acme/web-app#0", "acme/web-app#99999999999999999999",
		"https://example.com/acme/web-app/pull/95",
		"https://github.com.example.com/acme/web-app/pull/95",
		"https://github.com/acme/web-app/pull/95;rm -rf",
		"https://github.com/acme/web-app/issues/95",
		"-acme/web-app#95", "acme/$(id)#95", "acme/-R#95", "acme/..#95", "ac;me/web-app#95",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			if got, err := pull.ParseRef(text); err == nil {
				t.Errorf("accepted it as %v", got)
			}
		})
	}
}

func TestParseRefExplainsLinearLinks(t *testing.T) {
	t.Parallel()
	if _, err := pull.ParseRef("https://linear.app/acme/review/months-123"); !errors.Is(err, pull.ErrLinearLink) {
		t.Errorf("got %v", err)
	}
}

func TestParseRemote(t *testing.T) {
	t.Parallel()
	for _, remote := range []string{
		"https://github.com/acme/web-app.git", "https://github.com/acme/web-app", "git@github.com:acme/web-app.git",
		"git@github-work:acme/web-app.git\n", "ssh://git@github.com/acme/web-app/",
	} {
		t.Run(remote, func(t *testing.T) {
			t.Parallel()
			got, err := pull.ParseRemote(remote)
			if err != nil || got.String() != "acme/web-app" {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
	for _, remote := range []string{"", "nonsense", "git@github.com:acme/web app.git", "git@github.com:-o/web-app"} {
		t.Run("refuses "+remote, func(t *testing.T) {
			t.Parallel()
			if got, err := pull.ParseRemote(remote); err == nil {
				t.Errorf("accepted it as %v", got)
			}
		})
	}
}
