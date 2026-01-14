package workspace

import (
	"os"
	"path/filepath"
	"strings"
)

// extractImports finds @path/to/import references in content
func extractImports(content string) []string {
	var imports []string
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "@") {
			imports = append(imports, strings.TrimPrefix(line, "@"))
		}
	}
	return imports
}

// mergeSettings merges overlay settings into base settings
func mergeSettings(base, overlay *Settings) {
	if overlay.Permissions != nil {
		if base.Permissions == nil {
			base.Permissions = &Permissions{}
		}
		base.Permissions.Allow = append(base.Permissions.Allow, overlay.Permissions.Allow...)
		base.Permissions.Deny = append(base.Permissions.Deny, overlay.Permissions.Deny...)
	}

	for k, v := range overlay.Env {
		base.Env[k] = v
	}

	if overlay.Hooks != nil {
		if base.Hooks == nil {
			base.Hooks = make(map[string][]HookMatcher)
		}
		for k, v := range overlay.Hooks {
			base.Hooks[k] = append(base.Hooks[k], v...)
		}
	}

	if overlay.Sandbox != nil {
		base.Sandbox = overlay.Sandbox
	}

	if overlay.StatusLine != nil {
		base.StatusLine = overlay.StatusLine
	}
}

// parseFrontmatter extracts YAML frontmatter from markdown content
func parseFrontmatter(content string) (frontmatter, body string) {
	if !strings.HasPrefix(content, "---") {
		return "", content
	}

	parts := strings.SplitN(content, "---", 3)
	if len(parts) < 3 {
		return "", content
	}

	return strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
}

// findReferences finds all files in a skill directory (excluding SKILL.md)
func findReferences(skillDir string) []string {
	var refs []string
	filepath.Walk(skillDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if filepath.Base(path) != "SKILL.md" {
			relPath, _ := filepath.Rel(skillDir, path)
			refs = append(refs, relPath)
		}
		return nil
	})
	return refs
}
