Claude
-

[docs](https://platform.claude.com/docs/en/intro)
[courses](https://academy.claude.com/courses)

````sh
~/.claude/agents/     # for all projects.
~/.claude/skills/
~/.claude.json
.claude/agents/       # for project.
.claude/skills/
.claude/skills/code-review/SKILL.md

.claude/settings.json # hooks, etc.

.mcp.json             # for project.
````

### Claude Code

Claude Code - agentic coding tool that understands codebase, edits files,
runs commands, and integrates with existing development tools.

````sh
/init        # init CLAUDE.md.
/context     # see what in context.
/compact     # compress conversation to free up context window space.
/clear       # clear whole context window.

/rewind      # opens checkpoint menu to roll back conversation history.
/goal        # goal sets a completion condition.
/loop        # repeats cycles of work, taking action, checking results, until stop condition is met.
/code-review

/plugin
/agents      # general-purpose - for exploration and action.
             # explorer - for fast search in code base.
             # plan - for plan mode and analysis.
/mcp
````

Hooks:
* PreToolUse — runs before a tool call.
* PostToolUse — runs after a tool call completes.
* UserPromptSubmit — runs when you submit a prompt, before AI processes it.
* Stop — runs when AI finishes responding.
* Notification — runs when AI sends a notification.

Permission modes:
* Manual - read only, no prompt, everything else ask.
* Accept edits - read, edit, and common file system bash commands without asking (for code).
* Plan  - researches and proposes changes without editing.
* Auto - accepts everything, with separate classifier model reviewing most actions.
* Don't ask - allows file reads inside your working directories and pre-approved tools.
* Bypass permissions - skips permission prompts (danger, run only inside isolated container).

### Claude Platform

Claude Platform - infrastructure for building with AI programmatically.
Instead of chatting with AI in a browser, send structured requests from your code and get structured responses back.

Layers of the platform:
* Primitives — messages API, tool use, files, web search, code execution, MCP servers, and skills.
* Infrastructure - managed agents, retries, queues, observability.
* Controls — tools for running those systems in production, like dashboards and evals.

### MCP

````sh
s=ed/e/claude/examples/mcpOne/mcp_server.py
mcp mcp dev $s
npx @modelcontextprotocol/inspector mcp run $s

c=ed/e/claude/examples/mcpOne/mcp_client.py
mcp uv run mcp_client.py
````
