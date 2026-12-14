// Go popup (Folders, Worktrees, Sessions, Agents) and local repository
// discovery for ws.
package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/RyanSaxe/rex-workspace/popup"
	mux "github.com/RyanSaxe/rex-workspace/rex"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// A place is a folder, a place it's open in, or both, with the pane going
// to the place lands on.
type place struct {
	dir  string
	at   mux.Place // Session is "" while the folder isn't open
	pane mux.Pane
}

// The go popup's tabs.
const (
	foldersTab = iota
	worktreesTab
	sessionsTab
	agentsTab
)

// goPopup has a tab for each kind of place to go: repositories, worktrees
// and bookmarks by their last git activity, every worktree with its branch
// and agent, the places folders are open in, each session and named tab, and
// the agents by their latest report. It opens on first.
func goPopup(b mux.Backend, first int) popup.Popup {
	walk := perLoad(func(report func([]folder)) ([]folder, error) { return folders(report), nil })
	snapshot := perLoad(func(func(mux.Snapshot)) (mux.Snapshot, error) { return b.Snapshot() })
	return popup.Popup{
		Noun: "folders, worktrees, sessions and agents",
		Tabs: []popup.Tab{
			foldersTab:   {Name: "Folders", Empty: "No repositories, worktrees or bookmarks."},
			worktreesTab: {Name: "Worktrees", Empty: "No worktrees under ~/worktrees."},
			sessionsTab:  {Name: "Sessions", Empty: "No sessions are running."},
			agentsTab:    {Name: "Agents", Empty: "No terminal reports a program status."},
		},
		Start: first,
		// Every tab reads the same walk and the same snapshot. Folders shows
		// the folders as the walk finds them, and tags the ones that are open
		// once the snapshot comes. Enter on an untagged row still goes to its
		// place, since open finds it.
		Load: func(tab int, show func([]popup.Row)) ([]popup.Row, error) {
			switch tab {
			case worktreesTab:
				return worktreeRows(func() (mux.Snapshot, error) { return snapshot(tab, nil) }, show), nil
			case sessionsTab:
				s, err := snapshot(tab, nil)
				fs, _ := walk(tab, nil)
				return sessionRows(fs, s), err
			case agentsTab:
				s, err := snapshot(tab, nil)
				return agentRows(s), err
			}
			fs, _ := walk(tab, func(fs []folder) { show(folderRows(fs, mux.Snapshot{})) })
			s, err := snapshot(tab, nil)
			return folderRows(fs, s), err
		},
		Fetch: func(r popup.Row) (any, error) {
			// A pane shows what it's doing, a worktree its git summary, and a
			// folder that isn't open its summary and top folders.
			switch d := r.Data.(type) {
			case worktreeRow:
				return gitSummary(d.Path), nil
			case mux.Pane:
				out, err := b.Capture(d)
				return popup.Tail(out), err
			case place:
				if d.pane.ID != "" {
					out, err := b.Capture(d.pane)
					return popup.Tail(out), err
				}
				if d.dir != "" {
					return folderSummary(d.dir), nil
				}
			}
			return nil, nil
		},
		Actions: slices.Concat(
			onTabs([]int{foldersTab, sessionsTab}, placeActions(b)),
			onTabs([]int{worktreesTab}, worktreeActions(b)),
			onTabs([]int{agentsTab}, agentActions(b)),
		),
	}
}

// agentActions are the keys of the Agents tab: jump to the pane, or send a
// message inline without leaving the popup.
func agentActions(b mux.Backend) []popup.Action {
	actions := []popup.Action{{Key: "enter", Help: "go", Run: func(r popup.Row) tea.Cmd {
		p := r.Data.(mux.Pane)
		return popup.Do(func() error { return b.Focus(p) }, popup.Quit)
	}}}
	if sender, ok := b.(mux.Sender); ok {
		actions = append(actions, popup.Action{Key: "ctrl+s", Help: "send", Run: func(r popup.Row) tea.Cmd {
			p := r.Data.(mux.Pane)
			label := cmp.Or(p.Title, p.TabName, p.Label, p.ID)
			return popup.Ask("send to "+label+":", func(text string) tea.Cmd {
				if strings.TrimSpace(text) == "" {
					return nil
				}
				return popup.Do(func() error { return sender.Send(p, text, false, 0) }, popup.Reload("sent to "+label))
			})
		}})
	}
	return actions
}

