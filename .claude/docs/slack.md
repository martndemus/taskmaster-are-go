Claude Code in Slack
====================

> Delegate coding tasks directly from your Slack workspace

Claude Code in Slack brings the power of Claude Code directly into your Slack workspace. When you mention `@Claude` with a coding task, Claude automatically detects the intent and creates a Claude Code session on the web, allowing you to delegate development work without leaving your team conversations.

Use cases
---------

-	**Bug investigation and fixes**: Ask Claude to investigate and fix bugs as soon as they're reported in Slack channels.
-	**Quick code reviews and modifications**: Have Claude implement small features or refactor code based on team feedback.
-	**Collaborative debugging**: When team discussions provide crucial context, Claude can use that information to inform its debugging approach.
-	**Parallel task execution**: Kick off coding tasks in Slack while you continue other work, receiving notifications when complete.

Prerequisites
-------------

| Requirement            | Details                                                                        |
|:-----------------------|:-------------------------------------------------------------------------------|
| Claude Plan            | Pro, Max, Team, or Enterprise with Claude Code access (premium seats)          |
| Claude Code on the web | Access to Claude Code on the web must be enabled                               |
| GitHub Account         | Connected to Claude Code on the web with at least one repository authenticated |
| Slack Authentication   | Your Slack account linked to your Claude account via the Claude app            |

Setting up Claude Code in Slack
-------------------------------

### Step 1: Install the Claude App in Slack

A workspace administrator must install the Claude app from the Slack App Marketplace.

### Step 2: Connect your Claude account

1.	Open the Claude app in Slack by clicking on "Claude" in your Apps section
2.	Navigate to the App Home tab
3.	Click "Connect" to link your Slack account with your Claude account
4.	Complete the authentication flow in your browser

### Step 3: Configure Claude Code on the web

-	Visit claude.ai/code and sign in with the same account you connected to Slack
-	Connect your GitHub account if not already connected
-	Authenticate at least one repository that you want Claude to work with

### Step 4: Choose your routing mode

| Mode            | Behavior                                                        |
|:----------------|:----------------------------------------------------------------|
| **Code only**   | Claude routes all @mentions to Claude Code sessions             |
| **Code + Chat** | Claude intelligently routes between Claude Code and Claude Chat |

How it works
------------

### Automatic detection

When you mention @Claude in a Slack channel or thread, Claude automatically analyzes your message to determine if it's a coding task.

### Context gathering

**From threads**: When you @mention Claude in a thread, it gathers context from all messages in that thread.

**From channels**: When mentioned directly in a channel, Claude looks at recent channel messages for relevant context.

### Session flow

1.	**Initiation**: You @mention Claude with a coding request
2.	**Detection**: Claude analyzes your message and detects coding intent
3.	**Session creation**: A new Claude Code session is created on claude.ai/code
4.	**Progress updates**: Claude posts status updates to your Slack thread
5.	**Completion**: Claude @mentions you with a summary and action buttons
6.	**Review**: Click "View Session" or "Create PR"

Message actions
---------------

-	**View Session**: Opens the full Claude Code session in your browser
-	**Create PR**: Creates a pull request directly from the session's changes
-	**Retry as Code**: Retry the request as a Claude Code task
-	**Change Repo**: Select a different repository

Best practices
--------------

### Writing effective requests

-	**Be specific**: Include file names, function names, or error messages when relevant
-	**Provide context**: Mention the repository or project if it's not clear
-	**Define success**: Explain what "done" looks like
-	**Use threads**: Reply in threads when discussing bugs or features

### When to use Slack vs. web

**Use Slack when**: Context already exists in a Slack discussion, you want to kick off a task asynchronously, or you're collaborating with teammates who need visibility.

**Use the web directly when**: You need to upload files, want real-time interaction, or are working on longer, more complex tasks.

Current limitations
-------------------

-	**GitHub only**: Currently supports repositories on GitHub
-	**One PR at a time**: Each session can create one pull request
-	**Rate limits apply**: Sessions use your individual Claude plan's rate limits
-	**Web access required**: Users must have Claude Code on the web access
