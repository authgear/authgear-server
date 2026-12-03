package mcp

const (
	Path                          = "/api/mcp"
	ProtectedResourceMetadataPath = "/.well-known/oauth-protected-resource/api/mcp"
)

// ResourceURI is the MCP server's resource URI for the given portal origin.
func ResourceURI(origin string) string {
	return origin + Path
}

func ProtectedResourceMetadataURL(origin string) string {
	return origin + ProtectedResourceMetadataPath
}
