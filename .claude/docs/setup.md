Set up Claude Code
==================

> Install, authenticate, and start using Claude Code on your development machine.

System requirements
-------------------

-	**Operating Systems**: macOS 13.0+, Ubuntu 20.04+/Debian 10+, or Windows 10+ (with WSL 1, WSL 2, or Git for Windows)
-	**Hardware**: 4 GB+ RAM
-	**Network**: Internet connection required
-	**Shell**: Works best in Bash or Zsh
-	**Location**: [Anthropic supported countries](https://www.anthropic.com/supported-countries)

### Additional dependencies

-	**ripgrep**: Usually included with Claude Code. If search fails, see search troubleshooting.
-	**[Node.js 18+](https://nodejs.org/en/download)**: Only required for deprecated npm installation

Installation
------------

To install Claude Code, use one of the following methods:

### Native Install (Recommended)

**macOS, Linux, WSL:**

```bash
curl -fsSL https://claude.ai/install.sh | bash
```

**Windows PowerShell:**

```powershell
irm https://claude.ai/install.ps1 | iex
```

**Windows CMD:**

```batch
curl -fsSL https://claude.ai/install.cmd -o install.cmd && install.cmd && del install.cmd
```

### Homebrew

```sh
brew install --cask claude-code
```

### WinGet

```powershell
winget install Anthropic.ClaudeCode
```

After the installation process completes, navigate to your project and start Claude Code:

```bash
cd your-awesome-project
claude
```

### Authentication

#### For individuals

1.	**Claude Pro or Max plan** (recommended): Subscribe to Claude's [Pro or Max plan](https://claude.ai/pricing) for a unified subscription that includes both Claude Code and Claude on the web.
2.	**Claude Console**: Connect through the [Claude Console](https://console.anthropic.com) and complete the OAuth process.

#### For teams and organizations

1.	**Claude for Teams or Enterprise** (recommended): Subscribe to [Claude for Teams](https://claude.com/pricing#team-&-enterprise) or [Claude for Enterprise](https://anthropic.com/contact-sales) for centralized billing, team management, and access to both Claude Code and Claude on the web.
2.	**Claude Console with team billing**: Set up a shared [Claude Console](https://console.anthropic.com) organization with team billing.
3.	**Cloud providers**: Configure Claude Code to use [Amazon Bedrock, Google Vertex AI, or Microsoft Foundry](/en/third-party-integrations) for deployments with your existing cloud infrastructure.

### Install a specific version

The native installer accepts either a specific version number or a release channel (`latest` or `stable`).

To install the stable version:

**macOS, Linux, WSL:**

```bash
curl -fsSL https://claude.ai/install.sh | bash -s stable
```

To install a specific version number:

```bash
curl -fsSL https://claude.ai/install.sh | bash -s 1.0.58
```

NPM installation (deprecated)
-----------------------------

NPM installation is deprecated. Use the native installation method when possible. To migrate an existing npm installation to native, run `claude install`.

```sh
npm install -g @anthropic-ai/claude-code
```

Windows setup
-------------

**Option 1: Claude Code within WSL**

-	Both WSL 1 and WSL 2 are supported
-	WSL 2 supports sandboxing for enhanced security

**Option 2: Claude Code on native Windows with Git Bash**

-	Requires [Git for Windows](https://git-scm.com/downloads/win)

Update Claude Code
------------------

### Auto updates

Claude Code automatically keeps itself up to date to ensure you have the latest features and security fixes.

-	**Update checks**: Performed on startup and periodically while running
-	**Update process**: Downloads and installs automatically in the background
-	**Notifications**: You'll see a notification when updates are installed
-	**Applying updates**: Updates take effect the next time you start Claude Code

### Configure release channel

Configure which release channel Claude Code follows for both auto-updates and `claude update` with the `autoUpdatesChannel` setting:

-	`"latest"` (default): Receive new features as soon as they're released
-	`"stable"`: Use a version that is typically about one week old, skipping releases with major regressions

### Disable auto-updates

Set the `DISABLE_AUTOUPDATER` environment variable:

```bash
export DISABLE_AUTOUPDATER=1
```

### Update manually

```bash
claude update
```

Uninstall Claude Code
---------------------

### Native installation

Remove the Claude Code binary and version files:

**macOS, Linux, WSL:**

```bash
rm -f ~/.local/bin/claude
rm -rf ~/.local/share/claude
```

**Windows PowerShell:**

```powershell
Remove-Item -Path "$env:USERPROFILE\.local\bin\claude.exe" -Force
Remove-Item -Path "$env:USERPROFILE\.local\share\claude" -Recurse -Force
```

### Homebrew installation

```bash
brew uninstall --cask claude-code
```

### WinGet installation

```powershell
winget uninstall Anthropic.ClaudeCode
```

### NPM installation

```bash
npm uninstall -g @anthropic-ai/claude-code
```

### Clean up configuration files (optional)

To remove Claude Code settings and cached data:

**macOS, Linux, WSL:**

```bash
# Remove user settings and state
rm -rf ~/.claude
rm ~/.claude.json

# Remove project-specific settings (run from your project directory)
rm -rf .claude
rm -f .mcp.json
```
