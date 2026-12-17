package mux_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"workspace/mux"
)

// Sessions are found again by their label, so a folder must get the same one
// every time, with dots and colons normalized to underscores.
func TestLabel(t *testing.T) {
	for dir, want := range map[string]string{
		"/home/r/worktrees/pair/fix-login":          "pair/fix-login",
		"/home/r/Projects/the-nightly.build":        "Projects/the-nightly_build",
		"/home/r/Projects/Games/magic-the-battling": "Games/magic-the-battling",
		"/home/r/worktrees/pair":                    "worktrees/pair",
		"/home/r/brain":                             "brain",
		"/home/r":                                   "r",
		"/tmp":                                      "tmp",
		"/tmp/scratch":                              "tmp/scratch",
		"/home/r/a.b/c:d/":                          "a_b/c_d",
	} {
		if got := mux.Label(dir, "/home/r"); got != want {
			t.Errorf("%s: got %s, want %s", dir, got, want)
		}
	}
}

// A Rex agent needs you while it's blocked, and while it's failed or done
// until an app shows its pane, which asks the server for the pane's size.
// The pane you're looking at needs nothing, and nor does a failed or done
// report that came while you looked, which the caller lists in Seen.
func TestARexSnapshotTellsWhichAgentsNeedYou(t *testing.T) {
	bin := t.TempDir()
	script := `#!/bin/sh
cat >/dev/null
cat <<'EOF'
{"sessions": [{"id": "s:api", "label": "api"}, {"id": "s:web", "label": "web"}],
 "panes": [
  {"session": "s:api", "label": "api", "id": "looked-at", "landing": true, "visible": true, "status": "blocked", "updated": "2026-11-17T12:05:00-05:00", "shown": {}},
  {"session": "s:api", "label": "api", "id": "split-beside", "landing": false, "visible": true, "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": {}},
  {"session": "s:api", "label": "api", "id": "hidden-tab", "landing": false, "visible": false, "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": {}},
  {"session": "s:web", "label": "web", "id": "blocked", "landing": true, "visible": true, "status": "blocked", "updated": "2026-11-17T12:05:00-05:00", "shown": {}},
  {"session": "s:web", "label": "web", "id": "failed-unseen", "status": "error", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:00:00Z"]},
  {"session": "s:web", "label": "web", "id": "failed-shown-since", "status": "error", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:06:00Z"]},
  {"session": "s:web", "label": "web", "id": "failed-listed", "status": "error", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:00:00Z"]},
  {"session": "s:web", "label": "web", "id": "unseen", "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:00:00Z"]},
  {"session": "s:web", "label": "web", "id": "never-shown", "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": {}},
  {"session": "s:web", "label": "web", "id": "shown-since", "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:06:00Z"]},
  {"session": "s:web", "label": "web", "id": "listed", "status": "done", "updated": "2026-11-17T12:05:00-05:00", "shown": ["2026-11-17T17:00:00Z"]},
  {"session": "s:web", "label": "web", "id": "working", "status": "working", "updated": "2026-11-17T12:05:00-05:00", "shown": {}}
 ]}
EOF`
	if err := os.WriteFile(filepath.Join(bin, "rex"), []byte(script), 0o700); err != nil { //nolint:gosec // test writes executable fake rex shim to temp PATH
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	finished := time.Date(2026, 11, 17, 17, 5, 0, 0, time.UTC)
	s, err := mux.Rex{Shown: "api", Seen: map[string]time.Time{"listed": finished, "failed-listed": finished}}.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	var needing []string
	for _, p := range s.Panes {
		if p.NeedsYou {
			needing = append(needing, p.ID)
		}
	}
	if want := []string{"hidden-tab", "blocked", "failed-unseen", "unseen", "never-shown"}; !slices.Equal(needing, want) {
		t.Errorf("%v need you, want %v", needing, want)
	}
}

func TestDetectInside(t *testing.T) {
	if !mux.Detect(func(k string) string {
		if k == "REX_BLOCK" {
			return "block:abc"
		}
		return ""
	}, "").Inside() {
		t.Error("Inside() = false with REX_BLOCK set, want true")
	}
	if mux.Detect(func(string) string { return "" }, "").Inside() {
		t.Error("Inside() = true without REX_BLOCK, want false")
	}
}

// On Rex 0.1.0-preview.23 and later, new terminals set REX_BLOCK without
// REX_SESSION. Current resolves the session from the block, and viewers passes
// the block ID to -s rather than an empty string.
func TestRexWorksWithOnlyRexBlockSet(t *testing.T) {
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls")
	script := `#!/bin/sh
echo "$*" >> ` + calls + `
case "$2 $3" in
"session inspect") printf '{"session_id":"session:resolved"}\n' ;;
"block call") printf '{"owner":"client:owner","desired":[]}\n' ;;
"do session.select") exit 0 ;;
esac`
	if err := os.WriteFile(filepath.Join(bin, "rex"), []byte(script), 0o700); err != nil { //nolint:gosec // test writes executable fake rex shim to temp PATH
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	b := mux.Detect(func(k string) string {
		if k == "REX_BLOCK" {
			return "block:abc"
		}
		return ""
	}, "")
	got, err := b.Current()
	if err != nil || got != "session:resolved" {
		t.Fatalf("Current() = %q (%v), want session:resolved", got, err)
	}
	if err := b.Show(mux.Place{Session: "session:target", Tab: "window:1"}); err != nil {
		t.Fatalf("Show(): %v", err)
	}
	raw, err := os.ReadFile(calls) //nolint:gosec // reads test log written in t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	log := string(raw)
	for _, want := range []string{
		"--autostart=false session inspect block:abc --json",
		"--autostart=false block call -s block:abc -b block:abc size",
		"--autostart=false -C client:owner do session.select session_id=session:target window_id=window:1",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("rex calls missing %q:\n%s", want, log)
		}
	}
}
