package par_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
)

func TestParseRequestURI(t *testing.T) {
	Convey("ParseRequestURI", t, func() {
		Convey("valid", func() {
			id, ok := par.ParseRequestURI("urn:ietf:params:oauth:request_uri:abc")
			So(ok, ShouldBeTrue)
			So(id, ShouldEqual, "abc")
		})
		Convey("round trip", func() {
			e := par.NewEntry(nil)
			id, ok := par.ParseRequestURI(e.RequestURI())
			So(ok, ShouldBeTrue)
			So(id, ShouldEqual, e.ID)
		})
		Convey("another URN", func() {
			_, ok := par.ParseRequestURI("urn:ietf:params:oauth:other:abc")
			So(ok, ShouldBeFalse)
		})
		Convey("bare prefix", func() {
			_, ok := par.ParseRequestURI(par.RequestURIPrefix)
			So(ok, ShouldBeFalse)
		})
		Convey("empty", func() {
			_, ok := par.ParseRequestURI("")
			So(ok, ShouldBeFalse)
		})
	})
}
