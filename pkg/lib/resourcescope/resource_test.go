package resourcescope

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestNewResourceURI(t *testing.T) {
	Convey("NewResourceURI", t, func() {
		ctx := context.Background()
		const httpURI = "http://localhost:8000/api/mcp"

		Convey("panics on a URI that fails the Resource URI Requirements", func() {
			So(func() { NewResourceURI(ctx, httpURI) }, ShouldPanic)
		})

		Convey("NewResourceURIWithoutValidation accepts it as given", func() {
			So(NewResourceURIWithoutValidation(httpURI).Value, ShouldEqual, httpURI)
		})
	})
}