// placeActions are the keys of Folders and Sessions.
func placeActions(b mux.Backend) []popup.Action {
	return []popup.Action{
		{Key: "enter", Help: "go", Run: func(r popup.Row) tea.Cmd {
			p := r.Data.(place)
			return popup.Do(func() error {
				if p.at.Session != "" {
					return b.Show(p.at)
				}
				return open(b, p.dir, start{})
			}, popup.Quit)
		}},
		{Key: "ctrl+t", Help: "new project", Always: true, When: func(tab int, _ popup.Row) bool { return tab == foldersTab }, Run: func(popup.Row) tea.Cmd {
			return newProject(b)
		}},
		// A folder's row knows its place once the snapshot comes.
		{Key: "ctrl+x", Help: "close", When: func(_ int, r popup.Row) bool { return r.Data.(place).at.Session != "" }, Run: func(r popup.Row) tea.Cmd {
			at := r.Data.(place).at
			return popup.Ask("Close "+r.Title+" and everything running in it? (y/N)", func(answer string) tea.Cmd {
				if !strings.EqualFold(answer, "y") {
					return nil
				}
				return popup.Do(func() error { return b.Kill(at) }, popup.Reload("closed "+r.Title))
			})
		}},
		{Key: "ctrl+f", Help: "files", When: func(_ int, r popup.Row) bool { return r.Data.(place).dir != "" }, Run: func(r popup.Row) tea.Cmd {
			return popup.Push(filesPopup(b, r.Data.(place).dir))
		}},
	}
}

// A folder is a repository, a worktree or a bookmark.
type folder struct {
	dir      string
	at       time.Time // when git last moved its HEAD
	bookmark bool
}

// folders lists repositories, worktrees and bookmarks, each once, the latest
// git activity first. found gets the list so far as it grows: first the
// worktrees, which a glob lists at once, and the bookmarks, then each
// folder's repositories as the walk of the home folder finishes that folder.
func folders(found func([]folder)) []folder {
	marks := bookmarks()
	var fs []folder
	listed := map[string]bool{}
	add := func(dirs []string) {
		for _, d := range dirs {
			if !listed[d] {
				listed[d] = true
				fs = append(fs, folder{d, activity(d), slices.Contains(marks, d)})
			}
		}
		slices.SortStableFunc(fs, func(a, b folder) int { return b.at.Compare(a.at) })
		found(slices.Clone(fs))
	}
	wts, _ := filepath.Glob(filepath.Join(worktreeRoot, "*", "*", ".git"))
	for i, w := range wts {
		wts[i] = filepath.Dir(w)
	}
	add(slices.Concat(wts, marks))
	walkRepos(add)
	return fs
}

// folderRows are the Folders tab: each folder, with its place when it is
// open in s, so Enter goes to that place. The tag says whether that place is
// a session or a tab.
func folderRows(fs []folder, s mux.Snapshot) []popup.Row {
	places := map[string]mux.Place{} // a label to the first place with it
	for _, p := range s.Places() {
		if _, ok := places[p.Label]; !ok {
			places[p.Label] = p
		}
	}
	var rows []popup.Row
	for _, f := range fs {
		at, open := places[labelFor(f.dir)]
		pane, _ := s.Landing(at)
		r := popup.Row{ID: f.dir, Title: folderTitle(f.dir), Detail: tilde(f.dir), Qualifier: relAge(f.at), Data: place{f.dir, at, pane}}
		switch {
		case open && at.Named:
			r.Tag = popup.Green.SetString("tab")
		case open:
			r.Tag = popup.Green.SetString("session")
		case f.bookmark:
			r.Tag = popup.Dim.SetString("bookmark")
		}
		rows = append(rows, r)
	}
	return rows
}

// sessionRows are the Sessions tab: each place, a session or a named tab,
// with what it's doing, and its folder.
func sessionRows(fs []folder, s mux.Snapshot) []popup.Row {
	dirs := map[string]string{} // a place's label to its folder
	for _, f := range fs {
		dirs[labelFor(f.dir)] = f.dir
	}
	places := s.Places()
	rows := make([]popup.Row, len(places))
	for i, at := range places {
		dir, tag := dirs[at.Label], popup.Dim.SetString("open")
		pane, ok := s.Landing(at)
		if ok {
			tag = doingTag(pane)
		}
		rows[i] = popup.Row{ID: at.Session + " " + at.Tab, Title: at.Label, Detail: tilde(cmp.Or(dir, pane.Folder)), Tag: tag, Data: place{dir, at, pane}}
	}
	return rows
}

