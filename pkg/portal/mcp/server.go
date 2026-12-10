package mcp

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/authgear/authgear-server/pkg/util/panicutil"
)

// schemaCache avoids re-deriving the tool schemas, since a stateless server
// is built per request.
var schemaCache = mcp.NewSchemaCache()

func NewServer(svc *Service) *mcp.Server {
	// Version is left empty: pkg/portal may not import pkg/version.
	s := mcp.NewServer(&mcp.Implementation{
		Name: "authgear-portal",
	}, &mcp.ServerOptions{
		Instructions: instructions,
		SchemaCache:  schemaCache,
	})

	// The SDK calls handlers on goroutines of its own, which the portal's
	// panic middleware does not cover.
	s.AddReceivingMiddleware(recoverMiddleware)

	h := &toolHandlers{Service: svc}
	for _, def := range toolDefs {
		def.add(s, h)
	}
	return s
}

func recoverMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (result mcp.Result, err error) {
		defer func() {
			if r := recover(); r != nil {
				e := panicutil.MakeError(r)
				logger.GetLogger(ctx).WithError(e).Error(ctx, "panic occurred", slog.String("method", method))
				result = nil
				err = &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "internal error"}
			}
		}()
		return next(ctx, method, req)
	}
}
