package authflowv2

import (
	"testing"

	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/config"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIdPLoginFlowType(t *testing.T) {
	Convey("idpLoginFlowType", t, func() {
		Convey("uses the login flow when public signup is disabled", func() {
			So(idpLoginFlowType(&config.AuthenticationConfig{PublicSignupDisabled: true}), ShouldEqual, authflow.FlowTypeLogin)
		})

		Convey("uses the signup_login flow otherwise", func() {
			So(idpLoginFlowType(&config.AuthenticationConfig{}), ShouldEqual, authflow.FlowTypeSignupLogin)
		})
	})
}
