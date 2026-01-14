package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Load reads all configuration files from the workspace
func (w *Workspace) Load() error {
	if err := w.loadClaudeMD(); err != nil {
		return fmt.Errorf("failed to load CLAUDE.md: %w", err)
	}

	if err := w.loadSettings(); err != nil {
		return fmt.Errorf("failed to load settings: %w", err)
	}

	if err := w.loadSkills(); err != nil {
		return fmt.Errorf("failed to load skills: %w", err)
	}

	if err := w.loadRules(); err != nil {
		return fmt.Errorf("failed to load rules: %w", err)
	}

	if err := w.loadCommands(); err != nil {
		return fmt.Errorf("failed to load commands: %w", err)
	}

	if err := w.loadAgents(); err != nil {
		return fmt.Errorf("failed to load agents: %w", err)
	}

	if err := w.loadMCPConfig(); err != nil {
		return fmt.Errorf("failed to load MCP config: %w", err)
	}

	return nil
}

func (w *Workspace) loadClaudeMD() error {
	claudeMDPath := filepath.Join(w.Path, "CLAUDE.md")
	content, err := os.ReadFile(claudeMDPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // CLAUDE.md is optional
		}
		return err
	}

	w.ClaudeMD = &ClaudeMD{
		Path:    claudeMDPath,
		Content: string(content),
		Imports: extractImports(string(content)),
	}

	return nil
}

func (w *Workspace) loadSettings() error {
	paths := []string{
		filepath.Join(w.ClaudeDir, "settings.json"),
		filepath.Join(w.ClaudeDir, "settings.local.json"),
	}

	w.Settings = &Settings{
		Env: make(map[string]string),
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}

		var settings Settings
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("failed to parse %s: %w", path, err)
		}

		mergeSettings(w.Settings, &settings)
	}

	return nil
}

func (w *Workspace) loadSkills() error {
	skillsDir := filepath.Join(w.ClaudeDir, "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillPath := filepath.Join(skillsDir, entry.Name(), "SKILL.md")
		skill, err := loadSkill(skillPath)
		if err != nil {
			continue // Skip invalid skills
		}

		skill.Path = filepath.Dir(skillPath)
		skill.References = findReferences(skill.Path)
		w.Skills[skill.Name] = skill
	}

	return nil
}

func (w *Workspace) loadRules() error {
	rulesDir := filepath.Join(w.ClaudeDir, "rules")
	entries, err := os.ReadDir(rulesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		rulePath := filepath.Join(rulesDir, entry.Name())
		rule, err := loadRule(rulePath)
		if err != nil {
			continue
		}

		rule.Name = strings.TrimSuffix(entry.Name(), ".md")
		w.Rules = append(w.Rules, rule)
	}

	return nil
}

func (w *Workspace) loadCommands() error {
	commandsDir := filepath.Join(w.ClaudeDir, "commands")
	return filepath.Walk(commandsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		cmd, err := loadCommand(path)
		if err != nil {
			return nil // Skip invalid commands
		}

		relPath, _ := filepath.Rel(commandsDir, path)
		cmd.Name = strings.TrimSuffix(relPath, ".md")
		cmd.Name = strings.ReplaceAll(cmd.Name, "/", ":")
		w.Commands[cmd.Name] = cmd

		return nil
	})
}

func (w *Workspace) loadAgents() error {
	agentsDir := filepath.Join(w.ClaudeDir, "agents")
	entries, err := os.ReadDir(agentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		agentPath := filepath.Join(agentsDir, entry.Name())
		agent, err := loadAgent(agentPath)
		if err != nil {
			continue
		}

		w.Agents[agent.Name] = agent
	}

	return nil
}

func (w *Workspace) loadMCPConfig() error {
	mcpPath := filepath.Join(w.Path, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	w.MCPConfig = &MCPConfig{}
	return json.Unmarshal(data, w.MCPConfig)
}

func loadSkill(path string) (*Skill, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	skill := &Skill{}
	frontmatter, body := parseFrontmatter(string(content))

	if err := yaml.Unmarshal([]byte(frontmatter), skill); err != nil {
		return nil, err
	}

	skill.Content = body
	return skill, nil
}

func loadRule(path string) (*Rule, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	rule := &Rule{Path: path}
	frontmatter, body := parseFrontmatter(string(content))

	if frontmatter != "" {
		yaml.Unmarshal([]byte(frontmatter), rule)
	}

	rule.Content = body
	return rule, nil
}

func loadCommand(path string) (*Command, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cmd := &Command{Path: path}
	frontmatter, body := parseFrontmatter(string(content))

	if frontmatter != "" {
		yaml.Unmarshal([]byte(frontmatter), cmd)
	}

	cmd.Content = body
	return cmd, nil
}

func loadAgent(path string) (*Agent, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	agent := &Agent{Path: path}
	frontmatter, body := parseFrontmatter(string(content))

	if err := yaml.Unmarshal([]byte(frontmatter), agent); err != nil {
		return nil, err
	}

	agent.Content = body
	return agent, nil
}
