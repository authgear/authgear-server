package e2eclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/lib/session/idpsession"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/pkce"
	"github.com/authgear/authgear-server/pkg/util/secretcode"
)

type MakeHTTPRequestOptions struct {
	Method          string
	URL             string
	Headers         map[string]string
	Body            string
	FollowRedirects bool
}

type ProjectHostRewriteTransport struct {
	HTTPHost     httputil.HTTPHost
	MainEndpoint *url.URL
}

func (t *ProjectHostRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == string(t.HTTPHost) {
		// Send the request to main endpoint if it is to the project specific host
		req.Host = string(t.HTTPHost)
		req.URL.Host = t.MainEndpoint.Host
	}

	if req.Host == string(t.MainEndpoint.Host) {
		// Set the host header so that authgear server can map the request to the correct project
		req.Host = string(t.HTTPHost)
	}

	return http.DefaultTransport.RoundTrip(req)
}

type Client struct {
	Context          context.Context
	CookieJar        http.CookieJar
	HTTPClient       *http.Client
	NoRedirectClient *http.Client
	OAuthClient      *http.Client
	MainEndpoint     *url.URL
	AdminEndpoint    *url.URL
	HTTPHost         httputil.HTTPHost

	SAMLClient *SAMLClient
}

func NewClient(ctx context.Context, mainListenAddr string, adminListenAddr string, httpHost httputil.HTTPHost) *Client {
	// Always use http because we are going to call ourselves locally.
	mainEndpointString := fmt.Sprintf("http://%v", mainListenAddr)
	mainEndpointURL, err := url.Parse(mainEndpointString)
	if err != nil {
		panic(err)
	}

	adminEndpointString := fmt.Sprintf("http://%v", adminListenAddr)
	adminEndpointURL, err := url.Parse(adminEndpointString)
	if err != nil {
		panic(err)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		panic(err)
	}
	hostAwareJar := &HostAwareCookieJar{
		Jar:           jar,
		CorrectedHost: string(httpHost),
	}
	var transport = &ProjectHostRewriteTransport{
		MainEndpoint: mainEndpointURL,
		HTTPHost:     httpHost,
	}

	var httpClient = &http.Client{
		Jar:       hostAwareJar,
		Transport: transport,
	}
	var noRedirectClient = &http.Client{
		Jar: hostAwareJar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: transport,
	}
	var oauthClient = &http.Client{}

	// Use go test -timeout instead of setting timeout here.
	httpClient.Timeout = 0
	oauthClient.Timeout = 0

	// Intercept HTTP requests to the OAuth server.
	caCertPool, err := x509.SystemCertPool()
	if err != nil {
		panic(err)
	}
	caCert, err := os.ReadFile("../../ssl/ca.crt")
	if err != nil {
		panic(err)
	}
	caCertPool.AppendCertsFromPEM(caCert)

	proxyUrl, err := url.Parse("http://localhost:8080")
	if err != nil {
		panic(err)
	}

	oauthClient.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			// TLS 1.2 is minimum version by default
			MinVersion: tls.VersionTLS12,
			RootCAs:    caCertPool,
		},
		Proxy: http.ProxyURL(proxyUrl),
	}

	// Disable redirect following to extract OAuth callback code.
	oauthClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	samlClient := &SAMLClient{
		Context:    ctx,
		HTTPClient: noRedirectClient,
		HTTPHost:   httpHost,
	}

	return &Client{
		Context:          ctx,
		CookieJar:        hostAwareJar,
		HTTPClient:       httpClient,
		NoRedirectClient: noRedirectClient,
		OAuthClient:      oauthClient,
		MainEndpoint:     mainEndpointURL,
		AdminEndpoint:    adminEndpointURL,
		HTTPHost:         httpHost,
		SAMLClient:       samlClient,
	}
}

// CreateFlow creates a new authentication flow.
func (c *Client) CreateFlow(input map[string]any) (*FlowResponse, error) {
	endpoint := c.MainEndpoint.JoinPath("/api/v1/authentication_flows")

	req, err := c.makeRequest(nil, endpoint, input)
	if err != nil {
		return nil, err
	}

	return c.doFlowRequest(nil, req)
}

