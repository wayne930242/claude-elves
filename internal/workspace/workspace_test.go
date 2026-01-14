package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNew(t *testing.T) {
	w := New("/test/project")

	if w.Path != "/test/project" {
		t.Errorf("Expected Path '/test/project', got '%s'", w.Path)
	}

	if w.ClaudeDir != "/test/project/.claude" {
		t.Errorf("Expected ClaudeDir '/test/project/.claude', got '%s'", w.ClaudeDir)
	}

	if w.Skills == nil {
		t.Error("Expected Skills map to be initialized")
	}

	if w.Commands == nil {
		t.Error("Expected Commands map to be initialized")
	}

	if w.Agents == nil {
		t.Error("Expected Agents map to be initialized")
	}
}

func TestLoad_EmptyWorkspace(t *testing.T) {
	tmpDir := t.TempDir()
	w := New(tmpDir)

	err := w.Load()
	if err != nil {
		t.Errorf("Load on empty workspace should not error: %v", err)
	}
}

func TestLoad_WithClaudeMD(t *testing.T) {
	tmpDir := t.TempDir()
	claudeMDContent := `# My Project

This is a test project.

@imports/extra.md

## Guidelines
- Follow best practices
`
	os.WriteFile(filepath.Join(tmpDir, "CLAUDE.md"), []byte(claudeMDContent), 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	if w.ClaudeMD == nil {
		t.Fatal("Expected ClaudeMD to be loaded")
	}

	if w.ClaudeMD.Content != claudeMDContent {
		t.Error("ClaudeMD content mismatch")
	}

	if len(w.ClaudeMD.Imports) != 1 || w.ClaudeMD.Imports[0] != "imports/extra.md" {
		t.Errorf("Expected 1 import 'imports/extra.md', got %v", w.ClaudeMD.Imports)
	}
}

func TestLoad_WithSettings(t *testing.T) {
	tmpDir := t.TempDir()
	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	settings := Settings{
		Permissions: &Permissions{
			Allow: []string{"Bash(npm run *)"},
			Deny:  []string{"Read(.env)"},
		},
		Env: map[string]string{
			"NODE_ENV": "test",
		},
	}

	data, _ := json.Marshal(settings)
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), data, 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	if w.Settings == nil {
		t.Fatal("Expected Settings to be loaded")
	}

	if len(w.Settings.Permissions.Allow) != 1 {
		t.Errorf("Expected 1 allow permission, got %d", len(w.Settings.Permissions.Allow))
	}

	if w.Settings.Env["NODE_ENV"] != "test" {
		t.Error("Expected NODE_ENV to be 'test'")
	}
}

func TestLoad_WithSkill(t *testing.T) {
	tmpDir := t.TempDir()
	skillDir := filepath.Join(tmpDir, ".claude", "skills", "my-skill")
	os.MkdirAll(skillDir, 0755)

	skillContent := `---
name: my-skill
description: A test skill for doing things
---

# My Skill

Instructions for this skill.

## Usage
Use this skill when needed.
`
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0644)
	os.WriteFile(filepath.Join(skillDir, "reference.md"), []byte("# Reference"), 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	skill, ok := w.Skills["my-skill"]
	if !ok {
		t.Fatal("Expected skill 'my-skill' to be loaded")
	}

	if skill.Description != "A test skill for doing things" {
		t.Errorf("Expected description mismatch, got '%s'", skill.Description)
	}

	if len(skill.References) != 1 {
		t.Errorf("Expected 1 reference file, got %d", len(skill.References))
	}
}

