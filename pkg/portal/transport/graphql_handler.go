package transport

import (
	"net/http"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/portal/graphql"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/graphqlutil"
	"github.com/authgear/authgear-server/pkg/util/httproute"
)

func ConfigureGraphQLRoute(route httproute.Route) httproute.Route {
	return route.
		WithMethods("GET", "POST").
		WithPathPattern("/api/graphql")
}

type GraphQLHandler struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	GraphQLContext *graphql.Context
}

func (h *GraphQLHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		graphiql := &graphqlutil.GraphiQL{
			Title:    "GraphiQL: Portal - Authgear",
			IsPortal: true,
		}
		graphiql.ServeHTTP(w, r)
		return
	} else {
		// graphql-go/handler will use "query=" when it is present.
		// This causes GraphiQL unable to fetch the schema.
		q := r.URL.Query()
		q.Del("query")
		r.URL.RawQuery = q.Encode()
	}

	graphqlHandler := &graphqlutil.Handler{
		Schema: graphql.Schema,
	}

	// The portal's own client acts for the user here, as an MCP client does
	// in MCPHandler.
	ctx := session.WithActorClientID(r.Context(), h.AuthgearConfig.ClientID)
	ctx = graphql.WithContext(ctx, h.GraphQLContext)
	graphqlHandler.ContextHandler(ctx, w, r)
}
