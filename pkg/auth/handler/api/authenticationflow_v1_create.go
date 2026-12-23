package api

//go:generate go tool mockgen -source=authenticationflow_v1_create.go -destination=authenticationflow_v1_create_mock_test.go -package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/iawaknahc/jsonschema/pkg/jsonpointer"

	"github.com/authgear/authgear-server/pkg/api"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis/appredis"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/slice"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

func ConfigureAuthenticationFlowV1CreateRoute(route httproute.Route) httproute.Route {
	return route.WithMethods("OPTIONS", "POST").WithPathPattern("/api/v1/authentication_flows")
}

var AuthenticationFlowV1NonRestfulCreateRequestSchema *validation.SimpleSchema

func init() {
	b := validation.SchemaBuilder{}.Type(validation.TypeObject)
	b.Required("type", "name")

	b.Properties().Property("name", validation.SchemaBuilder{}.Type(validation.TypeString))
	b.Properties().Property("url_query", validation.SchemaBuilder{}.Type(validation.TypeString))
	b.Properties().Property("batch_input", validation.SchemaBuilder{}.
		Type(validation.TypeArray).
		Items(validation.SchemaBuilder{}.Type(validation.TypeObject)))
	b.Properties().Property("type", validation.SchemaBuilder{}.
		Type(validation.TypeString).
		Enum(slice.Cast[authflow.FlowType, any](authflow.AllFlowTypes)...))

	oauthSchema := validation.SchemaBuilder{}.
		Type(validation.TypeObject).
		AdditionalPropertiesFalse().
		Required("request_uri", "client_id")
	oauthSchema.Properties().Property("request_uri", validation.SchemaBuilder{}.Type(validation.TypeString).MinLength(1))
	oauthSchema.Properties().Property("client_id", validation.SchemaBuilder{}.Type(validation.TypeString).MinLength(1))
	b.Properties().Property("oauth", oauthSchema)

	// oauth and url_query are mutually exclusive.
	b.Not(validation.SchemaBuilder{}.Required("oauth", "url_query"))

	// account_recovery issues no tokens, so it cannot take an authorization request.
	typeIsAccountRecovery := validation.SchemaBuilder{}
	typeIsAccountRecovery.Properties().Property("type", validation.SchemaBuilder{}.Const(string(authflow.FlowTypeAccountRecovery)))
	b.If(typeIsAccountRecovery).
		Then(validation.SchemaBuilder{}.Not(validation.SchemaBuilder{}.Required("oauth")))

	AuthenticationFlowV1NonRestfulCreateRequestSchema = b.ToSimpleSchema()
}

type AuthenticationFlowV1NonRestfulCreateRequest struct {
	Type       authflow.FlowType `json:"type,omitempty"`
	Name       string            `json:"name,omitempty"`
	URLQuery   string            `json:"url_query,omitempty"`
	BatchInput []json.RawMessage `json:"batch_input,omitempty"`

	OAuth *AuthenticationFlowV1CreateRequestOAuth `json:"oauth,omitempty"`
}

type AuthenticationFlowV1CreateRequestOAuth struct {
	RequestURI string `json:"request_uri"`
	ClientID   string `json:"client_id"`
}

func (r *AuthenticationFlowV1NonRestfulCreateRequest) GetFlowReference() *authflow.FlowReference {
	return &authflow.FlowReference{
		Type: r.Type,
		Name: r.Name,
	}
}

type AuthenticationFlowV1OAuthSessionService interface {
	Get(ctx context.Context, entryID string) (*oauthsession.Entry, error)
	Save(ctx context.Context, entry *oauthsession.Entry) error
}

type AuthenticationFlowV1PushedAuthorizationRequestStore interface {
	Get(ctx context.Context, id string) (*par.Entry, error)
	Consume(ctx context.Context, id string) (*par.Entry, error)
}

type AuthenticationFlowV1OAuthClientResolver interface {
	ResolveClient(ctx context.Context, clientID string) *config.OAuthClientConfig
}

type AuthenticationFlowV1UIInfoResolver interface {
	GetOAuthSessionID(req *http.Request, urlQuery string) (string, bool)
	RemoveOAuthSessionID(w http.ResponseWriter, r *http.Request)
	ResolveForUI(ctx context.Context, r protocol.AuthorizationRequest) (*oidc.UIInfo, error)
}

