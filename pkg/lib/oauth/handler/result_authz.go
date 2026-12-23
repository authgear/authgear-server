package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

type (
	authorizationResultCode struct {
		RedirectURI *url.URL

		ResponseMode string
		UseHTTP200   bool

		Response protocol.AuthorizationResponse
		Cookies  []*http.Cookie
	}
	AuthorizationResultError struct {
		RedirectURI *url.URL

		ResponseMode string
		UseHTTP200   bool

		InternalError bool
		Response      protocol.ErrorResponse
		Cookies       []*http.Cookie

		// StatusCode is the status of the plain-text page written when there
		// is no RedirectURI. Zero means 400.
		StatusCode int
	}
)

func (a authorizationResultCode) WriteResponse(rw http.ResponseWriter, r *http.Request) {
	for _, cookie := range a.Cookies {
		httputil.UpdateCookie(rw, cookie)
	}
	writeResponseOptions := oauth.WriteResponseOptions{
		RedirectURI:  a.RedirectURI,
		ResponseMode: a.ResponseMode,
		UseHTTP200:   a.UseHTTP200,
		Response:     a.Response,
	}
	oauth.WriteResponse(rw, r, writeResponseOptions)
}

func (a authorizationResultCode) IsInternalError() bool {
	return false
}

func (a AuthorizationResultError) WriteResponse(rw http.ResponseWriter, r *http.Request) {
	for _, cookie := range a.Cookies {
		httputil.UpdateCookie(rw, cookie)
	}
	if a.RedirectURI != nil {
		writeResponseOptions := oauth.WriteResponseOptions{
			RedirectURI:  a.RedirectURI,
			ResponseMode: a.ResponseMode,
			UseHTTP200:   a.UseHTTP200,
			Response:     a.Response,
		}

		oauth.WriteResponse(rw, r, writeResponseOptions)
	} else {
		var err strings.Builder
		err.WriteString("Invalid OAuth authorization request:\n")
		keys := make([]string, 0, len(a.Response))
		for k := range a.Response {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for i, k := range keys {
			if i != 0 {
				err.WriteString("\n")
			}
			err.WriteString(fmt.Sprintf("%s: %s", k, a.Response[k]))
		}
		statusCode := a.StatusCode
		if statusCode == 0 {
			statusCode = http.StatusBadRequest
		}
		http.Error(rw, err.String(), statusCode)
	}
}

func (a AuthorizationResultError) IsInternalError() bool {
	return a.InternalError
}

type AuthorizationParams struct {
	Client      *config.OAuthClientConfig
	RedirectURI *url.URL
}
