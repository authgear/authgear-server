package oauth

import (
	"context"
	"net/http"

	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

func ConfigurePushedAuthorizationRequestRoute(route httproute.Route) httproute.Route {
	return route.
		WithMethods("POST", "OPTIONS").
		WithPathPattern("/oauth2/par")
}

type ProtocolPushedAuthorizationRequestHandler interface {
	Handle(ctx context.Context, req *http.Request, r protocol.AuthorizationRequest) httputil.Result
}

type PushedAuthorizationRequestHandler struct {
	PARHandler ProtocolPushedAuthorizationRequestHandler
}

func (h *PushedAuthorizationRequestHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	err := r.ParseForm() // #nosec G120 -- BodyLimitMiddleware caps POST bodies to 1MB for this endpoint.
	if err != nil {
		http.Error(rw, err.Error(), 400)
		return
	}

	// RFC 9126 puts the parameters in the body. Query parameters are ignored.
	req := protocol.AuthorizationRequest{}
	for name, values := range r.PostForm {
		req[name] = values[0]
	}

	result := h.PARHandler.Handle(r.Context(), r, req)
	result.WriteResponse(rw, r)
}