type AuthenticationFlowV1CreateHandler struct {
	RedisHandle    *appredis.Handle
	Cookies        AuthenticationFlowV1CookieManager
	Workflows      AuthenticationFlowV1WorkflowService
	OAuthSessions  AuthenticationFlowV1OAuthSessionService
	UIInfoResolver AuthenticationFlowV1UIInfoResolver

	PushedAuthorizationRequests AuthenticationFlowV1PushedAuthorizationRequestStore
	OAuthClientResolver         AuthenticationFlowV1OAuthClientResolver
}

func (h *AuthenticationFlowV1CreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var err error
	var request AuthenticationFlowV1NonRestfulCreateRequest
	ctx := r.Context()
	err = httputil.BindJSONBody(r, w, AuthenticationFlowV1NonRestfulCreateRequestSchema.Validator(), &request)
	if err != nil {
		httputil.WriteJSONResponse(ctx, w, &api.Response{Error: err})
		return
	}

	h.create(ctx, w, r, request)
}

func (h *AuthenticationFlowV1CreateHandler) create(ctx context.Context, w http.ResponseWriter, r *http.Request, request AuthenticationFlowV1NonRestfulCreateRequest) {
	output, err := h.create0(ctx, w, r, request)
	if err != nil {
		httputil.WriteJSONResponse(ctx, w, &api.Response{Error: err})
		return
	}

	if len(request.BatchInput) > 0 {
		stateToken := output.Flow.StateToken

		output, err = batchInput0(ctx, h.Workflows, w, r, stateToken, request.BatchInput)
		if err != nil {
			apiResp, apiRespErr := prepareErrorResponse(ctx, h.Workflows, stateToken, err)
			if apiRespErr != nil {
				// failed to get the workflow when preparing the error response
				httputil.WriteJSONResponse(ctx, w, &api.Response{Error: apiRespErr})
				return
			}
			httputil.WriteJSONResponse(ctx, w, apiResp)
			return
		}
	}

	for _, c := range output.Cookies {
		httputil.UpdateCookie(w, c)
	}

	result := output.ToFlowResponse()
	httputil.WriteJSONResponse(ctx, w, &api.Response{Result: result})
}

func (h *AuthenticationFlowV1CreateHandler) create0(ctx context.Context, w http.ResponseWriter, r *http.Request, request AuthenticationFlowV1NonRestfulCreateRequest) (*authflow.ServiceOutput, error) {
	flow, err := authflow.InstantiateFlow(*request.GetFlowReference(), jsonpointer.T{})
	if err != nil {
		return nil, err
	}

	// The oauth path never reads x_ref, the cookie or url_query.
	if request.OAuth != nil {
		sessionOptions, err := h.makeSessionOptionsFromPushedAuthorizationRequest(ctx, request.OAuth)
		if err != nil {
			return nil, err
		}
		return h.Workflows.CreateNewFlow(ctx, flow, sessionOptions)
	}

	var sessionOptionsFromOAuth *authflow.SessionOptions
	if oauthSessionID, ok := h.UIInfoResolver.GetOAuthSessionID(r, request.URLQuery); ok {
		sessionOptionsFromOAuth, err = h.makeSessionOptionsFromOAuth(ctx, oauthSessionID)
		if errors.Is(err, oauthsession.ErrNotFound) {
			// Clear the oauth session if it invalid or expired
			h.UIInfoResolver.RemoveOAuthSessionID(w, r)
		} else if err != nil {
			// Still return error for any other errors.
			return nil, err
		}

		// Do not clear the oauth session so that a new session can be created again.
	}

	// Accept client_id, state, ui_locales from query.
	// This is essential if the templates of some features require these paramenters.
	sessionOptionsFromQuery := h.makeSessionOptionsFromQuery(request.URLQuery)
	// The flow allowlist is checked against the client of the OAuth session,
	// so the query must not change it.
	if sessionOptionsFromOAuth != nil {
		sessionOptionsFromQuery.ClientID = ""
	}

	// The query overrides the cookie.
	sessionOptions := sessionOptionsFromOAuth.PartiallyMergeFrom(sessionOptionsFromQuery)

	output, err := h.Workflows.CreateNewFlow(ctx, flow, sessionOptions)
	if err != nil {
		return nil, err
	}

	return output, nil
}

