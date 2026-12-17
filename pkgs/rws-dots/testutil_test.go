package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/RyanSaxe/rex-workspace/layout"
	mux "github.com/RyanSaxe/rex-workspace/rex"
)

func gitLog(t *testing.T, gitDir string, at time.Time) {
	t.Helper()
	log := filepath.Join(gitDir, "logs", "HEAD")
	if err := os.MkdirAll(filepath.Dir(log), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(log, at, at); err != nil {
		t.Fatal(err)
	}
}

func onPath(t *testing.T, name, script string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil { //nolint:gosec // test helper writes executable shim script to temp PATH
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

func requireTools(t *testing.T, tools ...string) {
	t.Helper()
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
}

func clearGitHookEnv(t *testing.T) {
	t.Helper()
	for _, v := range gitHookEnv {
		t.Setenv(v, "")
		if err := os.Unsetenv(v); err != nil {
			t.Fatal(err)
		}
	}
}

func runGitSteps(t *testing.T, dir string, steps ...[]string) {
	t.Helper()
	for _, args := range steps {
		if _, err := git(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
}

type made struct {
	label, in, dir string
	panes          []layout.Pane
}

type recorder struct {
	mux.Backend
	snapshot mux.Snapshot
	made     []made
	tabs     [][]string
}

func (r *recorder) Snapshot() (mux.Snapshot, error) { return r.snapshot, nil }

func (r *recorder) Show(mux.Place) error { return nil }

func (r *recorder) Tab(p mux.Place, dir string, args ...string) (mux.Place, error) {
	r.tabs = append(r.tabs, append([]string{p.Label, dir}, args...))
	return mux.Place{Label: p.Label, Session: p.Session, Tab: "tab:new", Named: p.Named}, nil
}

func (r *recorder) Create(label, dir string, panes []layout.Pane) (mux.Place, error) {
	r.made = append(r.made, made{label: label, dir: dir, panes: panes})
	return mux.Place{Label: label, Session: "session:" + label, Whole: true}, nil
}

func (r *recorder) CreateTab(session, name, dir string, panes []layout.Pane) (mux.Place, error) {
	r.made = append(r.made, made{label: name, in: session, dir: dir, panes: panes})
	return mux.Place{Label: name, Session: session, Tab: "tab:" + name, Named: name != ""}, nil
}

func (r *recorder) lastPanes() []layout.Pane {
	if len(r.made) == 0 {
		return nil
	}
	return r.made[len(r.made)-1].panes
}
