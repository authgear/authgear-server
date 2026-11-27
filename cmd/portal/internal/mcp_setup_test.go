package internal

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestMCPResourceURI(t *testing.T) {
	Convey("mcpResourceURI", t, func() {
		valid := func(origin string, expected string) {
			actual, err := mcpResourceURI(origin)
			So(err, ShouldBeNil)
			So(actual, ShouldEqual, expected)
		}
		invalid := func(origin string) {
			_, err := mcpResourceURI(origin)
			So(err, ShouldNotBeNil)
		}

		valid("https://portal.example.com", "https://portal.example.com/api/mcp")
		valid("https://portal.example.com/", "https://portal.example.com/api/mcp")
		valid("http://localhost:8000", "http://localhost:8000/api/mcp")

		invalid("")
		invalid("portal.example.com")
		invalid("ftp://portal.example.com")
		invalid("https://portal.example.com/portal")
		invalid("https://portal.example.com?a=b")
		invalid("https://portal.example.com#a")
		invalid("https://user@portal.example.com")
	})
}

func TestSetCIMDEnabled(t *testing.T) {
	Convey("setCIMDEnabled", t, func() {
		Convey("enables CIMD when the section is absent", func() {
			out, changed, err := setCIMDEnabled([]byte("id: accounts\noauth:\n  clients: []\n"))
			So(err, ShouldBeNil)
			So(changed, ShouldBeTrue)
			So(string(out), ShouldEqual, `id: accounts
oauth:
  client_id_metadata_document:
    enabled: true
  clients: []
`)
		})

		Convey("keeps other CIMD settings", func() {
			out, changed, err := setCIMDEnabled([]byte("id: accounts\noauth:\n  client_id_metadata_document:\n    allowed_domains: [example.com]\n"))
			So(err, ShouldBeNil)
			So(changed, ShouldBeTrue)
			So(string(out), ShouldEqual, `id: accounts
oauth:
  client_id_metadata_document:
    allowed_domains:
    - example.com
    enabled: true
`)
		})

		Convey("does nothing when already enabled", func() {
			in := []byte("id: accounts\noauth:\n  client_id_metadata_document:\n    enabled: true\n")
			out, changed, err := setCIMDEnabled(in)
			So(err, ShouldBeNil)
			So(changed, ShouldBeFalse)
			So(out, ShouldResemble, in)
		})

		Convey("rejects a non-object oauth", func() {
			_, _, err := setCIMDEnabled([]byte("id: accounts\noauth: 1\n"))
			So(err, ShouldNotBeNil)
		})
	})
}