// makeSessionOptionsFromPushedAuthorizationRequest checks the request_uri,
// then consumes it. A failed check leaves it usable; a failure after the
// consume leaves it consumed, and the client starts again with /oauth2/par.
func (h *AuthenticationFlowV1CreateHandler) makeSessionOptionsFromPushedAuthorizationRequest(ctx context.Context, oauth *AuthenticationFlowV1CreateRequestOAuth) (*authflow.SessionOptions, error) {
	id, ok := par.ParseRequestURI(oauth.RequestURI)
	if !ok {
		return nil, authflow.ErrOAuthRequestURIInvalid
	}

	entry, err := h.PushedAuthorizationRequests.Get(ctx, id)
	if errors.Is(err, par.ErrNotFound) {
		return nil, authflow.ErrOAuthRequestURIInvalid
	} else if err != nil {
		return nil, err
	}
	authzReq := entry.AuthorizationRequest

	// RFC 9126 §2.2: the request_uri is bound to the client that pushed it.
	if oauth.ClientID != authzReq.ClientID() {
		return nil, authflow.ErrOAuthRequestURIInvalid
	}

	// The config can change in the 60 seconds after the push.
	client := h.OAuthClientResolver.ResolveClient(ctx, authzReq.ClientID())
	if client == nil || client.IsThirdParty() {
		return nil, authflow.ErrOAuthRequestURIInvalid
	}

	uiInfo, err := h.UIInfoResolver.ResolveForUI(ctx, authzReq)
	if err != nil {
		return nil, err
	}

	_, err = h.PushedAuthorizationRequests.Consume(ctx, id)
	if errors.Is(err, par.ErrNotFound) {
		return nil, authflow.ErrOAuthRequestURIInvalid
	} else if err != nil {
		return nil, err
	}

	// An ordinary OAuth session, so that every later read of the
	// authorization request works as for a flow started from /oauth2/authorize.
	oauthSessionEntry := oauthsession.NewEntry(oauthsession.T{
		AuthorizationRequest:           authzReq,
		FromPushedAuthorizationRequest: true,
	})
	err = h.OAuthSessions.Save(ctx, oauthSessionEntry)
	if err != nil {
		return nil, err
	}

	sessionOptions := makeSessionOptionsFromUIInfo(oauthSessionEntry.ID, authzReq, uiInfo)
	// The flow creates no IdP session, and finishes with a code.
	sessionOptions.SuppressIDPSessionCookie = true
	sessionOptions.FinishWithOAuthCode = true
	return sessionOptions, nil
}

func (h *AuthenticationFlowV1CreateHandler) makeSessionOptionsFromQuery(urlQuery string) *authflow.SessionOptions {
	q, _ := url.ParseQuery(urlQuery)
	return &authflow.SessionOptions{
		ClientID:  q.Get("client_id"),
		State:     q.Get("state"),
		XState:    q.Get("x_state"),
		UILocales: q.Get("ui_locales"),
		LoginHint: q.Get("login_hint"),
	}
}

func (h *AuthenticationFlowV1CreateHandler) makeSessionOptionsFromOAuth(ctx context.Context, oauthSessionID string) (*authflow.SessionOptions, error) {
	entry, err := h.OAuthSessions.Get(ctx, oauthSessionID)
	if err != nil {
		return nil, err
	}
	req := entry.T.AuthorizationRequest

	uiInfo, err := h.UIInfoResolver.ResolveForUI(ctx, req)
	if err != nil {
		return nil, err
	}

	return makeSessionOptionsFromUIInfo(oauthSessionID, req, uiInfo), nil
}

func makeSessionOptionsFromUIInfo(oauthSessionID string, req protocol.AuthorizationRequest, uiInfo *oidc.UIInfo) *authflow.SessionOptions {
	return &authflow.SessionOptions{
		OAuthSessionID: oauthSessionID,

		ClientID:    uiInfo.ClientID,
		RedirectURI: uiInfo.RedirectURI,
		Prompt:      uiInfo.Prompt,
		State:       uiInfo.State,
		XState:      uiInfo.XState,
		UILocales:   req.UILocalesRaw(),

		IDToken:                  uiInfo.IDTokenHint,
		SuppressIDPSessionCookie: uiInfo.SuppressIDPSessionCookie,
		UserIDHint:               uiInfo.UserIDHint,
		IDTokenHintSID:           uiInfo.IDTokenHintSID,
		LoginHint:                uiInfo.LoginHint,
	}
}
