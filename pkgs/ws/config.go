package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	agentcfg "github.com/RyanSaxe/rex-workspace/agents"
)

// configDir holds what ws reads as settings: config.toml, which the home
// switch writes from the host file, layouts and bookmarks. XDG_CONFIG_HOME
// moves it, so a scratch run can use its own.
var configDir = filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "ws")

// A config is what the host file sets for ws: the agent CLI it starts, and
// whether it opens a worktree as a tab of its project's session or as a
// session of its own.
type config struct {
	Agent  string `toml:"agent"`
	OpenAs string `toml:"open_as"`
}

func loadConfig() (config, error) {
	var c config
	path := filepath.Join(configDir, "config.toml")
	if _, err := toml.DecodeFile(path, &c); err != nil {
		return c, fmt.Errorf("reading ws's config, which home-switch writes: %w", err)
	}
	if !agentcfg.IsKnown(c.Agent) {
		return c, fmt.Errorf("%s names the agent %q, and ws starts only %s", path, c.Agent, agentNames())
	}
	if c.OpenAs != "tab" && c.OpenAs != "session" {
		return c, fmt.Errorf("%s says open_as %q, which is neither tab nor session", path, c.OpenAs)
	}
	return c, nil
}

var agents = agentcfg.Known

func agentNames() string { return agentcfg.Names() }

func defaultAgent() (string, error) {
	c, err := loadConfig()
	return c.Agent, err
}

func agentCommand(agent string, flags []string) ([]string, error) {
	if agent == "" {
		var err error
		if agent, err = defaultAgent(); err != nil {
			return nil, err
		}
	}
	return append([]string{agent}, flags...), nil
}

func agentPrompt(agent, prompt string) []string { return agentcfg.PromptArgs(agent, prompt) }

func agentSettings(agent string) (model, effort string, err error) {
	return agentcfg.Settings(home, agent)
}

func trustFolder(root string) error { return agentcfg.TrustFolder(home, root) }

// printAgent prints the agent ws starts, then the model and effort its own
// settings give it.
func printAgent() error {
	agent, err := defaultAgent()
	if err != nil {
		return err
	}
	model, effort, err := agentSettings(agent)
	if err != nil {
		return err
	}
	for _, line := range [][2]string{{"agent", agent}, {"model", model}, {"effort", effort}} {
		fmt.Printf("%-8s%s\n", line[0], cmp.Or(line[1], "not set"))
	}
	return nil
}
