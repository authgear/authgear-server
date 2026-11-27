package mcp

import (
	"context"
)

type accessTokenContextKeyType struct{}

var accessTokenContextKey = accessTokenContextKeyType{}

func WithAccessToken(ctx context.Context, token *AccessToken) context.Context {
	return context.WithValue(ctx, accessTokenContextKey, token)
}

func getAccessToken(ctx context.Context) *AccessToken {
	token, _ := ctx.Value(accessTokenContextKey).(*AccessToken)
	return token
}
