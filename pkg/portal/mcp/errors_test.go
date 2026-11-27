package mcp

import (
	"context"
	"errors"
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/portal/appresource"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

func TestToolErrorText(t *testing.T) {
	Convey("toolErrorText", t, func() {
		ctx := context.Background()
		text := func(err error) string {
			s, ok := toolErrorText(ctx, err, "a")
			So(ok, ShouldBeTrue)
			return s
		}

		Convey("project not found", func() {
			So(text(ProjectNotFound.New("project not found, or you are not a collaborator of it")), ShouldEqual,
				"project not found, or you are not a collaborator of it. Call list_projects to see the projects you can access.")
		})

		Convey("checksum mismatch", func() {
			So(text(appresource.ResourceUpdateConflict.New("resource update conflict: authgear.yaml")), ShouldEqual,
				"authgear.yaml has changed since it was read. Call get_project_config again and reapply your edit to the new config.")
		})

		Convey("checksum required", func() {
			So(text(ChecksumRequired.New("checksum is required")), ShouldEqual,
				"checksum is required. Call get_project_config and pass the checksum it returns.")
		})

		Convey("invalid YAML", func() {
			So(text(ConfigNotYAML.New("config is not valid YAML: yaml: line 1: did not find expected node content")), ShouldEqual,
				"config is not valid YAML: yaml: line 1: did not find expected node content. Fix the syntax and call update_project_config again.")
		})

		Convey("id changed", func() {
			So(text(appresource.IncorrectAppID.New("invalid resource 'authgear.yaml': incorrect app ID")), ShouldEqual,
				`id must stay "a". Keep id as it was and call update_project_config again.`)
		})

		Convey("validation failure lists each violation", func() {
			err := fmt.Errorf("cannot parse incoming app config: %w", &validation.AggregatedError{
				Message: "invalid configuration",
				Errors:  []validation.Error{{Location: "/http/public_origin", Keyword: "format"}},
			})
			So(text(err), ShouldEqual, "config is invalid. Fix each violation and call update_project_config again:\n- /http/public_origin: format")
		})

		Convey("missing secret", func() {
			err := fmt.Errorf("%w: %w", configsource.ErrInvalidSecretConfig, &validation.AggregatedError{
				Message: "invalid secrets",
				Errors:  []validation.Error{{Location: "/secrets", Keyword: "required"}},
			})
			So(text(err), ShouldEqual, "config needs secrets that are not set:\n- /secrets: required\nSet them in the portal first; secrets cannot be set through MCP.")
		})

		Convey("hides other errors", func() {
			for _, err := range []error{
				errors.New("db down"),
				apierrors.Forbidden.WithReason("SomethingElse").New("forbidden"),
			} {
				_, ok := toolErrorText(ctx, err, "a")
				So(ok, ShouldBeFalse)
			}
		})
	})
}
