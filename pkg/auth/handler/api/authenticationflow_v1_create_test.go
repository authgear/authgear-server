package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	_ "github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
)

type createWorkflowStub struct {
	sessionOptions *authflow.SessionOptions
	calls          int
}

func (s *createWorkflowStub) CreateNewFlow(ctx context.Context, intent authflow.PublicFlow, sessionOptions *authflow.SessionOptions) (*authflow.ServiceOutput, error) {
	s.calls++
	s.sessionOptions = sessionOptions
	return &authflow.ServiceOutput{}, nil
}

func (s *createWorkflowStub) Get(ctx context.Context, stateToken string) (*authflow.ServiceOutput, error) {
	panic("not implemented")
}

func (s *createWorkflowStub) FeedInput(ctx context.Context, stateToken string, rawMessage json.RawMessage) (*authflow.ServiceOutput, error) {
	panic("not implemented")
}

func TestAuthenticationFlowV1CreateHandlerOAuth(t *testing.T) {
	Convey("AuthenticationFlowV1CreateHandler with oauth.request_uri", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		workflows := &createWorkflowStub{}
		sessions := NewMockAuthenticationFlowV1OAuthSessionService(ctrl)
		uiInfoResolver := NewMockAuthenticationFlowV1UIInfoResolver(ctrl)
		store := NewMockAuthenticationFlowV1PushedAuthorizationRequestStore(ctrl)
		clients := NewMockAuthenticationFlowV1OAuthClientResolver(ctrl)

		h := &AuthenticationFlowV1CreateHandler{
			Workflows:                   workflows,
			OAuthSessions:               sessions,
			UIInfoResolver:              uiInfoResolver,
			PushedAuthorizationRequests: store,
			OAuthClientResolver:         clients,
		}

		newRequest := func(oauthSessionIDOK bool) *http.Request {
			return httptest.NewRequest("POST", "/api/v1/authentication_flows", nil)
		}
		createWithClient := func(requestURI string, clientID string) (*authflow.ServiceOutput, error) {
			return h.create0(context.Background(), httptest.NewRecorder(), newRequest(false), AuthenticationFlowV1NonRestfulCreateRequest{
				Type:  authflow.FlowTypeLogin,
				Name:  "default",
				OAuth: &AuthenticationFlowV1CreateRequestOAuth{RequestURI: requestURI, ClientID: clientID},
			})
		}
		createWith := func(requestURI string) (*authflow.ServiceOutput, error) {
			return createWithClient(requestURI, "client")
		}
		authzReq := protocol.AuthorizationRequest{"client_id": "client", "scope": "openid"}
		expectGet := func() {
			store.EXPECT().Get(gomock.Any(), "abc").Return(&par.Entry{ID: "abc", AuthorizationRequest: authzReq}, nil)
		}
		expectFirstPartyClient := func() {
			clients.EXPECT().ResolveClient(gomock.Any(), "client").Return(&config.OAuthClientConfig{
				ClientID:        "client",
				ApplicationType: config.OAuthClientApplicationTypeNative,
			})
		}

		Convey("a valid request_uri", func() {
			expectGet()
			expectFirstPartyClient()
			uiInfoResolver.EXPECT().ResolveForUI(gomock.Any(), authzReq).Return(&oidc.UIInfo{ClientID: "client"}, nil)
			store.EXPECT().Consume(gomock.Any(), "abc").Return(&par.Entry{ID: "abc", AuthorizationRequest: authzReq}, nil)

			var saved *oauthsession.Entry
			sessions.EXPECT().Save(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, e *oauthsession.Entry) error {
				saved = e
				return nil
			})

			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldBeNil)

			So(saved.T.FromPushedAuthorizationRequest, ShouldBeTrue)
			So(saved.T.AuthorizationRequest, ShouldResemble, authzReq)
			So(workflows.calls, ShouldEqual, 1)
			So(workflows.sessionOptions.SuppressIDPSessionCookie, ShouldBeTrue)
			So(workflows.sessionOptions.FinishWithOAuthCode, ShouldBeTrue)
			So(workflows.sessionOptions.OAuthSessionID, ShouldEqual, saved.ID)
			So(workflows.sessionOptions.ClientID, ShouldEqual, "client")
		})

		// The cases below expect no Consume, so the request_uri stays usable.

		Convey("a request_uri without the prefix", func() {
			_, err := createWith("abc")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
			So(workflows.calls, ShouldEqual, 0)
		})

		Convey("an unknown request_uri", func() {
			store.EXPECT().Get(gomock.Any(), "abc").Return(nil, par.ErrNotFound)
			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
			So(workflows.calls, ShouldEqual, 0)
		})

		Convey("a client_id other than the one that pushed", func() {
			expectGet()
			_, err := createWithClient(par.RequestURIPrefix+"abc", "other")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
			So(workflows.calls, ShouldEqual, 0)
		})

		Convey("the client no longer exists", func() {
			expectGet()
			clients.EXPECT().ResolveClient(gomock.Any(), "client").Return(nil)
			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
		})

		Convey("the client is third-party", func() {
			expectGet()
			clients.EXPECT().ResolveClient(gomock.Any(), "client").Return(&config.OAuthClientConfig{
				ClientID:        "client",
				ApplicationType: config.OAuthClientApplicationTypeThirdPartyApp,
			})
			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
		})

		Convey("resolving the authorization request fails", func() {
			expectGet()
			expectFirstPartyClient()
			resolveErr := errors.New("invalid id_token_hint")
			uiInfoResolver.EXPECT().ResolveForUI(gomock.Any(), authzReq).Return(nil, resolveErr)
			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldEqual, resolveErr)
			So(workflows.calls, ShouldEqual, 0)
		})

		Convey("the request_uri is consumed by another request after the checks", func() {
			expectGet()
			expectFirstPartyClient()
			uiInfoResolver.EXPECT().ResolveForUI(gomock.Any(), authzReq).Return(&oidc.UIInfo{ClientID: "client"}, nil)
			store.EXPECT().Consume(gomock.Any(), "abc").Return(nil, par.ErrNotFound)
			_, err := createWith(par.RequestURIPrefix + "abc")
			So(err, ShouldEqual, authflow.ErrOAuthRequestURIInvalid)
			So(workflows.calls, ShouldEqual, 0)
		})

		Convey("without oauth, the existing path runs", func() {
			uiInfoResolver.EXPECT().GetOAuthSessionID(gomock.Any(), "").Return("", false)

			_, err := h.create0(context.Background(), httptest.NewRecorder(), newRequest(false), AuthenticationFlowV1NonRestfulCreateRequest{
				Type: authflow.FlowTypeLogin,
				Name: "default",
			})
			So(err, ShouldBeNil)
			So(workflows.calls, ShouldEqual, 1)
			So(workflows.sessionOptions.FinishWithOAuthCode, ShouldBeFalse)
		})

		Convey("the schema", func() {
			serve := func(body string) string {
				r := httptest.NewRequest("POST", "/api/v1/authentication_flows", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w.Body.String()
			}

			Convey("rejects oauth together with url_query", func() {
				out := serve(`{"type":"login","name":"default","url_query":"client_id=a","oauth":{"request_uri":"urn:ietf:params:oauth:request_uri:abc","client_id":"a"}}`)
				So(out, ShouldContainSubstring, "ValidationFailed")
			})

			Convey("rejects oauth for account_recovery", func() {
				out := serve(`{"type":"account_recovery","name":"default","oauth":{"request_uri":"urn:ietf:params:oauth:request_uri:abc","client_id":"a"}}`)
				So(out, ShouldContainSubstring, "ValidationFailed")
			})

			Convey("rejects an oauth without request_uri", func() {
				out := serve(`{"type":"login","name":"default","oauth":{"client_id":"a"}}`)
				So(out, ShouldContainSubstring, "ValidationFailed")
			})

			Convey("rejects an oauth without client_id", func() {
				out := serve(`{"type":"login","name":"default","oauth":{"request_uri":"urn:ietf:params:oauth:request_uri:abc"}}`)
				So(out, ShouldContainSubstring, "ValidationFailed")
			})
		})
	})
}
