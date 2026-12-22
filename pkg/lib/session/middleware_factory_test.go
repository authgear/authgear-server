package session

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestNewMiddlewareFactory(t *testing.T) {
	Convey("NewMiddlewareFactory", t, func() {
		newMiddleware := func(struct{}) *Middleware { return &Middleware{} }

		Convey("sets the options on each middleware", func() {
			opts := ResolveOptions{RequireAllOfScopes: []string{"a"}}
			m := NewMiddlewareFactory(opts, newMiddleware)(struct{}{})
			So(m.(*Middleware).Options, ShouldResemble, opts)
		})

		Convey("panics on contradictory options", func() {
			opts := ResolveOptions{AnyScope: true, RequireAnyOfScopes: []string{"a"}}
			So(func() { NewMiddlewareFactory(opts, newMiddleware) }, ShouldPanic)
		})
	})
}
