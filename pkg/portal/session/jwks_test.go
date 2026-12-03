package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/lestrrat-go/jwx/v2/jwk"
	. "github.com/smartystreets/goconvey/convey"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
)

func TestEndpointOrigin(t *testing.T) {
	Convey("EndpointOrigin", t, func() {
		test := func(endpoint string, expected string) {
			actual, err := EndpointOrigin(endpoint)
			So(err, ShouldBeNil)
			So(actual, ShouldEqual, expected)
		}

		test("https://accounts.example.com", "https://accounts.example.com")
		test("https://accounts.example.com/", "https://accounts.example.com")
		test("https://accounts.example.com/some/path", "https://accounts.example.com")
		test("http://localhost:3100", "http://localhost:3100")

		_, err := EndpointOrigin("accounts.example.com")
		So(err, ShouldNotBeNil)
		_, err = EndpointOrigin("")
		So(err, ShouldNotBeNil)
	})
}

func TestJWKSProvider(t *testing.T) {
	Convey("JWKSProvider caches per endpoint", t, func() {
		serve := func(kid string, hits *int32) *httptest.Server {
			return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(hits, 1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"keys":[{"kty":"oct","kid":"` + kid + `","k":"c2VjcmV0"}]}`))
			}))
		}

		var hitsA, hitsB int32
		serverA := serve("key-a", &hitsA)
		defer serverA.Close()
		serverB := serve("key-b", &hitsB)
		defer serverB.Close()

		providerA := &JWKSProvider{
			AuthgearConfig: &portalconfig.AuthgearConfig{Endpoint: serverA.URL},
			HTTPClient:     HTTPClient{serverA.Client()},
		}
		providerB := &JWKSProvider{
			AuthgearConfig: &portalconfig.AuthgearConfig{Endpoint: serverB.URL},
			HTTPClient:     HTTPClient{serverB.Client()},
		}

		kidOf := func(set jwk.Set) string {
			key, ok := set.Key(0)
			So(ok, ShouldBeTrue)
			return key.KeyID()
		}

		setA, err := providerA.GetJWKs(context.Background())
		So(err, ShouldBeNil)
		So(kidOf(setA), ShouldEqual, "key-a")

		setB, err := providerB.GetJWKs(context.Background())
		So(err, ShouldBeNil)
		So(kidOf(setB), ShouldEqual, "key-b")

		_, err = providerA.GetJWKs(context.Background())
		So(err, ShouldBeNil)
		So(atomic.LoadInt32(&hitsA), ShouldEqual, 1)
		So(atomic.LoadInt32(&hitsB), ShouldEqual, 1)
	})
}
