Claude Code GitHub Actions
==========================

> Learn about integrating Claude Code into your development workflow with Claude Code GitHub Actions

Claude Code GitHub Actions brings AI-powered automation to your GitHub workflow. With a simple `@claude` mention in any PR or issue, Claude can analyze your code, create pull requests, implement features, and fix bugs - all while following your project's standards.

<Note> Claude Code GitHub Actions is built on top of the [Claude Code SDK](https://docs.claude.com/en/docs/agent-sdk), which enables programmatic integration of Claude Code into your applications. You can use the SDK to build custom automation workflows beyond GitHub Actions. </Note>

Why use Claude Code GitHub Actions?
-----------------------------------

-	**Instant PR creation**: Describe what you need, and Claude creates a complete PR with all necessary changes
-	**Automated code implementation**: Turn issues into working code with a single command
-	**Follows your standards**: Claude respects your `CLAUDE.md` guidelines and existing code patterns
-	**Simple setup**: Get started in minutes with our installer and API key
-	**Secure by default**: Your code stays on Github's runners

What can Claude do?
-------------------

Claude Code provides a powerful GitHub Action that transforms how you work with code:

### Claude Code Action

This GitHub Action allows you to run Claude Code within your GitHub Actions workflows. You can use this to build any custom workflow on top of Claude Code.

[View repository →](https://github.com/anthropics/claude-code-action)

Setup
-----

### Quick setup

The easiest way to set up this action is through Claude Code in the terminal. Just open claude and run `/install-github-app`.

This command will guide you through setting up the GitHub app and required secrets.

<Note>

-	You must be a repository admin to install the GitHub app and add secrets
-	The GitHub app will request read & write permissions for Contents, Issues, and Pull requests
-	This quickstart method is only available for direct Claude API users. If you're using AWS Bedrock or Google Vertex AI, please see the Using with AWS Bedrock & Google Vertex AI section.</Note>

### Manual setup

If the `/install-github-app` command fails or you prefer manual setup, please follow these manual setup instructions:

1.	**Install the Claude GitHub app** to your repository: https://github.com/apps/claude

The Claude GitHub app requires the following repository permissions:

-	**Contents**: Read & write (to modify repository files)
-	**Issues**: Read & write (to respond to issues)
-	**Pull requests**: Read & write (to create PRs and push changes)

1.	**Add ANTHROPIC_API_KEY** to your repository secrets
2.	**Copy the workflow file** from examples/claude.yml into your repository's `.github/workflows/`

Example use cases
-----------------

### Basic workflow

```yaml
name: Claude Code
on:
  issue_comment:
    types: [created]
  pull_request_review_comment:
    types: [created]
jobs:
  claude:
    runs-on: ubuntu-latest
    steps:
      - uses: anthropics/claude-code-action@v1
        with:
          anthropic_api_key: ${{ secrets.ANTHROPIC_API_KEY }}
          # Responds to @claude mentions in comments
```

### Using skills

```yaml
name: Code Review
on:
  pull_request:
    types: [opened, synchronize]
jobs:
  review:
    runs-on: ubuntu-latest
    steps:
      - uses: anthropics/claude-code-action@v1
        with:
          anthropic_api_key: ${{ secrets.ANTHROPIC_API_KEY }}
          prompt: "/review"
          claude_args: "--max-turns 5"
```

### Custom automation with prompts

```yaml
name: Daily Report
on:
  schedule:
    - cron: "0 9 * * *"
jobs:
  report:
    runs-on: ubuntu-latest
    steps:
      - uses: anthropics/claude-code-action@v1
        with:
          anthropic_api_key: ${{ secrets.ANTHROPIC_API_KEY }}
          prompt: "Generate a summary of yesterday's commits and open issues"
          claude_args: "--model claude-opus-4-5-20251101"
```

### Common use cases

In issue or PR comments:

```
@claude implement this feature based on the issue description
@claude how should I implement user authentication for this endpoint?
@claude fix the TypeError in the user dashboard component
```

Claude will automatically analyze the context and respond appropriately.

Best practices
--------------

### CLAUDE.md configuration

Create a `CLAUDE.md` file in your repository root to define code style guidelines, review criteria, project-specific rules, and preferred patterns. This file guides Claude's understanding of your project standards.

### Security considerations

**Never commit API keys directly to your repository.**

Always use GitHub Secrets for API keys:

-	Add your API key as a repository secret named `ANTHROPIC_API_KEY`
-	Reference it in workflows: `anthropic_api_key: ${{ secrets.ANTHROPIC_API_KEY }}`
-	Limit action permissions to only what's necessary
-	Review Claude's suggestions before merging

### Optimizing performance

Use issue templates to provide context, keep your `CLAUDE.md` concise and focused, and configure appropriate timeouts for your workflows.

Configuration examples
----------------------

The Claude Code Action v1 simplifies configuration with unified parameters:

```yaml
- uses: anthropics/claude-code-action@v1
  with:
    anthropic_api_key: ${{ secrets.ANTHROPIC_API_KEY }}
    prompt: "Your instructions here" # Optional
    claude_args: "--max-turns 5" # Optional CLI arguments
```

Key features:

-	**Unified prompt interface** - Use `prompt` for all instructions
-	**Commands** - Prebuilt prompts like `/review` or `/fix`
-	**CLI passthrough** - Any Claude Code CLI argument via `claude_args`
-	**Flexible triggers** - Works with any GitHub event

Visit the [examples directory](https://github.com/anthropics/claude-code-action/tree/main/examples) for complete workflow files.

Using with AWS Bedrock & Google Vertex AI
-----------------------------------------

For enterprise environments, you can use Claude Code GitHub Actions with your own cloud infrastructure. This approach gives you control over data residency and billing while maintaining the same functionality.

See the [Claude Code Action documentation](https://github.com/anthropics/claude-code-action/blob/main/docs) for detailed guides on authentication, security, and advanced configuration.

Advanced configuration
----------------------

### Action parameters

The Claude Code Action v1 uses a simplified configuration:

| Parameter           | Description                                             | Required |
|---------------------|---------------------------------------------------------|----------|
| `prompt`            | Instructions for Claude (text or skill like `/review`\) | No\*     |
| `claude_args`       | CLI arguments passed to Claude Code                     | No       |
| `anthropic_api_key` | Claude API key                                          | Yes\*\*  |
| `github_token`      | GitHub token for API access                             | No       |
| `trigger_phrase`    | Custom trigger phrase (default: "@claude")              | No       |
| `use_bedrock`       | Use AWS Bedrock instead of Claude API                   | No       |
| `use_vertex`        | Use Google Vertex AI instead of Claude API              | No       |

*Prompt is optional - when omitted for issue/PR comments, Claude responds to trigger phrase \**Required for direct Claude API, not for Bedrock/Vertex

#### Pass CLI arguments

The `claude_args` parameter accepts any Claude Code CLI arguments:

```yaml
claude_args: "--max-turns 5 --model claude-sonnet-4-5-20250929 --mcp-config /path/to/config.json"
```

Common arguments:

-	`--max-turns`: Maximum conversation turns (default: 10)
-	`--model`: Model to use (for example, `claude-sonnet-4-5-20250929`\)
-	`--mcp-config`: Path to MCP configuration
-	`--allowed-tools`: Comma-separated list of allowed tools
-	`--debug`: Enable debug output

### Customizing Claude's behavior

You can configure Claude's behavior in two ways:

1.	**CLAUDE.md**: Define coding standards, review criteria, and project-specific rules in a `CLAUDE.md` file at the root of your repository. Claude will follow these guidelines when creating PRs and responding to requests.
2.	**Custom prompts**: Use the `prompt` parameter in the workflow file to provide workflow-specific instructions. This allows you to customize Claude's behavior for different workflows or tasks.
