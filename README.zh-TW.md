# Claude Elves

Headless Claude Code webhook 服務，支援完整自訂。

## 快速開始

```bash
# 使用 Docker（開箱即用）
docker run -d \
  -p 8080:8080 \
  -e ANTHROPIC_API_KEY=sk-ant-xxxxx \
  -v /path/to/workspace:/workspace \
  ghcr.io/anthropics/claude-elves
```

服務會自動在 `/workspace` 建立預設的工作區結構：

```
workspace/
├── CLAUDE.md                    # 專案說明
└── .claude/
    ├── settings.json            # 設定與 hooks
    ├── skills/example/SKILL.md  # 範例技能
    ├── commands/example.md      # 範例指令
    ├── agents/example.md        # 範例代理
    └── rules/example.md         # 範例規則
```

## 安裝

### Docker（推薦）

```bash
# API Key 模式
docker run -d \
  -p 8080:8080 \
  -e AUTH_MODE=api_key \
  -e ANTHROPIC_API_KEY=sk-ant-xxxxx \
  -v /path/to/workspace:/workspace \
  ghcr.io/anthropics/claude-elves

# OAuth 模式
docker run -d \
  -p 8080:8080 \
  -v /path/to/workspace:/workspace \
  -v claude-config:/home/claude/.claude \
  ghcr.io/anthropics/claude-elves

# 設定 OAuth
docker exec -it <container> claude setup-token
```

### 本地編譯

```bash
go build -o claude-elves ./cmd/server
./claude-elves
```

## 環境變數

| 變數 | 說明 | 預設 |
|------|------|------|
| `AUTH_MODE` | `oauth` 或 `api_key` | `oauth` |
| `ANTHROPIC_API_KEY` | API Key (api_key 模式) | - |
| `CLAUDE_WORKSPACE` | 工作目錄 | `/workspace` |
| `CLAUDE_MODEL` | 使用的模型 | - |
| `PORT` | 伺服器埠號 | `8080` |

---

## 自訂方式

Claude Elves 提供三層自訂方式：

| 層級 | 方式 | 複雜度 | 適用場景 |
|------|------|--------|----------|
| **1** | 設定檔 | 零程式碼 | 大多數使用者 |
| **2** | Hook 腳本 | 簡單腳本 | 自訂驗證邏輯 |
| **3** | Go 程式化 | 進階 | 深度整合 |

---

## 第一層：設定檔（零程式碼）

### CLAUDE.md

主要的專案說明檔案。Claude 會遵循這些指引。

```markdown
# 我的專案

## 指引

- 永遠使用 TypeScript
- 遵循現有的程式碼風格
- 提交前執行測試

## 上下文

這是一個使用 Next.js 建立的網頁應用程式。
```

### 技能 (.claude/skills/*/SKILL.md)

技能是可重複使用的指令集。

```markdown
---
name: code-review
description: 執行完整的程式碼審查
---

# 程式碼審查技能

## 步驟

1. 檢查安全漏洞
2. 驗證錯誤處理
3. 審查效能影響
4. 確保測試覆蓋率
```

### 指令 (.claude/commands/*.md)

自訂斜線指令。

```markdown
---
description: 部署到正式環境
argument-hint: "<environment>"
allowed-tools:
  - Bash
  - Read
---

將應用程式部署到 $ARGUMENTS 環境。

1. 執行測試
2. 建置應用程式
3. 部署到指定環境
```

### 代理 (.claude/agents/*.md)

專業化的子代理。

```markdown
---
name: security-reviewer
description: 專注於安全的程式碼審查者
model: sonnet
tools:
  - Read
  - Grep
  - Glob
---

你是一位安全專家。審查程式碼以發現：

- SQL 注入
- XSS 漏洞
- 認證問題
- 資料洩露風險
```

### 規則 (.claude/rules/*.md)

路徑範圍的編碼指引。

```markdown
---
paths:
  - "**/*.go"
---

# Go 指引

- 使用 `gofmt` 格式化
- 明確處理所有錯誤
- 為匯出的函式添加註解
```

### 設定 (.claude/settings.json)

設定權限與環境變數。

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

## 第二層：Hook 腳本（簡單腳本）

Hook 腳本讓你可以在不修改 Go 程式碼的情況下添加自訂驗證邏輯。

### 可用的 Hooks

| 事件 | 說明 |
|------|------|
| `PreToolUse` | 工具執行前 |
| `PostToolUse` | 工具執行後 |
| `SessionStart` | 會話開始時 |
| `SessionEnd` | 會話結束時 |
| `PermissionRequest` | 請求權限時 |

### 設定方式

在 `.claude/settings.json` 中添加 hooks：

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

### 預先建置的 Hook 腳本

位於 `scripts/hooks/`：

#### block-dangerous
阻擋危險的 bash 指令（rm -rf /、curl | sh 等）

```bash
# 編譯
go build -o block-dangerous ./scripts/hooks/block-dangerous

# 在 settings.json 中設定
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
只允許特定工具。

```bash
# 編譯
go build -o allow-tools ./scripts/hooks/allow-tools

# 透過 env 設定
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
記錄所有工具使用到檔案。

```bash
# 編譯
go build -o log-tools ./scripts/hooks/log-tools

# 設定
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
自動批准特定權限模式。

```bash
# 編譯
go build -o auto-approve ./scripts/hooks/auto-approve

# 設定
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
在工具使用時發送 webhook 通知。