// GetFlowState retrieves the flow state.
func (c *Client) GetFlowState(stateToken string) (*FlowResponse, error) {
	endpoint := c.MainEndpoint.JoinPath("/api/v1/authentication_flows/states")

	body := map[string]interface{}{
		"state_token": stateToken,
	}

	req, err := c.makeRequest(nil, endpoint, body)
	if err != nil {
		return nil, err
	}

	return c.doFlowRequest(nil, req)
}

// GenerateTOTPCode generates a TOTP code for the given secret.
func (c *Client) GenerateTOTPCode(secret string) (string, error) {
	totp, err := secretcode.NewTOTPFromSecret(secret)
	if err != nil {
		return "", err
	}

	code, err := totp.GenerateCode(time.Now().UTC())
	if err != nil {
		return "", err
	}

	return code, nil
}

// OAuthRedirect follows the OAuth redirect until the URL matches the given prefix.
func (c *Client) OAuthRedirect(url string, redirectUntil string) (finalURL string, err error) {
	for {
		req, err := http.NewRequestWithContext(c.Context, "GET", url, nil)
		if err != nil {
			return "", err
		}

		resp, err := c.OAuthClient.Do(req)
		if err != nil {
			return "", err
		}

		if resp.StatusCode != http.StatusFound {
			return "", fmt.Errorf("unexpected status code at %s: %v", req.URL.String(), resp.StatusCode)
		}

		location := resp.Header.Get("Location")
		if strings.HasPrefix(location, redirectUntil) {
			return location, nil
		}

		url = location
	}
}

type SetupOAuthOptions struct {
	// ClientID defaults to "e2e" when empty.
	ClientID string
	// Scope defaults to {"openid", "offline_access", "https://authgear.com/scopes/full-access"} when empty.
	Scope []string
	// SSOEnabled controls x_sso_enabled. It defaults to false (matching the
	// historical hardcoded behavior): the IDP session cookie is suppressed,
	// and the client only relies on the returned tokens. Set to true when the
	// test needs a real IDP session cookie to be set (e.g. testing
	// session-cookie-dependent behavior like RP-initiated logout).
	SSOEnabled bool
	// SSOEnabledOmitted, when true, omits x_sso_enabled from the request
	// entirely (SSOEnabled is then ignored). This models a real OIDC client
	// that doesn't know about Authgear's x_sso_enabled extension at all --
	// distinct from explicitly requesting SSOEnabled=false. Per
	// AuthorizationRequest.SuppressIDPSessionCookie's backward-compatibility
	// default, an absent x_sso_enabled still gets a real IDP session cookie,
	// but AuthorizationRequest.SSOEnabled() still defaults to false, so the
	// resulting offline grant ends up with IDPSessionID set but
	// SSOEnabled=false -- a real, common combination distinct from either
	// SSOEnabled: true or SSOEnabled: false above.
	SSOEnabledOmitted bool
	// Resource is the RFC 8707 resource indicator, omitted from the request
	// entirely when empty.
	Resource string
}

func (c *Client) SetupOAuth(opts SetupOAuthOptions) (output map[string]any, err error) {
	clientID := opts.ClientID
	if clientID == "" {
		clientID = "e2e"
	}
	scope := opts.Scope
	if len(scope) == 0 {
		scope = []string{
			"openid",
			"offline_access",
			"https://authgear.com/scopes/full-access",
		}
	}

	u := c.MainEndpoint.JoinPath("/oauth2/authorize")

	values := make(url.Values)
	values.Set("client_id", clientID)
	values.Set("redirect_uri", "http://localhost:4000")
	values.Set("response_type", "code")
	values.Set("code_challenge_method", "S256")

	codeVerifier := pkce.GenerateS256Verifier()
	values.Set("code_challenge", codeVerifier.Challenge())
	values.Set("scope", strings.Join(scope, " "))
	if !opts.SSOEnabledOmitted {
		if opts.SSOEnabled {
			values.Set("x_sso_enabled", "true")
		} else {
			values.Set("x_sso_enabled", "false")
		}
	}
	if opts.Resource != "" {
		values.Set("resource", opts.Resource)
	}

	u.RawQuery = values.Encode()

	req, err := http.NewRequestWithContext(c.Context, "GET", u.String(), nil)
	if err != nil {
		return
	}

	resp, err := c.NoRedirectClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")

	redirectURI, err := url.Parse(location)
	if err != nil {
		return
	}

	output = map[string]any{
		"query":         redirectURI.RawQuery,
		"code_verifier": codeVerifier.CodeVerifier,
	}
	return
}

