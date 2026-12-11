package config_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/config"
)

func TestGenerateOAuthConfigFromOptions(t *testing.T) {
	Convey("GenerateOAuthConfigFromOptions", t, func() {
		Convey("sets grant_types and response_types", func() {
			for _, applicationType := range []config.OAuthClientApplicationType{
				config.OAuthClientApplicationTypeSPA,
				config.OAuthClientApplicationTypeTraditionalWeb,
				config.OAuthClientApplicationTypeNative,
			} {
				cfg, err := config.GenerateOAuthConfigFromOptions(&config.GenerateOAuthClientConfigOptions{
					Name:            "Test",
					ClientID:        "test",
					ApplicationType: applicationType,
					RedirectURI:     "http://localhost/after-authentication",
				})
				So(err, ShouldBeNil)
				So(cfg.GrantTypes_do_not_use_directly, ShouldResemble, []string{"authorization_code", "refresh_token"})
				So(cfg.ResponseTypes, ShouldResemble, []string{"code", "none"})
			}
		})
	})
}
