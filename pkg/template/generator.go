package template

import (
	"fmt"
	"os"
	"path/filepath"
)

// Generator creates workspace files from templates
type Generator struct {
	workspacePath string
}

// NewGenerator creates a new template generator
func NewGenerator(workspacePath string) *Generator {
	return &Generator{workspacePath: workspacePath}
}

// GenerateAll creates all default workspace files
func (g *Generator) GenerateAll() error {
	if err := g.GenerateClaudeMD(); err != nil {
		return err
	}
	if err := g.GenerateSettings(); err != nil {
		return err
	}
	if err := g.GenerateExampleSkill(); err != nil {
		return err
	}
	if err := g.GenerateExampleCommand(); err != nil {
		return err
	}
	if err := g.GenerateExampleAgent(); err != nil {
		return err
	}
	if err := g.GenerateExampleRule(); err != nil {
		return err
	}
	return nil
}

// GenerateClaudeMD creates the CLAUDE.md file
func (g *Generator) GenerateClaudeMD() error {
	return g.writeIfNotExists(
		filepath.Join(g.workspacePath, "CLAUDE.md"),
		DefaultClaudeMD,
	)
}

// GenerateSettings creates the settings.json file
func (g *Generator) GenerateSettings() error {
	claudeDir := filepath.Join(g.workspacePath, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return fmt.Errorf("failed to create .claude directory: %w", err)
	}
	return g.writeIfNotExists(
		filepath.Join(claudeDir, "settings.json"),
		DefaultSettings,
	)
}

// GenerateExampleSkill creates an example skill
func (g *Generator) GenerateExampleSkill() error {
	skillDir := filepath.Join(g.workspacePath, ".claude", "skills", "example")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		return fmt.Errorf("failed to create skill directory: %w", err)
	}
	return g.writeIfNotExists(
		filepath.Join(skillDir, "SKILL.md"),
		ExampleSkill,
	)
}

// GenerateExampleCommand creates an example command
func (g *Generator) GenerateExampleCommand() error {
	commandDir := filepath.Join(g.workspacePath, ".claude", "commands")
	if err := os.MkdirAll(commandDir, 0755); err != nil {
		return fmt.Errorf("failed to create commands directory: %w", err)
	}
	return g.writeIfNotExists(
		filepath.Join(commandDir, "example.md"),
		ExampleCommand,
	)
}

// GenerateExampleAgent creates an example agent
func (g *Generator) GenerateExampleAgent() error {
	agentDir := filepath.Join(g.workspacePath, ".claude", "agents")
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		return fmt.Errorf("failed to create agents directory: %w", err)
	}
	return g.writeIfNotExists(
		filepath.Join(agentDir, "example.md"),
		ExampleAgent,
	)
}

// GenerateExampleRule creates an example rule
func (g *Generator) GenerateExampleRule() error {
	ruleDir := filepath.Join(g.workspacePath, ".claude", "rules")
	if err := os.MkdirAll(ruleDir, 0755); err != nil {
		return fmt.Errorf("failed to create rules directory: %w", err)
	}
	return g.writeIfNotExists(
		filepath.Join(ruleDir, "example.md"),
		ExampleRule,
	)
}

// GenerateMCPConfig creates the .mcp.json file
func (g *Generator) GenerateMCPConfig() error {
	return g.writeIfNotExists(
		filepath.Join(g.workspacePath, ".mcp.json"),
		MCPConfigTemplate,
	)
}

func (g *Generator) writeIfNotExists(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil // File exists, skip
	}
	return os.WriteFile(path, []byte(content), 0644)
}
