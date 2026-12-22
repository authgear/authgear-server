package graphql

import (
	"context"
	"encoding/json"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
)

func validAppConfigJSON() map[string]any {
	return map[string]any{
		"id":   "test",
		"http": map[string]any{"public_origin": "http://test"},
		"authentication": map[string]any{
			"identities":             []any{"login_id"},
			"primary_authenticators": []any{"password", "oob_otp_email", "oob_otp_sms"},
		},
		"identity": map[string]any{
			"login_id": map[string]any{
				"keys": []any{
					map[string]any{"type": "email"},
					map[string]any{"type": "phone"},
				},
			},
		},
		"verification": map[string]any{
			"claims": map[string]any{
				"email":        map[string]any{"enabled": true, "required": true},
				"phone_number": map[string]any{"enabled": true, "required": true},
			},
		},
	}
}

func TestStandardAuthenticationFlowsResolver(t *testing.T) {
	Convey("resolveStandardAuthenticationFlows", t, func() {
		ctx := context.Background()

		Convey("generates all_of sign-up with the form fields", func() {
			flows, err := resolveStandardAuthenticationFlows(ctx, map[string]any{
				"appConfig":      validAppConfigJSON(),
				"signupLoginIDs": declarative.SignupLoginIDsAllOf,
				"signupFormFields": []any{
					map[string]any{"pointer": "/name", "required": true},
				},
			})
			So(err, ShouldBeNil)
			So(flows.SignupFlows, ShouldHaveLength, 1)
			So(flows.SignupFlows[0].Standard, ShouldBeTrue)

			steps, err := json.Marshal(flows.SignupFlows[0].Steps)
			So(err, ShouldBeNil)
			So(string(steps), ShouldContainSubstring, "signup_identify_phone")
			So(string(steps), ShouldContainSubstring, "signup_profile")
		})

		Convey("returns an error for an invalid app config", func() {
			_, err := resolveStandardAuthenticationFlows(ctx, map[string]any{
				"appConfig":        map[string]any{"id": 1},
				"signupLoginIDs":   declarative.SignupLoginIDsOneOf,
				"signupFormFields": []any{},
			})
			So(err, ShouldNotBeNil)
		})

		Convey("returns an error for a form field without a pointer", func() {
			_, err := resolveStandardAuthenticationFlows(ctx, map[string]any{
				"appConfig":      validAppConfigJSON(),
				"signupLoginIDs": declarative.SignupLoginIDsOneOf,
				"signupFormFields": []any{
					map[string]any{"required": true},
				},
			})
			So(err, ShouldNotBeNil)
		})
	})

}
