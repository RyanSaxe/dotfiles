// Personal dotfiles extension for rws: GitHub Reviews and Obsidian Tasks
// popups, Theme/Mascot picker, SketchyBar attention daemon, AeroSpace focus
// jumps, and personal project placement. Core workspace commands live in rws.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	agentcfg "github.com/RyanSaxe/rex-workspace/agents"
	"github.com/RyanSaxe/rex-workspace/layout"
	mux "github.com/RyanSaxe/rex-workspace/rex"
	wt "github.com/RyanSaxe/rex-workspace/worktree"
	"github.com/mattn/go-isatty"
)

var (
	home, _ = os.UserHomeDir()
	// interactive means a person ran rws-dots in a terminal.
	interactive = isatty.IsTerminal(os.Stdout.Fd())
)

// gitHookEnv is what git hands to hooks, which would point every git command
// at the repository whose hook ran it.
var gitHookEnv = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR"}

func main() {
	for _, v := range gitHookEnv {
		_ = os.Unsetenv(v)
	}
	if len(os.Args) < 2 || slices.Contains([]string{"-h", "--help", "help"}, os.Args[1]) {
		fmt.Print(usage)
		return
	}
	cmd, rest := os.Args[1], os.Args[2:]
	if err := run(cmd, rest, func(client string) mux.Backend { return mux.Detect(os.Getenv, client) }); err != nil {
		fmt.Fprintln(os.Stderr, "rws-dots:", err)
		os.Exit(1)
	}
}

const usage = `rws-dots — personal Rex dotfiles extensions for rws

Usage:
  rws-dots pick reviews|tasks|inbox|theme [--client ID]
  rws-dots attention [--watch]
  rws-dots focus agent|reviews|tasks
  rws-dots project NAME|OWNER/REPO [--in DIR]
`

func run(cmd string, args []string, detect func(client string) mux.Backend) error {
	client, rest, err := stripFlag(args, "--client")
	if err != nil {
		return err
	}
	b := detect(client)
	switch cmd {
	case "pick":
		if len(rest) != 1 {
			return errors.New("usage: rws-dots pick reviews|tasks|inbox|theme")
		}
		return pick(b, rest[0])
	case "attention":
		return attention(b, slices.Contains(rest, "--watch"))
	case "focus":
		if len(rest) != 1 {
			return errors.New("usage: rws-dots focus agent|reviews|tasks")
		}
		return focus(rest[0])
	case "project":
		return runProject(b, rest)
	default:
		return fmt.Errorf("unknown command %q (use rws for workspace commands)", cmd)
	}
}

func runProject(b mux.Backend, rest []string) error {
	inDir, pos, err := stripFlag(rest, "--in")
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: rws-dots project NAME|OWNER/REPO [--in DIR]")
	}
	cs := checkouts()
	p, err := planProject(pos[0], cs)
	if err != nil {
		return err
	}
	if inDir != "" && p.existing == "" {
		if suffix, ok := strings.CutPrefix(inDir, "~/"); ok {
			inDir = filepath.Join(home, suffix)
		}
		p.parent, _ = filepath.Abs(inDir)
	}
	if p.needsFolder() {
		return fmt.Errorf("say which folder %s goes in with --in DIR, such as %s", p.name, oneOf(folderChoices(cs)))
	}
	dir, err := p.make(b)
	if err != nil {
		return err
	}
	return rwsOpen(dir)
}

func stripFlag(args []string, flag string) (val string, rest []string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == flag {
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("%s needs a value", flag)
			}
			val = args[i+1]
			i++
			continue
		}
		if v, ok := strings.CutPrefix(args[i], flag+"="); ok {
			val = v
			continue
		}
		rest = append(rest, args[i])
	}
	return val, rest, nil
}

// labelFor names a folder's place.
func labelFor(dir string) string {
	if realHome, err := filepath.EvalSymlinks(home); err == nil && realHome != home {
		if rel, err := filepath.Rel(realHome, dir); err == nil && !strings.HasPrefix(rel, "..") {
			dir = filepath.Join(home, rel)
		}
	}
	return mux.Label(dir, home)
}

// runInTab runs command in a new tab of dir's place, creating the place first
// when needed, and focuses it.
func runInTab(b mux.Backend, dir string, command []string) error {
	snap, err := b.Snapshot()
	if err != nil {
		return err
	}
	place, found := snap.Find(labelFor(dir))
	if found {
		place, err = b.Tab(place, dir, command...)
	} else {
		place, err = b.Create(labelFor(dir), dir, []layout.Pane{{Run: layout.Line(command), Focus: true}})
	}
	if err != nil {
		return err
	}
	return b.Show(place)
}

func rwsOpen(dir string) error {
	_, err := runIn("", "rws", "open", dir)
	return err
}

func repos() []string { return wt.DiscoverRepos([]string{home}) }

func activity(dir string) time.Time { return wt.Activity(dir) }

func trustFolder(root string) error { return agentcfg.TrustFolder(home, root) }

func git(dir string, args ...string) (string, error) { return wt.Git(dir, args...) }

func runIn(dir, name string, args ...string) (string, error) { return wt.RunIn(dir, name, args...) }
