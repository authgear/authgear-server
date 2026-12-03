package httputil

import (
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCrossOriginOpenerPolicySameOrigin(t *testing.T) {
	Convey("CrossOriginOpenerPolicySameOrigin", t, func() {
		makeHandler := func() http.Handler {
			dummy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
			h := CrossOriginOpenerPolicySameOrigin(dummy)
			return h
		}

		Convey("output cross-origin-opener-policy: same-origin", func() {
			w := httptest.NewRecorder()
			r, _ := http.NewRequest("GET", "/", nil)
			makeHandler().ServeHTTP(w, r)

			So(w.Result().Header.Get("Cross-Origin-Opener-Policy"), ShouldEqual, "same-origin")
		})
	})
}
