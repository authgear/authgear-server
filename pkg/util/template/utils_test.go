package template

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestEmbed(t *testing.T) {
	Convey("Embed", t, func() {
		type Inner struct {
			Foo string
			Bar string
		}
		type Outer struct {
			Inner
			Bar string
		}

		Convey("promotes the fields of an embedded struct, and outer fields win", func() {
			data := map[string]any{}
			Embed(data, Outer{Inner: Inner{Foo: "foo", Bar: "inner"}, Bar: "outer"})
			So(data["Foo"], ShouldEqual, "foo")
			So(data["Bar"], ShouldEqual, "outer")
			So(data["Inner"], ShouldResemble, Inner{Foo: "foo", Bar: "inner"})
		})
	})
}
