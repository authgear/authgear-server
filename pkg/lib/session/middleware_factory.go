package session

import (
	"github.com/authgear/authgear-server/pkg/util/httproute"
)

// NewMiddlewareFactory returns a constructor that sets opts on every Middleware
// newMiddleware builds. It validates opts once and panics on contradictory
// options, so a misconfigured route fails at startup.
func NewMiddlewareFactory[P any](opts ResolveOptions, newMiddleware func(P) *Middleware) func(P) httproute.Middleware {
	if err := opts.Validate(); err != nil {
		panic(err)
	}
	return func(p P) httproute.Middleware {
		m := newMiddleware(p)
		m.Options = opts
		return m
	}
}
