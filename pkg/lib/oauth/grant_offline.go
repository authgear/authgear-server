package oauth

import (
	"context"
	"crypto/subtle"
	"slices"
	"time"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/dpop"
	"github.com/authgear/authgear-server/pkg/lib/session"
	"github.com/authgear/authgear-server/pkg/lib/session/access"
	"github.com/authgear/authgear-server/pkg/util/deviceinfo"
	"github.com/authgear/authgear-server/pkg/util/geoip"
	"github.com/authgear/authgear-server/pkg/util/setutil"
)

type OfflineGrantRefreshToken struct {
	// InitialTokenHash is effectively the ID of this OfflineGrantRefreshToken
	InitialTokenHash string    `json:"token_hash"`
	ClientID         string    `json:"client_id"`
	CreatedAt        time.Time `json:"created_at"`
	Scopes           []string  `json:"scopes"`
	AuthorizationID  string    `json:"authz_id"`
	DPoPJKT          string    `json:"dpop_jkt"`
	// AccessInfo was added on 2025-07-15
	// Refresh token created before the day has nil AccessInfo
	AccessInfo *access.Info `json:"access_info"`
	// ExpireAt was added on 2025-07-28
	// Refresh token created before the day has nil ExpireAt.
	// Only short-lived pre-authenticated URL refresh token created after the day has non-nil ExpireAt.
	ExpireAt *time.Time `json:"expire_at"`

	// Set after the refresh token rotated at least once
	RotatedTokenHash *string    `json:"rotated_token_hash,omitzero"`
	RotatedAt        *time.Time `json:"rotated_at,omitzero"`

	// ResourceURI was added on 2026-08-18. Refresh tokens created before that
	// date have an empty ResourceURI (equivalent to no resource bound) —
	// matches the existing nil-AccessInfo/nil-ExpireAt backward-compatibility
	// comments above. Rotation (RotateOfflineGrantRefreshToken) mutates this
	// same struct in place rather than creating a new one, so ResourceURI
	// automatically carries forward across rotation with no extra code.
	ResourceURI string `json:"resource_uri,omitempty"`
}

type OfflineGrant struct {
	AppID           string `json:"app_id"`
	ID              string `json:"id"`
	InitialClientID string `json:"client_id"`
	// IDPSessionID refers to the IDP session.
	IDPSessionID string `json:"idp_session_id,omitempty"`
	// IdentityID refers to the identity.
	// It is only set for biometric authentication.
	IdentityID string `json:"identity_id,omitempty"`

	CreatedAt       time.Time `json:"created_at"`
	AuthenticatedAt time.Time `json:"authenticated_at"`

	Attrs      session.Attrs `json:"attrs"`
	AccessInfo access.Info   `json:"access_info"`

	DeviceInfo map[string]any `json:"device_info,omitempty"`

	SSOEnabled bool `json:"sso_enabled,omitempty"`

	App2AppDeviceKeyJWKJSON string `json:"app2app_device_key_jwk_json"`
	DeviceSecretHash        string `json:"device_secret_hash"`
	DeviceSecretDPoPJKT     string `json:"device_secret_dpop_jkt"`

	RefreshTokens []OfflineGrantRefreshToken `json:"refresh_tokens,omitempty"`

	ParticipatedSAMLServiceProviderIDs []string `json:"participated_saml_service_provider_ids,omitempty"`

	// Readonly fields for backward compatibility.
	// Write these fields in OfflineGrantRefreshToken
	Deprecated_AuthorizationID string   `json:"authz_id"`
	Deprecated_Scopes          []string `json:"scopes"`
	Deprecated_TokenHash       string   `json:"token_hash"`

	// ExpireAtForResolvedSession is a transient field that tells when the session will exire at, computed now.
	// Note that ExpireAtForResolvedSession will keep changing if idle timeout is enabled.
	// This is NOT supposed to be stored, hence it is json-ignored.
	// This field is always the expiry of the OfflineGrant, but not the expiry of any of the children refresh tokens
	// Expiry of children refresh tokens could be shorter due to different last access time
	ExpireAtForResolvedSession time.Time `json:"-"`
}

var _ session.ListableSession = &OfflineGrant{}

