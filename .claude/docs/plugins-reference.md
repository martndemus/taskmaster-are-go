Plugins reference
=================

> Complete technical reference for Claude Code plugin system, including schemas, CLI commands, and component specifications.

This reference provides complete technical specifications for the Claude Code plugin system, including component schemas, CLI commands, and development tools.

Plugin components reference
---------------------------

### Skills

Plugins add skills to Claude Code, creating `/name` shortcuts that you or Claude can invoke.

**Location**: `skills/` or `commands/` directory in plugin root

**File format**: Skills are directories with `SKILL.md`; commands are simple markdown files

### Agents

Plugins can provide specialized subagents for specific tasks.

**Location**: `agents/` directory in plugin root

**File format**: Markdown files describing agent capabilities

### Hooks

Plugins can provide event handlers that respond to Claude Code events automatically.

**Location**: `hooks/hooks.json` in plugin root, or inline in plugin.json

**Available events**:

-	`PreToolUse`: Before Claude uses any tool
-	`PostToolUse`: After Claude successfully uses any tool
-	`PostToolUseFailure`: After Claude tool execution fails
-	`PermissionRequest`: When a permission dialog is shown
-	`UserPromptSubmit`: When user submits a prompt
-	`Notification`: When Claude Code sends notifications
-	`Stop`: When Claude attempts to stop
-	`SubagentStart`: When a subagent is started
-	`SubagentStop`: When a subagent attempts to stop
-	`Setup`: When `--init`, `--init-only`, or `--maintenance` flags are used
-	`SessionStart`: At the beginning of sessions
-	`SessionEnd`: At the end of sessions
-	`PreCompact`: Before conversation history is compacted

### MCP servers

Plugins can bundle Model Context Protocol (MCP) servers.

**Location**: `.mcp.json` in plugin root, or inline in plugin.json

```json
{
  "mcpServers": {
    "plugin-database": {
      "command": "${CLAUDE_PLUGIN_ROOT}/servers/db-server",
      "args": ["--config", "${CLAUDE_PLUGIN_ROOT}/config.json"]
    }
  }
}
```

### LSP servers

Plugins can provide Language Server Protocol (LSP) servers for code intelligence.

**Location**: `.lsp.json` in plugin root, or inline in `plugin.json`

```json
{
  "go": {
    "command": "gopls",
    "args": ["serve"],
    "extensionToLanguage": {
      ".go": "go"
    }
  }
}
```

Plugin installation scopes
--------------------------

| Scope     | Settings file                 | Use case                                                 |
|:----------|:------------------------------|:---------------------------------------------------------|
| `user`    | `~/.claude/settings.json`     | Personal plugins available across all projects (default) |
| `project` | `.claude/settings.json`       | Team plugins shared via version control                  |
| `local`   | `.claude/settings.local.json` | Project-specific plugins, gitignored                     |
| `managed` | `managed-settings.json`       | Managed plugins (read-only, update only)                 |

Plugin manifest schema
----------------------

### Complete schema

```json
{
  "name": "plugin-name",
  "version": "1.2.0",
  "description": "Brief plugin description",
  "author": {
    "name": "Author Name",
    "email": "author@example.com"
  },
  "homepage": "https://docs.example.com/plugin",
  "repository": "https://github.com/author/plugin",
  "license": "MIT",
  "keywords": ["keyword1", "keyword2"],
  "commands": ["./custom/commands/special.md"],
  "agents": "./custom/agents/",
  "skills": "./custom/skills/",
  "hooks": "./config/hooks.json",
  "mcpServers": "./mcp-config.json",
  "lspServers": "./.lsp.json"
}
```

### Required fields

| Field  | Type   | Description                               | Example              |
|:-------|:-------|:------------------------------------------|:---------------------|
| `name` | string | Unique identifier (kebab-case, no spaces) | `"deployment-tools"` |

### Metadata fields

| Field         | Type   | Description                         |
|:--------------|:-------|:------------------------------------|
| `version`     | string | Semantic version                    |
| `description` | string | Brief explanation of plugin purpose |
| `author`      | object | Author information                  |
| `homepage`    | string | Documentation URL                   |
| `repository`  | string | Source code URL                     |
| `license`     | string | License identifier                  |
| `keywords`    | array  | Discovery tags                      |

### Environment variables

**`${CLAUDE_PLUGIN_ROOT}`**: Contains the absolute path to your plugin directory. Use this in hooks, MCP servers, and scripts.

Plugin directory structure
--------------------------

```
enterprise-plugin/
├── .claude-plugin/           # Metadata directory
│   └── plugin.json          # Required: plugin manifest
├── commands/                 # Default command location
├── agents/                   # Default agent location
├── skills/                   # Agent Skills
├── hooks/                    # Hook configurations
├── .mcp.json                # MCP server definitions
├── .lsp.json                # LSP server configurations
├── scripts/                 # Hook and utility scripts
├── LICENSE
└── CHANGELOG.md
```

CLI commands reference
----------------------

### plugin install

```bash
claude plugin install <plugin> [options]
```

**Options:**

| Option                | Description                                       | Default |
|:----------------------|:--------------------------------------------------|:--------|
| `-s, --scope <scope>` | Installation scope: `user`, `project`, or `local` | `user`  |

### plugin uninstall

```bash
claude plugin uninstall <plugin> [options]
```

### plugin enable

```bash
claude plugin enable <plugin> [options]
```

### plugin disable

```bash
claude plugin disable <plugin> [options]
```

### plugin update

```bash
claude plugin update <plugin> [options]
```

Debugging and development tools
-------------------------------

Use `claude --debug` to see plugin loading details:

```bash
claude --debug
```

### Common issues

| Issue                               | Cause                           | Solution                                             |
|:------------------------------------|:--------------------------------|:-----------------------------------------------------|
| Plugin not loading                  | Invalid `plugin.json`           | Validate JSON syntax with `claude plugin validate`   |
| Commands not appearing              | Wrong directory structure       | Ensure `commands/` at root, not in `.claude-plugin/` |
| Hooks not firing                    | Script not executable           | Run `chmod +x script.sh`                             |
| MCP server fails                    | Missing `${CLAUDE_PLUGIN_ROOT}` | Use variable for all plugin paths                    |
| Path errors                         | Absolute paths used             | All paths must be relative and start with `./`       |
| LSP `Executable not found in $PATH` | Language server not installed   | Install the binary                                   |

See also
--------

-	[Plugins](/en/plugins) - Tutorials and practical usage
-	[Plugin marketplaces](/en/plugin-marketplaces) - Creating and managing marketplaces
-	[Skills](/en/skills) - Skill development details
-	[Subagents](/en/sub-agents) - Agent configuration and capabilities
-	[Hooks](/en/hooks) - Event handling and automation
-	[MCP](/en/mcp) - External tool integration
-	[Settings](/en/settings) - Configuration options for plugins
