package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	"github.com/authgear/authgear-server/pkg/lib/oauth/handler"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
)

type failingDeleteOAuthSessionService struct {
	mockOAuthSessionService
}

func (*failingDeleteOAuthSessionService) Delete(ctx context.Context, entryID string) error {
	return errors.New("redis down")
}

type failingDeleteAuthenticationInfoService struct {
	mockAuthenticationInfoService
}

func (*failingDeleteAuthenticationInfoService) Delete(ctx context.Context, entryID string) error {
	return errors.New("redis down")
}

func TestAuthenticationFlowCodeService(t *testing.T) {
	Convey("AuthenticationFlowCodeService", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		clientResolver := &multiClientResolver{ClientConfigs: map[string]*config.OAuthClientConfig{
			"client": {ClientID: "client", ApplicationType: config.OAuthClientApplicationTypeNative},
			"third":  {ClientID: "third", ApplicationType: config.OAuthClientApplicationTypeThirdPartyApp},
		}}
		idTokenIssuer := NewMockIDTokenIssuer(ctrl)
		idTokenIssuer.EXPECT().Iss().AnyTimes().Return("https://app.authgear.example.com")
		resourceService := NewMockResourceAccessPolicyService(ctrl)
		uiInfoResolver := NewMockUIInfoResolver(ctrl)
		authzService := NewMockAuthorizationService(ctrl)
		codeGrantService := NewMockTokenHandlerCodeGrantService(ctrl)
		oauthSessions := &mockOAuthSessionService{}
		authInfos := &mockAuthenticationInfoService{}

		s := &handler.AuthenticationFlowCodeService{
			Database:                  &db.MockHandle{},
			IDTokenIssuer:             idTokenIssuer,
			ResourceScopeService:      resourceService,
			ClientResolver:            clientResolver,
			UIInfoResolver:            uiInfoResolver,
			OAuthSessionService:       oauthSessions,
			AuthenticationInfoService: authInfos,
			Authorizations:            authzService,
			CodeGrantService:          codeGrantService,
		}

		newRequest := func() protocol.AuthorizationRequest {
			return protocol.AuthorizationRequest{
				"client_id": "client",
				"scope":     "openid",
				"dpop_jkt":  "jkt",
			}
		}
		setSession := func(r protocol.AuthorizationRequest, fromPushed bool) {
			oauthSessions.Entry = &oauthsession.Entry{
				ID: "session-id",
				T:  oauthsession.T{AuthorizationRequest: r, FromPushedAuthorizationRequest: fromPushed},
			}
		}
		authInfoEntry := &authenticationinfo.Entry{
			ID:             "auth-info-id",
			OAuthSessionID: "session-id",
			T:              authenticationinfo.T{UserID: "user-id", AuthenticatedBySessionID: "sid", AuthenticatedBySessionType: "idp"},
		}
		authInfos.Entry = authInfoEntry

		Convey("happy path", func() {
			r := newRequest()
			r["resource"] = "https://api.example.com"
			r["scope"] = "openid res:read res:write"
			setSession(r, true)

			resourceService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com", gomock.Any()).
				Return(&resourcescope.Resource{ID: "res-id"}, nil)
			resourceService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "res-id", gomock.Any()).
				Return(
					[]*resourcescope.Scope{{Scope: "res:read"}, {Scope: "res:write"}},
					[]*resourcescope.Scope{{Scope: "res:read"}},
					nil,
				)
			uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).Return(&oidc.UIInfo{}, nil, nil)

			authz := &oauth.Authorization{ID: "authz-id"}
			gomock.InOrder(
				authzService.EXPECT().CheckAndGrant(gomock.Any(), "client", "user-id", "res-id", []string{"openid", "res:read"}).Return(authz, nil),
				codeGrantService.EXPECT().CreateCodeGrant(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts *handler.CreateCodeGrantOptions) (string, *oauth.CodeGrant, error) {
						So(opts.Authorization, ShouldEqual, authz)
						So(opts.RedirectURI, ShouldEqual, "")
						So(opts.DPoPJKT, ShouldEqual, "jkt")
						So(opts.AuthenticationInfo, ShouldResemble, authInfoEntry.T)
						So(string(opts.SessionType), ShouldEqual, "idp")
						So(opts.SessionID, ShouldEqual, "sid")
						return "the-code", nil, nil
					}),
			)

			code, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			So(err, ShouldBeNil)
			So(code, ShouldEqual, "the-code")
			// Nothing is deleted until the transaction commits.
			So(oauthSessions.Entry, ShouldNotBeNil)
			So(authInfos.Entry, ShouldNotBeNil)

			So(s.DeleteConsumedState(context.Background(), "session-id", authInfoEntry), ShouldBeNil)
			So(oauthSessions.Entry, ShouldBeNil)
			So(authInfos.Entry, ShouldBeNil)
		})

		Convey("the OAuth session is missing", func() {
			_, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			So(err, ShouldEqual, authflow.ErrOAuthSessionExpired)
		})

		Convey("the session is not from a pushed request", func() {
			setSession(newRequest(), false)
			_, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			So(err, ShouldNotBeNil)
		})

		Convey("the client is third-party", func() {
			r := newRequest()
			r["client_id"] = "third"
			setSession(r, true)
			_, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			So(apierrors.AsAPIErrorWithContext(context.Background(), err).Reason, ShouldEqual, "AuthenticationFlowInvalidOAuthRequest")
		})

		Convey("id_token_hint names another user", func() {
			setSession(newRequest(), true)
			uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&oidc.UIInfo{UserIDHint: "other-user"}, nil, nil)

			_, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			So(err, ShouldEqual, authflow.ErrDifferentUserID)
		})

		Convey("the resource is no longer allowed", func() {
			r := newRequest()
			r["resource"] = "https://api.example.com"
			setSession(r, true)
			resourceService.EXPECT().GetResourceByURI(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, resourcescope.ErrResourceNotFound)

			_, err := s.IssueCodeForAuthenticationFlow(context.Background(), "session-id", authInfoEntry)
			apiErr := apierrors.AsAPIErrorWithContext(context.Background(), err)
			So(apiErr.Reason, ShouldEqual, "AuthenticationFlowInvalidOAuthRequest")
			So(apiErr.Info_ReadOnly["error"], ShouldEqual, "invalid_target")
		})

		Convey("DeleteConsumedState reports a failed delete, after trying both", func() {
			authInfos2 := &failingDeleteAuthenticationInfoService{}
			failingSessions := &failingDeleteOAuthSessionService{}
			s.OAuthSessionService = failingSessions
			s.AuthenticationInfoService = authInfos2

			err := s.DeleteConsumedState(context.Background(), "session-id", authInfoEntry)
			So(err, ShouldNotBeNil)
		})
	})
}
