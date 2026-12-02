package mcp

const (
	docsURL       = "https://docs.authgear.com/llms.txt"
	specsListURL  = "https://api.github.com/repos/authgear/authgear-server/contents/docs/specs"
	specsFileURL  = "https://raw.githubusercontent.com/authgear/authgear-server/main/docs/specs/<file>.md"
	lookUpSources = "the Authgear documentation (" + docsURL + "; append .md to a page URL to read it as Markdown) or specifications (file list: " + specsListURL + "; file: " + specsFileURL + ")"
)

// documentation is the get_project_config result's documentation field. It
// repeats the instructions where the agent reads the config, as not every
// client passes instructions to the model.
const documentation = "Before you explain, recommend or change a setting, look it up in " + lookUpSources + ". Do not rely on what you already know about Authgear."

// instructions is sent in the initialize result. See docs/specs/portal-mcp.md
// § Server instructions.
const instructions = `An Authgear project is configured by its authgear.yaml. To change it, call get_project_config, edit the YAML, then call update_project_config with the checksum you read. A rejected update says what to fix, including the JSON pointer of an invalid value.

Before you explain, recommend or change any authgear.yaml setting, look it up in the Authgear documentation or specifications below, and name the page you relied on. Do not rely on what you already know about Authgear: settings change between versions, what you know may be out of date, and a setting's name often does not tell what it does. If you cannot read them, say that your explanation is unverified.

- Authgear documentation. If you have the Authgear Docs MCP server (https://docs.authgear.com/~gitbook/mcp), use it. Otherwise, fetch ` + docsURL + ` for the page index, and append .md to a page URL to read it as Markdown. Do not fetch llms-full.txt; it is too large. The documentation mostly describes the portal's screens, so map what it says to authgear.yaml keys.
- Authgear specifications. They describe authgear.yaml keys precisely. List the files at ` + specsListURL + `, and read one as Markdown at ` + specsFileURL + `. They describe the latest development version, so a key may not exist on this server yet; update_project_config is what decides.

Secrets, such as an OAuth provider's client secret, cannot be set here. Ask the user to set them in the portal first. The project's plan may not allow some settings; a rejected update says which.`
