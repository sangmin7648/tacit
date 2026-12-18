package skillinstaller

import (
	"fmt"
	"os/exec"
	"strings"
)

// Agent is an AI agent tacit can install its skills for.
type Agent struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Command string `json:"-"`
	// Invoke is what a skill's name is typed after in this agent: /tacit.knowledge
	// in Claude Code, $tacit.knowledge in Codex.
	Invoke string `json:"invoke"`
}

// Agents lists the supported agents. The first is the default.
var Agents = []Agent{
	{Name: "claude", Label: "Claude Code", Command: "claude", Invoke: "/"},
	{Name: "codex", Label: "Codex", Command: "codex", Invoke: "$"},
}

// Installed reports whether the agent's CLI is on PATH. Skills can be
// installed for an agent that is not, but they would sit unused.
func (a Agent) Installed() bool {
	_, err := exec.LookPath(a.Command)
	return err == nil
}

// AgentNames returns the names of the supported agents.
func AgentNames() []string {
	names := make([]string, len(Agents))
	for i, a := range Agents {
		names[i] = a.Name
	}
	return names
}

// ParseAgents reads the skill_agent setting: one or more agent names separated
// by commas. It is a single string so settings written before tacit supported
// several agents ("claude") stay valid. Names are returned in the order of
// Agents, without repeats.
func ParseAgents(spec string) ([]string, error) {
	want := map[string]bool{}
	for _, n := range strings.Split(spec, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	var names []string
	for _, a := range Agents {
		if want[a.Name] {
			names = append(names, a.Name)
			delete(want, a.Name)
		}
	}
	for n := range want {
		return nil, fmt.Errorf("unknown skill agent %q (want any of %s)", n, strings.Join(AgentNames(), ", "))
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("choose at least one skill agent (%s)", strings.Join(AgentNames(), ", "))
	}
	return names, nil
}

// JoinAgents is the skill_agent setting for the given agent names.
func JoinAgents(names []string) string { return strings.Join(names, ",") }
