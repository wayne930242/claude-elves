package workspace

import (
	"fmt"
	"path/filepath"
	"strings"
)

// New creates a new Workspace from a directory path
func New(path string) *Workspace {
	return &Workspace{
		Path:      path,
		ClaudeDir: filepath.Join(path, ".claude"),
		Skills:    make(map[string]*Skill),
		Rules:     []*Rule{},
		Commands:  make(map[string]*Command),
		Agents:    make(map[string]*Agent),
	}
}

// GenerateSystemPrompt creates a combined system prompt from all loaded configuration
func (w *Workspace) GenerateSystemPrompt() string {
	var parts []string

	// Add CLAUDE.md content
	if w.ClaudeMD != nil && w.ClaudeMD.Content != "" {
		parts = append(parts, "# Project Configuration\n\n"+w.ClaudeMD.Content)
	}

	// Add rules
	if len(w.Rules) > 0 {
		parts = append(parts, "\n# Rules\n")
		for _, rule := range w.Rules {
			parts = append(parts, fmt.Sprintf("## %s\n%s\n", rule.Name, rule.Content))
		}
	}

	// Add skill descriptions
	if len(w.Skills) > 0 {
		parts = append(parts, "\n# Available Skills\n")
		for name, skill := range w.Skills {
			parts = append(parts, fmt.Sprintf("- **%s**: %s\n", name, skill.Description))
		}
	}

	// Add agent descriptions
	if len(w.Agents) > 0 {
		parts = append(parts, "\n# Available Agents\n")
		for name, agent := range w.Agents {
			parts = append(parts, fmt.Sprintf("- **%s**: %s\n", name, agent.Description))
		}
	}

	return strings.Join(parts, "\n")
}

// GetSkill returns a skill by name
func (w *Workspace) GetSkill(name string) (*Skill, bool) {
	skill, ok := w.Skills[name]
	return skill, ok
}

// GetCommand returns a command by name
func (w *Workspace) GetCommand(name string) (*Command, bool) {
	cmd, ok := w.Commands[name]
	return cmd, ok
}

// GetAgent returns an agent by name
func (w *Workspace) GetAgent(name string) (*Agent, bool) {
	agent, ok := w.Agents[name]
	return agent, ok
}

// GetRulesForPath returns rules that apply to a specific file path
func (w *Workspace) GetRulesForPath(path string) []*Rule {
	var applicable []*Rule
	for _, rule := range w.Rules {
		if len(rule.Paths) == 0 {
			applicable = append(applicable, rule)
			continue
		}
		for _, pattern := range rule.Paths {
			if matched, _ := filepath.Match(pattern, path); matched {
				applicable = append(applicable, rule)
				break
			}
		}
	}
	return applicable
}

// ListSkills returns all skill names
func (w *Workspace) ListSkills() []string {
	names := make([]string, 0, len(w.Skills))
	for name := range w.Skills {
		names = append(names, name)
	}
	return names
}

// ListCommands returns all command names
func (w *Workspace) ListCommands() []string {
	names := make([]string, 0, len(w.Commands))
	for name := range w.Commands {
		names = append(names, name)
	}
	return names
}

// ListAgents returns all agent names
func (w *Workspace) ListAgents() []string {
	names := make([]string, 0, len(w.Agents))
	for name := range w.Agents {
		names = append(names, name)
	}
	return names
}
