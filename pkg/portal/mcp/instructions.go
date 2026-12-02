package mcp

const (
	docsURL  = "https://docs.authgear.com/llms.txt"
	specsURL = "https://github.com/authgear/authgear-server/tree/main/docs/specs"
)

// instructions is sent in the initialize result. See docs/specs/portal-mcp.md
// § Server instructions.
const instructions = `An Authgear project is configured by its authgear.yaml. To change it, call get_project_config, edit the YAML, then call update_project_config with the checksum you read. A rejected update says what to fix, including the JSON pointer of an invalid value.

To learn what a setting means:
- Authgear documentation. If you have the Authgear Docs MCP server (https://docs.authgear.com/~gitbook/mcp), use it. Otherwise, fetch ` + docsURL + ` for the page index, and append .md to a page URL to read it as Markdown. Do not fetch llms-full.txt; it is too large. The documentation mostly describes the portal's screens, so map what it says to authgear.yaml keys.
- Authgear specifications at ` + specsURL + `. They describe authgear.yaml keys precisely. Read a file as Markdown at https://raw.githubusercontent.com/authgear/authgear-server/main/docs/specs/<file>.md. They describe the latest development version, so a key may not exist on this server yet; update_project_config is what decides.

Secrets, such as an OAuth provider's client secret, cannot be set here. Ask the user to set them in the portal first. The project's plan may not allow some settings; a rejected update says which.`
