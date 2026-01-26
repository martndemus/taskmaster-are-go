Sandboxing
==========

> Learn how Claude Code's sandboxed bash tool provides filesystem and network isolation for safer, more autonomous agent execution.

Overview
--------

Claude Code features native sandboxing to provide a more secure environment for agent execution while reducing the need for constant permission prompts. Instead of asking permission for each bash command, sandboxing creates defined boundaries upfront where Claude Code can work more freely with reduced risk.

The sandboxed bash tool uses OS-level primitives to enforce both filesystem and network isolation.

Why sandboxing matters
----------------------

Traditional permission-based security requires constant user approval for bash commands. While this provides control, it can lead to:

-	**Approval fatigue**: Repeatedly clicking "approve" can cause users to pay less attention to what they're approving
-	**Reduced productivity**: Constant interruptions slow down development workflows
-	**Limited autonomy**: Claude Code cannot work as efficiently when waiting for approvals

Sandboxing addresses these challenges by:

1.	**Defining clear boundaries**: Specify exactly which directories and network hosts Claude Code can access
2.	**Reducing permission prompts**: Safe commands within the sandbox don't require approval
3.	**Maintaining security**: Attempts to access resources outside the sandbox trigger immediate notifications
4.	**Enabling autonomy**: Claude Code can run more independently within defined limits

How it works
------------

### Filesystem isolation

The sandboxed bash tool restricts file system access to specific directories:

-	**Default writes behavior**: Read and write access to the current working directory and its subdirectories
-	**Default read behavior**: Read access to the entire computer, except certain denied directories
-	**Blocked access**: Cannot modify files outside the current working directory without explicit permission
-	**Configurable**: Define custom allowed and denied paths through settings

### Network isolation

Network access is controlled through a proxy server running outside the sandbox:

-	**Domain restrictions**: Only approved domains can be accessed
-	**User confirmation**: New domain requests trigger permission prompts
-	**Custom proxy support**: Advanced users can implement custom rules on outgoing traffic
-	**Comprehensive coverage**: Restrictions apply to all scripts, programs, and subprocesses spawned by commands

### OS-level enforcement

The sandboxed bash tool leverages operating system security primitives:

-	**macOS**: Uses Seatbelt for sandbox enforcement
-	**Linux**: Uses [bubblewrap](https://github.com/containers/bubblewrap) for isolation
-	**WSL2**: Uses bubblewrap, same as Linux

WSL1 is not supported because bubblewrap requires kernel features only available in WSL2.

Getting started
---------------

### Prerequisites

On **macOS**, sandboxing works out of the box using the built-in Seatbelt framework.

On **Linux and WSL2**, install the required packages first:

**Ubuntu/Debian:**

```bash
sudo apt-get install bubblewrap socat
```

**Fedora:**

```bash
sudo dnf install bubblewrap socat
```

### Enable sandboxing

You can enable sandboxing by running the `/sandbox` command:

```
> /sandbox
```

This opens a menu where you can choose between sandbox modes.

### Sandbox modes

Claude Code offers two sandbox modes:

**Auto-allow mode**: Bash commands will attempt to run inside the sandbox and are automatically allowed without requiring permission.

**Regular permissions mode**: All bash commands go through the standard permission flow, even when sandboxed.

In both modes, the sandbox enforces the same filesystem and network restrictions. The difference is only in whether sandboxed commands are auto-approved or require explicit permission.

### Configure sandboxing

Customize sandbox behavior through your `settings.json` file. See [Settings](/en/settings#sandbox-settings) for complete configuration reference.

Security benefits
-----------------

### Protection against prompt injection

Even if an attacker successfully manipulates Claude Code's behavior through prompt injection, the sandbox ensures your system remains secure:

**Filesystem protection:**

-	Cannot modify critical config files such as `~/.bashrc`
-	Cannot modify system-level files in `/bin/`
-	Cannot read files that are denied in your Claude permission settings

**Network protection:**

-	Cannot exfiltrate data to attacker-controlled servers
-	Cannot download malicious scripts from unauthorized domains
-	Cannot make unexpected API calls to unapproved services
-	Cannot contact any domains not explicitly allowed

### Reduced attack surface

Sandboxing limits the potential damage from:

-	**Malicious dependencies**: NPM packages or other dependencies with harmful code
-	**Compromised scripts**: Build scripts or tools with security vulnerabilities
-	**Social engineering**: Attacks that trick users into running dangerous commands
-	**Prompt injection**: Attacks that trick Claude into running dangerous commands

Advanced usage
--------------

### Custom proxy configuration

For organizations requiring advanced network security, you can implement a custom proxy to:

-	Decrypt and inspect HTTPS traffic
-	Apply custom filtering rules
-	Log all network requests
-	Integrate with existing security infrastructure

	```json
	{
	"sandbox": {
	"network": {
	  "httpProxyPort": 8080,
	  "socksProxyPort": 8081
	}
	}
	}
	```

Best practices
--------------

1.	**Start restrictive**: Begin with minimal permissions and expand as needed
2.	**Monitor logs**: Review sandbox violation attempts to understand Claude Code's needs
3.	**Use environment-specific configs**: Different sandbox rules for development vs. production contexts
4.	**Combine with permissions**: Use sandboxing alongside IAM policies for comprehensive security
5.	**Test configurations**: Verify your sandbox settings don't block legitimate workflows

Open source
-----------

The sandbox runtime is available as an open source npm package for use in your own agent projects. For example, to sandbox an MCP server you could run:

```bash
npx @anthropic-ai/sandbox-runtime <command-to-sandbox>
```

For implementation details and source code, visit the [GitHub repository](https://github.com/anthropic-experimental/sandbox-runtime).

Limitations
-----------

-	**Performance overhead**: Minimal, but some filesystem operations may be slightly slower
-	**Compatibility**: Some tools that require specific system access patterns may need configuration adjustments
-	**Platform support**: Supports macOS, Linux, and WSL2. WSL1 is not supported. Native Windows support is planned.

See also
--------

-	[Security](/en/security) - Comprehensive security features and best practices
-	[IAM](/en/iam) - Permission configuration and access control
-	[Settings](/en/settings) - Complete configuration reference
-	[CLI reference](/en/cli-reference) - Command-line options