// ResolvedRefreshToken is an offline grant accessed through one of its
// refresh tokens. It is not a session.ResolvedSession; see OfflineGrantSession.
type ResolvedRefreshToken struct {
	OfflineGrant *OfflineGrant
	// OfflineGrantRefreshToken is the matched refresh token. For a legacy
	// grant, it is built from the grant's own fields.
	OfflineGrantRefreshToken
}

// OfflineGrantSession is an offline grant accessed by a request credential:
// an access token, or an app session token cookie. Construct it with
// NewAccessTokenSession or NewAppSessionTokenSession.
type OfflineGrantSession struct {
	refreshToken      *ResolvedRefreshToken
	accessTokenScopes []string
	tokenType         session.TokenType
}

// NewAccessTokenSession is the session of a request authenticated by an
// access token issued from rt.
func NewAccessTokenSession(rt *ResolvedRefreshToken, grant *AccessGrant, tokenType session.TokenType) *OfflineGrantSession {
	return &OfflineGrantSession{
		refreshToken:      rt,
		accessTokenScopes: grant.Scopes,
		tokenType:         tokenType,
	}
}

// NewAppSessionTokenSession is the session of a request authenticated by an
// app session token cookie issued from rt. It always has full access.
func NewAppSessionTokenSession(rt *ResolvedRefreshToken) *OfflineGrantSession {
	return &OfflineGrantSession{
		refreshToken:      rt,
		accessTokenScopes: []string{FullAccessScope},
		tokenType:         session.TokenTypeAppSession,
	}
}

// RefreshToken is the refresh token the request credential was issued from.
func (o *OfflineGrantSession) RefreshToken() *ResolvedRefreshToken {
	return o.refreshToken
}

// OfflineGrant is RefreshToken().OfflineGrant.
func (o *OfflineGrantSession) OfflineGrant() *OfflineGrant {
	return o.refreshToken.OfflineGrant
}

// AccessTokenScopes are the scopes of the request credential, which may be
// narrower than those of its refresh token.
func (o *OfflineGrantSession) AccessTokenScopes() []string {
	return o.accessTokenScopes
}

func (o *OfflineGrantSession) Session() {}
func (o *OfflineGrantSession) SessionID() string {
	return o.OfflineGrant().ID
}
func (o *OfflineGrantSession) SessionType() session.Type {
	return o.OfflineGrant().SessionType()
}
func (o *OfflineGrantSession) GetTokenType() session.TokenType {
	return o.tokenType
}
func (o *OfflineGrantSession) GetCreatedAt() time.Time {
	return o.refreshToken.CreatedAt
}
func (o *OfflineGrantSession) GetExpireAt() time.Time {
	return o.OfflineGrant().ExpireAtForResolvedSession
}
func (o *OfflineGrantSession) GetAuthenticationInfo() authenticationinfo.T {
	return o.OfflineGrant().GetAuthenticationInfo()
}
func (o *OfflineGrantSession) GetAccessInfo() *access.Info {
	return &o.OfflineGrant().AccessInfo
}
func (o *OfflineGrantSession) SSOGroupIDPSessionID() string {
	return o.OfflineGrant().SSOGroupIDPSessionID()
}
func (o *OfflineGrantSession) CreateNewAuthenticationInfoByThisSession() authenticationinfo.T {
	amr, _ := o.OfflineGrant().GetOIDCAMR()
	return authenticationinfo.T{
		UserID:                     o.OfflineGrant().GetUserID(),
		AuthenticatedAt:            o.OfflineGrant().GetAuthenticatedAt(),
		AMR:                        amr,
		AuthenticatedBySessionType: string(o.SessionType()),
		AuthenticatedBySessionID:   o.SessionID(),
	}
}

