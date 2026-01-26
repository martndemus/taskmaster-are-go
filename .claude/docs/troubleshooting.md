Troubleshooting
===============

> Discover solutions to common issues with Claude Code installation and usage.

Common installation issues
--------------------------

### Windows installation issues: errors in WSL

**OS/platform detection issues**: If you receive an error during installation, WSL may be using Windows `npm`. Try:

-	Run `npm config set os linux` before installation
-	Install with `npm install -g @anthropic-ai/claude-code --force --no-os-check` (Do NOT use `sudo`\)

**Node not found errors**: If you see `exec: node: not found` when running `claude`, your WSL environment may be using a Windows installation of Node.js. Install Node via your Linux distribution's package manager or via nvm.

### WSL2 sandbox setup

Sandboxing is supported on WSL2 but requires installing additional packages:

**Ubuntu/Debian:**

```bash
sudo apt-get install bubblewrap socat
```

**Fedora:**

```bash
sudo dnf install bubblewrap socat
```

WSL1 does not support sandboxing.

### Linux and Mac installation issues: permission or command not found errors

#### Recommended solution: Native Claude Code installation

```bash
curl -fsSL https://claude.ai/install.sh | bash
```

This installs Claude Code to `~/.local/bin/claude`.

### Windows: "Claude Code on Windows requires git-bash"

Claude Code on native Windows requires Git for Windows. If Git is installed but not detected:

```powershell
$env:CLAUDE_CODE_GIT_BASH_PATH="C:\Program Files\Git\bin\bash.exe"
```

Permissions and authentication
------------------------------

### Repeated permission prompts

If you find yourself repeatedly approving the same commands, you can allow specific tools to run without approval using the `/permissions` command.

### Authentication issues

If you're experiencing authentication problems:

1.	Run `/logout` to sign out completely
2.	Close Claude Code
3.	Restart with `claude` and complete the authentication process again

If the browser doesn't open automatically during login, press `c` to copy the OAuth URL to your clipboard.

If problems persist:

```bash
rm -rf ~/.config/claude-code/auth.json
claude
```

Configuration file locations
----------------------------

| File                          | Purpose                                             |
|:------------------------------|:----------------------------------------------------|
| `~/.claude/settings.json`     | User settings (permissions, hooks, model overrides) |
| `.claude/settings.json`       | Project settings (checked into source control)      |
| `.claude/settings.local.json` | Local project settings (not committed)              |
| `~/.claude.json`              | Global state (theme, OAuth, MCP servers)            |
| `.mcp.json`                   | Project MCP servers (checked into source control)   |
| `managed-settings.json`       | Managed settings                                    |

**Managed file locations:**

-	macOS: `/Library/Application Support/ClaudeCode/`
-	Linux/WSL: `/etc/claude-code/`
-	Windows: `C:\Program Files\ClaudeCode\`

### Resetting configuration

```bash
# Reset all user settings and state
rm ~/.claude.json
rm -rf ~/.claude/

# Reset project-specific settings
rm -rf .claude/
rm .mcp.json
```

Performance and stability
-------------------------

### High CPU or memory usage

1.	Use `/compact` regularly to reduce context size
2.	Close and restart Claude Code between major tasks
3.	Consider adding large build directories to your `.gitignore` file

### Command hangs or freezes

1.	Press Ctrl+C to attempt to cancel the current operation
2.	If unresponsive, close the terminal and restart

### Search and discovery issues

If Search tool, `@file` mentions, custom agents, and custom skills aren't working, install system `ripgrep`:

```bash
# macOS (Homebrew)
brew install ripgrep

# Ubuntu/Debian
sudo apt install ripgrep

# Windows (winget)
winget install BurntSushi.ripgrep.MSVC
```

Then set `USE_BUILTIN_RIPGREP=0` in your environment.

IDE integration issues
----------------------

### JetBrains IDE not detected on WSL2

If you're using Claude Code on WSL2 with JetBrains IDEs:

**Option 1: Configure Windows Firewall** (recommended)

1.	Find your WSL2 IP address: `wsl hostname -I`
2.	Create a firewall rule in PowerShell as Administrator

**Option 2: Switch to mirrored networking**

Add to `.wslconfig`:

```ini
[wsl2]
networkingMode=mirrored
```

Then restart WSL with `wsl --shutdown`.

### Escape key not working in JetBrains terminals

1.	Go to Settings -> Tools -> Terminal
2.	Either uncheck "Move focus to the editor with Escape", or click "Configure terminal keybindings" and delete the "Switch focus to Editor" shortcut

Markdown formatting issues
--------------------------

### Missing language tags in code blocks

**Solutions:**

1.	Ask Claude to add language tags
2.	Use post-processing hooks to detect and add missing language tags
3.	Manual verification after generating markdown files

Getting more help
-----------------

1.	Use the `/bug` command within Claude Code to report problems directly to Anthropic
2.	Check the [GitHub repository](https://github.com/anthropics/claude-code) for known issues
3.	Run `/doctor` to diagnose issues
4.	Ask Claude directly about its capabilities and features
