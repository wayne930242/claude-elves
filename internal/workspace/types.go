package workspace

// Workspace represents a Claude Code workspace configuration
type Workspace struct {
	Path      string
	ClaudeDir string

	// Configuration components
	ClaudeMD  *ClaudeMD
	Settings  *Settings
	Skills    map[string]*Skill
	Rules     []*Rule
	Commands  map[string]*Command
	Agents    map[string]*Agent
	MCPConfig *MCPConfig
}

// ClaudeMD represents the CLAUDE.md file content
type ClaudeMD struct {
	Path    string
	Content string
	Imports []string // @path/to/import references
}

// Settings represents .claude/settings.json
type Settings struct {
	Permissions *Permissions             `json:"permissions,omitempty"`
	Env         map[string]string        `json:"env,omitempty"`
	Hooks       map[string][]HookMatcher `json:"hooks,omitempty"`
	Sandbox     *SandboxConfig           `json:"sandbox,omitempty"`
	StatusLine  *StatusLineConfig        `json:"statusLine,omitempty"`
}

// Permissions defines allowed and denied operations
type Permissions struct {
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

// HookMatcher matches hooks to tool patterns
type HookMatcher struct {
	Matcher string       `json:"matcher,omitempty"`
	Hooks   []HookConfig `json:"hooks"`
}

// HookConfig defines a single hook
type HookConfig struct {
	Type    string            `json:"type"`
	Command string            `json:"command,omitempty"`
	Prompt  string            `json:"prompt,omitempty"`
	Timeout int               `json:"timeout,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// SandboxConfig defines sandbox settings
type SandboxConfig struct {
	Enabled          bool     `json:"enabled,omitempty"`
	AutoAllowBash    bool     `json:"autoAllowBashIfSandboxed,omitempty"`
	ExcludedCommands []string `json:"excludedCommands,omitempty"`
}

// StatusLineConfig defines status line settings
type StatusLineConfig struct {
	Type    string `json:"type,omitempty"`
	Command string `json:"command,omitempty"`
	Padding int    `json:"padding,omitempty"`
}

// Skill represents a skill definition from .claude/skills/*/SKILL.md
type Skill struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Path        string                 `yaml:"-"`
	Content     string                 `yaml:"-"`
	Hooks       map[string][]HookConfig `yaml:"hooks,omitempty"`
	References  []string               `yaml:"-"` // Additional files in skill directory
}

// Rule represents a rule from .claude/rules/*.md
type Rule struct {
	Name    string   `yaml:"-"`
	Path    string   `yaml:"-"`
	Paths   []string `yaml:"paths,omitempty"` // Path-scoped rules
	Content string   `yaml:"-"`
}

// Command represents a slash command from .claude/commands/*.md
type Command struct {
	Name                   string                 `yaml:"-"`
	Path                   string                 `yaml:"-"`
	Description            string                 `yaml:"description,omitempty"`
	ArgumentHint           string                 `yaml:"argument-hint,omitempty"`
	AllowedTools           []string               `yaml:"allowed-tools,omitempty"`
	Model                  string                 `yaml:"model,omitempty"`
	Hooks                  map[string][]HookConfig `yaml:"hooks,omitempty"`
	DisableModelInvocation bool                   `yaml:"disable-model-invocation,omitempty"`
	Content                string                 `yaml:"-"`
}

// Agent represents a subagent from .claude/agents/*.md
type Agent struct {
	Name            string   `yaml:"name"`
	Description     string   `yaml:"description"`
	Model           string   `yaml:"model,omitempty"`
	PermissionMode  string   `yaml:"permissionMode,omitempty"` // bypassPermissions, requestPermission, denyPermissions
	Tools           []string `yaml:"tools,omitempty"`
	DisallowedTools []string `yaml:"disallowedTools,omitempty"`
	Path            string   `yaml:"-"`
	Content         string   `yaml:"-"` // System prompt
}

// MCPConfig represents .mcp.json
type MCPConfig struct {
	MCPServers map[string]MCPServer `json:"mcpServers"`
}

// MCPServer defines an MCP server configuration
type MCPServer struct {
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}
