package oauthsession

import (
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/base32"
	"github.com/authgear/authgear-server/pkg/util/rand"
)

type T struct {
	AuthorizationRequest protocol.AuthorizationRequest `json:"authorization_request,omitempty"`
	// FromPushedAuthorizationRequest is true when the request came from
	// /oauth2/par. Such a session is finished by its Authentication Flow, never
	// by /oauth2/consent.
	FromPushedAuthorizationRequest bool                  `json:"from_pushed_authorization_request,omitempty"`
	SettingsActionID               string                `json:"settings_action_id,omitempty"`
	SettingsActionResult           *SettingsActionResult `json:"settings_action_result,omitempty"`
}

type Entry struct {
	ID string `json:"id,omitempty"`
	T  T      `json:"t,omitempty"`
}

func NewEntry(t T) *Entry {
	id := rand.StringWithAlphabet(32, base32.Alphabet, rand.SecureRand)
	return &Entry{
		ID: id,
		T:  t,
	}
}