type OAuthExchangeCodeOptions struct {
	CodeVerifier string
	RedirectURI  string
	// Code is used as is, and the token request has no redirect_uri: that is
	// the code of an Authentication Flow created with an authorization request.
	// RedirectURI is ignored when it is set.
	Code string
	// ClientID defaults to "e2e" when empty.
	ClientID string
	// ClientSecret is omitted from the token request when empty.
	ClientSecret string
}

type OAuthExchangeCodeResult struct {
	IDToken     map[string]any `json:"id_token"`
	AccessToken string         `json:"access_token"`
	// RawIDToken is the signed JWT string as returned by the token endpoint,
	// for use as id_token_hint in a later request (IDToken only exposes the
	// decoded claims, not the string needed for that).
	RawIDToken string `json:"raw_id_token"`
	// RefreshToken lets a test independently verify that a logout actually
	// revoked the underlying offline grant: presenting it again via a
	// refresh_token grant after logout must fail, since ParseRefreshToken
	// looks the grant up from storage, not from any in-request state.
	RefreshToken string `json:"refresh_token"`
	// DeviceSecret is returned when the device_sso scope was granted. It is
	// the actor_token of the pre-authenticated URL token exchange, so a test
	// driving that flow needs it from here rather than from a raw token
	// request. Omitted when the token response carries no device_secret.
	DeviceSecret string `json:"device_secret,omitempty"`
	// AccessTokenIsJWT and AccessTokenClaims are a best-effort decode of
	// AccessToken: false/nil when the access token is opaque (an ordinary
	// random string, not the "eyJ..." shape of a JWT), populated when it
	// parses as one — lets a test assert on access_token's aud claim
	// (resource indicators) without a dedicated JWT-decoding action.
	AccessTokenIsJWT  bool           `json:"access_token_is_jwt"`
	AccessTokenClaims map[string]any `json:"access_token_claims,omitempty"`
}

// extractCodeFromRedirectURI reads the code from the query of redirectURI.
// When there is none, it visits redirectURI first, and reads the code from the Location.
func (c *Client) extractCodeFromRedirectURI(rawRedirectURI string) (code string, err error) {
	redirectURI, err := url.Parse(rawRedirectURI)
	if err != nil {
		return
	}

	code = redirectURI.Query().Get("code")
	if code != "" && !c.isAuthgearRedirectURI(redirectURI) {
		return
	}

	req, err := http.NewRequestWithContext(c.Context, "GET", rawRedirectURI, nil)
	if err != nil {
		return
	}

	resp, err := c.NoRedirectClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	redirectURI, err = url.Parse(resp.Header.Get("Location"))
	if err != nil {
		return
	}

	code = redirectURI.Query().Get("code")
	return
}

