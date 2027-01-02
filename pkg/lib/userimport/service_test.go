package userimport

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity/loginid"
	"github.com/authgear/authgear-server/pkg/lib/authn/user"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/feature/verification"
)

type importIdentities struct {
	IdentityService
	infos []*identity.Info
}

func (i *importIdentities) ListByClaim(ctx context.Context, name, value string) ([]*identity.Info, error) {
	var matches []*identity.Info
	for _, info := range i.infos {
		if info.AllStandardClaims()[name] == value {
			matches = append(matches, info)
		}
	}
	return matches, nil
}

type importUserCommands struct{ UserCommands }

func (*importUserCommands) Create(ctx context.Context, userID string) (*user.User, error) {
	return nil, errors.New("unexpected insert for existing user")
}

type importVerifiedClaims struct {
	VerifiedClaimService
	marked *verification.Claim
}

func (v *importVerifiedClaims) NewVerifiedClaim(ctx context.Context, userID, name, value string) *verification.Claim {
	return &verification.Claim{Name: name, Value: value}
}

func (v *importVerifiedClaims) MarkClaimVerified(ctx context.Context, claim *verification.Claim) error {
	v.marked = claim
	return nil
}

func TestImportNormalizedClaims(t *testing.T) {
	for _, tc := range []struct {
		name, input, stored string
		sensitive           bool
	}{
		{IdentifierEmail, "John@Example.com", "john@example.com", false},
		{IdentifierPreferredUsername, "JohnDoe", "johndoe", false},
		{IdentifierPhoneNumber, "+852 9876 5432", "+85298765432", false},
		{IdentifierEmail, "John@Example.com", "John@example.com", true},
		{IdentifierPreferredUsername, "JohnDoe", "JohnDoe", true},
	} {
		t.Run(tc.stored, func(t *testing.T) {
			Convey("Match the stored claim", t, func() {
				cfg := &config.AppConfig{}
				config.SetFieldDefaults(cfg)
				cfg.UI.PhoneInput.Validation.Libphonenumber.ValidationMethod = config.LibphonenumberValidationMethodIsPossibleNumber
				ctx := config.WithAppContext(t.Context(), &config.AppContext{Config: &config.Config{AppConfig: cfg}})
				loginIDs := cfg.Identity.LoginID
				if tc.sensitive {
					loginIDs.Types.Email.CaseSensitive = new(true)
					loginIDs.Types.Username.CaseSensitive = new(true)
				}
				typ, _ := model.GetClaimLoginIDKeyType(model.ClaimName(tc.name))
				info := &identity.Info{
					UserID: "user",
					Type:   model.IdentityTypeLoginID,
					LoginID: &identity.LoginID{
						LoginIDType: typ,
						LoginIDKey:  string(typ),
						Claims:      map[string]any{tc.name: tc.stored},
					},
				}
				verified := &importVerifiedClaims{}
				s := &UserImportService{
					LoginIDConfig:  loginIDs,
					Identities:     &importIdentities{infos: []*identity.Info{info}},
					UserCommands:   &importUserCommands{},
					VerifiedClaims: verified,
				}
				record := Record{tc.name: tc.input}

				Convey("Find the existing user on reimport", func() {
					raw, err := json.Marshal(record)
					So(err, ShouldBeNil)
					detail := &Detail{}
					_, err = s.importRecordInTxn(ctx, detail, &Options{Identifier: tc.name}, raw)
					So(err, ShouldBeNil)
					So(detail.Outcome, ShouldEqual, OutcomeSkipped)
					So(detail.UserID, ShouldEqual, info.UserID)
				})

				if tc.name != IdentifierPreferredUsername {
					Convey("Verify the stored value on upsert", func() {
						record[tc.name+"_verified"] = true
						upsert := s.upsertEmailVerifiedInTxn
						if tc.name == IdentifierPhoneNumber {
							upsert = s.upsertPhoneNumberVerifiedInTxn
						}
						err := upsert(ctx, &Detail{}, record, info.UserID, []*identity.Info{info}, nil)
						So(err, ShouldBeNil)
						So(verified.marked, ShouldNotBeNil)
						So(verified.marked.Name, ShouldEqual, tc.name)
						So(verified.marked.Value, ShouldEqual, tc.stored)
					})
				}
			})
		})
	}
}

