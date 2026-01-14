package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultClaudeMD(t *testing.T) {
	if DefaultClaudeMD == "" {
		t.Error("DefaultClaudeMD should not be empty")
	}
	if !strings.Contains(DefaultClaudeMD, "# Project") {
		t.Error("DefaultClaudeMD should contain '# Project'")
	}
}

func TestDefaultSettings(t *testing.T) {
	if DefaultSettings == "" {
		t.Error("DefaultSettings should not be empty")
	}
	if !strings.Contains(DefaultSettings, "permissions") {
		t.Error("DefaultSettings should contain 'permissions'")
	}
}

func TestExampleSkill(t *testing.T) {
	if ExampleSkill == "" {
		t.Error("ExampleSkill should not be empty")
	}
	if !strings.Contains(ExampleSkill, "---") {
		t.Error("ExampleSkill should contain frontmatter delimiter")
	}
	if !strings.Contains(ExampleSkill, "name:") {
		t.Error("ExampleSkill should contain 'name:' field")
	}
}

func TestExampleCommand(t *testing.T) {
	if ExampleCommand == "" {
		t.Error("ExampleCommand should not be empty")
	}
	if !strings.Contains(ExampleCommand, "description:") {
		t.Error("ExampleCommand should contain 'description:' field")
	}
}

func TestExampleAgent(t *testing.T) {
	if ExampleAgent == "" {
		t.Error("ExampleAgent should not be empty")
	}
	if !strings.Contains(ExampleAgent, "name:") {
		t.Error("ExampleAgent should contain 'name:' field")
	}
	if !strings.Contains(ExampleAgent, "model:") {
		t.Error("ExampleAgent should contain 'model:' field")
	}
}

func TestExampleRule(t *testing.T) {
	if ExampleRule == "" {
		t.Error("ExampleRule should not be empty")
	}
	if !strings.Contains(ExampleRule, "paths:") {
		t.Error("ExampleRule should contain 'paths:' field")
	}
}

func TestMCPConfigTemplate(t *testing.T) {
	if MCPConfigTemplate == "" {
		t.Error("MCPConfigTemplate should not be empty")
	}
	if !strings.Contains(MCPConfigTemplate, "mcpServers") {
		t.Error("MCPConfigTemplate should contain 'mcpServers'")
	}
}

func TestNewGenerator(t *testing.T) {
	gen := NewGenerator("/test/path")
	if gen == nil {
		t.Fatal("NewGenerator returned nil")
	}
	if gen.workspacePath != "/test/path" {
		t.Errorf("expected path '/test/path', got '%s'", gen.workspacePath)
	}
}

func TestGeneratorGenerateClaudeMD(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateClaudeMD()
	if err != nil {
		t.Fatalf("GenerateClaudeMD failed: %v", err)
	}

	// Verify file exists
	path := filepath.Join(tmpDir, "CLAUDE.md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("CLAUDE.md was not created")
	}

	// Verify content
	content, _ := os.ReadFile(path)
	if !strings.Contains(string(content), "# Project") {
		t.Error("CLAUDE.md content is incorrect")
	}

	// Test idempotency - should not overwrite
	err = gen.GenerateClaudeMD()
	if err != nil {
		t.Fatalf("Second GenerateClaudeMD failed: %v", err)
	}
}

func TestGeneratorGenerateSettings(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateSettings()
	if err != nil {
		t.Fatalf("GenerateSettings failed: %v", err)
	}

	// Verify file exists
	path := filepath.Join(tmpDir, ".claude", "settings.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("settings.json was not created")
	}

	// Verify .claude directory was created
	claudeDir := filepath.Join(tmpDir, ".claude")
	info, err := os.Stat(claudeDir)
	if err != nil || !info.IsDir() {
		t.Error(".claude directory was not created")
	}
}

func TestGeneratorGenerateExampleSkill(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateExampleSkill()
	if err != nil {
		t.Fatalf("GenerateExampleSkill failed: %v", err)
	}

	path := filepath.Join(tmpDir, ".claude", "skills", "example", "SKILL.md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("SKILL.md was not created")
	}
}

func TestGeneratorGenerateExampleCommand(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateExampleCommand()
	if err != nil {
		t.Fatalf("GenerateExampleCommand failed: %v", err)
	}

	path := filepath.Join(tmpDir, ".claude", "commands", "example.md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("example.md command was not created")
	}
}

func TestGeneratorGenerateExampleAgent(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateExampleAgent()
	if err != nil {
		t.Fatalf("GenerateExampleAgent failed: %v", err)
	}

	path := filepath.Join(tmpDir, ".claude", "agents", "example.md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("example.md agent was not created")
	}
}

func TestGeneratorGenerateExampleRule(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateExampleRule()
	if err != nil {
		t.Fatalf("GenerateExampleRule failed: %v", err)
	}

	path := filepath.Join(tmpDir, ".claude", "rules", "example.md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("example.md rule was not created")
	}
}

func TestGeneratorGenerateMCPConfig(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateMCPConfig()
	if err != nil {
		t.Fatalf("GenerateMCPConfig failed: %v", err)
	}

	path := filepath.Join(tmpDir, ".mcp.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error(".mcp.json was not created")
	}
}

func TestGeneratorGenerateAll(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	err := gen.GenerateAll()
	if err != nil {
		t.Fatalf("GenerateAll failed: %v", err)
	}

	// Verify all expected files exist
	expectedPaths := []string{
		"CLAUDE.md",
		".claude/settings.json",
		".claude/skills/example/SKILL.md",
		".claude/commands/example.md",
		".claude/agents/example.md",
		".claude/rules/example.md",
	}

	for _, p := range expectedPaths {
		fullPath := filepath.Join(tmpDir, p)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file not created: %s", p)
		}
	}
}

func TestGeneratorIdempotency(t *testing.T) {
	tmpDir := t.TempDir()
	gen := NewGenerator(tmpDir)

	// First generation
	err := gen.GenerateAll()
	if err != nil {
		t.Fatalf("First GenerateAll failed: %v", err)
	}

	// Modify a file
	claudeMD := filepath.Join(tmpDir, "CLAUDE.md")
	os.WriteFile(claudeMD, []byte("# Custom Content"), 0644)

	// Second generation should not overwrite
	err = gen.GenerateAll()
	if err != nil {
		t.Fatalf("Second GenerateAll failed: %v", err)
	}

	// Verify file was not overwritten
	content, _ := os.ReadFile(claudeMD)
	if string(content) != "# Custom Content" {
		t.Error("existing file was overwritten")
	}
}
