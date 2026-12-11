package par

import (
	"strings"
	"time"

	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/base32"
	"github.com/authgear/authgear-server/pkg/util/rand"
)

const Lifetime = 60 * time.Second

const RequestURIPrefix = "urn:ietf:params:oauth:request_uri:"

type Entry struct {
	ID                   string                        `json:"id"`
	AuthorizationRequest protocol.AuthorizationRequest `json:"authorization_request"`
}

func NewEntry(r protocol.AuthorizationRequest) *Entry {
	return &Entry{
		ID:                   rand.StringWithAlphabet(32, base32.Alphabet, rand.SecureRand),
		AuthorizationRequest: r,
	}
}

func (e *Entry) RequestURI() string {
	return RequestURIPrefix + e.ID
}

// ParseRequestURI returns the entry ID of a request_uri, and false when the
// value does not start with RequestURIPrefix or has nothing after it.
func ParseRequestURI(requestURI string) (id string, ok bool) {
	id, ok = strings.CutPrefix(requestURI, RequestURIPrefix)
	if !ok || id == "" {
		return "", false
	}
	return id, true
}