func TestImportPreferredUsernameExactMatch(t *testing.T) {
	oauth := func(userID, username string) *identity.Info {
		return &identity.Info{
			Type:   model.IdentityTypeOAuth,
			UserID: userID,
			OAuth:  &identity.OAuth{Claims: map[string]any{IdentifierPreferredUsername: username}},
		}
	}
	loginID := func(userID, username string) *identity.Info {
		return &identity.Info{
			Type:    model.IdentityTypeLoginID,
			UserID:  userID,
			LoginID: &identity.LoginID{Claims: map[string]any{IdentifierPreferredUsername: username}},
		}
	}

	for _, tc := range []struct {
		name, input string
		infos       []*identity.Info
	}{
		{"Only login IDs use the normalized username", "JohnDoe", []*identity.Info{oauth("user", "JohnDoe"), oauth("other", "johndoe")}},
		{"Match a provider username that is not a valid login ID", "John Doe", []*identity.Info{oauth("user", "John Doe")}},
		{"Count a user with both identities once", "JohnDoe", []*identity.Info{oauth("user", "JohnDoe"), loginID("user", "johndoe")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Convey(tc.name, t, func() {
				cfg := &config.LoginIDConfig{}
				config.SetFieldDefaults(cfg)
				s := &UserImportService{
					LoginIDConfig: cfg,
					Identities:    &importIdentities{infos: tc.infos},
					UserCommands:  &importUserCommands{},
				}
				raw, err := json.Marshal(Record{IdentifierPreferredUsername: tc.input})
				So(err, ShouldBeNil)
				detail := &Detail{}
				_, err = s.importRecordInTxn(t.Context(), detail, &Options{Identifier: IdentifierPreferredUsername}, raw)
				So(err, ShouldBeNil)
				So(detail.Outcome, ShouldEqual, OutcomeSkipped)
				So(detail.UserID, ShouldEqual, "user")
			})
		})
	}
}

type importNewUserCommands struct{ UserCommands }

func (*importNewUserCommands) Create(ctx context.Context, userID string) (*user.User, error) {
	return &user.User{ID: userID}, nil
}

type importNewIdentities struct {
	importIdentities
	loginIDs *loginid.Provider
}

func (i *importNewIdentities) New(ctx context.Context, userID string, spec *identity.Spec, options identity.NewIdentityOptions) (*identity.Info, error) {
	loginID, err := i.loginIDs.New(ctx, userID, *spec.LoginID, loginid.CheckerOptions{})
	if err != nil {
		return nil, err
	}
	return loginID.ToInfo(), nil
}

func TestImportInvalidUsername(t *testing.T) {
	Convey("Report a new username that cannot be normalized as a validation error", t, func() {
		cfg := &config.LoginIDConfig{
			Keys: []config.LoginIDKeyConfig{{Key: "username", Type: model.LoginIDKeyTypeUsername}},
		}
		config.SetFieldDefaults(cfg)
		cfg.Types.Username.BlockReservedUsernames = new(false)
		s := &UserImportService{
			LoginIDConfig: cfg,
			Identities: &importNewIdentities{loginIDs: &loginid.Provider{
				Config: cfg,
				Checker: &loginid.Checker{
					Config:             cfg,
					TypeCheckerFactory: &loginid.TypeCheckerFactory{LoginIDConfig: cfg},
				},
				NormalizerFactory: &loginid.NormalizerFactory{Config: cfg},
			}},
			UserCommands: &importNewUserCommands{},
		}
		_, err := s.importRecordInTxn(t.Context(), &Detail{}, &Options{Identifier: IdentifierPreferredUsername}, json.RawMessage(`{"preferred_username":"john doe"}`))
		So(apierrors.IsKind(err, apierrors.ValidationFailed), ShouldBeTrue)
	})
}

func TestImportMissingVerificationValue(t *testing.T) {
	Convey("Warn when the email or phone to verify is absent or null", t, func() {
		s := &UserImportService{}
		for _, record := range []Record{
			{"email_verified": true, "phone_number_verified": true},
			{"email_verified": true, "phone_number_verified": true, IdentifierEmail: nil, IdentifierPhoneNumber: nil},
		} {
			detail := &Detail{}
			So(s.upsertEmailVerifiedInTxn(t.Context(), detail, record, "user", nil, nil), ShouldBeNil)
			So(s.upsertPhoneNumberVerifiedInTxn(t.Context(), detail, record, "user", nil, nil), ShouldBeNil)
			So(detail.Warnings, ShouldHaveLength, 2)
		}
	})
}
