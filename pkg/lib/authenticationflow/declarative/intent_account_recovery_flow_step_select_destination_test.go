package declarative

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity/loginid"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/util/stringutil"
)

type fakeIdentityServiceForAccountRecovery struct {
	authflow.IdentityService
	normalizerFactory *loginid.NormalizerFactory
}

func (s *fakeIdentityServiceForAccountRecovery) Normalize(ctx context.Context, typ model.LoginIDKeyType, value string) (string, string, error) {
	normalized, err := s.normalizerFactory.NormalizerWithLoginIDType(typ).Normalize(value)
	return normalized, "", err
}

func TestStandardAttributeForChannel(t *testing.T) {
	Convey("standardAttributeForChannel", t, func() {
		Convey("nil stdAttrs returns empty string", func() {
			So(standardAttributeForChannel(nil, AccountRecoveryChannelEmail), ShouldEqual, "")
		})
		Convey("email+phone stdAttrs, channel=email returns email", func() {
			stdAttrs := map[string]any{
				"email":        "user@example.com",
				"phone_number": "+85291234567",
			}
			So(standardAttributeForChannel(stdAttrs, AccountRecoveryChannelEmail), ShouldEqual, "user@example.com")
		})
		Convey("email+phone stdAttrs, channel=sms returns phone", func() {
			stdAttrs := map[string]any{
				"email":        "user@example.com",
				"phone_number": "+85291234567",
			}
			So(standardAttributeForChannel(stdAttrs, AccountRecoveryChannelSMS), ShouldEqual, "+85291234567")
		})
		Convey("email+phone stdAttrs, channel=whatsapp returns phone", func() {
			stdAttrs := map[string]any{
				"email":        "user@example.com",
				"phone_number": "+85291234567",
			}
			So(standardAttributeForChannel(stdAttrs, AccountRecoveryChannelWhatsapp), ShouldEqual, "+85291234567")
		})
		Convey("only email, channel=sms returns empty string", func() {
			stdAttrs := map[string]any{
				"email": "user@example.com",
			}
			So(standardAttributeForChannel(stdAttrs, AccountRecoveryChannelSMS), ShouldEqual, "")
		})
	})
}

func TestDeriveAccountRecoveryDestinationOptionsTargetLoginID(t *testing.T) {
	Convey("deriveAccountRecoveryDestinationOptions normalizes the typed login ID", t, func() {
		loginIDConfig := &config.LoginIDConfig{}
		config.SetFieldDefaults(loginIDConfig)
		deps := &authflow.Dependencies{
			Identities: &fakeIdentityServiceForAccountRecovery{
				normalizerFactory: &loginid.NormalizerFactory{Config: loginIDConfig},
			},
		}

		derive := func(identification config.AuthenticationFlowAccountRecoveryIdentification, loginID string) []*AccountRecoveryDestinationOptionInternal {
			options, err := deriveAccountRecoveryDestinationOptions(
				context.Background(),
				&config.AuthenticationFlowAccountRecoveryFlowStep{},
				AccountRecoveryIdentity{
					Identification: identification,
					IdentitySpec:   makeLoginIDSpec(identification.AuthenticationFlowIdentification(), stringutil.NewUserInputString(loginID)),
				},
				deps,
			)
			So(err, ShouldBeNil)
			So(options, ShouldNotBeEmpty)
			return options
		}

		Convey("email", func() {
			for _, option := range derive(config.AuthenticationFlowAccountRecoveryIdentificationEmail, " John@Example.com ") {
				So(option.TargetLoginID, ShouldEqual, "john@example.com")
			}
		})
		Convey("email with case_sensitive=true", func() {
			caseSensitive := true
			loginIDConfig.Types.Email.CaseSensitive = &caseSensitive
			for _, option := range derive(config.AuthenticationFlowAccountRecoveryIdentificationEmail, "John@Example.com") {
				So(option.TargetLoginID, ShouldEqual, "John@example.com")
			}
		})
		Convey("phone", func() {
			for _, option := range derive(config.AuthenticationFlowAccountRecoveryIdentificationPhone, "+852 9123 4567") {
				So(option.TargetLoginID, ShouldEqual, "+85291234567")
			}
		})
		Convey("a value that cannot be normalized is kept", func() {
			for _, option := range derive(config.AuthenticationFlowAccountRecoveryIdentificationEmail, "John") {
				So(option.TargetLoginID, ShouldEqual, "John")
			}
		})
	})
}
