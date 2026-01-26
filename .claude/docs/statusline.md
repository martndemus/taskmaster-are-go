Status line configuration
=========================

> Create a custom status line for Claude Code to display contextual information

Make Claude Code your own with a custom status line that displays at the bottom of the Claude Code interface, similar to how terminal prompts (PS1) work in shells like Oh-my-zsh.

Create a custom status line
---------------------------

You can either:

-	Run `/statusline` to ask Claude Code to help you set up a custom status line
-	Directly add a `statusLine` command to your `.claude/settings.json`:

	```json
	{
	"statusLine": {
	"type": "command",
	"command": "~/.claude/statusline.sh",
	"padding": 0
	}
	}
	```

How it Works
------------

-	The status line is updated when the conversation messages update
-	Updates run at most every 300 ms
-	The first line of stdout from your command becomes the status line text
-	ANSI color codes are supported for styling your status line
-	Claude Code passes contextual information about the current session as JSON to your script via stdin

JSON Input Structure
--------------------

Your status line command receives structured data via stdin in JSON format:

```json
{
  "hook_event_name": "Status",
  "session_id": "abc123...",
  "cwd": "/current/working/directory",
  "model": {
    "id": "claude-opus-4-1",
    "display_name": "Opus"
  },
  "workspace": {
    "current_dir": "/current/working/directory",
    "project_dir": "/original/project/directory"
  },
  "version": "1.0.80",
  "cost": {
    "total_cost_usd": 0.01234,
    "total_duration_ms": 45000,
    "total_lines_added": 156,
    "total_lines_removed": 23
  },
  "context_window": {
    "total_input_tokens": 15234,
    "total_output_tokens": 4521,
    "context_window_size": 200000,
    "used_percentage": 42.5,
    "remaining_percentage": 57.5
  }
}
```

Example Scripts
---------------

### Simple Status Line

```bash
#!/bin/bash
input=$(cat)
MODEL_DISPLAY=$(echo "$input" | jq -r '.model.display_name')
CURRENT_DIR=$(echo "$input" | jq -r '.workspace.current_dir')
echo "[$MODEL_DISPLAY] ${CURRENT_DIR##*/}"
```

### Git-Aware Status Line

```bash
#!/bin/bash
input=$(cat)
MODEL_DISPLAY=$(echo "$input" | jq -r '.model.display_name')
CURRENT_DIR=$(echo "$input" | jq -r '.workspace.current_dir')

GIT_BRANCH=""
if git rev-parse --git-dir > /dev/null 2>&1; then
    BRANCH=$(git branch --show-current 2>/dev/null)
    if [ -n "$BRANCH" ]; then
        GIT_BRANCH=" | $BRANCH"
    fi
fi

echo "[$MODEL_DISPLAY] ${CURRENT_DIR##*/}$GIT_BRANCH"
```

### Context Window Usage

```bash
#!/bin/bash
input=$(cat)
MODEL=$(echo "$input" | jq -r '.model.display_name')
PERCENT_USED=$(echo "$input" | jq -r '.context_window.used_percentage // 0')
echo "[$MODEL] Context: ${PERCENT_USED}%"
```

Tips
----

-	Keep your status line concise - it should fit on one line
-	Use colors and emojis to make information scannable
-	Use `jq` for JSON parsing in Bash
-	Test your script by running it manually with mock JSON input
-	Consider caching expensive operations if needed

Troubleshooting
---------------

-	If your status line doesn't appear, check that your script is executable (`chmod +x`\)
-	Ensure your script outputs to stdout (not stderr)
