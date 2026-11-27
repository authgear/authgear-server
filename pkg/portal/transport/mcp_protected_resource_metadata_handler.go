package transport

import (
	"encoding/json"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/oauthex"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

func ConfigureMCPProtectedResourceMetadataRoute(route httproute.Route) httproute.Route {
	return route.
		WithMethods("GET").
		WithPathPattern(portalmcp.ProtectedResourceMetadataPath)
}

type MCPProtectedResourceMetadataHandler struct {
	HTTPOrigin     httputil.HTTPOrigin
	AuthgearConfig *portalconfig.AuthgearConfig
}

func (h *MCPProtectedResourceMetadataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	authorizationServer, err := session.EndpointOrigin(h.AuthgearConfig.Endpoint)
	if err != nil {
		panic(err)
	}

	origin := string(h.HTTPOrigin)
	metadata := &oauthex.ProtectedResourceMetadata{
		Resource:               portalmcp.ResourceURI(origin),
		AuthorizationServers:   []string{authorizationServer},
		ScopesSupported:        portalmcp.AllScopes,
		BearerMethodsSupported: []string{"header"},
	}

	// The metadata is public discovery data.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metadata); err != nil {
		panic(err)
	}
}
