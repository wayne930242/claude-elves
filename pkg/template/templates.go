// Package template provides embedded default templates for workspace initialization.
package template

// DefaultClaudeMD is the default CLAUDE.md content
const DefaultClaudeMD = `# Project

This is a Claude Elves workspace.

## Instructions

Add your project-specific instructions here. Claude will follow these guidelines when working in this workspace.

## Environment

- Workspace managed by Claude Elves
- Webhook-based execution
`

// DefaultSettings is the default settings.json content
const DefaultSettings = `{
  "permissions": {
    "allow": [],
    "deny": []
  },
  "env": {},
  "hooks": {}
}
`

// ExampleSkill is an example SKILL.md template
const ExampleSkill = `---
name: example-skill
description: An example skill template
---

# Example Skill

This skill demonstrates how to create custom skills.

## Usage

Describe how to use this skill.

## Steps

1. First step
2. Second step
3. Third step
`

// ExampleCommand is an example command template
const ExampleCommand = `---
description: An example command
argument-hint: "<arg>"
allowed-tools:
  - Read
  - Write
  - Bash
---

# Example Command

This command demonstrates how to create custom slash commands.

Execute the requested operation with the provided argument: $ARGUMENTS
`

// ExampleAgent is an example agent template
const ExampleAgent = `---
name: example-agent
description: An example sub-agent for specialized tasks
model: sonnet
tools:
  - Read
  - Grep
  - Glob
---

# Example Agent

You are a specialized agent for performing specific tasks.

## Capabilities

- Task 1
- Task 2

## Guidelines

Follow these guidelines when executing tasks.
`

// ExampleRule is an example rule template
const ExampleRule = `---
paths:
  - "**/*.go"
---

# Go Code Guidelines

When working with Go files:

- Follow Go conventions
- Use gofmt for formatting
- Handle errors explicitly
`

// MCPConfigTemplate is the default .mcp.json template
const MCPConfigTemplate = `{
  "mcpServers": {}
}
`
