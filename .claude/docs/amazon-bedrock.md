Claude Code on Amazon Bedrock
=============================

> Learn about configuring Claude Code through Amazon Bedrock, including setup, IAM configuration, and troubleshooting.

Prerequisites
-------------

Before configuring Claude Code with Bedrock, ensure you have:

-	An AWS account with Bedrock access enabled
-	Access to desired Claude models (for example, Claude Sonnet 4.5) in Bedrock
-	AWS CLI installed and configured (optional - only needed if you don't have another mechanism for getting credentials)
-	Appropriate IAM permissions

Setup
-----

### 1. Submit use case details

First-time users of Anthropic models are required to submit use case details before invoking a model. This is done once per account.

1.	Ensure you have the right IAM permissions (see more on that below)
2.	Navigate to the [Amazon Bedrock console](https://console.aws.amazon.com/bedrock/)
3.	Select **Chat/Text playground**
4.	Choose any Anthropic model and you will be prompted to fill out the use case form

### 2. Configure AWS credentials

Claude Code uses the default AWS SDK credential chain. Set up your credentials using one of these methods:

**Option A: AWS CLI configuration**

```bash
aws configure
```

**Option B: Environment variables (access key)**

```bash
export AWS_ACCESS_KEY_ID=your-access-key-id
export AWS_SECRET_ACCESS_KEY=your-secret-access-key
export AWS_SESSION_TOKEN=your-session-token
```

**Option C: Environment variables (SSO profile)**

```bash
aws sso login --profile=<your-profile-name>

export AWS_PROFILE=your-profile-name
```

**Option D: AWS Management Console credentials**

```bash
aws login
```

[Learn more](https://docs.aws.amazon.com/signin/latest/userguide/command-line-sign-in.html) about aws login.

**Option E: Bedrock API keys**

```bash
export AWS_BEARER_TOKEN_BEDROCK=your-bedrock-api-key
```

Bedrock API keys provide a simpler authentication method without needing full AWS credentials. [Learn more about Bedrock API keys](https://aws.amazon.com/blogs/machine-learning/accelerate-ai-development-with-amazon-bedrock-api-keys/).

### 3. Configure Claude Code

Set the following environment variables to enable Bedrock:

```bash
# Enable Bedrock integration
export CLAUDE_CODE_USE_BEDROCK=1
export AWS_REGION=us-east-1  # or your preferred region

# Optional: Override the region for the small/fast model (Haiku)
export ANTHROPIC_SMALL_FAST_MODEL_AWS_REGION=us-west-2
```

### 4. Model configuration

Claude Code uses these default models for Bedrock:

| Model type       | Default value                                    |
|:-----------------|:-------------------------------------------------|
| Primary model    | global.anthropic.claude-sonnet-4-5-20250929-v1:0 |
| Small/fast model | us.anthropic.claude-haiku-4-5-20251001-v1:0      |

IAM configuration
-----------------

Create an IAM policy with the required permissions for Claude Code:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowModelAndInferenceProfileAccess",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:ListInferenceProfiles"
      ],
      "Resource": [
        "arn:aws:bedrock:*:*:inference-profile/*",
        "arn:aws:bedrock:*:*:application-inference-profile/*",
        "arn:aws:bedrock:*:*:foundation-model/*"
      ]
    }
  ]
}
```

Additional resources
--------------------

-	[Bedrock documentation](https://docs.aws.amazon.com/bedrock/)
-	[Bedrock pricing](https://aws.amazon.com/bedrock/pricing/)
-	[Bedrock inference profiles](https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles-support.html)
