package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/lestrrat-go/jwx/v2/jwk"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/oauth/handler"
	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/lib/ratelimit"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
)

func TestPushedAuthorizationRequestHandler(t *testing.T) {
	Convey("PushedAuthorizationRequestHandler", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		clientResolver := &multiClientResolver{ClientConfigs: map[string]*config.OAuthClientConfig{}}
		limiter := NewMockPushedAuthorizationRequestHandlerRateLimiter(ctrl)
		store := NewMockPushedAuthorizationRequestStore(ctrl)
		idTokenIssuer := NewMockIDTokenIssuer(ctrl)
		idTokenIssuer.EXPECT().Iss().AnyTimes().Return("https://app.authgear.example.com")
		resourceService := NewMockResourceAccessPolicyService(ctrl)

		secretKey, err := jwk.FromRaw([]byte("the-secret"))
		So(err, ShouldBeNil)
		keySet := jwk.NewSet()
		_ = keySet.AddKey(secretKey)

		h := &handler.PushedAuthorizationRequestHandler{
			Database:       &db.MockHandle{},
			ClientResolver: clientResolver,
			OAuthClientCredentials: &config.OAuthClientCredentials{
				Items: []config.OAuthClientCredentialsItem{{
					ClientID:                     "confidential",
					OAuthClientCredentialsKeySet: config.OAuthClientCredentialsKeySet{Set: keySet},
				}},
			},
			IDTokenIssuer:        idTokenIssuer,
			ResourceScopeService: resourceService,
			RateLimiter:          limiter,
			Store:                store,
			RemoteIP:             "1.2.3.4",
		}

		clientResolver.ClientConfigs["native"] = &config.OAuthClientConfig{
			ClientID:        "native",
			ApplicationType: config.OAuthClientApplicationTypeNative,
		}
		clientResolver.ClientConfigs["confidential"] = &config.OAuthClientConfig{
			ClientID:        "confidential",
			ApplicationType: config.OAuthClientApplicationTypeConfidential,
		}
		clientResolver.ClientConfigs["third"] = &config.OAuthClientConfig{
			ClientID:        "third",
			ApplicationType: config.OAuthClientApplicationTypeThirdPartyApp,
		}
		clientResolver.ClientConfigs["m2m"] = &config.OAuthClientConfig{
			ClientID:        "m2m",
			ApplicationType: config.OAuthClientApplicationTypeM2M,
		}

		allowLimiter := func() {
			limiter.EXPECT().Allow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
		}
		validRequest := func() protocol.AuthorizationRequest {
			return protocol.AuthorizationRequest{
				"client_id":             "native",
				"response_type":         "code",
				"scope":                 "openid",
				"code_challenge":        "challenge",
				"code_challenge_method": "S256",
			}
		}

		// run returns the status code and the decoded body.
		run := func(r protocol.AuthorizationRequest, req *http.Request) (int, map[string]any) {
			if req == nil {
				req = httptest.NewRequest("POST", "/oauth2/par", nil)
			}
			result := h.Handle(context.Background(), req, r)
			rec := httptest.NewRecorder()
			result.WriteResponse(rec, req)
			body := map[string]any{}
			So(json.Unmarshal(rec.Body.Bytes(), &body), ShouldBeNil)
			return rec.Code, body
		}
		expectSave := func(saved **par.Entry) {
			store.EXPECT().Save(gomock.Any(), gomock.Any()).Times(1).DoAndReturn(
				func(ctx context.Context, e *par.Entry) error {
					*saved = e
					return nil
				})
		}

		Convey("public client with a valid request", func() {
			allowLimiter()
			var saved *par.Entry
			expectSave(&saved)

			code, body := run(validRequest(), nil)
			So(code, ShouldEqual, 201)
			So(body["request_uri"], ShouldStartWith, "urn:ietf:params:oauth:request_uri:")
			So(body["expires_in"], ShouldEqual, 60)
			So(saved.RequestURI(), ShouldEqual, body["request_uri"])
			So(saved.AuthorizationRequest.ClientID(), ShouldEqual, "native")
		})

		Convey("confidential client", func() {
			allowLimiter()
			r := validRequest()
			r["client_id"] = "confidential"

			Convey("secret in the body", func() {
				var saved *par.Entry
				expectSave(&saved)
				r["client_secret"] = "the-secret"
				code, _ := run(r, nil)
				So(code, ShouldEqual, 201)
				_, ok := saved.AuthorizationRequest["client_secret"]
				So(ok, ShouldBeFalse)
			})

			Convey("secret in HTTP Basic", func() {
				var saved *par.Entry
				expectSave(&saved)
				delete(r, "client_id")
				req := httptest.NewRequest("POST", "/oauth2/par", nil)
				req.SetBasicAuth("confidential", "the-secret")
				code, _ := run(r, req)
				So(code, ShouldEqual, 201)
				So(saved.AuthorizationRequest.ClientID(), ShouldEqual, "confidential")
				_, ok := saved.AuthorizationRequest["client_secret"]
				So(ok, ShouldBeFalse)
			})

			Convey("wrong secret", func() {
				r["client_secret"] = "wrong"
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error"], ShouldEqual, "invalid_client")
			})

			Convey("no secret", func() {
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error"], ShouldEqual, "invalid_client")
			})

			Convey("wrong secret in HTTP Basic is 401 with WWW-Authenticate", func() {
				delete(r, "client_id")
				req := httptest.NewRequest("POST", "/oauth2/par", nil)
				req.SetBasicAuth("confidential", "wrong")
				result := h.Handle(context.Background(), req, r)
				rec := httptest.NewRecorder()
				result.WriteResponse(rec, req)
				So(rec.Code, ShouldEqual, 401)
				So(rec.Header().Get("WWW-Authenticate"), ShouldStartWith, "Basic")
				So(rec.Body.String(), ShouldContainSubstring, "invalid_client")
			})
		})

		Convey("unknown client", func() {
			allowLimiter()
			r := validRequest()
			r["client_id"] = "unknown"
			code, body := run(r, nil)
			So(code, ShouldEqual, 400)
			So(body["error"], ShouldEqual, "invalid_client")
		})

		Convey("third-party client", func() {
			allowLimiter()
			r := validRequest()
			r["client_id"] = "third"
			code, body := run(r, nil)
			So(code, ShouldEqual, 400)
			So(body["error"], ShouldEqual, "unauthorized_client")
		})

		Convey("m2m client", func() {
			allowLimiter()
			r := validRequest()
			r["client_id"] = "m2m"
			code, body := run(r, nil)
			So(code, ShouldEqual, 400)
			So(body["error"], ShouldEqual, "unauthorized_client")
		})

		Convey("request validation", func() {
			allowLimiter()
			cases := []struct {
				name   string
				mutate func(r protocol.AuthorizationRequest)
				errTyp string
				errMsg string
			}{
				{"request_uri", func(r protocol.AuthorizationRequest) { r["request_uri"] = "x" }, "invalid_request", "request_uri must not be present"},
				{"response_type", func(r protocol.AuthorizationRequest) { r["response_type"] = "token" }, "unsupported_response_type", "response_type must be code"},
				{"no response_type", func(r protocol.AuthorizationRequest) { delete(r, "response_type") }, "unsupported_response_type", "response_type must be code"},
				{"redirect_uri", func(r protocol.AuthorizationRequest) { r["redirect_uri"] = "https://a" }, "invalid_request", "redirect_uri must not be present"},
				{"response_mode", func(r protocol.AuthorizationRequest) { r["response_mode"] = "query" }, "invalid_request", "response_mode must not be present"},
				{"prompt none", func(r protocol.AuthorizationRequest) { r["prompt"] = "none" }, "invalid_request", "prompt=none is not supported"},
				{"scope", func(r protocol.AuthorizationRequest) { delete(r, "scope") }, "invalid_request", "scope is required"},
				{"code_challenge", func(r protocol.AuthorizationRequest) { delete(r, "code_challenge") }, "invalid_request", "PKCE code challenge is required"},
				{"code_challenge_method", func(r protocol.AuthorizationRequest) { r["code_challenge_method"] = "plain" }, "invalid_request", "only 'S256' PKCE transform is supported"},
			}
			for _, c := range cases {
				Convey(c.name, func() {
					r := validRequest()
					c.mutate(r)
					code, body := run(r, nil)
					So(code, ShouldEqual, 400)
					So(body["error"], ShouldEqual, c.errTyp)
					So(body["error_description"], ShouldEqual, c.errMsg)
				})
			}

			Convey("sso_enabled with one concurrent session", func() {
				clientResolver.ClientConfigs["native"].MaxConcurrentSession = 1
				r := validRequest()
				r["x_sso_enabled"] = "true"
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error"], ShouldEqual, "invalid_request")
			})

			Convey("PKCE is required for a confidential client", func() {
				r := validRequest()
				r["client_id"] = "confidential"
				r["client_secret"] = "the-secret"
				delete(r, "code_challenge")
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error_description"], ShouldEqual, "PKCE code challenge is required")
			})
		})

		Convey("resource", func() {
			allowLimiter()
			r := validRequest()
			r["resource"] = "https://api.example.com"
			r["scope"] = "openid res:read res:write"

			Convey("narrows the scope to the granted ones", func() {
				resourceService.EXPECT().GetResourceByURI(gomock.Any(), "https://api.example.com", gomock.Any()).
					Return(&resourcescope.Resource{ID: "res-id"}, nil)
				resourceService.EXPECT().ListAllAndAllowedScopesByResourceID(gomock.Any(), "res-id", gomock.Any()).
					Return(
						[]*resourcescope.Scope{{Scope: "res:read"}, {Scope: "res:write"}},
						[]*resourcescope.Scope{{Scope: "res:read"}},
						nil,
					)
				var saved *par.Entry
				expectSave(&saved)

				code, _ := run(r, nil)
				So(code, ShouldEqual, 201)
				So(saved.AuthorizationRequest.Scope(), ShouldResemble, []string{"openid", "res:read"})
			})

			Convey("unknown resource", func() {
				resourceService.EXPECT().GetResourceByURI(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, resourcescope.ErrResourceNotFound)
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error"], ShouldEqual, "invalid_target")
			})
		})

		Convey("id_token_hint", func() {
			Convey("a valid hint is accepted", func() {
				allowLimiter()
				idTokenIssuer.EXPECT().VerifyIDToken("valid-hint").Return(nil, nil)
				var saved *par.Entry
				expectSave(&saved)

				r := validRequest()
				r["id_token_hint"] = "valid-hint"
				code, _ := run(r, nil)
				So(code, ShouldEqual, 201)
				So(saved.AuthorizationRequest["id_token_hint"], ShouldEqual, "valid-hint")
			})

			Convey("an invalid hint is invalid_request and nothing is saved", func() {
				allowLimiter()
				idTokenIssuer.EXPECT().VerifyIDToken("bad-hint").Return(nil, errors.New("bad signature"))

				r := validRequest()
				r["id_token_hint"] = "bad-hint"
				code, body := run(r, nil)
				So(code, ShouldEqual, 400)
				So(body["error"], ShouldEqual, "invalid_request")
				So(body["error_description"], ShouldEqual, "invalid id_token_hint")
			})
		})

		Convey("rate limited", func() {
			limiter.EXPECT().Allow(gomock.Any(), gomock.Any()).Times(1).Return(nil, ratelimit.ErrRateLimited(
				ratelimit.RateLimitOAuthAuthorizePerIP, ratelimit.RateLimitGroupOAuthAuthorize, ratelimit.OAuthAuthorizePerIP,
			))
			// No client is resolved and nothing is saved: any call fails the test.
			h.ClientResolver = &orderCheckingResolver{
				inner:     clientResolver,
				onResolve: func() { t.Fatal("client must not be resolved") },
			}

			code, body := run(validRequest(), nil)
			So(code, ShouldEqual, 429)
			So(body["error"], ShouldEqual, "x_rate_limited")
		})

		Convey("Save fails", func() {
			allowLimiter()
			store.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("redis down"))

			req := httptest.NewRequest("POST", "/oauth2/par", strings.NewReader(""))
			result := h.Handle(context.Background(), req, validRequest())
			So(result.IsInternalError(), ShouldBeTrue)
			rec := httptest.NewRecorder()
			result.WriteResponse(rec, req)
			So(rec.Code, ShouldEqual, 500)
			So(rec.Body.String(), ShouldContainSubstring, "server_error")
		})
	})
}
