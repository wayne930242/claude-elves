# Claude Elves

Headless Claude Code webhook service with full customization support.

## Quick Start

```bash
# Run with Docker (out-of-box)
docker run -d \
  -p 8080:8080 \
  -e ANTHROPIC_API_KEY=sk-ant-xxxxx \
  -v /path/to/workspace:/workspace \
  ghcr.io/anthropics/claude-elves
```

The server will automatically create a default workspace structure at `/workspace`:

```
workspace/
├── CLAUDE.md                    # Project instructions
└── .claude/
    ├── settings.json            # Settings & hooks
    ├── skills/example/SKILL.md  # Example skill
    ├── commands/example.md      # Example command
    ├── agents/example.md        # Example agent
    └── rules/example.md         # Example rule
```

## Installation

### Docker (Recommended)

```bash
# API Key Mode
docker run -d \
  -p 8080:8080 \
  -e AUTH_MODE=api_key \
  -e ANTHROPIC_API_KEY=sk-ant-xxxxx \
  -v /path/to/workspace:/workspace \
  ghcr.io/anthropics/claude-elves

# OAuth Mode
docker run -d \
  -p 8080:8080 \
  -v /path/to/workspace:/workspace \
  -v claude-config:/home/claude/.claude \
  ghcr.io/anthropics/claude-elves

# Setup OAuth
docker exec -it <container> claude setup-token
```

### Local Build

```bash
go build -o claude-elves ./cmd/server
./claude-elves
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `AUTH_MODE` | `oauth` or `api_key` | `oauth` |
| `ANTHROPIC_API_KEY` | API Key (api_key mode) | - |
| `CLAUDE_WORKSPACE` | Working directory | `/workspace` |
| `CLAUDE_MODEL` | Model to use | - |
| `PORT` | Server port | `8080` |

---

## Customization

Claude Elves provides three layers of customization:

| Layer | Method | Complexity | Use Case |
|-------|--------|------------|----------|
| **1** | Configuration Files | Zero code | Most users |
| **2** | Hook Scripts | Simple scripts | Custom validation |
| **3** | Go Programming | Advanced | Deep integration |

---

## Layer 1: Configuration Files (Zero Code)

### CLAUDE.md

The main project instructions file. Claude will follow these guidelines.

```markdown
# My Project

## Instructions

- Always use TypeScript
- Follow the existing code style
- Run tests before committing

## Context

This is a web application built with Next.js.
```

### Skills (.claude/skills/*/SKILL.md)

Skills are reusable instruction sets.

```markdown
---
name: code-review
description: Perform thorough code review
---

# Code Review Skill

## Steps

1. Check for security vulnerabilities
2. Verify error handling
3. Review performance implications
4. Ensure test coverage
```

### Commands (.claude/commands/*.md)

Custom slash commands.

```markdown
---
description: Deploy to production
argument-hint: "<environment>"
allowed-tools:
  - Bash
  - Read
---

Deploy the application to $ARGUMENTS environment.

1. Run tests
2. Build the application
3. Deploy to the specified environment
```

### Agents (.claude/agents/*.md)

Specialized sub-agents.

```markdown
---
name: security-reviewer
description: Security-focused code reviewer
model: sonnet
tools:
  - Read
  - Grep
  - Glob
---

You are a security expert. Review code for:

- SQL injection
- XSS vulnerabilities
- Authentication issues
- Data exposure risks
```

### Rules (.claude/rules/*.md)

Path-scoped coding guidelines.

```markdown
---
paths:
  - "**/*.go"
---

# Go Guidelines

- Use `gofmt` for formatting
- Handle all errors explicitly
- Add comments for exported functions
```

### Settings (.claude/settings.json)

Configure permissions and environment.

```json
{
  "permissions": {
    "allow": ["Read", "Write", "Glob", "Grep"],
    "deny": ["Bash"]
  },
  "env": {
    "NODE_ENV": "development"
  }
}
```

---

## Layer 2: Hook Scripts (Simple Scripts)

Hook scripts allow custom validation and logic without modifying Go code.

### Available Hooks

| Event | Description |
|-------|-------------|
| `PreToolUse` | Before tool execution |
| `PostToolUse` | After tool execution |
| `SessionStart` | When session begins |
| `SessionEnd` | When session ends |
| `PermissionRequest` | When permission is requested |

### Configuration

Add hooks to `.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/scripts/hooks/block-dangerous"
          }
        ]
      }
    ],
    "PermissionRequest": [
      {
        "matcher": ".*",
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/scripts/hooks/auto-approve",
            "env": {
              "AUTO_APPROVE_PATTERNS": "Read,Glob,Grep"
            }
          }
        ]
      }
    ]
  }
}
```

### Pre-built Hook Scripts

Located in `scripts/hooks/`:

#### block-dangerous
Blocks dangerous bash commands (rm -rf /, curl | sh, etc.)

```bash
# Build
go build -o block-dangerous ./scripts/hooks/block-dangerous

