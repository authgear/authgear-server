package transport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	. "github.com/smartystreets/goconvey/convey"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
)

type fakeMCPTokenVerifier struct {
	token       *portalmcp.AccessToken
	resourceURI string
}

func (v *fakeMCPTokenVerifier) Verify(ctx context.Context, rawToken string, resourceURI string) (*portalmcp.AccessToken, error) {
	v.resourceURI = resourceURI
	if rawToken != "good" {
		return nil, portalmcp.ErrInvalidToken
	}
	return v.token, nil
}

func TestMCPHandler(t *testing.T) {
	Convey("MCPHandler", t, func() {
		verifier := &fakeMCPTokenVerifier{
			token: &portalmcp.AccessToken{UserID: "user-1", Scopes: []string{portalmcp.ScopeProjectsRead}},
		}
		h := &MCPHandler{
			HTTPOrigin: "http://portal.example.com",
			Verifier:   verifier,
			Service:    &portalmcp.Service{},
		}

		do := func(authorization string, body string) *httptest.ResponseRecorder {
			r := httptest.NewRequest("POST", "http://portal.example.com/api/mcp", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Accept", "application/json, text/event-stream")
			if authorization != "" {
				r.Header.Set("Authorization", authorization)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		callTool := func(name string) string {
			return `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":{}}}`
		}
		const metadataURL = "http://portal.example.com/.well-known/oauth-protected-resource/api/mcp"

		Convey("rejects a request without a bearer token", func() {
			w := do("", callTool("list_projects"))
			So(w.Code, ShouldEqual, http.StatusUnauthorized)
			So(w.Header().Get("WWW-Authenticate"), ShouldEqual, `Bearer resource_metadata="`+metadataURL+`"`)
		})

		Convey("rejects an invalid token", func() {
			w := do("Bearer bad", callTool("list_projects"))
			So(w.Code, ShouldEqual, http.StatusUnauthorized)
			So(w.Header().Get("WWW-Authenticate"), ShouldEqual, `Bearer resource_metadata="`+metadataURL+`"`)
		})

		Convey("verifies against the resource URI of the request origin", func() {
			_ = do("Bearer bad", callTool("list_projects"))
			So(verifier.resourceURI, ShouldEqual, "http://portal.example.com/api/mcp")
		})

		Convey("uses the request origin it is given", func() {
			h.HTTPOrigin = "https://portal.example.com"
			w := do("Bearer bad", callTool("list_projects"))
			So(verifier.resourceURI, ShouldEqual, "https://portal.example.com/api/mcp")
			So(w.Header().Get("WWW-Authenticate"), ShouldEqual, `Bearer resource_metadata="https://portal.example.com/.well-known/oauth-protected-resource/api/mcp"`)
		})

		Convey("rejects update_project_config without projects:write", func() {
			w := do("Bearer good", callTool("update_project_config"))
			So(w.Code, ShouldEqual, http.StatusForbidden)
			So(w.Header().Get("WWW-Authenticate"), ShouldEqual, `Bearer error="insufficient_scope", scope="projects:write", resource_metadata="`+metadataURL+`"`)
		})

		Convey("rejects get_project_config without projects:read", func() {
			verifier.token = &portalmcp.AccessToken{UserID: "user-1", Scopes: []string{portalmcp.ScopeProjectsWrite}}
			w := do("Bearer good", callTool("get_project_config"))
			So(w.Code, ShouldEqual, http.StatusForbidden)
			So(w.Header().Get("WWW-Authenticate"), ShouldContainSubstring, `scope="projects:read"`)
		})

		Convey("answers 400 when the request body cannot be read", func() {
			r := httptest.NewRequest("POST", "http://portal.example.com/api/mcp", io.MultiReader(
				strings.NewReader(`{"jsonrpc":"2.0",`),
				iotest.ErrReader(io.ErrUnexpectedEOF),
			))
			r.Header.Set("Authorization", "Bearer good")
			w := httptest.NewRecorder()
			So(func() { h.ServeHTTP(w, r) }, ShouldNotPanic)
			So(w.Code, ShouldEqual, http.StatusBadRequest)
		})

		Convey("rejects a batch request", func() {
			w := do("Bearer good", "  ["+callTool("update_project_config")+"]")
			So(w.Code, ShouldEqual, http.StatusBadRequest)
			So(w.Body.String(), ShouldEqualJSON, `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"batch requests are not supported"}}`)
		})

		Convey("reads keys case-sensitively, as the SDK does", func() {
			w := do("Bearer good", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"update_project_config","Name":"list_projects","arguments":{}}}`)
			So(w.Code, ShouldEqual, http.StatusForbidden)
			So(w.Header().Get("WWW-Authenticate"), ShouldContainSubstring, `scope="projects:write"`)
		})

		Convey("lists every tool regardless of scope", func() {
			verifier.token = &portalmcp.AccessToken{UserID: "user-1"}
			w := do("Bearer good", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
			So(w.Code, ShouldEqual, http.StatusOK)

			var resp struct {
				Result struct {
					Tools []struct {
						Name string `json:"name"`
					} `json:"tools"`
				} `json:"result"`
			}
			So(json.Unmarshal(w.Body.Bytes(), &resp), ShouldBeNil)
			So(resp.Result.Tools, ShouldHaveLength, 3)
		})
	})
}

type panickingAuthzService struct{}

func (panickingAuthzService) CheckAccessOfViewer(ctx context.Context, appID string) (string, error) {
	panic("boom")
}

func TestMCPHandlerToolPanic(t *testing.T) {
	Convey("a panic in a tool, which the SDK runs on its own goroutine, becomes an internal error", t, func() {
		h := &MCPHandler{
			HTTPOrigin: "http://portal.example.com",
			Verifier: &fakeMCPTokenVerifier{
				token: &portalmcp.AccessToken{UserID: "user-1", Scopes: []string{portalmcp.ScopeProjectsRead}},
			},
			Service: &portalmcp.Service{AuthzService: panickingAuthzService{}},
		}
		r := httptest.NewRequest("POST", "http://portal.example.com/api/mcp", strings.NewReader(
			`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_project_config","arguments":{"project_id":"a"}}}`,
		))
		r.Header.Set("Authorization", "Bearer good")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		So(w.Code, ShouldEqual, http.StatusOK)
		So(w.Body.String(), ShouldEqualJSON, `{"jsonrpc":"2.0","id":1,"error":{"code":-32603,"message":"internal error"}}`)
	})
}

func TestMCPProtectedResourceMetadataHandler(t *testing.T) {
	Convey("MCPProtectedResourceMetadataHandler", t, func() {
		h := &MCPProtectedResourceMetadataHandler{
			HTTPOrigin:     "https://portal.example.com",
			AuthgearConfig: &portalconfig.AuthgearConfig{Endpoint: "https://accounts.example.com/"},
		}
		r := httptest.NewRequest("GET", "http://internal:3003/.well-known/oauth-protected-resource/api/mcp", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		So(w.Code, ShouldEqual, http.StatusOK)
		So(w.Header().Get("Access-Control-Allow-Origin"), ShouldEqual, "*")
		So(w.Body.String(), ShouldEqualJSON, `{
			"resource": "https://portal.example.com/api/mcp",
			"authorization_servers": ["https://accounts.example.com"],
			"scopes_supported": ["projects:read", "projects:write"],
			"bearer_methods_supported": ["header"]
		}`)
	})
}
