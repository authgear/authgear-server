package mcp

const (
	ScopeProjectsRead  = "projects:read"
	ScopeProjectsWrite = "projects:write"
)

var AllScopes = []string{ScopeProjectsRead, ScopeProjectsWrite}

// ScopeDescriptions are shown on the consent screen.
var ScopeDescriptions = map[string]string{
	ScopeProjectsRead:  "View your Authgear projects and their configuration",
	ScopeProjectsWrite: "Change the configuration of your Authgear projects",
}
