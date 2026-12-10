package session

import (
	"context"

	"github.com/authgear/authgear-server/pkg/api/model"
)

type contextKeyType struct{}

var contextKey = contextKeyType{}

type contextValue struct {
	SessionInfo *model.SessionInfo
}

func WithSessionInfo(ctx context.Context, info *model.SessionInfo) context.Context {
	val := &contextValue{
		SessionInfo: info,
	}
	return context.WithValue(ctx, contextKey, val)
}

func getContextValue(ctx context.Context) *contextValue {
	val, _ := ctx.Value(contextKey).(*contextValue)
	return val
}

func GetValidSessionInfo(ctx context.Context) *model.SessionInfo {
	val := getContextValue(ctx)
	if val == nil || val.SessionInfo == nil || !val.SessionInfo.IsValid {
		return nil
	}
	return val.SessionInfo
}

type actorClientIDContextKeyType struct{}

var actorClientIDContextKey = actorClientIDContextKeyType{}

// WithActorClientID records the OAuth client of the portal's Authgear project
// that acts for the session's user, such as an MCP client.
func WithActorClientID(ctx context.Context, clientID string) context.Context {
	return context.WithValue(ctx, actorClientIDContextKey, clientID)
}

func GetActorClientID(ctx context.Context) string {
	clientID, _ := ctx.Value(actorClientIDContextKey).(string)
	return clientID
}
