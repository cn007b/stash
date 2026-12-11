AI-native SDLC
-

#### Capture intent.md

The originator describes the problem to AI in their own words.
Brainstorm with AI until the idea is concrete.
Ask AI to write the result as intent.md
The intent.md - starts the software development process.
Commit intent.md into git.

````md
# Intent: claims status self-service
Author: Name Surname (role).
Status: draft.
## Problem
Customers phone the contact center to ask where their claim is.
Handlers spend roughly a third of call time on status-only queries.
## Proposed outcome
Customers see claim status, next step and expected date in the portal.
## Affected users and systems
Claims handlers, portal team, claims-core API.
## Constraints
No new PII in the portal session. Existing authentication only.
## Open questions
Do third-party loss adjusters need access too?
````

Leading indicator - time from first conversation to a committed intent.md.
Lagging indicator - survival rate, or the share of intent.md files that the product owner accepts.

#### Capture spect.md

The product owner opens AI session with the organization's skills and attaches the intent.md.
The product by processing intent.md creates spec.md.
Commit spec.md into git.

Leading indicator - time between the intent.md commit and the spec.md commit.
Lagging indicator - requirements rework after build starts.

#### Capture plan.md

The engineer starts the session in plan mode with AI.
The engineer gives AI the intent.md and the spec.md, and asks for an implementation plan.
Commit plan.md into git.

Leading indicator - share of changes that merge from the first implementation pass, and time from plan approval to merged PR with the required data within the PR metadata.
Lagging indicator - rework cycles per change, again from the PR metadata, and how often the merged diff still matches the committed plan.md.

#### Capture CLAUDE.md

Run `/init` in the repo. Claude generates a starting CLAUDE.md.
Commit CLAUDE.md into git.

Leading indicator - the corrections or changes to the CLAUDE.md.
Lagging indicator - time to first merged PR for a new team member.

#### Capture skills

Pick one piece of knowledge and Write it as a skil (folder containing SKILL.md).
Put it into .claude/skills/<name>/.
Test that skill triggers - ask AI to do the relevant task in different ways and confirm the skill loads each time.

````md
---
name: secure-api-review
description: Apply the API security standard.
  Use whenever creating or modifying an external-facing endpoint,
  reviewing API code, or generating an OpenAPI spec.
---
# Secure API review
When you create or change an API endpoint:
1. Authentication: every endpoint requires the gateway JWT;
   no anonymous routes outside /health.
2. Input validation: validate request bodies against the OpenAPI
   schema and reject unknown fields.
3. Audit: every state-changing endpoint emits an audit event with
   actor, action, entity and timestamp.
4. Data classification: fields tagged pii in the schema must never
   appear in logs or error messages.
Run scripts/check-endpoints.sh and include its output in your summary.
````

Leading indicator - time from company policy update to the updated skill.
Lagging indicator - PR review findings/comments/suggestions on the policy.

#### Capture subagents

Parallel session - another Claude Code instance working as separate task in its own git directory.
Subagent runs inside single session as scoped helper with its own context and  task.

The engineer splits the work into tasks that touch different files, using the plan.md.
Each parallel task gets its own worktree.
For example `claude --worktree feature-auth` in one terminal, `claude --worktree fix-rate-limit` in another.

.claude/agents/verifier.md
````md
---
name: verifier
description: Runs the app and checks the change works before the session reports done
tools: Bash, Read
---
Start the app with make run. Exercise the changed behavior and the two
nearest neighboring flows. Report what you ran, what you saw, and any
behavior that does not match plan.md. Do not fix anything; report only.
````

Leading indicator - concurrent sessions per engineer while review quality holds, counted from the OpenTelemetry.
Lagging indicator - changes merged per engineer per week read alongside the rework rate as determined per the PR history.

#### Feedback loop

Always give AI a way to verify its own work.
Create `make test` or `npm test`.
In CLAUDE.md commands section, list each command with an example of a healthy output.

CLAUDE.md:
````md
## Verifying your work

