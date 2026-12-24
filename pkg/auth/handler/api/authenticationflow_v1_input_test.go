package api

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAuthenticationFlowV1InputHandlerInvalidJSON(t *testing.T) {
	Convey("AuthenticationFlowV1InputHandler returns 400 on malformed JSON", t, func() {
		h := &AuthenticationFlowV1InputHandler{}

		test := func(body string, message string, byteOffset int) {
			status, resp := serveLoginLinkV1(h, "application/json", body)
			So(status, ShouldEqual, 400)
			So(resp, ShouldResemble, map[string]any{
				"error": map[string]any{
					"name":    "BadRequest",
					"reason":  "InvalidJSON",
					"message": message,
					"code":    float64(400),
					"info": map[string]any{
						"byte_offset": float64(byteOffset),
					},
				},
			})
		}

		Convey("trailing comma", func() {
			test(
				`{"state_token":"authflowstate_a","input":{"index":0,}}`,
				"invalid character '}' looking for beginning of object key string",
				53,
			)
		})

		Convey("truncated", func() {
			test(
				`{"state_token":"authflowstate_a","input":{"index":0`,
				"unexpected end of JSON input",
				51,
			)
		})
	})
}