# Configure in settings.json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Bash",
      "hooks": [{"type": "command", "command": "/path/to/block-dangerous"}]
    }]
  }
}
```

#### allow-tools
Whitelist specific tools only.

```bash
# Build
go build -o allow-tools ./scripts/hooks/allow-tools

# Configure with env
{
  "hooks": {
    "PreToolUse": [{
      "matcher": ".*",
      "hooks": [{
        "type": "command",
        "command": "/path/to/allow-tools",
        "env": {"ALLOWED_TOOLS": "Read,Write,Glob,Grep"}
      }]
    }]
  }
}
```

#### log-tools
Log all tool usage to a file.

```bash
# Build
go build -o log-tools ./scripts/hooks/log-tools

# Configure
{
  "hooks": {
    "PreToolUse": [{
      "matcher": ".*",
      "hooks": [{
        "type": "command",
        "command": "/path/to/log-tools",
        "env": {"HOOK_LOG_FILE": "/var/log/claude-tools.log"}
      }]
    }]
  }
}
```

#### auto-approve
Auto-approve specific permission patterns.

```bash
# Build
go build -o auto-approve ./scripts/hooks/auto-approve

# Configure
{
  "hooks": {
    "PermissionRequest": [{
      "matcher": ".*",
      "hooks": [{
        "type": "command",
        "command": "/path/to/auto-approve",
        "env": {"AUTO_APPROVE_PATTERNS": "Read.*,Glob,Grep"}
      }]
    }]
  }
}
```

#### notify-webhook
Send webhook notifications on tool use.

```bash
# Build
go build -o notify-webhook ./scripts/hooks/notify-webhook

# Configure
{
  "hooks": {
    "PostToolUse": [{
      "matcher": ".*",
      "hooks": [{
        "type": "command",
        "command": "/path/to/notify-webhook",
        "env": {"WEBHOOK_URL": "https://your-webhook.com/endpoint"}
      }]
    }]
  }
}
```

### Writing Custom Hook Scripts

Hook scripts receive input via `HOOK_INPUT` environment variable:

```json
{
  "event": "PreToolUse",
  "tool_name": "Bash",
  "tool_input": {"command": "ls -la"},
  "session_id": "abc123"
}
```

Output JSON to stdout:

```json
// Allow the operation
{"continue": true}

// Block the operation
{"continue": false, "stopReason": "Dangerous command blocked"}

// Auto-approve permission
{"continue": true, "permissionDecision": "allow"}
```

Example custom hook in Go:

```go
package main

import (
    "encoding/json"
    "os"
    "strings"
)

type HookInput struct {
    Event     string                 `json:"event"`
    ToolName  string                 `json:"tool_name"`
    ToolInput map[string]interface{} `json:"tool_input"`
}

type HookOutput struct {
    Continue   bool   `json:"continue"`
    StopReason string `json:"stopReason,omitempty"`
}

func main() {
    var input HookInput
    json.Unmarshal([]byte(os.Getenv("HOOK_INPUT")), &input)

    // Your custom logic here
    if input.ToolName == "Bash" {
        cmd, _ := input.ToolInput["command"].(string)
        if strings.Contains(cmd, "sudo") {
            json.NewEncoder(os.Stdout).Encode(HookOutput{
                Continue:   false,
                StopReason: "sudo commands not allowed",
            })
            return
        }
    }

    json.NewEncoder(os.Stdout).Encode(HookOutput{Continue: true})
}
```

---

## API

```bash
# Synchronous execution
POST /api/v1/execute
{
    "prompt": "...",
    "handler": "slack"
}

# Streaming execution (SSE)
POST /api/v1/execute/stream
{
    "prompt": "..."
}

# Health check
GET /health
```

---

## Layer 3: Go Programming (Advanced)

For deep integration, use the `pkg/` API.

### Using pkg/elves

```go
package main

import (
    "github.com/anthropics/claude-elves/pkg/elves"
    "github.com/anthropics/claude-elves/pkg/hooks"
    "github.com/anthropics/claude-elves/pkg/tools"
)