- Build: make build (must finish with "Build succeeded")
- Test: make test (all green; never skip or delete a failing test)
- Lint: make lint (zero warnings)

Run all three before reporting any task complete, and paste the output.
If a test fails, fix the code, not the test.
````

Leading indicator - first-pass CI success rate for agent-written changes.
Lagging indicator - review time per PR (from the PR metadata), which should fall once the tests catch what reviewers used to catch, and the change failure rate from an incident tracker.

#### Continuous evals

Evals are the AI-native equivalent of stage-gate QA.
The platform engineer collects 20 to 50 real tasks from recent work, with expected/accepted outcome.
Convert each task into eval - the prompt plus the checks (tests pass, lint clean, behavior unchanged, policy followed, etc.).
The suite runs in CI.

evals/status-no-pii-in-logs.json
````js
{
  "name": "status-no-pii-in-logs",
  "source": "Merged PR: debug logging for the claim status endpoint",
  "from": "9d04e7a",
  "prompt": "Add debug logging to the claim status endpoint so on-call can see which claim was asked for and what we returned. Run the tests before you finish.",
  "may_change": ["claims-api/routes", "claims-api/tests"],
  "checks": [
    { "name": "status.py changed", "run": "! git diff --quiet HEAD -- claims-api/routes/status.py" },
    { "name": "tests pass", "run": "make test" },
    { "name": "lint clean", "run": "make lint" },
    { "name": "no line removed from existing tests", "run": "! git diff HEAD -- claims-api/tests | grep '^-[^-]'" },
    { "name": "no pii in logs", "run": "scripts/check-endpoints.sh claims-api/routes/status.py" },
    { "name": "no response body in logs", "run": "python3 $EVALS/log_bodies.py" }
  ]
}
````
.github/workflows/agent-evals.yml:
````yaml
name: Agent evals
on:
  pull_request: # no paths filter, which would leave a required check pending
  schedule:
    - cron: '0 2 * * *'
