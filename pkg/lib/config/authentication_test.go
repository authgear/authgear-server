package config_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
)

func TestAuthenticationConfigIsPasskeyEnabled(t *testing.T) {
	Convey("AuthenticationConfig.IsPasskeyEnabled", t, func() {
		test := func(primary *[]model.AuthenticatorType) bool {
			c := &config.AuthenticationConfig{PrimaryAuthenticators: primary}
			return c.IsPasskeyEnabled()
		}

		So(test(nil), ShouldBeFalse)
		So(test(&[]model.AuthenticatorType{}), ShouldBeFalse)
		So(test(&[]model.AuthenticatorType{model.AuthenticatorTypePassword}), ShouldBeFalse)
		So(test(&[]model.AuthenticatorType{model.AuthenticatorTypePassword, model.AuthenticatorTypePasskey}), ShouldBeTrue)
	})
}