func TestLoad_WithRule(t *testing.T) {
	tmpDir := t.TempDir()
	rulesDir := filepath.Join(tmpDir, ".claude", "rules")
	os.MkdirAll(rulesDir, 0755)

	// Simple rule without frontmatter
	simpleRule := `# Code Style

- Use 2-space indentation
- No trailing whitespace
`
	os.WriteFile(filepath.Join(rulesDir, "code-style.md"), []byte(simpleRule), 0644)

	// Path-scoped rule
	scopedRule := `---
paths:
  - "**/*.ts"
  - "**/*.tsx"
---

# TypeScript Rules

Use strict mode.
`
	os.WriteFile(filepath.Join(rulesDir, "typescript.md"), []byte(scopedRule), 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	if len(w.Rules) != 2 {
		t.Errorf("Expected 2 rules, got %d", len(w.Rules))
	}

	// Find typescript rule
	var tsRule *Rule
	for _, r := range w.Rules {
		if r.Name == "typescript" {
			tsRule = r
			break
		}
	}

	if tsRule == nil {
		t.Fatal("Expected typescript rule to be loaded")
	}

	if len(tsRule.Paths) != 2 {
		t.Errorf("Expected 2 paths in typescript rule, got %d", len(tsRule.Paths))
	}
}

func TestLoad_WithCommand(t *testing.T) {
	tmpDir := t.TempDir()
	commandsDir := filepath.Join(tmpDir, ".claude", "commands")
	os.MkdirAll(commandsDir, 0755)

	cmdContent := `---
description: Fix a GitHub issue
argument-hint: "[issue-number]"
allowed-tools:
  - Bash
  - Read
  - Edit
model: claude-opus-4-5
---

# Fix GitHub Issue

Use $1 for the issue number.

1. Read the issue details
2. Find related code
3. Fix the issue
`
	os.WriteFile(filepath.Join(commandsDir, "fix-issue.md"), []byte(cmdContent), 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	cmd, ok := w.Commands["fix-issue"]
	if !ok {
		t.Fatal("Expected command 'fix-issue' to be loaded")
	}

	if cmd.Description != "Fix a GitHub issue" {
		t.Errorf("Expected description mismatch, got '%s'", cmd.Description)
	}

	if cmd.ArgumentHint != "[issue-number]" {
		t.Errorf("Expected argument hint '[issue-number]', got '%s'", cmd.ArgumentHint)
	}

	if len(cmd.AllowedTools) != 3 {
		t.Errorf("Expected 3 allowed tools, got %d", len(cmd.AllowedTools))
	}

	if cmd.Model != "claude-opus-4-5" {
		t.Errorf("Expected model 'claude-opus-4-5', got '%s'", cmd.Model)
	}
}

func TestLoad_WithAgent(t *testing.T) {
	tmpDir := t.TempDir()
	agentsDir := filepath.Join(tmpDir, ".claude", "agents")
	os.MkdirAll(agentsDir, 0755)

	agentContent := `---
name: code-reviewer
description: Reviews code for quality and style
model: claude-opus-4-5
permissionMode: requestPermission
tools:
  - Read
  - Grep
  - Glob
disallowedTools:
  - Write
  - Bash
---

# Code Reviewer

You are a senior code reviewer. Review code for:
- Style consistency
- Potential bugs
- Performance issues
`
	os.WriteFile(filepath.Join(agentsDir, "code-reviewer.md"), []byte(agentContent), 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	agent, ok := w.Agents["code-reviewer"]
	if !ok {
		t.Fatal("Expected agent 'code-reviewer' to be loaded")
	}

	if agent.Description != "Reviews code for quality and style" {
		t.Errorf("Expected description mismatch, got '%s'", agent.Description)
	}

	if agent.PermissionMode != "requestPermission" {
		t.Errorf("Expected permissionMode 'requestPermission', got '%s'", agent.PermissionMode)
	}

	if len(agent.Tools) != 3 {
		t.Errorf("Expected 3 tools, got %d", len(agent.Tools))
	}

	if len(agent.DisallowedTools) != 2 {
		t.Errorf("Expected 2 disallowed tools, got %d", len(agent.DisallowedTools))
	}
}

func TestLoad_WithMCPConfig(t *testing.T) {
	tmpDir := t.TempDir()

	mcpConfig := MCPConfig{
		MCPServers: map[string]MCPServer{
			"github": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-github"},
				Env: map[string]string{
					"GITHUB_TOKEN": "${GITHUB_TOKEN}",
				},
			},
		},
	}

	data, _ := json.Marshal(mcpConfig)
	os.WriteFile(filepath.Join(tmpDir, ".mcp.json"), data, 0644)

	w := New(tmpDir)
	err := w.Load()
	if err != nil {
		t.Errorf("Load failed: %v", err)
	}

	if w.MCPConfig == nil {
		t.Fatal("Expected MCPConfig to be loaded")
	}

	server, ok := w.MCPConfig.MCPServers["github"]
	if !ok {
		t.Fatal("Expected github MCP server to be configured")
	}

	if server.Command != "npx" {
		t.Errorf("Expected command 'npx', got '%s'", server.Command)
	}
}

func TestGenerateSystemPrompt(t *testing.T) {
	tmpDir := t.TempDir()

	// Create CLAUDE.md
	os.WriteFile(filepath.Join(tmpDir, "CLAUDE.md"), []byte("# Test Project\nMain instructions."), 0644)

	// Create rule
	rulesDir := filepath.Join(tmpDir, ".claude", "rules")
	os.MkdirAll(rulesDir, 0755)
	os.WriteFile(filepath.Join(rulesDir, "style.md"), []byte("Use tabs."), 0644)

	// Create skill
	skillDir := filepath.Join(tmpDir, ".claude", "skills", "test-skill")
	os.MkdirAll(skillDir, 0755)
	skillContent := `---
name: test-skill
description: A test skill
---
Instructions.`
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0644)

	w := New(tmpDir)
	w.Load()

	prompt := w.GenerateSystemPrompt()

	if prompt == "" {
		t.Error("Expected non-empty system prompt")
	}

	// Check components are included
	if !contains(prompt, "Test Project") {
		t.Error("Expected CLAUDE.md content in prompt")
	}

	if !contains(prompt, "Rules") {
		t.Error("Expected Rules section in prompt")
	}

	if !contains(prompt, "test-skill") {
		t.Error("Expected skill in prompt")
	}
}

func TestParseFrontmatter(t *testing.T) {
	tests := []struct {
		name          string
		content       string
		wantFrontmatter string
		wantBody      string
	}{
		{
			name:          "with frontmatter",
			content:       "---\nname: test\n---\nBody content",
			wantFrontmatter: "name: test",
			wantBody:      "Body content",
		},
		{
			name:          "no frontmatter",
			content:       "Just body content",
			wantFrontmatter: "",
			wantBody:      "Just body content",
		},
		{
			name:          "empty frontmatter",
			content:       "---\n---\nBody",
			wantFrontmatter: "",
			wantBody:      "Body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, body := parseFrontmatter(tt.content)
			if fm != tt.wantFrontmatter {
				t.Errorf("frontmatter = %q, want %q", fm, tt.wantFrontmatter)
			}
			if body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
		})
	}
}

