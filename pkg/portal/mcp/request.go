package mcp

import (
	"bytes"
	"encoding/json"
)

// ScopeForRequest returns the scope a JSON-RPC request body needs before it
// is handed to the SDK, so that a missing scope can fail with HTTP 403, which
// a tool handler cannot produce.
//
//   - tools/call: the called tool's scope, from toolDefs.
//   - Anything else, an unknown tool, or a body that is not JSON: "". The SDK
//     then answers it, and an unknown tool fails there.
//   - A JSON-RPC batch: isBatch is true, and the request must be rejected, as
//     the scope of each call in it is not checked here.
func ScopeForRequest(body []byte) (scope string, isBatch bool) {
	trimmed := bytes.TrimLeft(body, " \t\r\n")
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return "", true
	}

	var req struct {
		Method string `json:"method"`
		Params struct {
			Name string `json:"name"`
		} `json:"params"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", false
	}
	if req.Method != "tools/call" {
		return "", false
	}
	scope, _ = toolScope(req.Params.Name)
	return scope, false
}
