package authflowv2

import (
	"context"
	"testing"

	"github.com/spf13/afero"

	runtimeresource "github.com/authgear/authgear-server"
	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/util/resource"
	"github.com/authgear/authgear-server/pkg/util/template"

	. "github.com/smartystreets/goconvey/convey"
)

func renderLDAPLoginPageWithError(t *testing.T, rawError *apierrors.APIError, publicSignupDisabled bool) string {
	t.Helper()

	manager := resource.NewManagerWithDir(resource.NewManagerWithDirOptions{
		Registry:              resource.DefaultRegistry,
		BuiltinResourceFS:     runtimeresource.EmbedFS_resources_authgear,
		BuiltinResourceFSRoot: runtimeresource.RelativePath_resources_authgear,
	})

	// Render the page content only, without the page frame.
	fs := afero.NewMemMapFs()
	err := fs.MkdirAll("templates/en/web/authflowv2", 0o777)
	if err != nil {
		t.Fatal(err)
	}
	err = afero.WriteFile(fs, "templates/en/web/authflowv2/__page_frame.html", []byte(`{{ define "authflowv2/__page_frame.html" }}{{ template "page-content" . }}{{ end }}`), 0o666)
	if err != nil {
		t.Fatal(err)
	}
	manager = manager.Overlay(resource.LeveledAferoFs{
		Fs:      fs,
		FsLevel: resource.FsLevelCustom,
	})

	engine := &template.Engine{
		Resolver: &template.Resolver{
			Resources:             manager,
			DefaultLanguageTag:    template.DefaultLanguageTag("en"),
			SupportedLanguageTags: template.SupportedLanguageTags{"en"},
		},
	}

	data := map[string]any{
		"LDAPServerName":       "ldap-server-1",
		"PublicSignupDisabled": publicSignupDisabled,
		"RawError":             rawError,
	}

	result, err := engine.Render(context.Background(), TemplateWebAuthflowLDAPLoginHTML, []string{"en"}, data)
	if err != nil {
		t.Fatal(err)
	}
	return result.String
}

func TestLDAPLoginPageUserNotFound(t *testing.T) {
	Convey("UserNotFound for an LDAP identity on the LDAP login page", t, func() {
		rawError := &apierrors.APIError{
			Kind: apierrors.Kind{
				Name:   apierrors.NotFound,
				Reason: "UserNotFound",
			},
			Message: "user not found",
			Info_ReadOnly: map[string]any{
				"IdentityTypeIncoming": string(model.IdentityTypeLDAP),
			},
		}

		Convey("does not offer to sign up when public signup is disabled", func() {
			html := renderLDAPLoginPageWithError(t, rawError, true)
			So(html, ShouldContainSubstring, "This identity cannot be found.")
			So(html, ShouldNotContainSubstring, "Do you want to create an account?")
			So(html, ShouldNotContainSubstring, "An unknown error occurred")
		})

		Convey("offers to sign up otherwise", func() {
			html := renderLDAPLoginPageWithError(t, rawError, false)
			So(html, ShouldContainSubstring, "This identity cannot be found. Do you want to create an account?")
		})
	})
}