func TestExtractImports(t *testing.T) {
	content := `# Project
@imports/file1.md
Some text
@imports/file2.md
More text
`
	imports := extractImports(content)

	if len(imports) != 2 {
		t.Errorf("Expected 2 imports, got %d", len(imports))
	}

	if imports[0] != "imports/file1.md" {
		t.Errorf("Expected first import 'imports/file1.md', got '%s'", imports[0])
	}
}

func TestGetSkill(t *testing.T) {
	w := New("/test")
	w.Skills["my-skill"] = &Skill{Name: "my-skill", Description: "Test"}

	skill, ok := w.GetSkill("my-skill")
	if !ok {
		t.Error("Expected to find skill")
	}
	if skill.Name != "my-skill" {
		t.Errorf("Expected skill name 'my-skill', got '%s'", skill.Name)
	}

	_, ok = w.GetSkill("nonexistent")
	if ok {
		t.Error("Expected not to find nonexistent skill")
	}
}

func TestGetCommand(t *testing.T) {
	w := New("/test")
	w.Commands["my-cmd"] = &Command{Name: "my-cmd", Description: "Test"}

	cmd, ok := w.GetCommand("my-cmd")
	if !ok {
		t.Error("Expected to find command")
	}
	if cmd.Name != "my-cmd" {
		t.Errorf("Expected command name 'my-cmd', got '%s'", cmd.Name)
	}
}

func TestGetAgent(t *testing.T) {
	w := New("/test")
	w.Agents["my-agent"] = &Agent{Name: "my-agent", Description: "Test"}

	agent, ok := w.GetAgent("my-agent")
	if !ok {
		t.Error("Expected to find agent")
	}
	if agent.Name != "my-agent" {
		t.Errorf("Expected agent name 'my-agent', got '%s'", agent.Name)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
