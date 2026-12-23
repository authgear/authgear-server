package authflowv2

import (
	"net/http/httptest"
	"testing"

	"github.com/authgear/authgear-server/pkg/lib/config"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAuthflowV2SettingsDeleteAccountSuccessHandlerDoneRedirectURI(t *testing.T) {
	Convey("AuthflowV2SettingsDeleteAccountSuccessHandler doneRedirectURI", t, func() {
		suffixes := config.AppHostSuffixes{".authgear.cloud"}

		test := func(host string, uiConfig *config.UIConfig, expectedURI string, expectedOK bool) {
			h := &AuthflowV2SettingsDeleteAccountSuccessHandler{
				UIConfig:        uiConfig,
				AppHostSuffixes: suffixes,
			}
			r := httptest.NewRequest("POST", "http://"+host+"/settings/delete_account/success", nil)
			uri, ok := h.doneRedirectURI(r)
			So(uri, ShouldEqual, expectedURI)
			So(ok, ShouldEqual, expectedOK)
		}

		Convey("uses default_post_logout_redirect_uri when set", func() {
			test("myapp.authgear.cloud", &config.UIConfig{
				DefaultPostLogoutRedirectURI: "https://example.com/bye",
			}, "https://example.com/bye", true)
		})

		Convey("uses /login when direct access is allowed", func() {
			test("auth.example.com", &config.UIConfig{}, AuthflowV2RouteLogin, true)
		})

		Convey("has no destination on a default domain", func() {
			test("myapp.authgear.cloud", &config.UIConfig{}, "", false)
		})

		Convey("has no destination when direct access is disabled", func() {
			test("auth.example.com", &config.UIConfig{
				DirectAccessDisabled: true,
			}, "", false)
		})
	})
}
