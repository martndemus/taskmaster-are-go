Hooks reference
===============

> This page provides reference documentation for implementing hooks in Claude Code.

<Tip> For a quickstart guide with examples, see [Get started with Claude Code hooks](/en/hooks-guide). </Tip>

Hook lifecycle
--------------

Hooks fire at specific points during a Claude Code session.

| Hook                 | When it fires                   |
|:---------------------|:--------------------------------|
| `SessionStart`       | Session begins or resumes       |
| `UserPromptSubmit`   | User submits a prompt           |
| `PreToolUse`         | Before tool execution           |
| `PermissionRequest`  | When permission dialog appears  |
| `PostToolUse`        | After tool succeeds             |
| `PostToolUseFailure` | After tool fails                |
| `SubagentStart`      | When spawning a subagent        |
| `SubagentStop`       | When subagent finishes          |
| `Stop`               | Claude finishes responding      |
| `PreCompact`         | Before context compaction       |
| `SessionEnd`         | Session terminates              |
| `Notification`       | Claude Code sends notifications |

Configuration
-------------

Claude Code hooks are configured in your [settings files](/en/settings):

-	`~/.claude/settings.json` - User settings
-	`.claude/settings.json` - Project settings
-	`.claude/settings.local.json` - Local project settings (not committed)
-	Managed policy settings

