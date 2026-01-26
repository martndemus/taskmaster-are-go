Extend Claude with skills
=========================

> Create, manage, and share skills to extend Claude's capabilities in Claude Code. Includes custom slash commands.

Skills extend what Claude can do. Create a `SKILL.md` file with instructions, and Claude adds it to its toolkit. Claude uses skills when relevant, or you can invoke one directly with `/skill-name`.

Getting started
---------------

### Create your first skill

This example creates a skill that teaches Claude to explain code using visual diagrams and analogies.

**Step 1: Create the skill directory**

```bash
mkdir -p ~/.claude/skills/explain-code
```

**Step 2: Write SKILL.md**

Create `~/.claude/skills/explain-code/SKILL.md`:

```yaml
---
name: explain-code
description: Explains code with visual diagrams and analogies. Use when explaining how code works or when the user asks "how does this work?"
---

When explaining code, always include:

1. **Start with an analogy**: Compare the code to something from everyday life
2. **Draw a diagram**: Use ASCII art to show the flow, structure, or relationships
3. **Walk through the code**: Explain step-by-step what happens
4. **Highlight a gotcha**: What's a common mistake or misconception?

Keep explanations conversational. For complex concepts, use multiple analogies.
```

**Step 3: Test the skill**

Let Claude invoke it automatically:

```
How does this code work?
```

Or invoke it directly:

```
/explain-code src/auth/login.ts
```

### Where skills live

| Location   | Path                                     | Applies to                     |
|:-----------|:-----------------------------------------|:-------------------------------|
| Enterprise | See managed settings                     | All users in your organization |
| Personal   | `~/.claude/skills/<skill-name>/SKILL.md` | All your projects              |
| Project    | `.claude/skills/<skill-name>/SKILL.md`   | This project only              |
| Plugin     | `<plugin>/skills/<skill-name>/SKILL.md`  | Where plugin is enabled        |

Configure skills
----------------

### Frontmatter reference

| Field                      | Required    | Description                                                                              |
|:---------------------------|:------------|:-----------------------------------------------------------------------------------------|
| `name`                     | No          | Display name for the skill. If omitted, uses the directory name.                         |
| `description`              | Recommended | What the skill does and when to use it.                                                  |
| `argument-hint`            | No          | Hint shown during autocomplete. Example: `[issue-number]`.                               |
| `disable-model-invocation` | No          | Set to `true` to prevent Claude from automatically loading this skill. Default: `false`. |
| `user-invocable`           | No          | Set to `false` to hide from the `/` menu. Default: `true`.                               |
| `allowed-tools`            | No          | Tools Claude can use without asking permission when this skill is active.                |
| `model`                    | No          | Model to use when this skill is active.                                                  |
| `context`                  | No          | Set to `fork` to run in a forked subagent context.                                       |
| `agent`                    | No          | Which subagent type to use when `context: fork` is set.                                  |
| `hooks`                    | No          | Hooks scoped to this skill's lifecycle.                                                  |

### Control who invokes a skill

-	**`disable-model-invocation: true`**: Only you can invoke the skill. Use for workflows with side effects like `/commit`, `/deploy`.
-	**`user-invocable: false`**: Only Claude can invoke the skill. Use for background knowledge.

### Pass arguments to skills

Arguments are available via the `$ARGUMENTS` placeholder:

```yaml
---
name: fix-issue
description: Fix a GitHub issue
disable-model-invocation: true
---

Fix GitHub issue $ARGUMENTS following our coding standards.
```

When you run `/fix-issue 123`, Claude receives "Fix GitHub issue 123 following our coding standards..."

### Restrict tool access

Use the `allowed-tools` field to limit which tools Claude can use:

```yaml
---
name: safe-reader
description: Read files without making changes
allowed-tools: Read, Grep, Glob
---
```

Advanced patterns
-----------------

### Inject dynamic context

The `!`command\`` syntax runs shell commands before the skill content is sent to Claude:

```yaml
---
name: pr-summary
description: Summarize changes in a pull request
context: fork
agent: Explore
---

## Pull request context
- PR diff: !`gh pr diff`
- PR comments: !`gh pr view --comments`

## Your task
Summarize this pull request...
```

### Run skills in a subagent

Add `context: fork` to run a skill in isolation:

```yaml
---
name: deep-research
description: Research a topic thoroughly
context: fork
agent: Explore
---

Research $ARGUMENTS thoroughly:

1. Find relevant files using Glob and Grep
2. Read and analyze the code
3. Summarize findings with specific file references
```

Share skills
------------

Skills can be distributed at different scopes:

-	**Project skills**: Commit `.claude/skills/` to version control
-	**Plugins**: Create a `skills/` directory in your plugin
-	**Managed**: Deploy organization-wide through managed settings

Related resources
-----------------

-	[Subagents](/en/sub-agents) - delegate tasks to specialized agents
-	[Plugins](/en/plugins) - package and distribute skills with other extensions
-	[Hooks](/en/hooks) - automate workflows around tool events
-	[Memory](/en/memory) - manage CLAUDE.md files for persistent context
