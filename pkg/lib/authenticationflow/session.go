package authenticationflow

import (
	"context"
	"maps"

	"github.com/authgear/authgear-server/pkg/lib/otelauthgear"
	"github.com/authgear/authgear-server/pkg/lib/uiparam"
	"github.com/authgear/authgear-server/pkg/util/intl"
)

// Session must not contain web session ID.
// This is to ensure webapp does not have privilege in authflow.
type Session struct {
	FlowID string `json:"flow_id"`

	OAuthSessionID string `json:"oauth_session_id,omitempty"`
	SAMLSessionID  string `json:"saml_session_id,omitempty"`

	ClientID    string   `json:"client_id,omitempty"`
	RedirectURI string   `json:"redirect_uri,omitempty"`
	Prompt      []string `json:"prompt,omitempty"`
	State       string   `json:"state,omitempty"`
	XState      string   `json:"x_state,omitempty"`
	UILocales   string   `json:"ui_locales,omitempty"`

	BotProtectionVerificationResult *BotProtectionVerificationResult `json:"bot_protection_verification_result,omitempty"`
	IDToken                         string                           `json:"id_token,omitempty"`
	SuppressIDPSessionCookie        bool                             `json:"suppress_idp_session_cookie,omitempty"`
	// FinishWithOAuthCode is true when the flow was created with an
	// authorization request. It finishes with a code instead of a redirect URI.
	FinishWithOAuthCode bool   `json:"finish_with_oauth_code,omitempty"`
	UserIDHint          string `json:"user_id_hint,omitempty"`
	IDTokenHintSID      string `json:"id_token_hint_sid,omitempty"`
	LoginHint           string `json:"login_hint,omitempty"`

	// SMSOTPSentCountByPhone tracks how many SMS OTPs were sent per phone number in this flow.
	// Used by the root-flow OnCommitEffect to compute unverified sends for alt-auth exclusion.
	SMSOTPSentCountByPhone map[string]int `json:"sms_otp_sent_count_by_phone,omitempty"`
	// SMSOTPVerifiedCountByPhone tracks how many SMS OTPs were verified per phone number.
	SMSOTPVerifiedCountByPhone map[string]int `json:"sms_otp_verified_count_by_phone,omitempty"`
}

type SessionOutput struct {
	FlowID      string `json:"flow_id"`
	ClientID    string `json:"client_id,omitempty"`
	RedirectURI string `json:"redirect_uri,omitempty"`
}

type SessionOptions struct {
	OAuthSessionID string
	SAMLSessionID  string

	ClientID    string
	RedirectURI string
	Prompt      []string
	State       string
	XState      string
	UILocales   string

	BotProtectionVerificationResult *BotProtectionVerificationResult
	IDToken                         string
	SuppressIDPSessionCookie        bool
	FinishWithOAuthCode             bool
	UserIDHint                      string
	IDTokenHintSID                  string
	LoginHint                       string
}

func (s *SessionOptions) PartiallyMergeFrom(o *SessionOptions) *SessionOptions {
	out := &SessionOptions{}
	if s != nil {
		out.OAuthSessionID = s.OAuthSessionID
		out.SAMLSessionID = s.SAMLSessionID

		out.ClientID = s.ClientID
		out.RedirectURI = s.RedirectURI
		out.Prompt = s.Prompt
		out.State = s.State
		out.XState = s.XState
		out.UILocales = s.UILocales

		out.BotProtectionVerificationResult = s.BotProtectionVerificationResult
		out.IDToken = s.IDToken
		out.SuppressIDPSessionCookie = s.SuppressIDPSessionCookie
		out.FinishWithOAuthCode = s.FinishWithOAuthCode
		out.UserIDHint = s.UserIDHint
		out.IDTokenHintSID = s.IDTokenHintSID
		out.LoginHint = s.LoginHint
	}
	if o != nil {
		if o.ClientID != "" {
			out.ClientID = o.ClientID
		}
		if o.State != "" {
			out.State = o.State
		}
		if o.XState != "" {
			out.XState = o.XState
		}
		if o.UILocales != "" {
			out.UILocales = o.UILocales
		}
		if o.LoginHint != "" {
			out.LoginHint = o.LoginHint
		}
	}
	return out
}