func (g *ResolvedRefreshToken) MatchDPoPJKT(
	ctx context.Context,
	client *config.OAuthClientConfig,
	errorLogger func(err error),
) error {
	var checker oauthDPoPChecker = func(proof *dpop.DPoPProof) error {
		if g.DPoPJKT == "" {
			// Not binded, always ok
			return nil
		}
		if proof == nil {
			return dpop.NewErrUnmatchedJKT("expect DPoP proof exist to use the offline grant session",
				&g.DPoPJKT,
				nil,
			)
		}
		if subtle.ConstantTimeCompare([]byte(proof.JKT), []byte(g.DPoPJKT)) == 1 {
			return nil
		}
		return dpop.NewErrUnmatchedJKT("failed to match DPoP JKT of offline grant session",
			&g.DPoPJKT,
			&proof.JKT,
		)
	}
	return checkDPoPWithClient(ctx, client, checker, errorLogger)
}

var _ session.ResolvedSession = &OfflineGrantSession{}

func (g *OfflineGrant) ListableSession()          {}
func (g *OfflineGrant) SessionID() string         { return g.ID }
func (g *OfflineGrant) SessionType() session.Type { return session.TypeOfflineGrant }

func (g *OfflineGrant) GetCreatedAt() time.Time               { return g.CreatedAt }
func (g *OfflineGrant) GetAuthenticatedAt() time.Time         { return g.AuthenticatedAt }
func (g *OfflineGrant) GetAccessInfo() *access.Info           { return &g.AccessInfo }
func (g *OfflineGrant) GetDeviceInfo() (map[string]any, bool) { return g.DeviceInfo, true }
func (g *OfflineGrant) GetUserID() string                     { return g.Attrs.UserID }
func (g *OfflineGrant) GetOIDCAMR() ([]string, bool)          { return g.Attrs.GetAMR() }

func (g *OfflineGrant) ToAPIModel() *model.Session {
	var displayName string
	formattedDeviceInfo := deviceinfo.DeviceModel(g.DeviceInfo)
	ua := model.ParseUserAgent(g.AccessInfo.LastAccess.UserAgent)
	if formattedDeviceInfo != "" {
		displayName = formattedDeviceInfo
	} else {
		displayName = ua.Format()
	}

	amr, _ := g.Attrs.GetAMR()

	apiModel := &model.Session{
		Meta: model.Meta{
			ID:        g.ID,
			CreatedAt: g.CreatedAt,
			// TODO(session): Session Updated At should be the time user actively updates it.
			UpdatedAt: g.AccessInfo.LastAccess.Timestamp,
		},
		Type: model.SessionTypeOfflineGrant,

		AMR:      amr,
		ClientID: &g.InitialClientID,

		LastAccessedAt:   g.AccessInfo.LastAccess.Timestamp,
		CreatedByIP:      g.AccessInfo.InitialAccess.RemoteIP,
		LastAccessedByIP: g.AccessInfo.LastAccess.RemoteIP,

		DisplayName:     displayName,
		ApplicationName: deviceinfo.ApplicationName(g.DeviceInfo),
		UserAgent:       ua.Raw,
	}

	ipInfo, ok := geoip.IPString(g.AccessInfo.LastAccess.RemoteIP)
	if ok {
		apiModel.LastAccessedByIPCountryCode = ipInfo.CountryCode
		apiModel.LastAccessedByIPEnglishCountryName = ipInfo.EnglishCountryName
	}

	return apiModel
}

func (g *OfflineGrant) GetAuthenticationInfo() authenticationinfo.T {
	amr, _ := g.GetOIDCAMR()
	return authenticationinfo.T{
		UserID:          g.GetUserID(),
		AuthenticatedAt: g.GetAuthenticatedAt(),
		AMR:             amr,
	}
}

func (g *OfflineGrant) SSOGroupIDPSessionID() string {
	if g.SSOEnabled {
		return g.IDPSessionID
	}
	return ""
}

// IsSameSSOGroup returns true when the session argument
//   - is the same offline grant
//   - is the idp session that this offline grant's IDPSessionID names directly
//     (regardless of this offline grant's own SSOEnabled: creating an offline
//     grant from an existing/created IDP session is itself what makes it part
//     of that session's group, whether or not the client that requested it
//     also asked for cross-client SSO sharing)
//   - is another offline grant in the same sso group (that other grant needs
//     to be sso enabled, via SSOGroupIDPSessionID, for grant-to-grant sharing
//     to apply)
func (g *OfflineGrant) IsSameSSOGroup(ss session.SessionBase) bool {
	if g.EqualSession(ss) {
		return true
	}

	if g.IDPSessionID == "" {
		return false
	}

	return g.IDPSessionID == ss.SSOGroupIDPSessionID()
}

