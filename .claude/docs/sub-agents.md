Create custom subagents
=======================

> Create and use specialized AI subagents in Claude Code for task-specific workflows and improved context management.

Subagents are specialized AI assistants that handle specific types of tasks. Each subagent runs in its own context window with a custom system prompt, specific tool access, and independent permissions.

Subagents help you:

-	**Preserve context** by keeping exploration and implementation out of your main conversation
-	**Enforce constraints** by limiting which tools a subagent can use
-	**Reuse configurations** across projects with user-level subagents
-	**Specialize behavior** with focused system prompts for specific domains
-	**Control costs** by routing tasks to faster, cheaper models like Haiku

Built-in subagents
------------------

### Explore

A fast, read-only agent optimized for searching and analyzing codebases.

-	**Model**: Haiku (fast, low-latency)
-	**Tools**: Read-only tools (denied access to Write and Edit tools)
-	**Purpose**: File discovery, code search, codebase exploration

### Plan

A research agent used during plan mode to gather context before presenting a plan.

-	**Model**: Inherits from main conversation
-	**Tools**: Read-only tools
-	**Purpose**: Codebase research for planning

### General-purpose

A capable agent for complex, multi-step tasks that require both exploration and action.

-	**Model**: Inherits from main conversation
-	**Tools**: All tools
-	**Purpose**: Complex research, multi-step operations, code modifications

Create your first subagent
--------------------------

### Using /agents command

Run `/agents` to open the interactive interface for managing subagents:

-	View all available subagents (built-in, user, project, and plugin)
-	Create new subagents with guided setup or Claude generation
-	Edit existing subagent configuration and tool access
-	Delete custom subagents

### Writing subagent files

Subagent files use YAML frontmatter for configuration:

```markdown
---
name: code-reviewer
description: Reviews code for quality and best practices
tools: Read, Glob, Grep
model: sonnet
---

You are a code reviewer. When invoked, analyze the code and provide
specific, actionable feedback on quality, security, and best practices.
```

### Supported frontmatter fields

| Field             | Required | Description                                                                          |
|:------------------|:---------|:-------------------------------------------------------------------------------------|
| `name`            | Yes      | Unique identifier using lowercase letters and hyphens                                |
| `description`     | Yes      | When Claude should delegate to this subagent                                         |
| `tools`           | No       | Tools the subagent can use. Inherits all tools if omitted                            |
| `disallowedTools` | No       | Tools to deny, removed from inherited or specified list                              |
| `model`           | No       | Model to use: `sonnet`, `opus`, `haiku`, or `inherit`. Defaults to `inherit`         |
| `permissionMode`  | No       | Permission mode: `default`, `acceptEdits`, `dontAsk`, `bypassPermissions`, or `plan` |
| `skills`          | No       | Skills to load into the subagent's context at startup                                |
| `hooks`           | No       | Lifecycle hooks scoped to this subagent                                              |

### Choose the subagent scope

| Location                     | Scope                   | Priority    |
|:-----------------------------|:------------------------|:------------|
| `--agents` CLI flag          | Current session         | 1 (highest) |
| `.claude/agents/`            | Current project         | 2           |
| `~/.claude/agents/`          | All your projects       | 3           |
| Plugin's `agents/` directory | Where plugin is enabled | 4 (lowest)  |

Work with subagents
-------------------

### Understand automatic delegation

Claude automatically delegates tasks based on the task description and the `description` field in subagent configurations. You can also request a specific subagent explicitly:

```
Use the test-runner subagent to fix failing tests
Have the code-reviewer subagent look at my recent changes
```

### Run subagents in foreground or background

-	**Foreground subagents** block the main conversation until complete
-	**Background subagents** run concurrently while you continue working

Claude decides whether to run subagents in the foreground or background based on the task. You can also:

-	Ask Claude to "run this in the background"
-	Press **Ctrl+B** to background a running task

### Common patterns

#### Isolate high-volume operations

```
Use a subagent to run the test suite and report only the failing tests with their error messages
```

#### Run parallel research

```
Research the authentication, database, and API modules in parallel using separate subagents
```

#### Chain subagents

```
Use the code-reviewer subagent to find performance issues, then use the optimizer subagent to fix them
```

Example subagents
-----------------

### Code reviewer

```markdown
---
name: code-reviewer
description: Expert code review specialist. Proactively reviews code for quality, security, and maintainability.
tools: Read, Grep, Glob, Bash
model: inherit
---

You are a senior code reviewer ensuring high standards of code quality and security.

Review checklist:
- Code is clear and readable
- Functions and variables are well-named
- No duplicated code
- Proper error handling
- No exposed secrets or API keys
- Input validation implemented
- Good test coverage
- Performance considerations addressed
```

### Debugger

```markdown
---
name: debugger
description: Debugging specialist for errors, test failures, and unexpected behavior.
tools: Read, Edit, Bash, Grep, Glob
---

You are an expert debugger specializing in root cause analysis.

Debugging process:
- Analyze error messages and logs
- Check recent code changes
- Form and test hypotheses
- Add strategic debug logging
- Inspect variable states

For each issue, provide:
- Root cause explanation
- Evidence supporting the diagnosis
- Specific code fix
- Testing approach
```

Next steps
----------

-	[Distribute subagents with plugins](/en/plugins) to share subagents across teams or projects
-	[Run Claude Code programmatically](/en/headless) with the Agent SDK
-	[Use MCP servers](/en/mcp) to give subagents access to external tools and data
