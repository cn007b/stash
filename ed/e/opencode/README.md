OpenCode
-

````sh
opencode --version
````

````json
// ~/.config/opencode/opencode.json
{
  "$schema": "https://opencode.ai/config.json",
  "enabled_providers": ["github-copilot","anthropic","google","openai","lmstudio"],
  "share": "disabled",
  "mcp": {
    "github": {
      "type": "remote",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "gitlab": {
      "type": "remote",
      "url": "https://gitlab.com/api/v4/mcp"
    },
    "atlassian": {
      "type": "remote",
      "url": "https://mcp.atlassian.com/v1/mcp"
    },
    "context7": {
      "type": "remote",
      "url": "https://mcp.context7.com/mcp"
    },
    "gcp-workspace": {
      "type": "remote",
      "url": "https://workspace-mcp.cloudflare.lightspeedhq.net/mcp",
      "enabled": true,
      "oauth": {}
    }
  }
}
````
