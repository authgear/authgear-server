package mcp

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/authgear/authgear-server/pkg/util/slogutil"
)

var logger = slogutil.NewLogger("portal-mcp")

// toolDefs is every tool the server offers, with the scope a token must have
// to call it. To add a tool, define its *mcp.Tool and handler below and add
// one entry here. Both the HTTP layer's 403 check and the handler's own
// check read the scope from this entry.
var toolDefs = []toolDef{
	defineTool(listProjectsTool, ScopeProjectsRead, (*toolHandlers).listProjects),
	defineTool(getProjectConfigTool, ScopeProjectsRead, (*toolHandlers).getProjectConfig),
	defineTool(updateProjectConfigTool, ScopeProjectsWrite, (*toolHandlers).updateProjectConfig),
}

type toolDef struct {
	name  string
	scope string
	add   func(s *mcp.Server, h *toolHandlers)
}

// defineTool binds a tool to its scope. The handler it registers checks the
// scope before running, so a tool is never reachable without it.
func defineTool[In, Out any](
	tool *mcp.Tool,
	scope string,
	handler func(h *toolHandlers, ctx context.Context, req *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error),
) toolDef {
	return toolDef{
		name:  tool.Name,
		scope: scope,
		add: func(s *mcp.Server, h *toolHandlers) {
			mcp.AddTool(s, tool, func(ctx context.Context, req *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
				if err := requireScope(ctx, scope); err != nil {
					var zero Out
					return nil, zero, err
				}
				return handler(h, ctx, req, input)
			})
		},
	}
}

// toolScope returns the scope a tool requires. ok is false for an unknown tool.
func toolScope(name string) (scope string, ok bool) {
	for _, def := range toolDefs {
		if def.name == name {
			return def.scope, true
		}
	}
	return "", false
}

var listProjectsTool = &mcp.Tool{
	Name:        "list_projects",
	Description: "List the Authgear projects you collaborate on, sorted by project ID.",
	Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
}

var getProjectConfigTool = &mcp.Tool{
	Name:        "get_project_config",
	Description: "Read a project's authgear.yaml as stored, with the checksum needed to update it. " + documentation,
	Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
}

var updateProjectConfigTool = &mcp.Tool{
	Name:        "update_project_config",
	Description: "Replace a project's authgear.yaml. config is the complete new file; checksum is from the get_project_config result the edit is based on. Look up each setting you change in " + lookUpSources + " before changing it.",
	Annotations: &mcp.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: new(true),
		IdempotentHint:  true,
	},
}

type ListProjectsInput struct{}

type ListProjectsOutput struct {
	Projects []Project `json:"projects"`
}

type GetProjectConfigInput struct {
	ProjectID string `json:"project_id" jsonschema:"The project ID, as returned by list_projects"`
}

type UpdateProjectConfigInput struct {
	ProjectID string `json:"project_id" jsonschema:"The project ID, as returned by list_projects"`
	Config    string `json:"config" jsonschema:"The complete new authgear.yaml, as YAML text"`
	Checksum  string `json:"checksum" jsonschema:"The checksum from the get_project_config result this edit is based on"`
}

type UpdateProjectConfigOutput struct {
	Checksum string `json:"checksum"`
}

type toolHandlers struct {
	Service *Service
}

func (h *toolHandlers) listProjects(ctx context.Context, _ *mcp.CallToolRequest, _ ListProjectsInput) (*mcp.CallToolResult, ListProjectsOutput, error) {
	projects, err := h.Service.ListProjects(ctx, getAccessToken(ctx).UserID)
	if err != nil {
		return nil, ListProjectsOutput{}, toolError(ctx, err, "")
	}
	return nil, ListProjectsOutput{Projects: projects}, nil
}

func (h *toolHandlers) getProjectConfig(ctx context.Context, _ *mcp.CallToolRequest, input GetProjectConfigInput) (*mcp.CallToolResult, ProjectConfig, error) {
	cfg, err := h.Service.GetProjectConfig(ctx, input.ProjectID)
	if err != nil {
		return nil, ProjectConfig{}, toolError(ctx, err, input.ProjectID)
	}
	cfg.Documentation = documentation
	return nil, *cfg, nil
}

func (h *toolHandlers) updateProjectConfig(ctx context.Context, _ *mcp.CallToolRequest, input UpdateProjectConfigInput) (*mcp.CallToolResult, UpdateProjectConfigOutput, error) {
	checksum, err := h.Service.UpdateProjectConfig(ctx, input.ProjectID, input.Config, input.Checksum)
	if err != nil {
		return nil, UpdateProjectConfigOutput{}, toolError(ctx, err, input.ProjectID)
	}
	return nil, UpdateProjectConfigOutput{Checksum: checksum}, nil
}

// requireScope re-checks the scope the HTTP layer already enforced with
// ScopeForRequest, as defense in depth.
func requireScope(ctx context.Context, scope string) error {
	token := getAccessToken(ctx)
	if token == nil || !token.HasScope(scope) {
		return &jsonrpc.Error{Code: jsonrpc.CodeInvalidRequest, Message: "insufficient scope"}
	}
	return nil
}

// toolError returns an error the agent can act on as a tool result with
// isError: true, and hides anything else behind a JSON-RPC internal error.
func toolError(ctx context.Context, err error, projectID string) error {
	if text, ok := toolErrorText(ctx, err, projectID); ok {
		return errors.New(text)
	}
	logger.GetLogger(ctx).WithError(err).Error(ctx, "portal mcp tool failed")
	return &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "internal error"}
}
