package accountmanagement

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
)

func TestAddPasskeyRequiresPasskeyEnabled(t *testing.T) {
	Convey("AddPasskey", t, func() {
		Convey("is refused when passkey is not a primary authenticator", func() {
			s := &Service{
				Config: &config.AppConfig{
					Authentication: &config.AuthenticationConfig{
						PrimaryAuthenticators: &[]model.AuthenticatorType{model.AuthenticatorTypePassword},
					},
				},
			}

			// The check comes before the session is read, so a nil session is fine.
			_, err := s.AddPasskey(context.Background(), nil, &AddPasskeyInput{})
			So(err, ShouldEqual, api.ErrIdentityModifyDisabled)
		})
	})
}
