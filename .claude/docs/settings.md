Claude Code Settings
====================

Claude Code offers comprehensive configuration through a scope-based system with hierarchical settings files. Here's the complete overview:

Configuration Scopes
--------------------

| Scope       | Location                             | Who it affects               | Shared with team?      |
|-------------|--------------------------------------|------------------------------|------------------------|
| **Managed** | System-level `managed-settings.json` | All users on machine         | Yes (deployed by IT)   |
| **User**    | `~/.claude/` directory               | You, across all projects     | No                     |
| **Project** | `.claude/` in repository             | All collaborators            | Yes (committed to git) |
| **Local**   | `.claude/*.local.*` files            | You, in this repository only | No (gitignored)        |

Scope Precedence (Highest to Lowest)
------------------------------------

1.	**Managed** (can't be overridden)
2.	**Command line arguments** (temporary overrides)
3.	**Local** (project-specific personal overrides)
4.	**Project** (team-shared settings)
5.	**User** (personal global settings)

Settings Files
--------------

### Main Configuration Files

```json
{
  "permissions": {
    "allow": ["Bash(npm run lint)", "Read(~/.zshrc)"],
    "deny": ["Bash(curl:*)", "Read(./.env)"]
  },
  "env": {
    "CLAUDE_CODE_ENABLE_TELEMETRY": "1"
  },
  "model": "claude-sonnet-4-5-20250929",
  "companyAnnouncements": ["Welcome to Acme Corp!"]
}
```

### File Locations

| Feature         | User                      | Project                            | Local                         |
|-----------------|---------------------------|------------------------------------|-------------------------------|
| **Settings**    | `~/.claude/settings.json` | `.claude/settings.json`            | `.claude/settings.local.json` |
| **Subagents**   | `~/.claude/agents/`       | `.claude/agents/`                  | —                             |
| **MCP servers** | `~/.claude.json`          | `.mcp.json`                        | `~/.claude.json`              |
| **Plugins**     | `~/.claude/settings.json` | `.claude/settings.json`            | `.claude/settings.local.json` |
| **CLAUDE.md**   | `~/.claude/CLAUDE.md`     | `CLAUDE.md` or `.claude/CLAUDE.md` | `CLAUDE.local.md`             |

Key Settings
------------

| Setting                 | Purpose                                | Example                                    |
|-------------------------|----------------------------------------|--------------------------------------------|
| `permissions`           | Allow/deny/ask for tool usage          | See permission rules below                 |
| `env`                   | Environment variables for all sessions | `{"FOO": "bar"}`                           |
| `model`                 | Override default model                 | `"claude-sonnet-4-5-20250929"`             |
| `sandbox`               | Advanced sandboxing configuration      | `{"enabled": true}`                        |
| `attribution`           | Git commit/PR attribution              | `{"commit": "Generated with Claude Code"}` |
| `hooks`                 | Custom commands before/after tools     | `{"PreToolUse": {...}}`                    |
| `language`              | Preferred response language            | `"japanese"`                               |
| `alwaysThinkingEnabled` | Enable extended thinking by default    | `true`                                     |

Permission Rules
----------------

### Format: `Tool` or `Tool(specifier)`

**Rule Evaluation Order:**

1.	**Deny** rules (highest priority)
2.	**Ask** rules
3.	**Allow** rules (lowest priority)

### Examples

```json
{
  "permissions": {
    "allow": [
      "Bash(npm run:*)",
      "Bash(git commit:*)",
      "Bash(* --version)"
    ],
    "deny": [
      "Bash(git push:*)",
      "Bash(rm -rf:*)",
      "Read(./.env)",
      "Read(./secrets/**)",
      "WebFetch"
    ],
    "ask": [
      "Bash(git push:*)"
    ]
  }
}
```

### Wildcard Patterns

| Wildcard | Behavior                        | Example                                      |
|----------|---------------------------------|----------------------------------------------|
| `:*`     | Prefix matching (word boundary) | `Bash(ls:*)` matches `ls -la` but not `lsof` |
| `*`      | Glob matching (anywhere)        | `Bash(ls*)` matches both `ls -la` and `lsof` |

Managed Settings (Organization Deployment)
------------------------------------------

Located at system paths (require admin privileges):

-	**macOS**: `/Library/Application Support/ClaudeCode/`
-	**Linux/WSL**: `/etc/claude-code/`
-	**Windows**: `C:\Program Files\ClaudeCode\`

### Managed-Only Settings

| Setting                        | Purpose                                      |
|--------------------------------|----------------------------------------------|
| `allowManagedHooksOnly`        | Prevent loading user/project/plugin hooks    |
| `allowedMcpServers`            | Allowlist of MCP servers users can configure |
| `deniedMcpServers`             | Denylist of blocked MCP servers              |
| `strictKnownMarketplaces`      | Allowlist of plugin marketplaces             |
| `disableBypassPermissionsMode` | Disable permission bypass option             |

Environment Variables
---------------------

Common variables:

-	`ANTHROPIC_API_KEY` - API authentication
-	`CLAUDE_CODE_ENABLE_TELEMETRY` - Enable OpenTelemetry
-	`CLAUDE_CODE_TMPDIR` - Override temp directory
-	`DISABLE_TELEMETRY` - Opt out of telemetry
-	`MAX_THINKING_TOKENS` - Extended thinking budget
-	`CLAUDE_CODE_USE_BEDROCK` - Use AWS Bedrock
-	`CLAUDE_CODE_USE_FOUNDRY` - Use Microsoft Foundry
-	`CLAUDE_CODE_USE_VERTEX` - Use Google Vertex AI

Tools Available to Claude
-------------------------

| Tool                   | Permission Required           |
|------------------------|-------------------------------|
| **Bash**               | Yes                           |
| **Read/Edit/Write**    | Yes (Read only for discovery) |
| **WebFetch/WebSearch** | Yes                           |
| **Task/Skill**         | Yes (Task) / Yes (Skill)      |
| **AskUserQuestion**    | No                            |
| **Glob/Grep**          | No                            |
| **LSP**                | No                            |

See Also
--------

-	[Identity and Access Management](/en/iam) - Permission system details
-	[Tool-specific permission rules](/en/iam#tool-specific-permission-rules) - Detailed patterns
-	[Managed settings](/en/iam#managed-settings) - Organization configuration
