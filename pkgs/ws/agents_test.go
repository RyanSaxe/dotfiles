package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mux "github.com/RyanSaxe/rex-workspace/rex"
)

// The Agents tab lists the latest status report first, whatever the
// status, and leaves out terminals that report none.
func TestTheAgentsTabListsTheLatestReportFirst(t *testing.T) {
	onPath(t, "rex", `cat >/dev/null
echo '{"sessions": {}, "panes": [
  {"id": "blocked", "status": "blocked", "updated": "2026-11-17T09:00:00Z"},
  {"id": "working", "status": "working", "updated": "2026-11-17T11:00:00Z"},
  {"id": "plain"},
  {"id": "done", "status": "done", "updated": "2026-11-17T10:00:00Z"}
]}'`)
	rows, err := goPopup(mux.Rex{}, agentsTab).Load(agentsTab, nil)
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, r := range rows {
		listed = append(listed, r.ID)
	}
	if want := []string{"working", "done", "blocked"}; !slices.Equal(listed, want) {
		t.Errorf("Agents lists %v, want %v", listed, want)
	}
}

// `ws pick agents --json` orders needing-you agents first (error, blocked,
// done), then active and idle agents by newest report first.
func TestPickAgentsJSONOrdersByUrgency(t *testing.T) {
	oldState := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldState })
	onPath(t, "rex", `cat >/dev/null
echo '{"sessions": [{"id": "s:1", "label": "api"}], "panes": [
  {"session": "s:1", "label": "api", "id": "b:work", "tab": "w:1", "status": "working", "title": "Working", "updated": "2026-11-17T12:00:00Z", "shown": {}},
  {"session": "s:1", "label": "api", "id": "b:done", "tab": "w:2", "status": "done", "title": "Done", "updated": "2026-11-17T10:00:00Z", "shown": {}},
  {"session": "s:1", "label": "api", "id": "b:block", "tab": "w:3", "status": "blocked", "title": "Blocked", "updated": "2026-11-17T09:00:00Z", "shown": {}},
  {"session": "s:1", "label": "api", "id": "b:err", "tab": "w:4", "status": "error", "title": "Failed", "updated": "2026-11-17T08:00:00Z", "shown": {}}
]}'`)
	items, err := agentPickItems(mux.Rex{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		got = append(got, it.BlockID+":"+it.Detail)
	}
	if want := []string{"b:err:error", "b:block:blocked", "b:done:done", "b:work:working"}; !slices.Equal(got, want) {
		t.Errorf("agentPickItems = %v, want %v", got, want)
	}
	raw, err := json.Marshal(items)
	if err != nil || !strings.Contains(string(raw), `"window_id":"w:4"`) {
		t.Errorf("marshaled items missing window_id: %s (%v)", raw, err)
	}
}

// `ws open DIR --client ID` selects Rex and switches that client even when
// stdout is not a terminal (as when invoked via rex.exec).
func TestOpenWithClientSwitchesRexNonInteractively(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(t.TempDir(), "calls")
	label := labelFor(dir)
	onPath(t, "rex", `echo "$*" >> `+calls+`
case "$2 $3" in
"do -") cat >/dev/null; printf '{"sessions":[{"id":"s:proj","label":"`+label+`"}],"panes":[{"session":"s:proj","label":"`+label+`","id":"b:1","tab":"w:1","landing":true}]}\n' ;;
esac`)
	oldInteractive := interactive
	interactive = false
	t.Cleanup(func() { interactive = oldInteractive })

	err := run("open", []string{dir, "--client", "client:ios"}, func(client string) mux.Backend {
		return mux.Detect(func(string) string { return "" }, client)
	})
	if err != nil {
		t.Fatalf("ws open --client: %v", err)
	}
	raw, err := os.ReadFile(calls) //nolint:gosec // reads test log in t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	want := "--autostart=false -C client:ios do session.select session_id=s:proj window_id=w:1"
	if !strings.Contains(string(raw), want) {
		t.Errorf("rex calls missing %q:\n%s", want, raw)
	}
}

func TestPickAgentsUsesWorktreeTabLabel(t *testing.T) {
	oldState := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldState })
	snap := mux.Snapshot{
		Sessions: []mux.Session{{ID: "s:1", Label: "repos/demo-app"}},
		Panes: []mux.Pane{
			{Session: "s:1", Label: "repos/demo-app", Tab: "w:1", TabName: "demo-app/feat-osc", ID: "b:1", Folder: filepath.Join(home, "worktrees", "demo-app", "feat-osc"), App: "claude", Status: mux.Working},
			{Session: "s:1", Label: "repos/demo-app", Tab: "w:2", TabName: "demo-app/fix-bug", ID: "b:2", Folder: filepath.Join(home, "worktrees", "demo-app", "fix-bug"), App: "codex", Status: mux.Idle},
		},
	}
	items, err := agentPickItems(&recorder{snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Title != "demo-app/feat-osc" || items[1].Title != "demo-app/fix-bug" {
		t.Errorf("agentPickItems titles = %+v, want demo-app/feat-osc and demo-app/fix-bug", items)
	}
	if !strings.Contains(items[0].Subtitle, "demo-app/feat-osc") {
		t.Errorf("item 0 subtitle = %q, want demo-app/feat-osc", items[0].Subtitle)
	}
	rows := agentRows(snap)
	if len(rows) != 2 || rows[0].Title != "demo-app/feat-osc" || !strings.Contains(rows[0].Detail, "demo-app/feat-osc") {
		t.Errorf("agentRows = %+v, want demo-app/feat-osc", rows)
	}
}
