package httputil

import (
	"net/http"
)

// CrossOriginOpenerPolicySameOrigin must not be used on AuthUI,
// because it severs window.opener for login opened in a popup by a cross-origin app.
func CrossOriginOpenerPolicySameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