func NewSession(opts *SessionOptions) *Session {
	return &Session{
		FlowID: newFlowID(),

		OAuthSessionID: opts.OAuthSessionID,
		SAMLSessionID:  opts.SAMLSessionID,

		ClientID:    opts.ClientID,
		RedirectURI: opts.RedirectURI,
		Prompt:      opts.Prompt,
		State:       opts.State,
		XState:      opts.XState,
		UILocales:   opts.UILocales,

		BotProtectionVerificationResult: opts.BotProtectionVerificationResult,
		IDToken:                         opts.IDToken,
		SuppressIDPSessionCookie:        opts.SuppressIDPSessionCookie,
		FinishWithOAuthCode:             opts.FinishWithOAuthCode,
		UserIDHint:                      opts.UserIDHint,
		IDTokenHintSID:                  opts.IDTokenHintSID,
		LoginHint:                       opts.LoginHint,
	}
}

func (s *Session) ToOutput() *SessionOutput {
	return &SessionOutput{
		FlowID:      s.FlowID,
		ClientID:    s.ClientID,
		RedirectURI: s.RedirectURI,
	}
}

func (s *Session) MakeContext(ctx context.Context, deps *Dependencies) context.Context {
	ctx = context.WithValue(ctx, contextKeyOAuthSessionID, s.OAuthSessionID)
	ctx = context.WithValue(ctx, contextKeySAMLSessionID, s.SAMLSessionID)
	ctx = WithFormInputConsumption(ctx)

	if s.ClientID != "" {
		otelauthgear.SetClientID(ctx, s.ClientID)
	}

	ctx = uiparam.WithUIParam(ctx, &uiparam.T{
		ClientID:  s.ClientID,
		Prompt:    s.Prompt,
		UILocales: s.UILocales,
		State:     s.State,
		XState:    s.XState,
	})

	if s.UILocales != "" {
		tags := intl.ParseUILocales(s.UILocales)
		ctx = intl.WithPreferredLanguageTags(ctx, tags)
	} else {
		acceptLanguage := deps.HTTPRequest.Header.Get("Accept-Language")
		tags := intl.ParseAcceptLanguage(acceptLanguage)
		ctx = intl.WithPreferredLanguageTags(ctx, tags)
	}

	ctx = context.WithValue(ctx, contextKeyBotProtectionVerificationResult, s.BotProtectionVerificationResult)
	ctx = context.WithValue(ctx, contextKeyIDToken, s.IDToken)
	ctx = context.WithValue(ctx, contextKeySuppressIDPSessionCookie, s.SuppressIDPSessionCookie)
	ctx = context.WithValue(ctx, contextKeyUserIDHint, s.UserIDHint)
	ctx = context.WithValue(ctx, contextKeyIDTokenHintSID, s.IDTokenHintSID)
	ctx = context.WithValue(ctx, contextKeyLoginHint, s.LoginHint)

	ctx = context.WithValue(ctx, contextKeyFlowID, s.FlowID)

	// Store a pointer to the live session so callers can read the latest state via GetSession(ctx).
	ctx = context.WithValue(ctx, contextKeySession, s)

	return ctx
}

func (s *Session) SetBotProtectionVerificationResult(result *BotProtectionVerificationResult) {
	s.BotProtectionVerificationResult = result
}

// WithSMSOTPSentCountAdded returns a new Session with the sent count for phone incremented by 1.
// The maps are copied to avoid mutating the live session's maps.
func (s *Session) WithSMSOTPSentCountAdded(phone string) *Session {
	updated := *s
	newMap := make(map[string]int, len(s.SMSOTPSentCountByPhone)+1)
	maps.Copy(newMap, s.SMSOTPSentCountByPhone)
	newMap[phone]++
	updated.SMSOTPSentCountByPhone = newMap
	return &updated
}

// WithSMSOTPVerifiedCountAdded returns a new Session with the verified count for phone incremented by 1.
func (s *Session) WithSMSOTPVerifiedCountAdded(phone string) *Session {
	updated := *s
	newMap := make(map[string]int, len(s.SMSOTPVerifiedCountByPhone)+1)
	maps.Copy(newMap, s.SMSOTPVerifiedCountByPhone)
	newMap[phone]++
	updated.SMSOTPVerifiedCountByPhone = newMap
	return &updated
}

// PatchFrom copies all fields from updated into s.
// Callers construct a full updated session by copying the live session and modifying fields,
// then pass it here so processAcceptResult can persist the changes atomically.
func (s *Session) PatchFrom(updated *Session) {
	*s = *updated
}