func (c *Client) OAuthExchangeCode(opts OAuthExchangeCodeOptions) (result *OAuthExchangeCodeResult, err error) {
	code := opts.Code
	if code == "" {
		code, err = c.extractCodeFromRedirectURI(opts.RedirectURI)
		if err != nil {
			return
		}
	}

	clientID := opts.ClientID
	if clientID == "" {
		clientID = "e2e"
	}

	u := c.MainEndpoint.JoinPath("/oauth2/token")

	values := make(url.Values)
	values.Set("grant_type", "authorization_code")
	values.Set("client_id", clientID)
	values.Set("code", code)
	if opts.Code == "" {
		values.Set("redirect_uri", "http://localhost:4000")
	}
	values.Set("code_verifier", opts.CodeVerifier)
	if opts.ClientSecret != "" {
		values.Set("client_secret", opts.ClientSecret)
	}

	tokenReq, err := http.NewRequestWithContext(
		c.Context,
		"POST",
		u.String(),
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tokenResp, err := c.NoRedirectClient.Do(tokenReq)
	if err != nil {
		return
	}
	defer tokenResp.Body.Close()

	var tokenRespBody map[string]any
	err = json.NewDecoder(tokenResp.Body).Decode(&tokenRespBody)
	if err != nil {
		return
	}

	if _, ok := tokenRespBody["error"]; ok {
		return nil, fmt.Errorf("token request failed for redirect_uri=%s code=%q: %v", opts.RedirectURI, code, tokenRespBody)
	}

	// Without the openid scope, no id_token is issued; IDToken is then nil.
	var idTokenMap map[string]any
	var idTokenStr string
	if idTokenValue, ok := tokenRespBody["id_token"]; ok {
		idTokenStr, ok = idTokenValue.(string)
		if !ok {
			return nil, fmt.Errorf("token response id_token is not a string: %T", idTokenValue)
		}

		var idToken jwt.Token
		idToken, err = jwt.ParseInsecure([]byte(idTokenStr))
		if err != nil {
			return
		}

		idTokenMap, err = idToken.AsMap(c.Context)
		if err != nil {
			return
		}
	}

	accessToken, _ := tokenRespBody["access_token"].(string)
	refreshToken, _ := tokenRespBody["refresh_token"].(string)
	deviceSecret, _ := tokenRespBody["device_secret"].(string)

	var accessTokenIsJWT bool
	var accessTokenClaims map[string]any
	if accessTok, err := jwt.ParseInsecure([]byte(accessToken)); err == nil {
		if m, err := accessTok.AsMap(c.Context); err == nil {
			accessTokenIsJWT = true
			accessTokenClaims = m
		}
	}

	result = &OAuthExchangeCodeResult{
		IDToken:           idTokenMap,
		AccessToken:       accessToken,
		RawIDToken:        idTokenStr,
		RefreshToken:      refreshToken,
		DeviceSecret:      deviceSecret,
		AccessTokenIsJWT:  accessTokenIsJWT,
		AccessTokenClaims: accessTokenClaims,
	}
	return
}

type OAuthRefreshTokenOptions struct {
	RefreshToken string
	// ClientID defaults to "e2e" when empty.
	ClientID string
	// Resource is the RFC 8707 resource indicator, omitted from the
	// refresh_token grant request entirely when empty (not the same as an
	// explicitly-empty resource=, which this framework has no way to send).
	Resource string
}

type OAuthRefreshTokenResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	// AccessTokenIsJWT and AccessTokenClaims are a best-effort decode of
	// AccessToken, same rationale as OAuthExchangeCodeResult's fields of the
	// same name -- lets a test assert on the refreshed access token's aud
	// claim without a dedicated JWT-decoding action.
	AccessTokenIsJWT  bool           `json:"access_token_is_jwt"`
	AccessTokenClaims map[string]any `json:"access_token_claims,omitempty"`
}

