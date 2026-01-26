Claude Code GitLab CI/CD
========================

> Learn about integrating Claude Code into your development workflow with GitLab CI/CD

<Info> Claude Code for GitLab CI/CD is currently in beta. Features and functionality may evolve as we refine the experience.

This integration is maintained by GitLab. For support, see the following [GitLab issue](https://gitlab.com/gitlab-org/gitlab/-/issues/573776). </Info>

<Note> This integration is built on top of the [Claude Code CLI and SDK](https://docs.claude.com/en/docs/agent-sdk), enabling programmatic use of Claude in your CI/CD jobs and custom automation workflows. </Note>

Why use Claude Code with GitLab?
--------------------------------

-	**Instant MR creation**: Describe what you need, and Claude proposes a complete MR with changes and explanation
-	**Automated implementation**: Turn issues into working code with a single command or mention
-	**Project-aware**: Claude follows your `CLAUDE.md` guidelines and existing code patterns
-	**Simple setup**: Add one job to `.gitlab-ci.yml` and a masked CI/CD variable
-	**Enterprise-ready**: Choose Claude API, AWS Bedrock, or Google Vertex AI to meet data residency and procurement needs
-	**Secure by default**: Runs in your GitLab runners with your branch protection and approvals

How it works
------------

Claude Code uses GitLab CI/CD to run AI tasks in isolated jobs and commit results back via MRs:

1.	**Event-driven orchestration**: GitLab listens for your chosen triggers (for example, a comment that mentions `@claude` in an issue, MR, or review thread). The job collects context from the thread and repository, builds prompts from that input, and runs Claude Code.

2.	**Provider abstraction**: Use the provider that fits your environment:

	-	Claude API (SaaS)
	-	AWS Bedrock (IAM-based access, cross-region options)
	-	Google Vertex AI (GCP-native, Workload Identity Federation)

3.	**Sandboxed execution**: Each interaction runs in a container with strict network and filesystem rules. Claude Code enforces workspace-scoped permissions to constrain writes. Every change flows through an MR so reviewers see the diff and approvals still apply.

Pick regional endpoints to reduce latency and meet data-sovereignty requirements while using existing cloud agreements.

What can Claude do?
-------------------

Claude Code enables powerful CI/CD workflows that transform how you work with code:

-	Create and update MRs from issue descriptions or comments
-	Analyze performance regressions and propose optimizations
-	Implement features directly in a branch, then open an MR
-	Fix bugs and regressions identified by tests or comments
-	Respond to follow-up comments to iterate on requested changes

Setup
-----

### Quick setup

The fastest way to get started is to add a minimal job to your `.gitlab-ci.yml` and set your API key as a masked variable.

1.	**Add a masked CI/CD variable**

	-	Go to **Settings** → **CI/CD** → **Variables**
	-	Add `ANTHROPIC_API_KEY` (masked, protected as needed)

2.	**Add a Claude job to `.gitlab-ci.yml`**

	```yaml
	stages:
	- ai

	claude:
	stage: ai
	image: node:24-alpine3.21
	rules:
	- if: '$CI_PIPELINE_SOURCE == "web"'
	- if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
	variables:
	GIT_STRATEGY: fetch
	before_script:
	- apk update
	- apk add --no-cache git curl bash
	- curl -fsSL https://claude.ai/install.sh | bash
	script:
	- /bin/gitlab-mcp-server || true
	- >
	  claude
	  -p "${AI_FLOW_INPUT:-'Review this MR and implement the requested changes'}"
	  --permission-mode acceptEdits
	  --allowedTools "Bash Read Edit Write mcp__gitlab"
	  --debug
	```

After adding the job and your `ANTHROPIC_API_KEY` variable, test by running the job manually from **CI/CD** → **Pipelines**, or trigger it from an MR to let Claude propose updates in a branch and open an MR if needed.

Example use cases
-----------------

### Turn issues into MRs

In an issue comment:

```
@claude implement this feature based on the issue description
```

Claude analyzes the issue and codebase, writes changes in a branch, and opens an MR for review.

### Get implementation help

In an MR discussion:

```
@claude suggest a concrete approach to cache the results of this API call
```

Claude proposes changes, adds code with appropriate caching, and updates the MR.

### Fix bugs quickly

In an issue or MR comment:

```
@claude fix the TypeError in the user dashboard component
```

Claude locates the bug, implements a fix, and updates the branch or opens a new MR.

Using with AWS Bedrock & Google Vertex AI
-----------------------------------------

For enterprise environments, you can run Claude Code entirely on your cloud infrastructure with the same developer experience.

### AWS Bedrock

Configure AWS to allow GitLab CI jobs to assume an IAM role via OIDC (no static keys).

**Required setup:**

1.	Enable Amazon Bedrock and request access to your target Claude models
2.	Create an IAM OIDC provider for GitLab if not already present
3.	Create an IAM role trusted by the GitLab OIDC provider, restricted to your project and protected refs
4.	Attach least-privilege permissions for Bedrock invoke APIs

**Required values to store in CI/CD variables:**

-	`AWS_ROLE_TO_ASSUME`
-	`AWS_REGION`

### Google Vertex AI

Configure Google Cloud to allow GitLab CI jobs to impersonate a service account via Workload Identity Federation.

**Required setup:**

1.	Enable IAM Credentials API, STS API, and Vertex AI API
2.	Create a Workload Identity Pool and provider for GitLab OIDC
3.	Create a dedicated service account with Vertex AI roles
4.	Grant the WIF principal permission to impersonate the service account

**Required values to store in CI/CD variables:**

-	`GCP_WORKLOAD_IDENTITY_PROVIDER`
-	`GCP_SERVICE_ACCOUNT`
-	`CLOUD_ML_REGION` (for example, us-east5)

Best practices
--------------

### CLAUDE.md configuration

Create a `CLAUDE.md` file at the repository root to define coding standards, review criteria, and project-specific rules. Claude reads this file during runs and follows your conventions when proposing changes.

### Security considerations

**Never commit API keys or cloud credentials to your repository**. Always use GitLab CI/CD variables:

-	Add `ANTHROPIC_API_KEY` as a masked variable (and protect it if needed)
-	Use provider-specific OIDC where possible (no long-lived keys)
-	Limit job permissions and network egress
-	Review Claude's MRs like any other contributor

### Optimizing performance

-	Keep `CLAUDE.md` focused and concise
-	Provide clear issue/MR descriptions to reduce iterations
-	Configure sensible job timeouts to avoid runaway runs
-	Cache npm and package installs in runners where possible

Security and governance
-----------------------

-	Each job runs in an isolated container with restricted network access
-	Claude's changes flow through MRs so reviewers see every diff
-	Branch protection and approval rules apply to AI-generated code
-	Claude Code uses workspace-scoped permissions to constrain writes
-	Costs remain under your control because you bring your own provider credentials