// folderTitle is PROJECT/NAME for a worktree and the folder's name otherwise.
func folderTitle(dir string) string {
	if rel, err := filepath.Rel(worktreeRoot, dir); err == nil && !strings.HasPrefix(rel, "..") && strings.Count(rel, "/") == 1 {
		return rel
	}
	return filepath.Base(dir)
}

// doingTag names what a pane is doing: its agent's status in its color,
// else the program it runs.
func doingTag(p mux.Pane) lipgloss.Style {
	if p.Status != mux.Open {
		return statusTag(p.Status)
	}
	return popup.Dim.SetString(cmp.Or(p.Program, "open"))
}

// folderSummary is a folder's git status, the top two levels of its tree,
// then its recent commits. tree leaves out what git ignores and does not
// open a folder of more than 25 entries.
func folderSummary(dir string) string {
	summary := gitSummary(dir)
	args := []string{"-C", "--dirsfirst", "--gitignore", "--noreport", "-I", ".git"}
	tree, _ := runIn(dir, "tree", append(args, "-L", "2", "--filelimit", "25")...)
	// The limit holds for the top folder too, and then tree prints only its
	// name, so a top folder over the limit is listed one level deep instead.
	if !strings.Contains(tree, "\n") {
		tree, _ = runIn(dir, "tree", append(args, "-L", "1")...)
	}
	if status, log, ok := strings.Cut(summary, "\n\n"); ok {
		return status + "\n\n" + tree + "\n\n" + log
	}
	return summary + "\n\n" + tree
}

// activity is when git last moved a folder's HEAD, by a commit, checkout or
// pull. It reads the time off git's log file, since asking git costs a
// process per folder.
func activity(dir string) time.Time {
	gitDir := filepath.Join(dir, ".git")
	// A worktree's .git is a file naming its folder in the main checkout's.
	if data, err := os.ReadFile(gitDir); err == nil { //nolint:gosec // reads local .git pointer file in discovered repo
		if named, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: "); ok {
			gitDir = named
			if !filepath.IsAbs(named) {
				gitDir = filepath.Join(dir, named)
			}
		}
	}
	info, err := os.Stat(filepath.Join(gitDir, "logs", "HEAD")) //nolint:gosec // stats local git HEAD reflog in discovered repo
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// repos finds git checkouts anywhere under the home folder.
func repos() []string {
	var found []string
	walkRepos(func(dirs []string) { found = append(found, dirs...) })
	return found
}

// walkRepos walks the home folder for git checkouts, and gives found each
// top-level folder's checkouts as soon as it has walked that folder. It stops
// at a repository, since nothing inside one is a separate project, and skips
// hidden folders, ~/Library, ~/worktrees, which Worktrees lists, and folders
// that hold no projects. Go's module cache in ~/go would add about 140 ms, so
// GOPATH keeps it in ~/.local/share/go.
func walkRepos(found func([]string)) {
	skip := map[string]bool{
		"Library": true, filepath.Base(worktreeRoot): true, "node_modules": true,
		"Applications": true, "Movies": true, "Music": true, "Pictures": true,
	}
	subfolders := func(dir string) []string {
		entries, _ := os.ReadDir(dir)
		var dirs []string
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !skip[e.Name()] {
				dirs = append(dirs, filepath.Join(dir, e.Name()))
			}
		}
		return dirs
	}
	// within is the checkouts at or under dir.
	var within func(dir string) []string
	within = func(dir string) []string {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return []string{dir}
		}
		var repos []string
		for _, sub := range subfolders(dir) {
			repos = append(repos, within(sub)...)
		}
		return repos
	}
	for _, dir := range subfolders(home) {
		if repos := within(dir); len(repos) > 0 {
			found(repos)
		}
	}
}

func bookmarks() []string {
	data, _ := os.ReadFile(filepath.Join(configDir, "bookmarks"))
	var dirs []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			if rest, ok := strings.CutPrefix(line, "~"); ok {
				line = home + rest
			}
			dirs = append(dirs, line)
		}
	}
	return dirs
}
