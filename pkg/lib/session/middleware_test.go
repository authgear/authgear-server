package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type optsRecordingResolver struct {
	opts ResolveOptions
}

func (r *optsRecordingResolver) Resolve(ctx context.Context, rw http.ResponseWriter, req *http.Request, opts ResolveOptions) (ResolvedSession, error) {
	r.opts = opts
	return nil, nil
}

func TestMiddlewareResolveOptions(t *testing.T) {
	Convey("Middleware.resolveSession", t, func() {
		accessTokenResolver := &optsRecordingResolver{}
		idpSessionResolver := &optsRecordingResolver{}
		m := &Middleware{
			AccessTokenSessionResolver: accessTokenResolver,
			IDPSessionResolver:         idpSessionResolver,
		}
		r := httptest.NewRequest("GET", "/", nil)

		Convey("passes its options to every resolver", func() {
			m.Options = ResolveOptions{RequireAnyOfScopes: []string{"openid"}}
			_, err := m.resolveSession(context.Background(), httptest.NewRecorder(), r)
			So(err, ShouldBeNil)
			So(accessTokenResolver.opts, ShouldResemble, m.Options)
			So(idpSessionResolver.opts, ShouldResemble, m.Options)
		})
	})

	Convey("ResolveOptions.Validate", t, func() {
		So(ResolveOptions{}.Validate(), ShouldBeNil)
		So(ResolveOptions{AnyScope: true}.Validate(), ShouldBeNil)
		So(ResolveOptions{RequireAnyOfScopes: []string{"a"}, RequireAllOfScopes: []string{"b"}}.Validate(), ShouldBeNil)
		So(ResolveOptions{AnyScope: true, RequireAnyOfScopes: []string{"a"}}.Validate(), ShouldNotBeNil)
		So(ResolveOptions{AnyScope: true, RequireAllOfScopes: []string{"a"}}.Validate(), ShouldNotBeNil)
	})
}