func (c *Client) OAuthRefreshToken(opts OAuthRefreshTokenOptions) (result *OAuthRefreshTokenResult, err error) {
	clientID := opts.ClientID
	if clientID == "" {
		clientID = "e2e"
	}

	u := c.MainEndpoint.JoinPath("/oauth2/token")

	values := make(url.Values)
	values.Set("grant_type", "refresh_token")
	values.Set("client_id", clientID)
	values.Set("refresh_token", opts.RefreshToken)
	if opts.Resource != "" {
		values.Set("resource", opts.Resource)
	}

	tokenReq, err := http.NewRequestWithContext(
		c.Context,
		"POST",
		u.String(),
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tokenResp, err := c.NoRedirectClient.Do(tokenReq)
	if err != nil {
		return
	}
	defer tokenResp.Body.Close()

	var tokenRespBody map[string]any
	err = json.NewDecoder(tokenResp.Body).Decode(&tokenRespBody)
	if err != nil {
		return
	}

	accessToken, ok := tokenRespBody["access_token"].(string)
	if !ok {
		return nil, fmt.Errorf("refresh_token response missing access_token: %v", tokenRespBody)
	}
	refreshToken, _ := tokenRespBody["refresh_token"].(string)

	var accessTokenIsJWT bool
	var accessTokenClaims map[string]any
	if accessTok, err := jwt.ParseInsecure([]byte(accessToken)); err == nil {
		if m, err := accessTok.AsMap(c.Context); err == nil {
			accessTokenIsJWT = true
			accessTokenClaims = m
		}
	}

	result = &OAuthRefreshTokenResult{
		AccessToken:       accessToken,
		RefreshToken:      refreshToken,
		AccessTokenIsJWT:  accessTokenIsJWT,
		AccessTokenClaims: accessTokenClaims,
	}
	return
}

// ApproveConsent approves the OAuth consent screen for a non-first-party
// client on its first grant. redirectURI is the login flow's
// finish_redirect_uri: reaching the consent page requires following the
// same-origin redirect chain from there (through /oauth2/authorize deciding
// consent is required) down to /oauth2/consent, which carries the oauth
// session reference in its query/cookie state - unlike SetupOAuth's redirect,
// there is no fixed, parameter-free consent URL to GET directly.
// It assumes the current cookie jar already holds a session cookie from a
// prior login.
func (c *Client) ApproveConsent(redirectURI string) (output map[string]any, err error) {
	getReq, err := http.NewRequestWithContext(c.Context, "GET", redirectURI, nil)
	if err != nil {
		return
	}

	// Follow the same-origin redirect chain (finish_redirect_uri ->
	// /oauth2/authorize -> /oauth2/consent) down to the rendered consent
	// page; unlike the post-consent redirect to the client's redirect_uri,
	// every hop here stays on Authgear's own origin.
	getResp, err := c.HTTPClient.Do(getReq)
	if err != nil {
		return
	}
	defer getResp.Body.Close()

	consentURL := getResp.Request.URL.String()

	values := make(url.Values)
	values.Set("x_action", "consent")

	postReq, err := http.NewRequestWithContext(
		c.Context,
		"POST",
		consentURL,
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return
	}
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	postResp, err := c.NoRedirectClient.Do(postReq)
	if err != nil {
		return
	}
	defer postResp.Body.Close()

	output = map[string]any{
		"redirect_uri": postResp.Header.Get("Location"),
	}
	return
}

func (c *Client) isAuthgearRedirectURI(u *url.URL) bool {
	if u == nil {
		return false
	}
	if u.Host == "" {
		return true
	}
	return u.Host == c.MainEndpoint.Host || u.Host == string(c.HTTPHost)
}

// InputFlow submits the input to the flow.
func (c *Client) InputFlow(w http.ResponseWriter, r *http.Request, stateToken string, input map[string]interface{}) (*FlowResponse, error) {
	endpoint := c.MainEndpoint.JoinPath("/api/v1/authentication_flows/states/input")

	body := map[string]interface{}{
		"input": input,
	}
	if stateToken != "" {
		body["state_token"] = stateToken
	}

	req, err := c.makeRequest(r, endpoint, body)
	if err != nil {
		return nil, err
	}

	return c.doFlowRequest(w, req)
}

func (c *Client) InjectSession(idpSessionID string, idpSessionToken string) {
	encodedToken := idpsession.E2EEncodeToken(idpSessionID, idpSessionToken)
	urlWithProjectHost := c.MainEndpoint.JoinPath("")
	urlWithProjectHost.Host = string(c.HTTPHost)
	c.CookieJar.SetCookies(urlWithProjectHost, []*http.Cookie{
		{Name: "session", Value: encodedToken},
	})
}

// ClearCookies discards every cookie the client has accumulated so far
// (e.g. a prior login's session and same-site-strict companion cookie) by
// replacing the jar with a fresh, empty one. Unlike a real browser, this
// client's cookiejar does not model SameSite policy at all, so cookies set
// by an earlier interactive step (which a real cross-site caller would
// never see attached) otherwise leak into later requests in the same test
// case and mask SameSite-dependent behavior. If names is non-empty, only
// those cookies (by exact name) are removed; everything else (e.g. the
// current session cookie) is preserved.
func (c *Client) ClearCookies(names ...string) {
	if len(names) == 0 {
		jar, err := cookiejar.New(nil)
		if err != nil {
			panic(err)
		}
		hostAwareJar := &HostAwareCookieJar{
			Jar:           jar,
			CorrectedHost: string(c.HTTPHost),
		}
		c.CookieJar = hostAwareJar
		c.HTTPClient.Jar = hostAwareJar
		c.NoRedirectClient.Jar = hostAwareJar
		return
	}

	urlWithProjectHost := c.MainEndpoint.JoinPath("")
	urlWithProjectHost.Host = string(c.HTTPHost)
	expired := make([]*http.Cookie, len(names))
	for i, name := range names {
		expired[i] = &http.Cookie{Name: name, Value: "", MaxAge: -1}
	}
	c.CookieJar.SetCookies(urlWithProjectHost, expired)
}

func (c *Client) SendSAMLRequest(
	path string,
	samlElementName string,
	samlElementXML string,
	binding SAMLBinding,
	relayState string,
	fn func(r *http.Response) error) error {
	destination := c.MainEndpoint.JoinPath(path)
	switch binding {
	case SAMLBindingHTTPPost:
		return c.SAMLClient.SendSAMLRequestWithHTTPPost(
			samlElementName,
			samlElementXML,
			destination,
			relayState,
			fn,
		)
	case SAMLBindingHTTPRedirect:
		return c.SAMLClient.SendSAMLRequestWithHTTPRedirect(
			samlElementName,
			samlElementXML,
			destination,
			relayState,
			fn,
		)
	default:
		return fmt.Errorf("unknown saml binding %s", binding)
	}
}

func (c *Client) MakeHTTPRequest(
	opts MakeHTTPRequestOptions,
	fn func(r *http.Response) error) error {
	buf := bytes.NewBufferString(opts.Body)

	req, err := http.NewRequestWithContext(c.Context, opts.Method, opts.URL, buf)
	if err != nil {
		return err
	}

	// Most e2e webapp requests go to the main listen address but must still
	// carry the per-app host so project-scoped cookies are attached.
	if req.URL.Host == c.MainEndpoint.Host {
		req.Host = string(c.HTTPHost)
	}

	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	if isUnsafeMethod(opts.Method) {
		if req.Header.Get("Sec-Fetch-Site") == "" {
			req.Header.Set("Sec-Fetch-Site", "same-origin")
		}
		if req.Header.Get("Origin") == "" {
			req.Header.Set("Origin", fmt.Sprintf("http://%s", c.HTTPHost))
		}
	}

	req.Header.Set("Content-Length", strconv.Itoa(buf.Len()))

	httpClient := c.HTTPClient
	if !opts.FollowRedirects {
		httpClient = c.NoRedirectClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return fn(resp)
}

func isUnsafeMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (c *Client) makeRequest(maybeOriginalRequest *http.Request, endpoint *url.URL, body interface{}) (*http.Request, error) {
	var buf bytes.Buffer

	err := json.NewEncoder(&buf).Encode(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(c.Context, "POST", endpoint.String(), &buf)
	if err != nil {
		return nil, err
	}

	req.Host = string(c.HTTPHost)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Length", strconv.Itoa(buf.Len()))

	if maybeOriginalRequest != nil {
		for _, c := range maybeOriginalRequest.Cookies() {
			req.AddCookie(c)
		}
	}

	return req, nil
}

func (c *Client) doFlowRequest(maybeResponseWriter http.ResponseWriter, r *http.Request) (*FlowResponse, error) {
	resp, err := c.HTTPClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Forward cookies.
	if maybeResponseWriter != nil {
		for _, c := range resp.Cookies() {
			httputil.UpdateCookie(maybeResponseWriter, c)
		}
	}

	var httpResponse HTTPResponse
	err = json.NewDecoder(resp.Body).Decode(&httpResponse)
	if err != nil {
		return nil, err
	}

	if httpResponse.Error != nil {
		return nil, httpResponse.Error
	}

	return httpResponse.Result, nil
}

type GraphQLAPIRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

type GraphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Extensions struct {
			ErrorName string `json:"errorName"`
			Reason    string `json:"reason"`
		} `json:"extensions"`
	} `json:"errors"`
	// Error carries the api.Response envelope the Admin API returns when it
	// rejects a request *before* executing it -- exceeding a rate limit, or
	// carrying too many mutation fields. Those rejections never reach the
	// GraphQL executor, so they appear here rather than in Errors, and the
	// response carries a non-200 status.
	Error *GraphQLResponseError `json:"error"`
}

type GraphQLResponseError struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Info   struct {
		RateLimit struct {
			Name  string `json:"name"`
			Group string `json:"group"`
		} `json:"rate_limit"`
	} `json:"info"`
}