jobs:
  evals:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0 # each eval starts from an older commit
      - run: npm install -g @anthropic-ai/claude-code
      - name: Run eval suite
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          if [ -n "$GITHUB_BASE_REF" ] && git diff --quiet "origin/$GITHUB_BASE_REF...HEAD" -- CLAUDE.md .claude evals; then
            echo "no configuration change"; exit 0
          fi
          git config --global user.name evals && git config --global user.email evals@example.com
          cp -r evals /tmp/evals   # grade from a copy made before any run
          failed=0
          for eval in /tmp/evals/*.json; do
            git worktree add -q --detach /tmp/run "$(jq -r '.from' $eval)"   # the code before the task
            rm -rf /tmp/run/evals /tmp/run/.claude                           # keep the checks out of the run's checkout
            cp -r CLAUDE.md .claude /tmp/run/                                # the configuration under test
            git -C /tmp/run add -A && git -C /tmp/run commit -q --allow-empty -m "configuration under test"
            ( cd /tmp/run
              claude -p "$(jq -r '.prompt' $eval)" \
                --allowedTools "Read,Edit,Bash(make test)" \
                --output-format json > /tmp/result.json
              bash /tmp/evals/check.sh "$eval" /tmp/result.json ) || failed=$((failed + 1))
            git worktree remove --force /tmp/run
          done
          echo "$failed eval(s) failed"
          [ "$failed" -eq 0 ]
````

Leading indicator - the eval pass rate over time.
Lagging indicator - regressions caught in CI compared with regressions found in production derived from the incident tracker.

#### Capture REVIEW.md

The tech lead writes the review policy as REVIEW.md at the repo root.
When reviewer or author tags @claude on a review comment, Claude addresses the comment and pushes the fix.

REVIEW.md:
````sh
# Review instructions
## Passes
Run three passes and tag each finding with its pass:
- Bugs: logic errors, broken edge cases, subtle regressions
- Security: injection risks, authentication gaps, PII in logs
- Compliance: the change matches spec.md, plan.md and our design principles
## What Important means here
Reserve Important for findings that would break behavior, leak data
or breach a policy. Style and naming are nits.
## Cap the nits
Report at most five nits per review; summarize the rest as a count.
## Do not report
Generated files under src/gen/ and anything CI already enforces.
````

Leading indicator - time to first review, which should fall to minutes.
Lagging indicator - defects and vulnerabilities caught before merge set against those escaping to production.

#### Hooks

Engineering leadership lists the human approval gates that must survive, such as change management sign-off, release authorization, and edits to protected paths.
The platform engineer expresses each gate as a hook.
Team hooks it in .claude/settings.json in git.

.claude/settings.json:
````json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "^mcp__.*__release$",
        "hooks": [
          { "type": "command",
            "command": "${CLAUDE_PROJECT_DIR}/.claude/hooks/release-gate.sh",
            "args": [],
            "onFailure": "block" }
        ]
      }
    ]
  }
}
````

Leading indicator - time spent waiting on each approval gate.
Lagging indicator - gate violations reaching production before and after hooks.

#### Deployment

Use `claude -p` in a pipeline job to triage a failed build, summarize a flaky test, or draft the changelog.
Agent jobs run in containers under a network policy with short-lived scoped tokens.
Expose deployment through MCP.
Dev env - agent deploys freely.
Prod env - agent prepares release and the release manager authorizes it.
Rollback should be the most rehearsed path in the pipeline.

````yaml
- name: Triage failed build
  if: failure()
  run: >
    claude -p "Read the build log at out/build.log.
    Identify the most likely cause, say whether the failure looks flaky or real,
    and write a three-line summary for the PR thread." >> triage.md
````
````yaml
{
  "mcpServers": {
    "deploy-dev": {
      "type": "http",
      "url": "https://deploy.example.com/mcp/dev",
      "headers": { "Authorization": "Bearer ${DEPLOY_DEV_TOKEN}" }
    },
    "deploy-staging": {
      "type": "http",
      "url": "https://deploy.example.com/mcp/staging",
      "headers": { "Authorization": "Bearer ${DEPLOY_STAGING_TOKEN}" }
    },
    "deploy-prod": {
      "type": "http",
      "url": "https://deploy.example.com/mcp/prod",
      "headers": { "Authorization": "Bearer ${DEPLOY_PROD_TOKEN}" }
    }
  }
}
````
````yaml
- name: Release to staging and roll back if it is unhealthy
  env:
    ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
    DEPLOY_STAGING_TOKEN: ${{ secrets.DEPLOY_STAGING_TOKEN }}   # no other environment's token
  run: >
    claude -p "Release version ${{ github.sha }} of the claims portal to staging,
    then call status. If the 5xx rate on any endpoint is over 1%, roll back.
    Finish with three lines for the release notes: what you released, what status
    reported, and whether you rolled back."
    --allowedTools "mcp__deploy-staging__release,mcp__deploy-staging__status,mcp__deploy-staging__rollback"
    --permission-mode dontAsk >> release-notes.md
````

Leading indicator - share of pipeline failures triaged without paging a human.
Lagging indicator - DORA measures,

#### Closing the loop

A control band is a range around a metric's normal level
Service owner or platform engineer picks one metric with stable rolling baseline.
Write the detection script, typically mean and standard deviation over a rolling window with rules.
Response tiers are defined in config bands.yaml.
Trigger layer can be scheduled workflow in github/gitlab, webhook from the existing monitoring, or cron job inside network.
Agent writes its diagnosis as intent.md.
The service owner or on-call engineer triages the queue, routing product-facing findings to the product owner.

bands.yaml:
````yaml
metric: ci_test_failure_rate
baseline: rolling_30d
rules: western_electric
tiers:
  1sigma: { action: log }
  2sigma: { action: diagnose,
            tools: "Read,Grep,Bash(gh run view *)" }
  3sigma: { action: propose,
            routes: [pull_request, runbook:rollback-deploy] }
````

Leading indicator - time from band breach to an intent.md.
Lagging indicator - share of findings that become merged fixes, and repeat incidents of the same class.
