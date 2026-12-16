package host_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/host"
	"github.com/zunh253/riposte/internal/program"
)

func TestNotify(t *testing.T) {
	t.Parallel()
	rude := alert.Alert{Kind: alert.New, Title: "New from Mina", Text: `api#1 "; do shell script "rm -rf ~" <b>now</b>`}
	for system, want := range map[string][]string{
		"darwin": {"osascript", "--", "New from Mina", rude.Text},
		"linux":  {"notify-send", "--", "New from Mina", `api#1 "; do shell script "rm -rf ~" &lt;b&gt;now&lt;/b&gt;`},
	} {
		var ran []string
		a := host.Announcer{System: system, Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
			ran = append([]string{name}, args...)
			return nil, nil
		}}
		if err := a.Notify(t.Context(), rude); err != nil {
			t.Errorf("%s: %v", system, err)
		}
		if ran[0] != want[0] || !slices.Equal(ran[len(ran)-3:], want[1:]) {
			t.Errorf("%s: ran %q", system, ran)
		}
	}
	if err := (host.Announcer{Remote: true}).Notify(t.Context(), rude); !errors.Is(err, host.ErrNoWay) {
		t.Errorf("nobody's here, but got %v", err)
	}
}

func TestPlay(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		system string
		there  string
		ran    string
		fails  bool
	}{
		"on a Mac":                  {"darwin", "afplay", "afplay", false},
		"the newest on Linux":       {"linux", "pw-play", "pw-play", false},
		"an old one":                {"linux", "aplay", "pw-play paplay aplay", false},
		"a computer without sounds": {"linux", "none", "pw-play paplay aplay", true},
	} {
		folder := t.TempDir()
		var ran []string
		a := host.Announcer{System: test.system, Folder: folder, Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
			if want := filepath.Join(folder, "needed.wav"); len(args) != 1 || args[0] != want {
				t.Errorf("played %q", args)
			}
			ran = append(ran, name)
			if name != test.there {
				return nil, program.ErrNotInstalled
			}
			return nil, nil
		}}
		if err := a.Play(t.Context(), alert.Needed); (err != nil) != test.fails {
			t.Errorf("%s: %v", name, err)
		}
		if got := strings.Join(ran, " "); got != test.ran {
			t.Errorf("%s: ran %s", name, got)
		}
	}
	if err := (host.Announcer{Remote: true}).Play(t.Context(), alert.Needed); !errors.Is(err, host.ErrNoWay) {
		t.Errorf("nobody's here, but got %v", err)
	}
}

func TestSounds(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, kind := range []alert.Kind{alert.Needed, alert.New, alert.Merged} {
		sound := host.Sound(kind)
		if !bytes.HasPrefix(sound, []byte("RIFF")) || int(binary.LittleEndian.Uint32(sound[4:])) != len(sound)-8 || int(binary.LittleEndian.Uint32(sound[40:])) != len(sound)-44 {
			t.Errorf("%s: no valid WAV file", kind)
		}
		highest := 0
		for at := 44; at < len(sound); at += 2 {
			highest = max(highest, int(int16(binary.LittleEndian.Uint16(sound[at:]))))
		}
		if highest < 3000 || highest > 16000 {
			t.Errorf("%s: the loudest sample is %d", kind, highest)
		}
		if seen[string(sound)] {
			t.Errorf("%s: sounds like another one", kind)
		}
		seen[string(sound)] = true
	}
}

// The Mac itself checks the script and the sounds, without showing or playing them.
func TestOnAMac(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"osacompile", "afinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("this isn't a Mac")
		}
	}
	var script []string
	a := host.Announcer{System: "darwin", Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
		script = args[:slices.Index(args, "--")]
		return nil, nil
	}}
	if err := a.Notify(t.Context(), alert.Alert{}); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), "osacompile", append(script, "-o", filepath.Join(folder, "test.scpt"))...).CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, out)
	}
	sound := filepath.Join(folder, "sound.wav")
	if err := os.WriteFile(sound, host.Sound(alert.Merged), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "afinfo", sound).CombinedOutput(); err != nil || !strings.Contains(string(out), "estimated duration: 0.8") {
		t.Errorf("%v: %s", err, out)
	}
}