```bash
# 編譯
go build -o notify-webhook ./scripts/hooks/notify-webhook

# 設定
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

### 撰寫自訂 Hook 腳本

Hook 腳本透過 `HOOK_INPUT` 環境變數接收輸入：

```json
{
  "event": "PreToolUse",
  "tool_name": "Bash",
  "tool_input": {"command": "ls -la"},
  "session_id": "abc123"
}
```

輸出 JSON 到 stdout：

```json
// 允許操作
{"continue": true}

// 阻擋操作
{"continue": false, "stopReason": "危險指令已阻擋"}

// 自動批准權限
{"continue": true, "permissionDecision": "allow"}
```

自訂 hook 範例（Go）：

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

    // 你的自訂邏輯
    if input.ToolName == "Bash" {
        cmd, _ := input.ToolInput["command"].(string)
        if strings.Contains(cmd, "sudo") {
            json.NewEncoder(os.Stdout).Encode(HookOutput{
                Continue:   false,
                StopReason: "不允許 sudo 指令",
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
# 同步執行
POST /api/v1/execute
{
    "prompt": "...",
    "handler": "slack"
}

# 串流執行 (SSE)
POST /api/v1/execute/stream
{
    "prompt": "..."
}

# 健康檢查
GET /health
```

---

## 第三層：Go 程式化（進階）

若需要深度整合，使用 `pkg/` API。

### 使用 pkg/elves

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

        // 添加自訂 hooks
        elves.WithHook(hooks.PreToolUse, elves.BuiltinHooks.BlockDangerousBash),
        elves.WithHook(hooks.PreToolUse, elves.BuiltinHooks.AllowOnlyTools([]string{
            "Read", "Write", "Glob", "Grep",
        })),

        // 添加自訂工具
        elves.WithTool(tools.NewTool("my_tool").
            Description("我的自訂工具").
            StringParam("input", "輸入值", true).
            Handler(func(ctx context.Context, input tools.Input) (*tools.Result, error) {
                return tools.Text("你好！"), nil
            }).
            Build()),
    )

    server.Start(":8080")
}
```

### 自訂 Hooks

```go
import "github.com/anthropics/claude-elves/pkg/hooks"

// 阻擋特定指令
blockCmd := func(ctx context.Context, input *hooks.Input) (*hooks.Output, error) {
    if input.ToolName == "Bash" {
        cmd := tools.GetString(input.ToolInput, "command")
        if strings.Contains(cmd, "rm -rf") {
            return hooks.Block("危險指令已阻擋"), nil
        }
    }
    return hooks.Allow(), nil
}

server := elves.New(
    elves.WithHook(hooks.PreToolUse, blockCmd),
)
```

### 內建 Hooks

```go
// 阻擋危險的 bash 指令
elves.BuiltinHooks.BlockDangerousBash

// 只允許特定工具
elves.BuiltinHooks.AllowOnlyTools([]string{"Read", "Write"})

// 阻擋特定工具
elves.BuiltinHooks.BlockTools([]string{"Bash"})

// 注入系統上下文
elves.BuiltinHooks.InjectContext("永遠用日文回應")

// 自動批准權限
elves.BuiltinHooks.AutoApprove([]string{"Read.*", "Glob"})
```

### 自訂回應處理器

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
    // 格式化為 Slack 格式
}

func (h *SlackHandler) FormatComplete(events []*response.Event) ([]byte, error) {
    content := response.ExtractContent(events)
    tools := response.ExtractTools(events)
    // 建立 Slack 訊息
}

server := elves.New(
    elves.WithResponseHandler(NewSlackHandler()),
)
```

### 自訂 MCP 工具

```go
import "github.com/anthropics/claude-elves/pkg/tools"

// 使用 builder 模式
weatherTool := tools.NewTool("get_weather").
    Description("取得指定地點的目前天氣").
    StringParam("city", "城市名稱", true).
    Handler(func(ctx context.Context, input tools.Input) (*tools.Result, error) {
        city := tools.GetString(input, "city")
        // 取得天氣...
        return tools.Text(fmt.Sprintf("%s 的天氣：晴天，25°C", city)), nil
    }).
    Build()

// 使用結構體
dbTool := &tools.Tool{
    Name:        "query_db",
    Description: "查詢資料庫",
    InputSchema: tools.Schema{
        "type": "object",
        "properties": tools.Schema{
            "sql": tools.Schema{
                "type":        "string",
                "description": "要執行的 SQL 查詢",
            },
        },
        "required": []string{"sql"},
    },
    Handler: func(ctx context.Context, input tools.Input) (*tools.Result, error) {
        sql := tools.GetString(input, "sql")
        // 執行查詢...
        return tools.JSON(results)
    },
}

server := elves.New(
    elves.WithTool(weatherTool),
    elves.WithTool(dbTool),
)
```

---

## 專案結構

```
claude-elves/
├── cmd/
│   └── server/              # 主要進入點
├── pkg/                     # 公開 API（第三層）
│   ├── elves/               # 主要伺服器建構器
│   ├── hooks/               # Hook 介面
│   ├── response/            # 回應處理器介面
│   ├── tools/               # MCP 工具介面
│   └── template/            # 工作區範本
├── scripts/
│   └── hooks/               # 預建 hook 腳本（第二層）
│       ├── block-dangerous/
│       ├── allow-tools/
│       ├── log-tools/
│       ├── auto-approve/
│       └── notify-webhook/
└── internal/                # 內部實作
```

## License

MIT