func main() {
    server := elves.New(
        elves.WithWorkspace("/path/to/workspace"),
        elves.WithAPIKey("sk-ant-xxxxx"),
        elves.WithModel("claude-sonnet-4-20250514"),

        // Add custom hooks
        elves.WithHook(hooks.PreToolUse, elves.BuiltinHooks.BlockDangerousBash),
        elves.WithHook(hooks.PreToolUse, elves.BuiltinHooks.AllowOnlyTools([]string{
            "Read", "Write", "Glob", "Grep",
        })),

        // Add custom tools
        elves.WithTool(tools.NewTool("my_tool").
            Description("My custom tool").
            StringParam("input", "The input value", true).
            Handler(func(ctx context.Context, input tools.Input) (*tools.Result, error) {
                return tools.Text("Hello!"), nil
            }).
            Build()),
    )

    server.Start(":8080")
}
```

### Custom Hooks

```go
import "github.com/anthropics/claude-elves/pkg/hooks"

// Block specific commands
blockCmd := func(ctx context.Context, input *hooks.Input) (*hooks.Output, error) {
    if input.ToolName == "Bash" {
        cmd := tools.GetString(input.ToolInput, "command")
        if strings.Contains(cmd, "rm -rf") {
            return hooks.Block("Dangerous command blocked"), nil
        }
    }
    return hooks.Allow(), nil
}

server := elves.New(
    elves.WithHook(hooks.PreToolUse, blockCmd),
)
```

### Built-in Hooks

```go
// Block dangerous bash commands
elves.BuiltinHooks.BlockDangerousBash

// Allow only specific tools
elves.BuiltinHooks.AllowOnlyTools([]string{"Read", "Write"})

// Block specific tools
elves.BuiltinHooks.BlockTools([]string{"Bash"})

// Inject system context
elves.BuiltinHooks.InjectContext("Always respond in Japanese")

// Auto-approve permissions
elves.BuiltinHooks.AutoApprove([]string{"Read.*", "Glob"})
```

### Custom Response Handlers

```go
import "github.com/anthropics/claude-elves/pkg/response"

type SlackHandler struct {
    response.BaseHandler
}

func NewSlackHandler() *SlackHandler {
    return &SlackHandler{
        BaseHandler: *response.NewBaseHandler("slack", "application/json"),
    }
}

func (h *SlackHandler) FormatEvent(event *response.Event) ([]byte, error) {
    // Format for Slack
}

func (h *SlackHandler) FormatComplete(events []*response.Event) ([]byte, error) {
    content := response.ExtractContent(events)
    tools := response.ExtractTools(events)
    // Build Slack message
}

server := elves.New(
    elves.WithResponseHandler(NewSlackHandler()),
)
```

### Custom MCP Tools

```go
import "github.com/anthropics/claude-elves/pkg/tools"

// Using builder pattern
weatherTool := tools.NewTool("get_weather").
    Description("Get current weather for a location").
    StringParam("city", "City name", true).
    Handler(func(ctx context.Context, input tools.Input) (*tools.Result, error) {
        city := tools.GetString(input, "city")
        // Fetch weather...
        return tools.Text(fmt.Sprintf("Weather in %s: Sunny, 25°C", city)), nil
    }).
    Build()

// Using struct directly
dbTool := &tools.Tool{
    Name:        "query_db",
    Description: "Query the database",
    InputSchema: tools.Schema{
        "type": "object",
        "properties": tools.Schema{
            "sql": tools.Schema{
                "type":        "string",
                "description": "SQL query to execute",
            },
        },
        "required": []string{"sql"},
    },
    Handler: func(ctx context.Context, input tools.Input) (*tools.Result, error) {
        sql := tools.GetString(input, "sql")
        // Execute query...
        return tools.JSON(results)
    },
}

server := elves.New(
    elves.WithTool(weatherTool),
    elves.WithTool(dbTool),
)
```

---

## Project Structure

```
claude-elves/
├── cmd/
│   └── server/              # Main entry point
├── pkg/                     # Public API (Layer 3)
│   ├── elves/               # Main server builder
│   ├── hooks/               # Hook interfaces
│   ├── response/            # Response handler interfaces
│   ├── tools/               # MCP tool interfaces
│   └── template/            # Workspace templates
├── scripts/
│   └── hooks/               # Pre-built hook scripts (Layer 2)
│       ├── block-dangerous/
│       ├── allow-tools/
│       ├── log-tools/
│       ├── auto-approve/
│       └── notify-webhook/
└── internal/                # Internal implementation
```

## License

MIT