<Note> Enterprise administrators can use `allowManagedHooksOnly` to block user, project, and plugin hooks. See [Hook configuration](/en/settings#hook-configuration). </Note>

### Structure

Hooks are organized by matchers, where each matcher can have multiple hooks:

```json
{
  "hooks": {
    "EventName": [
      {
        "matcher": "ToolPattern",
        "hooks": [
          {
            "type": "command",
            "command": "your-command-here"
          }
        ]
      }
    ]
  }
}
```

-	**matcher**: Pattern to match tool names, case-sensitive (only applicable for `PreToolUse`, `PermissionRequest`, and `PostToolUse`\)
	-	Simple strings match exactly: `Write` matches only the Write tool
	-	Supports regex: `Edit|Write` or `Notebook.*`
	-	Use `*` to match all tools. You can also use empty string (`""`) or leave `matcher` blank.
-	**hooks**: Array of hooks to execute when the pattern matches
	-	`type`: Hook execution type - `"command"` for bash commands or `"prompt"` for LLM-based evaluation
	-	`command`: (For `type: "command"`) The bash command to execute (can use `$CLAUDE_PROJECT_DIR` environment variable)
	-	`prompt`: (For `type: "prompt"`) The prompt to send to the LLM for evaluation
	-	`timeout`: (Optional) How long a hook should run, in seconds, before canceling that specific hook

For events like `UserPromptSubmit`, `Stop`, `SubagentStop`, and `Setup` that don't use matchers, you can omit the matcher field:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/prompt-validator.py"
          }
        ]
      }
    ]
  }
}
```

Hook Events
-----------

### PreToolUse

Runs after Claude creates tool parameters and before processing the tool call.

**Common matchers:**

-	`Task` - Subagent tasks (see [subagents documentation](/en/sub-agents)\)
-	`Bash` - Shell commands
-	`Glob` - File pattern matching
-	`Grep` - Content search
-	`Read` - File reading
-	`Edit` - File editing
-	`Write` - File writing
-	`WebFetch`, `WebSearch` - Web operations

### PostToolUse

Runs immediately after a tool completes successfully.

Recognizes the same matcher values as PreToolUse.

### SessionStart

Runs when Claude Code starts a new session or resumes an existing session. Useful for loading development context like existing issues or recent changes to your codebase, or setting up environment variables.

**Matchers:**

-	`startup` - Invoked from startup
-	`resume` - Invoked from `--resume`, `--continue`, or `/resume`
-	`clear` - Invoked from `/clear`
-	`compact` - Invoked from auto or manual compact.

### Stop

Runs when the main Claude Code agent has finished responding. Does not run if the stoppage occurred due to a user interrupt.

### SessionEnd

Runs when a Claude Code session ends. Useful for cleanup tasks, logging session statistics, or saving session state.

### Notification

Runs when Claude Code sends notifications. Supports matchers to filter by notification type.

**Common matchers:**

-	`permission_prompt` - Permission requests from Claude Code
-	`idle_prompt` - When Claude is waiting for user input (after 60+ seconds of idle time)
-	`auth_success` - Authentication success notifications
-	`elicitation_dialog` - When Claude Code needs input for MCP tool elicitation

Hook Input
----------

Hooks receive JSON data via stdin containing session information and event-specific data:

```typescript
{
  // Common fields
  session_id: string
  transcript_path: string  // Path to conversation JSON
  cwd: string              // The current working directory when the hook is invoked
  permission_mode: string  // Current permission mode: "default", "plan", "acceptEdits", "dontAsk", or "bypassPermissions"

  // Event-specific fields
  hook_event_name: string
  ...
}
```

Hook Output
-----------

There are two mutually exclusive ways for hooks to return output back to Claude Code. The output communicates whether to block and any feedback that should be shown to Claude and the user.

### Simple: Exit Code

Hooks communicate status through exit codes, stdout, and stderr:

-	**Exit code 0**: Success. `stdout` is shown to the user in verbose mode (ctrl+o), except for `UserPromptSubmit` and `SessionStart`, where stdout is added to the context. JSON output in `stdout` is parsed for structured control.
-	**Exit code 2**: Blocking error. Only `stderr` is used as the error message and fed back to Claude.
-	**Other exit codes**: Non-blocking error. `stderr` is shown to the user in verbose mode.

### Advanced: JSON Output

Hooks can return structured JSON in `stdout` for more sophisticated control.

<Warning> JSON output is only processed when the hook exits with code 0. If your hook exits with code 2 (blocking error), `stderr` text is used directly—any JSON in `stdout` is ignored. </Warning>

Hook Execution Details
----------------------

-	**Timeout**: 60-second execution limit by default, configurable per command.
-	**Parallelization**: All matching hooks run in parallel
-	**Deduplication**: Multiple identical hook commands are deduplicated automatically
-	**Environment**: Runs in current directory with Claude Code's environment
	-	The `CLAUDE_PROJECT_DIR` environment variable is available and contains the absolute path to the project root directory
	-	The `CLAUDE_CODE_REMOTE` environment variable indicates whether the hook is running in a remote (web) environment
-	**Input**: JSON via stdin
-	**Output**:
	-	PreToolUse/PermissionRequest/PostToolUse/Stop/SubagentStop: Progress shown in verbose mode (ctrl+o)
	-	Notification/SessionEnd: Logged to debug only (`--debug`\)
	-	UserPromptSubmit/SessionStart/Setup: stdout added as context for Claude

Debugging
---------

### Basic Troubleshooting

If your hooks aren't working:

1.	**Check configuration** - Run `/hooks` to see if your hook is registered
2.	**Verify syntax** - Ensure your JSON settings are valid
3.	**Test commands** - Run hook commands manually first
4.	**Check permissions** - Make sure scripts are executable
5.	**Review logs** - Use `claude --debug` to see hook execution details

Security Considerations
-----------------------

**USE AT YOUR OWN RISK**: Claude Code hooks execute arbitrary shell commands on your system automatically. By using hooks, you acknowledge that:

-	You are solely responsible for the commands you configure
-	Hooks can modify, delete, or access any files your user account can access
-	Malicious or poorly written hooks can cause data loss or system damage
-	Always review and understand any hook commands before adding them to your configuration

### Security Best Practices

1.	**Validate and sanitize inputs** - Never trust input data blindly
2.	**Always quote shell variables** - Use `"$VAR"` not `$VAR`
3.	**Block path traversal** - Check for `..` in file paths
4.	**Use absolute paths** - Specify full paths for scripts
5.	**Skip sensitive files** - Avoid `.env`, `.git/`, keys, etc.
