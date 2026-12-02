package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/authgear/authgear-server/pkg/api/model"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/slogutil"
)

var MCPHandlerLogger = slogutil.NewLogger("portal-mcp-handler")

func ConfigureMCPRoute(route httproute.Route) httproute.Route {
	// GET and DELETE are routed so that the stateless MCP handler answers them
	// with 405, instead of the static assets fallback.
	return route.
		WithMethods("GET", "POST", "DELETE").
		WithPathPattern(portalmcp.Path)
}

type MCPTokenVerifier interface {
	Verify(ctx context.Context, rawToken string, resourceURI string) (*portalmcp.AccessToken, error)
}

type MCPHandler struct {
	HTTPOrigin httputil.HTTPOrigin
	Verifier   MCPTokenVerifier
	Service    *portalmcp.Service
}

func (h *MCPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	origin := string(h.HTTPOrigin)
	resourceURI := portalmcp.ResourceURI(origin)
	metadataURL := portalmcp.ProtectedResourceMetadataURL(origin)

	rawToken, ok := bearerToken(r)
	if !ok {
		writeMCPUnauthorized(w, metadataURL)
		return
	}

	token, err := h.Verifier.Verify(ctx, rawToken, resourceURI)
	if errors.Is(err, portalmcp.ErrInvalidToken) {
		writeMCPUnauthorized(w, metadataURL)
		return
	} else if err != nil {
		panic(err)
	}

	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		} else if err != nil {
			// Reading the body fails when the client disconnects, times out or
			// sends a broken body. Answer 400 rather than panicking, so it is not
			// reported as a server fault, but keep the cause in the log.
			MCPHandlerLogger.GetLogger(ctx).WithError(err).Warn(ctx, "failed to read MCP request body")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		requiredScope, isBatch := portalmcp.ScopeForRequest(body)
		if isBatch {
			writeMCPBatchRejected(w)
			return
		}
		if requiredScope != "" && !token.HasScope(requiredScope) {
			writeMCPInsufficientScope(w, requiredScope, metadataURL)
			return
		}
	}

	ctx = session.WithSessionInfo(ctx, &model.SessionInfo{
		IsValid: true,
		UserID:  token.UserID,
	})
	ctx = session.WithActorClientID(ctx, token.ClientID)
	ctx = portalmcp.WithAccessToken(ctx, token)

	sdkHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return portalmcp.NewServer(h.Service)
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// The portal runs behind a reverse proxy, often on loopback, where this
		// check would refuse every public Host. Requests carry a bearer token,
		// not cookies, so it protects nothing here.
		DisableLocalhostProtection: true,
	})
	sdkHandler.ServeHTTP(w, r.WithContext(ctx))
}

func bearerToken(r *http.Request) (string, bool) {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return "", false
	}
	return fields[1], true
}

func writeMCPUnauthorized(w http.ResponseWriter, metadataURL string) {
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer resource_metadata="%s"`, metadataURL))
	w.WriteHeader(http.StatusUnauthorized)
}

func writeMCPInsufficientScope(w http.ResponseWriter, scope string, metadataURL string) {
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer error="insufficient_scope", scope="%s", resource_metadata="%s"`, scope, metadataURL))
	w.WriteHeader(http.StatusForbidden)
}

func writeMCPBatchRejected(w http.ResponseWriter) {
	body := map[string]any{
		"jsonrpc": "2.0",
		"id":      nil,
		"error": &jsonrpc.Error{
			Code:    jsonrpc.CodeInvalidRequest,
			Message: "batch requests are not supported",
		},
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		panic(err)
	}
}