// In e2e test, recommend to use `GraphQLAPIRaw` below to check the response in JSON string format over a GraphQLResponse Object
func (c *Client) GraphQLAPI(body GraphQLAPIRequest) (*GraphQLResponse, error) {
	endpoint := c.AdminEndpoint.JoinPath("/_api/admin/graphql")

	req, err := c.makeRequest(nil, endpoint, body)
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var graphQLResponse GraphQLResponse
	err = json.NewDecoder(resp.Body).Decode(&graphQLResponse)
	if err != nil {
		return nil, err
	}

	return &graphQLResponse, nil
}

func (c *Client) GraphQLAPIRaw(body GraphQLAPIRequest) (string, error) {
	endpoint := c.AdminEndpoint.JoinPath("/_api/admin/graphql")

	req, err := c.makeRequest(nil, endpoint, body)
	if err != nil {
		return "", err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

type UserImportRequest struct {
	JSONDocument string
}

type UserImportResponseResult struct {
	ID          string                     `json:"id"`
	CreatedAt   *time.Time                 `json:"created_at"`
	CompletedAt *time.Time                 `json:"completed_at,omitzero"`
	Status      string                     `json:"status"`
	Summary     *UserImportResponseSummary `json:"summary,omitzero"`
	Details     []UserImportResponseDetail `json:"details,omitzero"`
}

type UserImportResponseSummary struct {
	Total    int `json:"total"`
	Inserted int `json:"inserted"`
	Updated  int `json:"updated"`
	Skipped  int `json:"skipped"`
	Failed   int `json:"failed"`
}

type UserImportResponseDetail struct {
	Index    int                         `json:"index"`
	Outcome  string                      `json:"outcome"`
	UserID   string                      `json:"user_id,omitzero"`
	Record   map[string]interface{}      `json:"record"`
	Warnings []UserImportResponseWarning `json:"warnings,omitzero"`
	Errors   []*apierrors.APIError       `json:"errors,omitzero"`
}

type UserImportResponseWarning struct {
	Message string `json:"message"`
}

type UserImportResponse struct {
	Result *UserImportResponseResult `json:"result,omitzero"`
	Error  *apierrors.APIError       `json:"error,omitempty"`
}

func (c *Client) CreateUserImport(body UserImportRequest) (*UserImportResponseResult, error) {
	endpoint := c.AdminEndpoint.JoinPath("/_api/admin/users/import")

	req, err := c.makeRequest(nil, endpoint, json.RawMessage(body.JSONDocument))
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userImportResponse UserImportResponse
	err = json.NewDecoder(resp.Body).Decode(&userImportResponse)
	if err != nil {
		return nil, err
	}

	if userImportResponse.Error != nil {
		return nil, userImportResponse.Error
	}

	return userImportResponse.Result, nil
}

func (c *Client) GetUserImport(id string) (*UserImportResponseResult, error) {
	endpoint := c.AdminEndpoint.JoinPath("/_api/admin/users/import").JoinPath(id)

	req, err := http.NewRequestWithContext(c.Context, "GET", endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Host = string(c.HTTPHost)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userImportResponse UserImportResponse
	err = json.NewDecoder(resp.Body).Decode(&userImportResponse)
	if err != nil {
		return nil, err
	}

	if userImportResponse.Error != nil {
		return nil, userImportResponse.Error
	}

	return userImportResponse.Result, nil
}
