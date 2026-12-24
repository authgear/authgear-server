package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	gomock "github.com/golang/mock/gomock"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/app2app"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/authn/challenge"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	"github.com/authgear/authgear-server/pkg/lib/oauth/handler"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/lib/ratelimit"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	"github.com/authgear/authgear-server/pkg/lib/session"
	"github.com/authgear/authgear-server/pkg/lib/session/access"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/pkce"
)

func TestTokenHandler(t *testing.T) {

	Convey("Token handler", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		clientResolver := &multiClientResolver{
			ClientConfigs: make(map[string]*config.OAuthClientConfig),
		}
		origin := "http://accounts.example.com"
		idTokenIssuer := NewMockIDTokenIssuer(ctrl)
		idTokenIssuer.EXPECT().Iss().Return(origin).AnyTimes()

		appDB := NewMockTokenHandlerAppDatabase(ctrl)
		appDB.EXPECT().WithTx(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			},
		).AnyTimes()

		offlineGrants := NewMockTokenHandlerOfflineGrantStore(ctrl)
		codeGrants := NewMockTokenHandlerCodeGrantStore(ctrl)
		uiInfoResolver := NewMockUIInfoResolver(ctrl)

		authorizations := NewMockAuthorizationService(ctrl)
		codeGrantService := NewMockTokenHandlerCodeGrantService(ctrl)
		rateLimiter := NewMockTokenHandlerRateLimiter(ctrl)
		challenges := NewMockChallengeProvider(ctrl)
		app2appService := NewMockApp2AppService(ctrl)

		preAuthenticatedURLService := NewMockPreAuthenticatedURLTokenService(ctrl)

		appID := "testapp"

		tokenService := NewMockTokenHandlerTokenService(ctrl)
		accessTokenEncoding := NewMockTokenHandlerAccessTokenEncoding(ctrl)

		offlineGrantService := NewMockTokenHandlerOfflineGrantService(ctrl)
		clientResourceScopeService := NewMockTokenHandlerClientResourceScopeService(ctrl)
		resourceAccessPolicyService := NewMockResourceAccessPolicyService(ctrl)
		appSessionTokens := NewMockTokenHandlerAppSessionTokenStore(ctrl)

		events := NewMockEventService(ctrl)
		events.EXPECT().WillDeliverBlockingEvent(gomock.Any()).AnyTimes().Return(false)

		clock := clock.NewMockClockAt("2020-02-01T00:00:00Z")

		h := handler.TokenHandler{
			Database:               appDB,
			AppID:                  config.AppID(appID),
			AppDomains:             []string{},
			HTTPProto:              "http",
			HTTPOrigin:             httputil.HTTPOrigin(origin),
			OAuthFeatureConfig:     &config.OAuthFeatureConfig{},
			IdentityFeatureConfig:  &config.IdentityFeatureConfig{},
			OAuthClientCredentials: &config.OAuthClientCredentials{},
			Clock:                  clock,
			RemoteIP:               "1.2.3.4",
			UserAgentString:        "UA",

			TokenService:                    tokenService,
			AccessTokenEncoding:             accessTokenEncoding,
			ClientResolver:                  clientResolver,
			Authorizations:                  authorizations,
			CodeGrants:                      codeGrants,
			UIInfoResolver:                  uiInfoResolver,
			OfflineGrants:                   offlineGrants,
			OfflineGrantService:             offlineGrantService,
			IDTokenIssuer:                   idTokenIssuer,
			PreAuthenticatedURLTokenService: preAuthenticatedURLService,
			ClientResourceScopeService:      clientResourceScopeService,
			ResourceAccessPolicyService:     resourceAccessPolicyService,
			RateLimiter:                     rateLimiter,
			AppSessionTokens:                appSessionTokens,
			CodeGrantService:                codeGrantService,
			Challenges:                      challenges,
			App2App:                         app2appService,
			Events:                          events,
		}

		handle := func(ctx context.Context, req *http.Request, r protocol.TokenRequest) *httptest.ResponseRecorder {
			result := h.Handle(ctx, &httptest.ResponseRecorder{}, req, r)
			resp := httptest.NewRecorder()
			result.WriteResponse(resp, req)
			return resp
		}

		Convey("handle refresh token", func() {
			Convey("success", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid"},
						InitialTokenHash: refreshTokenHash,
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerUser,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerUser,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"user-id"},
					Period:         time.Minute,
					Burst:          60,
					Enabled:        true,
				}).Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						result := &handler.PrepareUserAccessGrantByRefreshTokenResult{
							// The value is unimportant.
							PreparationResult: nil,
						}
						if options.ShouldRotateRefreshToken {
							result.RotateRefreshTokenResult = &oauth.RotateRefreshTokenResult{
								Token: "new-refresh-token",
							}
						}

						return result, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
					}, nil
				})

				event := access.NewEvent(clock.NowUTC(), "1.2.3.4", "UA")
				offlineGrantService.EXPECT().AccessOfflineGrant(gomock.Any(), "offline-grant-id", refreshTokenHash, &event, offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				offlineGrants.EXPECT().UpdateOfflineGrantDeviceInfo(gomock.Any(), "offline-grant-id", gomock.Any(), offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
			})

			Convey("should rotate refresh token if enabled", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
					RefreshTokenRotationEnabled: true,
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid"},
						InitialTokenHash: refreshTokenHash,
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						result := &handler.PrepareUserAccessGrantByRefreshTokenResult{
							// The value is unimportant.
							PreparationResult: nil,
						}
						if options.ShouldRotateRefreshToken {
							result.RotateRefreshTokenResult = &oauth.RotateRefreshTokenResult{
								GrantID: "grant-id",
								Token:   "new-refresh-token",
							}
						}

						return result, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
					}, nil
				})

				event := access.NewEvent(clock.NowUTC(), "1.2.3.4", "UA")
				offlineGrantService.EXPECT().AccessOfflineGrant(gomock.Any(), "offline-grant-id", refreshTokenHash, &event, offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				offlineGrants.EXPECT().UpdateOfflineGrantDeviceInfo(gomock.Any(), "offline-grant-id", gomock.Any(), offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["refresh_token"], ShouldEqual, "grant-id.new-refresh-token")
			})

			Convey("should not rotate refresh token if disabled", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
					RefreshTokenRotationEnabled: false,
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid"},
						InitialTokenHash: refreshTokenHash,
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						result := &handler.PrepareUserAccessGrantByRefreshTokenResult{
							// The value is unimportant.
							PreparationResult: nil,
						}
						if options.ShouldRotateRefreshToken {
							result.RotateRefreshTokenResult = &oauth.RotateRefreshTokenResult{
								Token: "new-refresh-token",
							}
						}

						return result, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
					}, nil
				})

				event := access.NewEvent(clock.NowUTC(), "1.2.3.4", "UA")
				offlineGrantService.EXPECT().AccessOfflineGrant(gomock.Any(), "offline-grant-id", refreshTokenHash, &event, offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				offlineGrants.EXPECT().UpdateOfflineGrantDeviceInfo(gomock.Any(), "offline-grant-id", gomock.Any(), offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body, ShouldNotContainKey, "refresh_token")
			})

			// Revocation: the access policy is re-read on every issuance, not
			// only when the grant is created. See
			// docs/specs/api-resource.md § Revocation.
			Convey("resource-bound refresh, Resource level revoked: invalid_target, and the offline grant is untouched", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid", "read:orders"},
						InitialTokenHash: refreshTokenHash,
						ResourceURI:      "https://api.example.com/orders",
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				// app-id is static first-party (ApplicationType unset,
				// IsDynamic false); the Resource allows no category, so the
				// service reports it as not found and the refresh fails
				// closed.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(nil, resourcescope.ErrResourceNotFound)

				// The access policy is checked before any of PrepareIDToken,
				// AccessOfflineGrant, UpdateOfflineGrantDeviceInfo or
				// TokenService.PrepareUserAccessGrantByRefreshToken -- none
				// of them has an EXPECT set, so gomock fails the test if any
				// of them is called.
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_target")
			})

			Convey("resource-bound refresh, Scope level revoked: the resource scope is dropped, OIDC scopes and response scope survive", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid", "read:orders"},
						InitialTokenHash: refreshTokenHash,
						ResourceURI:      "https://api.example.com/orders",
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				// The Resource still allows the category; its Scope
				// "read:orders" no longer does, so the service filters it
				// out before returning -- the two-level check.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(&resourcescope.Resource{
						ID:          "resource-id",
						ResourceURI: "https://api.example.com/orders",
						AccessPolicy: model.AccessPolicy{
							AllowStaticFirstPartyClientAccess: true,
						},
					}, nil)
				resourceAccessPolicyService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "resource-id", gomock.Any()).
					Return(nil, nil, nil) // read:orders access_policy cleared, filtered out by the service

				var capturedScopes []string
				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						capturedScopes = options.Scopes
						return &handler.PrepareUserAccessGrantByRefreshTokenResult{
							PreparationResult: nil,
						}, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
						Scopes:    capturedScopes,
					}, nil
				})

				event := access.NewEvent(clock.NowUTC(), "1.2.3.4", "UA")
				offlineGrantService.EXPECT().AccessOfflineGrant(gomock.Any(), "offline-grant-id", refreshTokenHash, &event, offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				offlineGrants.EXPECT().UpdateOfflineGrantDeviceInfo(gomock.Any(), "offline-grant-id", gomock.Any(), offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)

				// The grant itself keeps read:orders -- only the issued
				// token dropped it.
				So(capturedScopes, ShouldResemble, []string{"openid"})
				So(offlineGrant.RefreshTokens[0].Scopes, ShouldResemble, []string{"openid", "read:orders"})

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["scope"], ShouldEqual, "openid")
			})

			Convey("resource-bound refresh, re-enabling a cleared Scope key restores it on the next issuance", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
					RedirectURIs: []string{
						"https://example.com/",
					},
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}
				refreshTokenHash := "hash1"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-id",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-id",
						Scopes:           []string{"openid", "read:orders"},
						InitialTokenHash: refreshTokenHash,
						ResourceURI:      "https://api.example.com/orders",
					}},
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				// Unlike the previous case, the Scope's key is set again.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(&resourcescope.Resource{
						ID:          "resource-id",
						ResourceURI: "https://api.example.com/orders",
						AccessPolicy: model.AccessPolicy{
							AllowStaticFirstPartyClientAccess: true,
						},
					}, nil)
				readOrders := []*resourcescope.Scope{
					{Scope: "read:orders", AccessPolicy: model.AccessPolicy{AllowStaticFirstPartyClientAccess: true}},
				}
				resourceAccessPolicyService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "resource-id", gomock.Any()).
					Return(readOrders, readOrders, nil)

				var capturedScopes []string
				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						capturedScopes = options.Scopes
						return &handler.PrepareUserAccessGrantByRefreshTokenResult{
							PreparationResult: nil,
						}, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
						Scopes:    capturedScopes,
					}, nil
				})

				event := access.NewEvent(clock.NowUTC(), "1.2.3.4", "UA")
				offlineGrantService.EXPECT().AccessOfflineGrant(gomock.Any(), "offline-grant-id", refreshTokenHash, &event, offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				offlineGrants.EXPECT().UpdateOfflineGrantDeviceInfo(gomock.Any(), "offline-grant-id", gomock.Any(), offlineGrant.ExpireAtForResolvedSession).Return(offlineGrant, nil)
				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
				So(capturedScopes, ShouldResemble, []string{"openid", "read:orders"})
			})

			Convey("rate limited", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID: "app-id",
				}
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"refresh_token"}
				r["client_id"] = []string{"app-id"}
				r["refresh_token"] = []string{"asdf"}

				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "asdf").Times(0)

				spec := ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), spec).Return(ratelimit.NewFailedReservation(spec), nil)

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 429)

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "x_rate_limited")
				So(body["error_description"], ShouldEqual, "rate limit exceeded, please try again later.")
			})
		})

		Convey("handle authorization_code", func() {
			Convey("issues an access token without a refresh token when offline_access is not requested", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeSPA,
					RedirectURIs: []string{
						"https://example.com/",
					},
				}

				verifier := pkce.GenerateS256Verifier()

				authzRequest := protocol.AuthorizationRequest{
					"client_id":             "app-id",
					"redirect_uri":          "https://example.com/",
					"scope":                 "some_scope",
					"code_challenge":        verifier.Challenge(),
					"code_challenge_method": "S256",
				}
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI:          "https://example.com/",
					AuthorizationRequest: authzRequest,
					ExpireAt:             clock.NowUTC().Add(time.Hour),
				}
				codeHash := oauth.HashToken("the-code")
				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), codeGrant).Return(nil)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&oidc.UIInfo{}, nil, nil)

				authz := &oauth.Authorization{
					ID:                "authz-id",
					ClientID:          "app-id",
					UserID:            "user-id",
					ScopesByResources: map[string][]string{oauth.AuthorizationProjectScopesKey: {"some_scope"}},
				}
				authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(authz, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerUser,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerUser,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"user-id"},
					Period:         time.Minute,
					Burst:          60,
					Enabled:        true,
				}).Return(nil, nil)

				issuedOfflineGrant := &oauth.OfflineGrant{
					ID:    "offline-grant-id",
					Attrs: *session.NewAttrs("user-id"),
				}
				tokenService.EXPECT().IssueOfflineGrant(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(issuedOfflineGrant, "", nil)

				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						return &handler.PrepareUserAccessGrantByRefreshTokenResult{
							// The value is unimportant.
							PreparationResult: nil,
						}, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
					}, nil
				})

				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"app-id"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://example.com/"}
				r["code_verifier"] = []string{verifier.CodeVerifier}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["access_token"], ShouldEqual, "access-token")
				So(body, ShouldNotContainKey, "refresh_token")
			})

			// A code from an Authentication Flow has no redirect URI and always
			// has a PKCE challenge. See docs/specs/oidc.md § Code from an Authentication Flow.
			Convey("code from an Authentication Flow", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeNative,
				}
				clientResolver.ClientConfigs["confidential"] = &config.OAuthClientConfig{
					ClientID:        "confidential",
					ApplicationType: config.OAuthClientApplicationTypeConfidential,
				}
				secret, err := jwk.FromRaw([]byte("the-secret"))
				So(err, ShouldBeNil)
				keySet := jwk.NewSet()
				_ = keySet.AddKey(secret)
				h.OAuthClientCredentials = &config.OAuthClientCredentials{
					Items: []config.OAuthClientCredentialsItem{{
						ClientID:                     "confidential",
						OAuthClientCredentialsKeySet: config.OAuthClientCredentialsKeySet{Set: keySet},
					}},
				}

				verifier := pkce.GenerateS256Verifier()
				newCodeGrant := func(clientID string) *oauth.CodeGrant {
					return &oauth.CodeGrant{
						AppID:           appID,
						AuthorizationID: "authz-id",
						AuthenticationInfo: authenticationinfo.T{
							UserID: "user-id",
						},
						RedirectURI: "",
						AuthorizationRequest: protocol.AuthorizationRequest{
							"client_id":             clientID,
							"scope":                 "some_scope",
							"code_challenge":        verifier.Challenge(),
							"code_challenge_method": "S256",
						},
						ExpireAt: clock.NowUTC().Add(time.Hour),
					}
				}
				expectIPRateLimit := func() {
					rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
						Name:           ratelimit.OAuthTokenPerIP,
						RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
						RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
						Arguments:      []string{"1.2.3.4"},
						Period:         time.Minute,
						Burst:          120,
						Enabled:        true,
					}).Return(nil, nil)
				}
				newRequest := func(clientID string) protocol.TokenRequest {
					r := protocol.TokenRequest{}
					r["grant_type"] = []string{"authorization_code"}
					r["client_id"] = []string{clientID}
					r["code"] = []string{"the-code"}
					return r
				}
				codeHash := oauth.HashToken("the-code")

				Convey("exchanges with the verifier and no redirect_uri", func() {
					codeGrant := newCodeGrant("app-id")
					codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
					codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), codeGrant).Return(nil)
					uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
						Return(&oidc.UIInfo{}, nil, nil)
					authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(&oauth.Authorization{
						ID:                "authz-id",
						ClientID:          "app-id",
						UserID:            "user-id",
						ScopesByResources: map[string][]string{oauth.AuthorizationProjectScopesKey: {"some_scope"}},
					}, nil)
					expectIPRateLimit()
					rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
						Name:           ratelimit.OAuthTokenPerUser,
						RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerUser,
						RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
						Arguments:      []string{"user-id"},
						Period:         time.Minute,
						Burst:          60,
						Enabled:        true,
					}).Return(nil, nil)
					tokenService.EXPECT().IssueOfflineGrant(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
						Return(&oauth.OfflineGrant{ID: "offline-grant-id", Attrs: *session.NewAttrs("user-id")}, "", nil)
					tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).
						Return(&handler.PrepareUserAccessGrantByRefreshTokenResult{}, nil)
					accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).
						Return(&oauth.IssueAccessGrantResult{Token: "access-token", TokenType: "Bearer", ExpiresIn: 300}, nil)

					r := newRequest("app-id")
					r["code_verifier"] = []string{verifier.CodeVerifier}
					res := handle(context.Background(), req, r)
					So(res.Result().StatusCode, ShouldEqual, 200)

					var body map[string]any
					So(json.Unmarshal(res.Body.Bytes(), &body), ShouldBeNil)
					So(body["access_token"], ShouldEqual, "access-token")
				})

				Convey("rejects a redirect_uri", func() {
					codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(newCodeGrant("app-id"), nil)
					codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), gomock.Any()).Times(0)
					uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
						Return(&oidc.UIInfo{}, nil, nil)
					expectIPRateLimit()

					r := newRequest("app-id")
					r["code_verifier"] = []string{verifier.CodeVerifier}
					r["redirect_uri"] = []string{"https://example.com/"}
					res := handle(context.Background(), req, r)
					So(res.Result().StatusCode, ShouldEqual, 400)

					var body map[string]any
					So(json.Unmarshal(res.Body.Bytes(), &body), ShouldBeNil)
					So(body["error"], ShouldEqual, "invalid_request")
				})

				Convey("a confidential client still needs the verifier", func() {
					codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(newCodeGrant("confidential"), nil)
					codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), gomock.Any()).Times(0)
					uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
						Return(&oidc.UIInfo{}, nil, nil)
					expectIPRateLimit()

					r := newRequest("confidential")
					r["client_secret"] = []string{"the-secret"}
					res := handle(context.Background(), req, r)
					So(res.Result().StatusCode, ShouldEqual, 400)

					var body map[string]any
					So(json.Unmarshal(res.Body.Bytes(), &body), ShouldBeNil)
					So(body["error"], ShouldEqual, "invalid_grant")
				})
			})

			// Revocation: the access policy is re-read on every issuance,
			// not only when the authorization code is exchanged. See
			// docs/specs/api-resource.md § Revocation.
			Convey("resource-bound exchange, Resource level revoked: invalid_target before any offline grant is created", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeSPA,
					RedirectURIs: []string{
						"https://example.com/",
					},
				}

				verifier := pkce.GenerateS256Verifier()

				authzRequest := protocol.AuthorizationRequest{
					"client_id":             "app-id",
					"redirect_uri":          "https://example.com/",
					"scope":                 "openid read:orders",
					"resource":              "https://api.example.com/orders",
					"code_challenge":        verifier.Challenge(),
					"code_challenge_method": "S256",
				}
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI:          "https://example.com/",
					AuthorizationRequest: authzRequest,
					ExpireAt:             clock.NowUTC().Add(time.Hour),
				}
				codeHash := oauth.HashToken("the-code")
				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), codeGrant).Return(nil)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&oidc.UIInfo{}, nil, nil)

				authz := &oauth.Authorization{
					ID:       "authz-id",
					ClientID: "app-id",
					UserID:   "user-id",
					ScopesByResources: map[string][]string{
						oauth.AuthorizationProjectScopesKey: {"openid"},
						"resource-id":                       {"read:orders"},
					},
				}
				authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(authz, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)

				// app-id is static first-party; the Resource allows no
				// category, so the service reports it as not found and the
				// exchange must fail closed, before TokenService.IssueOfflineGrant
				// or PrepareUserAccessGrantByRefreshToken -- neither has an
				// EXPECT set, so gomock fails the test if either is called.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(nil, resourcescope.ErrResourceNotFound)

				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"app-id"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://example.com/"}
				r["code_verifier"] = []string{verifier.CodeVerifier}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 400)

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_target")
			})

			Convey("resource-bound exchange, Scope level revoked: the resource scope is dropped from the issued token", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeSPA,
					RedirectURIs: []string{
						"https://example.com/",
					},
				}

				verifier := pkce.GenerateS256Verifier()

				authzRequest := protocol.AuthorizationRequest{
					"client_id":             "app-id",
					"redirect_uri":          "https://example.com/",
					"scope":                 "openid read:orders",
					"resource":              "https://api.example.com/orders",
					"code_challenge":        verifier.Challenge(),
					"code_challenge_method": "S256",
				}
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI:          "https://example.com/",
					AuthorizationRequest: authzRequest,
					ExpireAt:             clock.NowUTC().Add(time.Hour),
				}
				codeHash := oauth.HashToken("the-code")
				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), codeGrant).Return(nil)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&oidc.UIInfo{}, nil, nil)

				authz := &oauth.Authorization{
					ID:       "authz-id",
					ClientID: "app-id",
					UserID:   "user-id",
					ScopesByResources: map[string][]string{
						oauth.AuthorizationProjectScopesKey: {"openid"},
						"resource-id":                       {"read:orders"},
					},
				}
				authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(authz, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)

				// The Resource still allows the category; its Scope
				// "read:orders" no longer does, so the service filters it
				// out before returning -- the two-level check.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(&resourcescope.Resource{
						ID:          "resource-id",
						ResourceURI: "https://api.example.com/orders",
						AccessPolicy: model.AccessPolicy{
							AllowStaticFirstPartyClientAccess: true,
						},
					}, nil)
				resourceAccessPolicyService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "resource-id", gomock.Any()).
					Return(nil, nil, nil) // read:orders access_policy cleared, filtered out by the service

				issuedOfflineGrant := &oauth.OfflineGrant{
					ID:    "offline-grant-id",
					Attrs: *session.NewAttrs("user-id"),
				}
				tokenService.EXPECT().IssueOfflineGrant(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(issuedOfflineGrant, "", nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				var capturedScopes []string
				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						capturedScopes = options.Scopes
						return &handler.PrepareUserAccessGrantByRefreshTokenResult{
							PreparationResult: nil,
						}, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
						Scopes:    capturedScopes,
					}, nil
				})

				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"app-id"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://example.com/"}
				r["code_verifier"] = []string{verifier.CodeVerifier}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
				So(capturedScopes, ShouldResemble, []string{"openid"})

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["scope"], ShouldEqual, "openid")
			})

			Convey("resource-bound exchange, everything still allowed: the issued token keeps the resource scope", func() {
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeSPA,
					RedirectURIs: []string{
						"https://example.com/",
					},
				}

				verifier := pkce.GenerateS256Verifier()

				authzRequest := protocol.AuthorizationRequest{
					"client_id":             "app-id",
					"redirect_uri":          "https://example.com/",
					"scope":                 "openid read:orders",
					"resource":              "https://api.example.com/orders",
					"code_challenge":        verifier.Challenge(),
					"code_challenge_method": "S256",
				}
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI:          "https://example.com/",
					AuthorizationRequest: authzRequest,
					ExpireAt:             clock.NowUTC().Add(time.Hour),
				}
				codeHash := oauth.HashToken("the-code")
				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), codeGrant).Return(nil)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&oidc.UIInfo{}, nil, nil)

				authz := &oauth.Authorization{
					ID:       "authz-id",
					ClientID: "app-id",
					UserID:   "user-id",
					ScopesByResources: map[string][]string{
						oauth.AuthorizationProjectScopesKey: {"openid"},
						"resource-id":                       {"read:orders"},
					},
				}
				authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(authz, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)

				// Unlike the previous case, the Scope's key is still set.
				resourceAccessPolicyService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com/orders", gomock.Any()).
					Return(&resourcescope.Resource{
						ID:          "resource-id",
						ResourceURI: "https://api.example.com/orders",
						AccessPolicy: model.AccessPolicy{
							AllowStaticFirstPartyClientAccess: true,
						},
					}, nil)
				readOrders := []*resourcescope.Scope{
					{Scope: "read:orders", AccessPolicy: model.AccessPolicy{AllowStaticFirstPartyClientAccess: true}},
				}
				resourceAccessPolicyService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "resource-id", gomock.Any()).
					Return(readOrders, readOrders, nil)

				issuedOfflineGrant := &oauth.OfflineGrant{
					ID:    "offline-grant-id",
					Attrs: *session.NewAttrs("user-id"),
				}
				tokenService.EXPECT().IssueOfflineGrant(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(issuedOfflineGrant, "", nil)

				idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Return(&oidc.PrepareIDTokenResult{}, nil)
				idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Return("id-token", nil)

				var capturedScopes []string
				tokenService.EXPECT().PrepareUserAccessGrantByRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, options handler.PrepareUserAccessGrantByRefreshTokenOptions) (*handler.PrepareUserAccessGrantByRefreshTokenResult, error) {
						capturedScopes = options.Scopes
						return &handler.PrepareUserAccessGrantByRefreshTokenResult{
							PreparationResult: nil,
						}, nil
					})
				accessTokenEncoding.EXPECT().MakeUserAccessTokenFromPreparationResult(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, options oauth.MakeUserAccessTokenFromPreparationOptions) (*oauth.IssueAccessGrantResult, error) {
					return &oauth.IssueAccessGrantResult{
						Token:     "access-token",
						TokenType: "Bearer",
						ExpiresIn: 300,
						Scopes:    capturedScopes,
					}, nil
				})

				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"app-id"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://example.com/"}
				r["code_verifier"] = []string{verifier.CodeVerifier}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 200)
				So(capturedScopes, ShouldResemble, []string{"openid", "read:orders"})
			})

			Convey("a rate limited exchange does not consume the code", func() {
				// The user being throttled is the legitimate client. It has to
				// be able to retry the exchange rather than restart the whole
				// login, so the rate limit is checked while the code is still
				// intact.
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["app-id"] = &config.OAuthClientConfig{
					ClientID:        "app-id",
					ApplicationType: config.OAuthClientApplicationTypeSPA,
					RedirectURIs:    []string{"https://example.com/"},
				}

				verifier := pkce.GenerateS256Verifier()
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI: "https://example.com/",
					AuthorizationRequest: protocol.AuthorizationRequest{
						"client_id":             "app-id",
						"redirect_uri":          "https://example.com/",
						"scope":                 "some_scope",
						"code_challenge":        verifier.Challenge(),
						"code_challenge_method": "S256",
					},
					ExpireAt: clock.NowUTC().Add(time.Hour),
				}

				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), oauth.HashToken("the-code")).Return(codeGrant, nil)
				// The code must survive: the rate limit is checked before the
				// code is spent, so ConsumeCodeGrant is never reached.
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), gomock.Any()).Times(0)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					AnyTimes().Return(&oidc.UIInfo{}, nil, nil)

				authorizations.EXPECT().GetByID(gomock.Any(), "authz-id").Return(&oauth.Authorization{
					ID:                "authz-id",
					ClientID:          "app-id",
					UserID:            "user-id",
					ScopesByResources: map[string][]string{oauth.AuthorizationProjectScopesKey: {"some_scope"}},
				}, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)

				perUser := ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerUser,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerUser,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"user-id"},
					Period:         time.Minute,
					Burst:          60,
					Enabled:        true,
				}
				rateLimiter.EXPECT().Allow(gomock.Any(), perUser).Return(ratelimit.NewFailedReservation(perUser), nil)

				// No tokens may be issued.
				tokenService.EXPECT().IssueOfflineGrant(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"app-id"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://example.com/"}
				r["code_verifier"] = []string{verifier.CodeVerifier}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 429)

				var body map[string]any
				err := json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "x_rate_limited")

				// ConsumeCodeGrant not being called is asserted by the mock's
				// Times(0) expectation above.
			})

			Convey("rejects a code issued to another client", func() {
				// Client A initiates the flow and the code is issued to it.
				// Client B is a different confidential client in the same project,
				// authenticating with its own valid secret. Without the client
				// binding check, B redeems A's code and receives tokens for A's
				// user, because none of the other guards catch it:
				// the redirect URI is compared only against the value stored on
				// the grant, and PKCE is skipped for a confidential client when
				// the code carries no code_challenge.
				req, _ := http.NewRequest("POST", "/token", nil)
				clientResolver.ClientConfigs["client-a"] = &config.OAuthClientConfig{
					ClientID:        "client-a",
					ApplicationType: config.OAuthClientApplicationTypeConfidential,
					RedirectURIs: []string{
						"https://client-a.example.com/",
					},
				}
				clientResolver.ClientConfigs["client-b"] = &config.OAuthClientConfig{
					ClientID:        "client-b",
					ApplicationType: config.OAuthClientApplicationTypeConfidential,
					RedirectURIs: []string{
						"https://client-b.example.com/",
					},
				}

				clientBSecret, err := jwk.FromRaw([]byte("client-b-secret"))
				So(err, ShouldBeNil)
				clientBKeySet := jwk.NewSet()
				_ = clientBKeySet.AddKey(clientBSecret)
				h.OAuthClientCredentials = &config.OAuthClientCredentials{
					Items: []config.OAuthClientCredentialsItem{
						{
							ClientID:                     "client-b",
							OAuthClientCredentialsKeySet: config.OAuthClientCredentialsKeySet{Set: clientBKeySet},
						},
					},
				}

				// No code_challenge, so PKCE is skipped for a confidential client.
				authzRequest := protocol.AuthorizationRequest{
					"client_id":    "client-a",
					"redirect_uri": "https://client-a.example.com/",
					"scope":        "some_scope",
				}
				codeGrant := &oauth.CodeGrant{
					AppID:           appID,
					AuthorizationID: "authz-id",
					AuthenticationInfo: authenticationinfo.T{
						UserID: "user-id",
					},
					RedirectURI:          "https://client-a.example.com/",
					AuthorizationRequest: authzRequest,
					ExpireAt:             clock.NowUTC().Add(time.Hour),
				}
				codeHash := oauth.HashToken("the-code")
				codeGrants.EXPECT().GetCodeGrant(gomock.Any(), codeHash).Return(codeGrant, nil)
				// The code must not be consumed by the failed attempt.
				codeGrants.EXPECT().ConsumeCodeGrant(gomock.Any(), gomock.Any()).Times(0)

				uiInfoResolver.EXPECT().ResolveForAuthorizationEndpoint(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&oidc.UIInfo{}, nil, nil)

				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)

				// Client B echoes the redirect URI stored on the code and
				// authenticates with its own secret.
				r := protocol.TokenRequest{}
				r["grant_type"] = []string{"authorization_code"}
				r["client_id"] = []string{"client-b"}
				r["client_secret"] = []string{"client-b-secret"}
				r["code"] = []string{"the-code"}
				r["redirect_uri"] = []string{"https://client-a.example.com/"}

				ctx := context.Background()
				res := handle(ctx, req, r)
				So(res.Result().StatusCode, ShouldEqual, 400)

				var body map[string]any
				err = json.Unmarshal(res.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_grant")
				So(body, ShouldNotContainKey, "access_token")
				So(body, ShouldNotContainKey, "refresh_token")
			})
		})

		Convey("token exchange: pre-authenticated-url-token", func() {
			req, _ := http.NewRequest("POST", "/token", nil)
			clientID1 := "client-id-1"
			clientID2 := "client-id-2"
			clientResolver.ClientConfigs[clientID1] = &config.OAuthClientConfig{
				ClientID: clientID1,
				RedirectURIs: []string{
					"https://example.com/",
				},
			}
			// nolint:gosec
			testDeviceSecret := "TEST_DEVICE_SECRET"
			testOfflineGrantID := "TEST_SESSION_ID"
			testIdToken := "TEST_ID_TOKEN"
			testUserId := "TEST_USER_ID"
			testScopes := []string{
				"openid",
				oauth.OfflineAccess,
				oauth.DeviceSSOScope,
				oauth.PreAuthenticatedURLScope,
			}
			dsHash := oauth.HashToken(testDeviceSecret)
			testOfflineGrant := &oauth.OfflineGrant{
				AppID:            appID,
				ID:               testOfflineGrantID,
				Attrs:            *session.NewAttrs(testUserId),
				InitialClientID:  clientID2,
				DeviceSecretHash: dsHash,
				RefreshTokens: []oauth.OfflineGrantRefreshToken{{
					ClientID: clientID2,
					Scopes:   testScopes,
				}},
			}
			rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
				Name:           ratelimit.OAuthTokenPerIP,
				RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
				RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
				Arguments:      []string{"1.2.3.4"},
				Period:         time.Minute,
				Burst:          120,
				Enabled:        true,
			}).Return(nil, nil)
			rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
				Name:           ratelimit.OAuthTokenPerUser,
				RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerUser,
				RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
				Arguments:      []string{testUserId},
				Period:         time.Minute,
				Burst:          60,
				Enabled:        true,
			}).Return(nil, nil)
			offlineGrantService.EXPECT().GetOfflineGrant(gomock.Any(), testOfflineGrantID).
				AnyTimes().
				Return(testOfflineGrant, nil)
			sid := oauth.EncodeSID(testOfflineGrant)
			mockIdToken := jwt.New()
			_ = mockIdToken.Set("iss", origin)
			_ = mockIdToken.Set("sid", sid)
			_ = mockIdToken.Set("ds_hash", dsHash)
			idTokenIssuer.EXPECT().VerifyIDToken(testIdToken).
				Return(mockIdToken, nil).
				Times(1)

			testAuthz := &oauth.Authorization{
				ClientID:          clientID1,
				UserID:            testUserId,
				ScopesByResources: map[string][]string{oauth.AuthorizationProjectScopesKey: testScopes},
			}
			authorizations.EXPECT().CheckAndGrant(gomock.Any(), clientID1, testUserId, "", gomock.InAnyOrder(testScopes)).
				AnyTimes().
				Return(testAuthz, nil)

			// nolint:gosec
			expectedPreAuthenticatedURLToken := "TEST_PRE_AUTHENTICATED_URL_TOKEN"
			expectedPreAuthenticatedURLTokenHash := oauth.HashToken(expectedPreAuthenticatedURLToken)
			expectedPreAuthenticatedURLTokenType := "Bearer"
			expectedPreAuthenticatedURLTokenExpiresIn := 1234

			issuePreAuthenticatedURLTokenResult := &handler.IssuePreAuthenticatedURLTokenResult{
				Token:     expectedPreAuthenticatedURLToken,
				TokenHash: expectedPreAuthenticatedURLTokenHash,
				TokenType: expectedPreAuthenticatedURLTokenType,
				ExpiresIn: expectedPreAuthenticatedURLTokenExpiresIn,
			}
			preAuthenticatedURLService.EXPECT().
				// TODO: Implement a stricter matcher
				IssuePreAuthenticatedURLToken(gomock.Any(), gomock.AssignableToTypeOf((*handler.IssuePreAuthenticatedURLTokenOptions)(nil))).
				Times(1).
				Return(issuePreAuthenticatedURLTokenResult, nil)

			offlineGrants.EXPECT().UpdateOfflineGrantDeviceSecretHash(gomock.Any(), testOfflineGrantID, gomock.Any(), gomock.Any(), gomock.Any()).
				AnyTimes().
				Return(testOfflineGrant, nil)

			expectedNewIdToken := "NEW_ID_TOKEN"
			idTokenIssuer.EXPECT().PrepareIDToken(gomock.Any(), gomock.Any()).Times(1).Return(&oidc.PrepareIDTokenResult{}, nil)
			idTokenIssuer.EXPECT().MakeIDTokenFromPreparationResult(gomock.Any(), gomock.Any()).Times(1).Return(expectedNewIdToken, nil)

			newDeviceSecret := "newdevicesecret"
			tokenService.EXPECT().IssueDeviceSecret(gomock.Any(), gomock.Any()).Times(1).Return("newdshash").Do(func(ctx context.Context, resp protocol.TokenResponse) {
				resp.DeviceSecret(newDeviceSecret)
			})

			request := protocol.TokenRequest{
				"client_id":            []string{clientID1},
				"grant_type":           []string{"urn:ietf:params:oauth:grant-type:token-exchange"},
				"requested_token_type": []string{"urn:authgear:params:oauth:token-type:pre-authenticated-url-token"},
				"audience":             []string{"http://accounts.example.com"},
				"subject_token_type":   []string{"urn:ietf:params:oauth:token-type:id_token"},
				"subject_token":        []string{testIdToken},
				"actor_token_type":     []string{"urn:x-oath:params:oauth:token-type:device-secret"},
				"actor_token":          []string{testDeviceSecret},
			}
			ctx := context.Background()
			resp := handle(ctx, req, request)

			So(resp.Result().StatusCode, ShouldEqual, 200)
			var body map[string]any
			err := json.Unmarshal(resp.Body.Bytes(), &body)
			So(err, ShouldBeNil)

			So(body["access_token"], ShouldEqual, expectedPreAuthenticatedURLToken)
			So(body["device_secret"], ShouldEqual, newDeviceSecret)
			So(body["expires_in"], ShouldEqual, expectedPreAuthenticatedURLTokenExpiresIn)
			So(body["id_token"], ShouldEqual, expectedNewIdToken)
			So(body["issued_token_type"], ShouldEqual, "urn:authgear:params:oauth:token-type:pre-authenticated-url-token")
			So(body["token_type"], ShouldEqual, expectedPreAuthenticatedURLTokenType)
		})

		Convey("client_credentials flow", func() {
			clientID := "client-cred-client"
			resourceURI := "https://api.example.com/resource"
			resourceID := "resource-id-1"
			allowedScopes := []*resourcescope.Scope{
				{ID: "scope-id-1", ResourceID: resourceID, Scope: "read"},
				{ID: "scope-id-2", ResourceID: resourceID, Scope: "write"},
			}
			clientResolver.ClientConfigs[clientID] = &config.OAuthClientConfig{
				ClientID: clientID,
				// m2m, not confidential: confidential clients can no
				// longer use client_credentials (see
				// OAuthClientApplicationType.IsClientCredentialsFlowAllowed).
				ApplicationType:     config.OAuthClientApplicationTypeM2M,
				AccessTokenLifetime: config.DurationSeconds(3600),
				IssueJWTAccessToken: true,
			}

			// Mock the client secret for the client
			key, err := jwk.FromRaw([]byte("supersecret"))
			if err != nil {
				t.Fatalf("failed to create jwk: %v", err)
			}
			keySet := jwk.NewSet()
			_ = keySet.AddKey(key)
			h.OAuthClientCredentials = &config.OAuthClientCredentials{
				Items: []config.OAuthClientCredentialsItem{
					{
						ClientID:                     clientID,
						OAuthClientCredentialsKeySet: config.OAuthClientCredentialsKeySet{Set: keySet},
					},
				},
			}

			resource := &resourcescope.Resource{
				ID:          resourceID,
				ResourceURI: resourceURI,
			}
			Convey("success", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)

				accessToken := "access-token-123"
				tokenService.EXPECT().IssueClientCredentialsAccessToken(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts handler.ClientCredentialsAccessTokenOptions, resp protocol.TokenResponse) error {
						resp.AccessToken(accessToken)
						resp.TokenType("Bearer")
						resp.ExpiresIn(3600)
						resp.Scope("read write")
						return nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["access_token"], ShouldEqual, accessToken)
				So(body["token_type"], ShouldEqual, "Bearer")
				So(body["expires_in"], ShouldEqual, 3600)
				So(body["scope"], ShouldEqual, "read write")
			})

			Convey("request for subset of scopes", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)
				clientResourceScopeService.EXPECT().ListResourceScopes(gomock.Any(), resourceID).Return(allowedScopes, nil)

				accessToken := "access-token-123"
				tokenService.EXPECT().IssueClientCredentialsAccessToken(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts handler.ClientCredentialsAccessTokenOptions, resp protocol.TokenResponse) error {
						resp.AccessToken(accessToken)
						resp.TokenType("Bearer")
						resp.ExpiresIn(3600)
						resp.Scope(strings.Join(opts.Scopes, " "))
						return nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
					"scope":         []string{"read"},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["access_token"], ShouldEqual, accessToken)
				So(body["token_type"], ShouldEqual, "Bearer")
				So(body["expires_in"], ShouldEqual, 3600)
				So(body["scope"], ShouldEqual, "read")
			})

			Convey("drops built-in scopes and resource scopes not associated with the client", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)
				clientResourceScopeService.EXPECT().ListResourceScopes(gomock.Any(), resourceID).Return(append(
					slices.Clone(allowedScopes),
					&resourcescope.Scope{ID: "scope-id-3", ResourceID: resourceID, Scope: "delete"},
				), nil)

				tokenService.EXPECT().IssueClientCredentialsAccessToken(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts handler.ClientCredentialsAccessTokenOptions, resp protocol.TokenResponse) error {
						resp.AccessToken("access-token-123")
						resp.TokenType("Bearer")
						resp.ExpiresIn(3600)
						resp.Scope(strings.Join(opts.Scopes, " "))
						return nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
					"scope":         []string{"openid read delete"},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["scope"], ShouldEqual, "read")
			})

			Convey("request for invalid scopes", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)
				clientResourceScopeService.EXPECT().ListResourceScopes(gomock.Any(), resourceID).Return(allowedScopes, nil)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
					"scope":         []string{"admin"},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_scope")
				So(body["error_description"], ShouldEqual, "unknown scope: admin")
			})

			Convey("request for invalid resource", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(nil, resourcescope.ErrResourceNotFound)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_target")
				So(body["error_description"], ShouldEqual, "resource not found")
			})

			Convey("request for resource not associated with client", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, resourcescope.ErrResourceNotAssociatedWithClient)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{resourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_target")
				So(body["error_description"], ShouldEqual, "client is not associated with the resource")
			})

			Convey("resource uri prefixed with public origin is blocked", func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
				issuerResourceURI := origin + "/some-resource"
				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"client_secret": []string{"supersecret"},
					"resource":      []string{issuerResourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_target")
				So(body["error_description"], ShouldEqual, "resource URI must not be a prefixed by authgear endpoint")
			})
		})

		Convey("confidential client requesting client_credentials is unauthorized_client", func() {
			// The grant-type gate in doHandleWithTx rejects this before any
			// of handleClientCredentials' own checks run -- none of those
			// services has an EXPECT set, so gomock fails the test if any
			// of them is called.
			clientID := "confidential-client"
			clientResolver.ClientConfigs[clientID] = &config.OAuthClientConfig{
				ClientID:        clientID,
				ApplicationType: config.OAuthClientApplicationTypeConfidential,
			}
			rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)

			req, _ := http.NewRequest("POST", "/token", nil)
			r := protocol.TokenRequest{
				"grant_type":    []string{"client_credentials"},
				"client_id":     []string{clientID},
				"client_secret": []string{"whatever"},
				"resource":      []string{"https://api.example.com/resource"},
			}
			ctx := context.Background()
			resp := handle(ctx, req, r)

			So(resp.Result().StatusCode, ShouldEqual, 400)
			var body map[string]any
			err := json.Unmarshal(resp.Body.Bytes(), &body)
			So(err, ShouldBeNil)
			So(body["error"], ShouldEqual, "unauthorized_client")
		})

		Convey("client authentication via HTTP Basic auth (client_secret_basic)", func() {
			clientID := "basic-auth-client"
			resourceURI := "https://api.example.com/resource"
			resourceID := "resource-id-1"
			allowedScopes := []*resourcescope.Scope{
				{ID: "scope-id-1", ResourceID: resourceID, Scope: "read"},
			}
			clientResolver.ClientConfigs[clientID] = &config.OAuthClientConfig{
				ClientID: clientID,
				// m2m, not confidential -- see the same note in the
				// "client_credentials flow" Convey above. This test's own
				// purpose (client_secret_basic credential extraction) is
				// unaffected by which client type carries it.
				ApplicationType:     config.OAuthClientApplicationTypeM2M,
				AccessTokenLifetime: config.DurationSeconds(3600),
				IssueJWTAccessToken: true,
			}

			key, err := jwk.FromRaw([]byte("supersecret"))
			if err != nil {
				t.Fatalf("failed to create jwk: %v", err)
			}
			keySet := jwk.NewSet()
			_ = keySet.AddKey(key)
			h.OAuthClientCredentials = &config.OAuthClientCredentials{
				Items: []config.OAuthClientCredentialsItem{
					{
						ClientID:                     clientID,
						OAuthClientCredentialsKeySet: config.OAuthClientCredentialsKeySet{Set: keySet},
					},
				},
			}

			resource := &resourcescope.Resource{
				ID:          resourceID,
				ResourceURI: resourceURI,
			}

			expectClientCredentialsRateLimits := func() {
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenPerIP,
					RateLimitName:  ratelimit.RateLimitOAuthTokenGeneralPerIP,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenGeneral,
					Arguments:      []string{"1.2.3.4"},
					Period:         time.Minute,
					Burst:          120,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerClient,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerClient,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Arguments:      []string{clientID},
					Period:         time.Minute,
					Burst:          5,
					Enabled:        true,
				}).Return(nil, nil)
				rateLimiter.EXPECT().Allow(gomock.Any(), ratelimit.BucketSpec{
					Name:           ratelimit.OAuthTokenClientCredentialsPerProject,
					RateLimitName:  ratelimit.RateLimitOAuthTokenClientCredentialsPerProject,
					RateLimitGroup: ratelimit.RateLimitGroupOAuthTokenClientCredentials,
					Period:         time.Minute,
					Burst:          20,
					Enabled:        true,
				}).Return(nil, nil)
			}

			Convey("success: client_id and client_secret are taken from the Authorization header", func() {
				expectClientCredentialsRateLimits()
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)

				accessToken := "access-token-basic-auth"
				tokenService.EXPECT().IssueClientCredentialsAccessToken(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts handler.ClientCredentialsAccessTokenOptions, resp protocol.TokenResponse) error {
						resp.AccessToken(accessToken)
						resp.TokenType("Bearer")
						resp.ExpiresIn(3600)
						resp.Scope("read")
						return nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				req.SetBasicAuth(clientID, "supersecret")
				r := protocol.TokenRequest{
					"grant_type": []string{"client_credentials"},
					"resource":   []string{resourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["access_token"], ShouldEqual, accessToken)
			})

			Convey("prefers client_secret in the request body over Authorization header", func() {
				// e.g. a reverse proxy protecting a staging environment with its
				// own HTTP Basic auth, unrelated to OAuth client authentication.
				expectClientCredentialsRateLimits()
				clientResourceScopeService.EXPECT().GetClientResourceByURI(gomock.Any(), clientID, resourceURI).Return(resource, nil)
				clientResourceScopeService.EXPECT().GetClientResourceScopes(gomock.Any(), clientID, resourceID).Return(allowedScopes, nil)

				accessToken := "access-token-body-preferred"
				tokenService.EXPECT().IssueClientCredentialsAccessToken(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts handler.ClientCredentialsAccessTokenOptions, resp protocol.TokenResponse) error {
						resp.AccessToken(accessToken)
						resp.TokenType("Bearer")
						resp.ExpiresIn(3600)
						resp.Scope("read")
						return nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				req.SetBasicAuth("proxy-user", "proxy-password")
				r := protocol.TokenRequest{
					"grant_type":    []string{"client_credentials"},
					"client_id":     []string{clientID},
					"resource":      []string{resourceURI},
					"client_secret": []string{"supersecret"},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["access_token"], ShouldEqual, accessToken)
			})

			Convey("rejects an invalid client_secret sent via the Authorization header", func() {
				expectClientCredentialsRateLimits()

				req, _ := http.NewRequest("POST", "/token", nil)
				req.SetBasicAuth(clientID, "wrongsecret")
				r := protocol.TokenRequest{
					"grant_type": []string{"client_credentials"},
					"resource":   []string{resourceURI},
				}
				ctx := context.Background()
				resp := handle(ctx, req, r)

				So(resp.Result().StatusCode, ShouldEqual, 400)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["error"], ShouldEqual, "invalid_request")
			})
		})

		Convey("handle app2app request", func() {
			app2appEnabled := true
			h.OAuthFeatureConfig.Client = &config.OAuthClientFeatureConfig{
				App2AppEnabled: &app2appEnabled,
			}

			deviceKeyJSON := `{"kty":"oct","k":"c2VjcmV0"}`
			deviceKey, err := jwk.ParseKey([]byte(deviceKeyJSON))
			So(err, ShouldBeNil)

			originalScopes := []string{
				oauth.ScopeOpenID,
				oauth.ScopeProfile,
				oauth.OfflineAccess,
				oauth.FullAccessScope,
				oauth.FullUserInfoScope,
				oauth.DeviceSSOScope,
				oauth.PreAuthenticatedURLScope,
				"read:orders",
			}

			runApp2AppTest := func(targetClient *config.OAuthClientConfig, expectedScopes []string) {
				clientResolver.ClientConfigs["app-a"] = &config.OAuthClientConfig{
					ClientID:                   "app-a",
					ApplicationType:            config.OAuthClientApplicationTypeNative,
					App2appEnabled:             true,
					PreAuthenticatedURLEnabled: true,
				}
				clientResolver.ClientConfigs[targetClient.ClientID] = targetClient

				refreshTokenHash := "hash-app-a"
				offlineGrant := &oauth.OfflineGrant{
					ID:              "offline-grant-id",
					Attrs:           *session.NewAttrs("user-id"),
					InitialClientID: "app-a",
					RefreshTokens: []oauth.OfflineGrantRefreshToken{{
						ClientID:         "app-a",
						Scopes:           originalScopes,
						InitialTokenHash: refreshTokenHash,
					}},
					App2AppDeviceKeyJWKJSON:    deviceKeyJSON,
					ExpireAtForResolvedSession: time.Date(2020, 02, 01, 1, 0, 0, 0, time.UTC),
				}

				rateLimiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				tokenService.EXPECT().ParseRefreshToken(gomock.Any(), "refresh-token-a").Return(&oauth.Authorization{}, offlineGrant, refreshTokenHash, nil)

				purpose := challenge.PurposeApp2AppRequest
				app2appService.EXPECT().ParseTokenUnverified("app2app-jwt").Return(&app2app.Request{
					Key:       deviceKey,
					Challenge: "challenge-token",
				}, nil)
				challenges.EXPECT().Consume(gomock.Any(), "challenge-token").Return(&purpose, nil)
				app2appService.EXPECT().ParseToken("app2app-jwt", gomock.Any()).Return(&app2app.Request{
					Key:       deviceKey,
					Challenge: "challenge-token",
				}, nil)

				authz := &oauth.Authorization{
					ID:       "authz-id",
					ClientID: targetClient.ClientID,
					UserID:   "user-id",
				}
				authorizations.EXPECT().CheckAndGrant(
					gomock.Any(),
					targetClient.ClientID,
					"user-id",
					"",
					expectedScopes,
				).Return(authz, nil)

				var capturedOpts *handler.CreateCodeGrantOptions
				codeGrantService.EXPECT().CreateCodeGrant(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts *handler.CreateCodeGrantOptions) (string, *oauth.CodeGrant, error) {
						capturedOpts = opts
						return "app2app-auth-code", &oauth.CodeGrant{}, nil
					},
				)

				req, _ := http.NewRequest("POST", "/token", nil)
				r := protocol.TokenRequest{
					"grant_type":    []string{oauth.App2AppRequestGrantType},
					"client_id":     []string{targetClient.ClientID},
					"redirect_uri":  []string{"https://appb.example.com/callback"},
					"refresh_token": []string{"refresh-token-a"},
					"jwt":           []string{"app2app-jwt"},
				}
				resp := handle(context.Background(), req, r)

				So(resp.Result().StatusCode, ShouldEqual, 200)
				var body map[string]any
				err := json.Unmarshal(resp.Body.Bytes(), &body)
				So(err, ShouldBeNil)
				So(body["code"], ShouldEqual, "app2app-auth-code")
				So(capturedOpts, ShouldNotBeNil)
				So(capturedOpts.AuthorizationRequest.Scope(), ShouldResemble, expectedScopes)
			}

			Convey("drops pre-authenticated URL scopes when target native client does not enable them", func() {
				runApp2AppTest(&config.OAuthClientConfig{
					ClientID:        "app-b",
					ApplicationType: config.OAuthClientApplicationTypeNative,
					RedirectURIs:    []string{"https://appb.example.com/callback"},
					App2appEnabled:  true,
				}, []string{
					oauth.ScopeOpenID,
					oauth.ScopeProfile,
					oauth.OfflineAccess,
					oauth.FullAccessScope,
					oauth.FullUserInfoScope,
				})
			})

			Convey("drops full-access and pre-authenticated URL scopes for confidential target client", func() {
				runApp2AppTest(&config.OAuthClientConfig{
					ClientID:        "app-b",
					ApplicationType: config.OAuthClientApplicationTypeConfidential,
					RedirectURIs:    []string{"https://appb.example.com/callback"},
					App2appEnabled:  true,
				}, []string{
					oauth.ScopeOpenID,
					oauth.ScopeProfile,
					oauth.OfflineAccess,
					oauth.FullUserInfoScope,
				})
			})

			Convey("drops first-party and pre-authenticated URL scopes for third-party target client", func() {
				runApp2AppTest(&config.OAuthClientConfig{
					ClientID:        "app-b",
					ApplicationType: config.OAuthClientApplicationTypeThirdPartyApp,
					RedirectURIs:    []string{"https://appb.example.com/callback"},
					App2appEnabled:  true,
				}, []string{
					oauth.ScopeOpenID,
					oauth.ScopeProfile,
					oauth.OfflineAccess,
				})
			})

			Convey("keeps all granted project-level scopes when target native client enables pre-authenticated URL", func() {
				runApp2AppTest(&config.OAuthClientConfig{
					ClientID:                   "app-b",
					ApplicationType:            config.OAuthClientApplicationTypeNative,
					RedirectURIs:               []string{"https://appb.example.com/callback"},
					App2appEnabled:             true,
					PreAuthenticatedURLEnabled: true,
				}, []string{
					oauth.ScopeOpenID,
					oauth.ScopeProfile,
					oauth.OfflineAccess,
					oauth.FullAccessScope,
					oauth.FullUserInfoScope,
					oauth.DeviceSSOScope,
					oauth.PreAuthenticatedURLScope,
				})
			})
		})
	})
}
