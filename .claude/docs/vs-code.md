Use Claude Code in VS Code
==========================

> Install and configure the Claude Code extension for VS Code. Get AI coding assistance with inline diffs, @-mentions, plan review, and keyboard shortcuts.

The VS Code extension provides a native graphical interface for Claude Code, integrated directly into your IDE. This is the recommended way to use Claude Code in VS Code.

With the extension, you can review and edit Claude's plans before accepting them, auto-accept edits as they're made, @-mention files with specific line ranges from your selection, access conversation history, and open multiple conversations in separate tabs or windows.

Prerequisites
-------------

-	VS Code 1.98.0 or higher
-	An Anthropic account (you'll sign in when you first open the extension)

Install the extension
---------------------

-	[Install for VS Code](vscode:extension/anthropic.claude-code)
-	[Install for Cursor](cursor:extension/anthropic.claude-code)

Or in VS Code, press `Cmd+Shift+X` (Mac) or `Ctrl+Shift+X` (Windows/Linux) to open the Extensions view, search for "Claude Code", and click **Install**.

Get started
-----------

### Step 1: Open the Claude Code panel

Click the Spark icon in the **Editor Toolbar** (top-right corner of the editor). Other ways:

-	**Command Palette**: `Cmd+Shift+P` (Mac) or `Ctrl+Shift+P` (Windows/Linux), type "Claude Code"
-	**Status Bar**: Click **Claude Code** in the bottom-right corner

### Step 2: Send a prompt

Ask Claude to help with your code or files. Claude automatically sees your selected text. Press `Option+K` (Mac) / `Alt+K` (Windows/Linux) to insert an @-mention reference.

### Step 3: Review changes

When Claude wants to edit a file, it shows a side-by-side comparison of the original and proposed changes, then asks for permission.

Use the prompt box
------------------

-	**Permission modes**: Click the mode indicator to switch between normal mode, Plan mode, and auto-accept mode
-	**Command menu**: Click `/` or type `/` to open the command menu
-	**Context indicator**: Shows how much of Claude's context window you're using
-	**Extended thinking**: Toggle via the command menu for complex problems
-	**Multi-line input**: Press `Shift+Enter` to add a new line

### Reference files and folders

Use @-mentions to give Claude context about specific files or folders:

```
> Explain the logic in @auth (fuzzy matches auth.js, AuthService.ts, etc.)
> What's in @src/components/ (include a trailing slash for folders)
```

### Resume past conversations

Click the dropdown at the top of the Claude Code panel to access your conversation history.

Customize your workflow
-----------------------

### Choose where Claude lives

Drag the Claude panel to reposition it:

-	**Secondary sidebar**: The right side of the window
-	**Primary sidebar**: The left sidebar
-	**Editor area**: Opens Claude as a tab alongside your files

### Run multiple conversations

Use **Open in New Tab** or **Open in New Window** from the Command Palette.

### Switch to terminal mode

Open VS Code settings, go to Extensions -> Claude Code, and check **Use Terminal**.

VS Code commands and shortcuts
------------------------------

| Command                    | Shortcut                                                 | Description                                      |
|----------------------------|----------------------------------------------------------|--------------------------------------------------|
| Focus Input                | `Cmd+Esc` (Mac) / `Ctrl+Esc` (Windows/Linux)             | Toggle focus between editor and Claude           |
| Open in New Tab            | `Cmd+Shift+Esc` (Mac) / `Ctrl+Shift+Esc` (Windows/Linux) | Open a new conversation as an editor tab         |
| New Conversation           | `Cmd+N` (Mac) / `Ctrl+N` (Windows/Linux)                 | Start a new conversation (requires Claude focus) |
| Insert @-Mention Reference | `Option+K` (Mac) / `Alt+K` (Windows/Linux)               | Insert reference to current file and selection   |

Configure settings
------------------

### Extension settings

| Setting                           | Default   | Description                                                  |
|-----------------------------------|-----------|--------------------------------------------------------------|
| `selectedModel`                   | `default` | Model for new conversations                                  |
| `useTerminal`                     | `false`   | Launch Claude in terminal mode instead of graphical panel    |
| `initialPermissionMode`           | `default` | Controls approval prompts                                    |
| `preferredLocation`               | `panel`   | Where Claude opens: `sidebar` or `panel`                     |
| `autosave`                        | `true`    | Auto-save files before Claude reads or writes them           |
| `respectGitIgnore`                | `true`    | Exclude .gitignore patterns from file searches               |
| `allowDangerouslySkipPermissions` | `false`   | Bypass all permission prompts. **Use with extreme caution.** |

VS Code extension vs. Claude Code CLI
-------------------------------------

| Feature             | CLI | VS Code Extension                        |
|---------------------|-----|------------------------------------------|
| Commands and skills | All | Subset (type `/` to see available)       |
| MCP server config   | Yes | No (configure via CLI, use in extension) |
| Checkpoints         | Yes | Coming soon                              |
| Tab completion      | Yes | No                                       |

### Run CLI in VS Code

Open the integrated terminal and run `claude`. The CLI automatically integrates with your IDE.

### Connect to external tools with MCP

Configure MCP servers via CLI, then use them in both extension and CLI:

```bash
claude mcp add --transport http github https://api.githubcopilot.com/mcp/
```

Work with git
-------------

Claude Code integrates with git:

```
> commit my changes with a descriptive message
> create a pr for this feature
> summarize the changes I've made
```

### Use git worktrees for parallel tasks

```bash
git worktree add ../project-feature-a -b feature-a
cd ../project-feature-a && claude
```

Use third-party providers
-------------------------

1.	Open the Disable Login Prompt setting and check the box
2.	Configure your provider (Amazon Bedrock, Google Vertex AI, or Microsoft Foundry)

Security and privacy
--------------------

Your code stays private. Claude Code processes your code to provide assistance but does not use it to train models.

Fix common issues
-----------------

### Extension won't install

-	Ensure you have VS Code 1.98.0 or later
-	Try installing directly from the VS Code Marketplace

### Spark icon not visible

1.	Open a file (the icon requires a file to be open)
2.	Check VS Code version (requires 1.98.0 or higher)
3.	Restart VS Code
4.	Disable conflicting extensions temporarily

### Claude Code never responds

1.	Check your internet connection
2.	Start a new conversation
3.	Try the CLI from the terminal

Uninstall the extension
-----------------------

1.	Open the Extensions view
2.	Search for "Claude Code"
3.	Click **Uninstall**

To remove extension data:

```bash
rm -rf ~/.vscode/globalStorage/anthropic.claude-code
```

Next steps
----------

-	[Explore common workflows](/en/common-workflows)
-	[Set up MCP servers](/en/mcp)
-	[Configure Claude Code settings](/en/settings)
