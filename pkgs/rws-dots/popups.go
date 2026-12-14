// Personal popup dispatch (Reviews, Tasks, Inbox, Theme) and shared UI helpers.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/RyanSaxe/rex-workspace/kitty"
	"github.com/RyanSaxe/rex-workspace/popup"
	mux "github.com/RyanSaxe/rex-workspace/rex"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

func pick(b mux.Backend, name string) error {
	popups := map[string]func(kitty.Terminal) popup.Popup{
		"inbox":   func(term kitty.Terminal) popup.Popup { return inboxPopup(b, term, false) },
		"reviews": func(term kitty.Terminal) popup.Popup { return inboxPopup(b, term, false) },
		"tasks":   func(term kitty.Terminal) popup.Popup { return inboxPopup(b, term, true) },
		"theme":   themePopup,
	}
	build, ok := popups[name]
	if !ok {
		return fmt.Errorf("no personal popup named %s, only inbox, reviews, tasks or theme (use rws pick for go, worktrees, sessions, agents, files or keys)", name)
	}
	if !interactive || !isatty.IsTerminal(os.Stdin.Fd()) || !isatty.IsTerminal(os.Stdout.Fd()) {
		return fmt.Errorf("pick %s requires an interactive terminal", name)
	}
	term := b.Images()
	// The mascot's accent colors the personal popups, and only them.
	if hex := accentColor(); hex != "" {
		popup.Accent = lipgloss.NewStyle().Foreground(lipgloss.Color(hex))
	}
	// The mascot and its accent are drawn again on each reload, so the theme
	// popup shows a new mascot and its color as soon as it's set.
	return popup.Run(build(term), func() popup.Art {
		art := mascotArt(2, term)
		art.Accent = accentColor()
		return art
	}, popup.Placeholder(b))
}

// inboxPopup is what waits on you outside the terminal: Reviews' tabs, then
// the Tasks tabs. It opens on Needs you, or on the first Tasks tab when
// onTasks is set.
func inboxPopup(b mux.Backend, term kitty.Terminal, onTasks bool) popup.Popup {
	reviews, tasks := reviewTabs(b, term), taskTabs(b, term)
	p := popup.Combine(reviews, tasks)
	if onTasks {
		p.Start = len(reviews.Tabs)
	}
	return p
}

// page runs a pager such as delta in the popup's place, and comes back to
// the popup with its error, if any, as a notice.
func page(pager *exec.Cmd) tea.Cmd {
	return tea.ExecProcess(pager, func(err error) tea.Msg {
		if err != nil {
			return popup.Notice(err.Error())
		}
		return popup.Notice("")
	})
}

func tilde(p string) string {
	if p == home || strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}
