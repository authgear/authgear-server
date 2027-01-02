package httputil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

func TestBindJSONBody(t *testing.T) {
	Convey("BindJSONBody", t, func() {
		Convey("WithBodyMaxSize", func() {
			schema := validation.SchemaBuilder{}.ToSimpleSchema()
			body := strings.NewReader("{}")
			r, _ := http.NewRequest("POST", "", body)
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			var m any
			err := BindJSONBody(r, w, schema.Validator(), &m, WithBodyMaxSize(1))
			So(apierrors.AsAPIErrorWithContext(context.Background(), err), ShouldResemble, &apierrors.APIError{
				Kind: apierrors.Kind{
					Name:   apierrors.RequestEntityTooLarge,
					Reason: "JSONTooLarge",
				},
				Message: "request body too large",
				Code:    413,
				Info_ReadOnly: map[string]any{
					"limit": int64(1),
				},
			})
		})

		Convey("Empty or truncated body", func() {
			test := func(body string, byteOffset int64) {
				schema := validation.SchemaBuilder{}.ToSimpleSchema()
				r, _ := http.NewRequest("POST", "", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				var m any
				err := BindJSONBody(r, w, schema.Validator(), &m)
				So(apierrors.AsAPIErrorWithContext(context.Background(), err), ShouldResemble, &apierrors.APIError{
					Kind: apierrors.Kind{
						Name:   apierrors.BadRequest,
						Reason: "InvalidJSON",
					},
					Message: "unexpected end of JSON input",
					Code:    400,
					Info_ReadOnly: map[string]any{
						"byte_offset": byteOffset,
					},
				})
			}

			test(``, 0)
			test(`{"input":{"index":0}`, 20)
			test(`{"input":"a`, 11)
		})

		Convey("Validate against schema", func() {
			schema := validation.SchemaBuilder{}.
				Type(validation.TypeNumber).
				ToSimpleSchema()

			body := strings.NewReader(`{}`)
			r, _ := http.NewRequest("POST", "", body)
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			var m any
			err := BindJSONBody(r, w, schema.Validator(), &m)
			So(err, ShouldBeError, `invalid request body:
<root>: type
  map[actual:[object] expected:[number]]`)
		})
	})
}
