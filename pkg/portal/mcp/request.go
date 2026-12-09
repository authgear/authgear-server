package mcp

import (
	"bytes"
	"encoding/json"
)

// The go-sdk keeps its method names unexported.
const methodCallTool = "tools/call"

// ScopeForRequest returns the scope a JSON-RPC request body needs before it
// is handed to the SDK, so that a missing scope can fail with HTTP 403, which
// a tool handler cannot produce.
//
//   - tools/call of a known tool: the tool's scope, from toolDefs.
//   - Anything else, including a body it cannot read: "". The SDK answers it,
//     and each tool checks its own scope again.
//   - A JSON-RPC batch: isBatch is true, and the request must be rejected, as
//     the scope of each call in it is not checked here.
func ScopeForRequest(body []byte) (scope string, isBatch bool) {
	trimmed := bytes.TrimLeft(body, " \t\r\n")
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return "", true
	}

	// Maps, not structs: encoding/json matches struct fields case-insensitively,
	// while the SDK matches keys exactly, so "Name" must not count as "name".
	var req map[string]json.RawMessage
	if err := json.Unmarshal(body, &req); err != nil {
		return "", false
	}
	if stringField(req, "method") != methodCallTool {
		return "", false
	}
	var params map[string]json.RawMessage
	if err := json.Unmarshal(req["params"], &params); err != nil {
		return "", false
	}
	scope, _ = toolScope(stringField(params, "name"))
	return scope, false
}

// stringField returns the string at key, or "" when it is absent or not a
// string.
func stringField(m map[string]json.RawMessage, key string) string {
	var s string
	if err := json.Unmarshal(m[key], &s); err != nil {
		return ""
	}
	return s
}
