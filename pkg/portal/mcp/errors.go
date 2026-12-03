package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/portal/appresource"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

var ProjectNotFound = apierrors.NotFound.WithReason("ProjectNotFound")
var ConfigNotYAML = apierrors.Invalid.WithReason("ConfigNotYAML")
var ChecksumRequired = apierrors.Invalid.WithReason("ChecksumRequired")

// toolErrorText renders err as the text of a tool result with isError: true,
// telling the agent what to do next. ok is false for an error the agent
// cannot act on, which must not be shown to it.
func toolErrorText(ctx context.Context, err error, projectID string) (text string, ok bool) {
	if !apierrors.IsAPIError(err) {
		return "", false
	}
	apiErr := apierrors.AsAPIErrorWithContext(ctx, err)

	switch apiErr.Reason {
	case ProjectNotFound.Reason:
		return apiErr.Message + ". Call list_projects to see the projects you can access.", true
	case appresource.ResourceUpdateConflict.Reason:
		return "authgear.yaml has changed since it was read. Call get_project_config again and reapply your edit to the new config.", true
	case ChecksumRequired.Reason:
		return "checksum is required. Call get_project_config and pass the checksum it returns.", true
	case ConfigNotYAML.Reason:
		return apiErr.Message + ". Fix the syntax and call update_project_config again.", true
	case appresource.IncorrectAppID.Reason:
		return fmt.Sprintf("id must stay %q. Keep id as it was and call update_project_config again.", projectID), true
	case appresource.ResouceTooLarge.Reason:
		return apiErr.Message + ". Make the config smaller and call update_project_config again.", true
	case apierrors.ValidationFailed.Reason:
		if errors.Is(err, configsource.ErrInvalidSecretConfig) {
			return "config needs secrets that are not set:\n" + formatCauses(apiErr) + "\nSet them in the portal first; secrets cannot be set through MCP.", true
		}
		return "config is invalid. Fix each violation and call update_project_config again:\n" + formatCauses(apiErr), true
	default:
		return "", false
	}
}

func formatCauses(apiErr *apierrors.APIError) string {
	causes, _ := apiErr.Info_ReadOnly["causes"].([]apierrors.Cause)
	lines := make([]string, 0, len(causes))
	for _, cause := range causes {
		if e, ok := cause.(*validation.Error); ok {
			lines = append(lines, "- "+e.String())
		} else {
			lines = append(lines, "- "+cause.Kind())
		}
	}
	return strings.Join(lines, "\n")
}
