package authflowv2

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/auth/webapp"
)

func TestDeriveForgotPasswordAlternatives(t *testing.T) {
	Convey("Forgot-password method switches retain the requested locale", t, func() {
		r := httptest.NewRequest(http.MethodGet, "/forgot_password?ui_locales=fr%20de", nil)
		r.Header.Set("Accept-Language", "en")

		for _, tc := range []struct {
			current ForgotPasswordLoginIDInputType
			want    AuthFlowV2ForgotPasswordAlternativeType
		}{
			{ForgotPasswordLoginIDInputTypeEmail, AuthFlowV2ForgotPasswordAlternativeTypePhone},
			{ForgotPasswordLoginIDInputTypePhone, AuthFlowV2ForgotPasswordAlternativeTypeEmail},
		} {
			alternatives := deriveForgotPasswordAlternatives(r, tc.current, true, true)
			So(alternatives, ShouldHaveLength, 1)
			So(alternatives[0].AlternativeType, ShouldEqual, tc.want)
			href, err := url.Parse(alternatives[0].Href)
			So(err, ShouldBeNil)
			So(href.Query().Get("q_login_id_input_type"), ShouldEqual, string(tc.want))

			next := httptest.NewRequest(http.MethodGet, href.String(), nil)
			next.Header = r.Header.Clone()
			So(webapp.PreferredLanguageTagsFromRequest(next), ShouldResemble, []string{"fr", "de"})
		}
	})
}