func (g *OfflineGrant) EqualSession(ss session.SessionBase) bool {
	return g.SessionID() == ss.SessionID() && g.SessionType() == ss.SessionType()
}

// ResolveRefreshToken finds the refresh token of g by its current or initial
// hash.
func (g *OfflineGrant) ResolveRefreshToken(refreshTokenHash string) (*ResolvedRefreshToken, bool) {
	// Note(tung): For backward compatibility,
	// if refreshTokenHash is empty, the "root" offline grant should be used
	isEmpty := subtle.ConstantTimeCompare([]byte(refreshTokenHash), []byte("")) == 1
	isEqualRoot := subtle.ConstantTimeCompare([]byte(refreshTokenHash), []byte(g.Deprecated_TokenHash)) == 1
	if isEmpty || isEqualRoot {
		return &ResolvedRefreshToken{
			OfflineGrant: g,
			OfflineGrantRefreshToken: OfflineGrantRefreshToken{
				InitialTokenHash: g.Deprecated_TokenHash,
				ClientID:         g.InitialClientID,
				CreatedAt:        g.CreatedAt,
				Scopes:           g.Deprecated_Scopes,
				AuthorizationID:  g.Deprecated_AuthorizationID,
			},
		}, true
	}

	for _, token := range g.RefreshTokens {
		if token.MatchCurrentHash(refreshTokenHash) || token.MatchInitialHash(refreshTokenHash) {
			return &ResolvedRefreshToken{
				OfflineGrant:             g,
				OfflineGrantRefreshToken: token,
			}, true
		}
	}

	return nil, false
}

func (g *OfflineGrant) MatchCurrentHash(refreshTokenHash string) bool {
	var result bool = false
	if subtle.ConstantTimeCompare([]byte(refreshTokenHash), []byte(g.Deprecated_TokenHash)) == 1 {
		result = true
	}

	for _, token := range g.RefreshTokens {
		if token.MatchCurrentHash(refreshTokenHash) {
			result = true
		}
	}

	return result
}

func (g *OfflineGrant) MatchDeviceSecretDPoPJKT(
	ctx context.Context,
	client *config.OAuthClientConfig,
	errorLogger func(err error),
) error {
	var checker oauthDPoPChecker = func(proof *dpop.DPoPProof) error {
		if g.DeviceSecretDPoPJKT == "" {
			// Not binded, always ok
			return nil
		}
		if proof == nil {
			return dpop.NewErrUnmatchedJKT("expect DPoP proof exist to use the device secret",
				&g.DeviceSecretDPoPJKT,
				nil,
			)
		}
		if subtle.ConstantTimeCompare([]byte(proof.JKT), []byte(g.DeviceSecretDPoPJKT)) == 1 {
			return nil
		}
		return dpop.NewErrUnmatchedJKT("failed to match DPoP JKT of device secret",
			&g.DeviceSecretDPoPJKT,
			&proof.JKT,
		)
	}

	return checkDPoPWithClient(ctx, client, checker, errorLogger)
}

func (g *OfflineGrant) HasClientID(clientID string) bool {
	if g.InitialClientID == clientID {
		return true
	}
	for _, token := range g.RefreshTokens {
		if token.ClientID == clientID {
			return true
		}
	}

	return false
}

func (g *OfflineGrant) GetRemovableInitialTokenHashesByAuthorizationID(
	authorizationID string) (tokenHashes []string, shouldRemoveOfflinegrant bool) {
	shouldRemoveOfflinegrant = false
	tokenHashes = []string{}

	if g.Deprecated_AuthorizationID == authorizationID {
		shouldRemoveOfflinegrant = true
		tokenHashes = append(tokenHashes, g.Deprecated_TokenHash)
	}
	for _, token := range g.RefreshTokens {
		if token.AuthorizationID == authorizationID {
			tokenHashes = append(tokenHashes, token.InitialTokenHash)
		}
	}

	return tokenHashes, shouldRemoveOfflinegrant
}

func (g *OfflineGrant) GetAllRemovableInitialTokenHashesExcludeClientIDs(
	clientIDs []string) (tokenHashes []string, shouldRemoveOfflinegrant bool) {
	shouldRemoveOfflinegrant = false
	tokenHashes = []string{}
	clientIDsSet := map[string]any{}
	for _, clientID := range clientIDs {
		clientIDsSet[clientID] = clientID
	}

	if _, exist := clientIDsSet[g.Deprecated_AuthorizationID]; !exist {
		shouldRemoveOfflinegrant = true
		tokenHashes = append(tokenHashes, g.Deprecated_TokenHash)
	}
	for _, token := range g.RefreshTokens {
		if _, exist := clientIDsSet[token.AuthorizationID]; !exist {
			tokenHashes = append(tokenHashes, token.InitialTokenHash)
		}
	}

	return tokenHashes, shouldRemoveOfflinegrant
}

func (g *OfflineGrant) HasValidTokens() bool {
	if g.Deprecated_TokenHash != "" {
		return true
	}

	return len(g.RefreshTokens) > 0
}

func (g *OfflineGrant) getScopesSet(clientID string) map[string]struct{} {
	clientScopes := map[string]struct{}{}

	if g.InitialClientID == clientID {
		for _, scope := range g.Deprecated_Scopes {
			clientScopes[scope] = struct{}{}
		}
	}

	for _, token := range g.RefreshTokens {
		if token.ClientID == clientID {
			for _, scope := range token.Scopes {
				clientScopes[scope] = struct{}{}
			}
		}
	}

	return clientScopes
}

// ScopesByResourceURI groups the scopes of clientID's refresh tokens by the
// Resource each is bound to, "" for unbound.
func (g *OfflineGrant) ScopesByResourceURI(clientID string) map[string][]string {
	result := map[string][]string{}
	add := func(resourceURI string, scopes []string) {
		for _, scope := range scopes {
			if !slices.Contains(result[resourceURI], scope) {
				result[resourceURI] = append(result[resourceURI], scope)
			}
		}
	}

	if g.InitialClientID == clientID {
		add("", g.Deprecated_Scopes)
	}
	for _, token := range g.RefreshTokens {
		if token.ClientID == clientID {
			add(token.ResourceURI, token.Scopes)
		}
	}

	return result
}

func (g *OfflineGrant) GetScopes(clientID string) []string {
	clientScopes := g.getScopesSet(clientID)

	result := []string{}
	for scope := range clientScopes {
		result = append(result, scope)
	}
	return result
}

func (g *OfflineGrant) HasAllScopes(clientID string, requiredScopes []string) bool {
	clientScopes := g.getScopesSet(clientID)

	hasAll := true

	for _, scope := range requiredScopes {
		if _, exist := clientScopes[scope]; !exist {
			hasAll = false
		}
	}

	return hasAll
}

func (g *OfflineGrant) IsOnlyUsedInClientIDs(clientIDs []string) bool {
	result := true
	clientIDSet := map[string]any{}
	for _, clientID := range clientIDs {
		clientIDSet[clientID] = clientID
	}

	if _, exist := clientIDSet[g.InitialClientID]; !exist {
		result = false
	}
	for _, token := range g.RefreshTokens {
		if _, exist := clientIDSet[token.ClientID]; !exist {
			result = false
		}
	}
	return result
}

func (s *OfflineGrant) GetParticipatedSAMLServiceProviderIDsSet() setutil.Set[string] {
	return setutil.NewSetFromSlice(s.ParticipatedSAMLServiceProviderIDs, setutil.Identity)
}

func (t *OfflineGrantRefreshToken) MatchCurrentHash(anotherHash string) bool {
	if t.RotatedTokenHash != nil {
		return subtle.ConstantTimeCompare([]byte(anotherHash), []byte(*t.RotatedTokenHash)) == 1
	}
	return subtle.ConstantTimeCompare([]byte(anotherHash), []byte(t.InitialTokenHash)) == 1
}

func (t *OfflineGrantRefreshToken) MatchInitialHash(anotherHash string) bool {
	return subtle.ConstantTimeCompare([]byte(anotherHash), []byte(t.InitialTokenHash)) == 1
}
