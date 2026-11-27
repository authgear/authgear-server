package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/portal/service"
)

func TestNewServer(t *testing.T) {
	Convey("NewServer lists the three tools", t, func() {
		ctx := context.Background()
		server := NewServer(&Service{})
		clientTransport, serverTransport := mcp.NewInMemoryTransports()
		serverSession, err := server.Connect(ctx, serverTransport, nil)
		So(err, ShouldBeNil)
		defer serverSession.Close()

		client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil)
		clientSession, err := client.Connect(ctx, clientTransport, nil)
		So(err, ShouldBeNil)
		defer clientSession.Close()

		result, err := clientSession.ListTools(ctx, nil)
		So(err, ShouldBeNil)
		var names []string
		for _, tool := range result.Tools {
			names = append(names, tool.Name)
		}
		So(names, ShouldResemble, []string{"get_project_config", "list_projects", "update_project_config"})

		Convey("and each of them has a scope", func() {
			for _, name := range names {
				scope, ok := toolScope(name)
				So(ok, ShouldBeTrue)
				So(scope, ShouldBeIn, AllScopes)
			}
		})

		Convey("and a registered tool checks its scope itself", func() {
			// The in-memory transport carries no access token, which is what a
			// request that skipped the HTTP layer's check would look like.
			_, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
				Name:      "list_projects",
				Arguments: map[string]any{},
			})
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "insufficient scope")
		})
	})
}

func TestToolScope(t *testing.T) {
	Convey("toolScope", t, func() {
		test := func(name string, expected string) {
			scope, ok := toolScope(name)
			So(ok, ShouldBeTrue)
			So(scope, ShouldEqual, expected)
		}
		test("list_projects", ScopeProjectsRead)
		test("get_project_config", ScopeProjectsRead)
		test("update_project_config", ScopeProjectsWrite)

		_, ok := toolScope("unknown")
		So(ok, ShouldBeFalse)
	})
}

func TestToolHandlers(t *testing.T) {
	Convey("tool handlers", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		authz := NewMockAuthzService(ctrl)
		h := &toolHandlers{Service: &Service{AuthzService: authz}}
		readToken := &AccessToken{UserID: "user-1", Scopes: []string{ScopeProjectsRead}}

		Convey("returns a tool error as is", func() {
			ctx := WithAccessToken(context.Background(), readToken)
			authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("", service.ErrForbidden)
			_, _, err := h.getProjectConfig(ctx, nil, GetProjectConfigInput{ProjectID: "a"})
			So(err, ShouldBeError, "project not found, or you are not a collaborator of it. Call list_projects to see the projects you can access.")
		})

		Convey("hides an unexpected error", func() {
			ctx := WithAccessToken(context.Background(), readToken)
			authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("", errors.New("db down"))
			_, _, err := h.getProjectConfig(ctx, nil, GetProjectConfigInput{ProjectID: "a"})
			var wireErr *jsonrpc.Error
			So(errors.As(err, &wireErr), ShouldBeTrue)
			So(wireErr.Code, ShouldEqual, jsonrpc.CodeInternalError)
			So(wireErr.Message, ShouldEqual, "internal error")
		})
	})
}

func TestRecoverMiddleware(t *testing.T) {
	Convey("recoverMiddleware turns a panic into an internal error", t, func() {
		handler := recoverMiddleware(func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			panic("boom")
		})
		result, err := handler(context.Background(), "tools/call", nil)
		So(result, ShouldBeNil)
		var wireErr *jsonrpc.Error
		So(errors.As(err, &wireErr), ShouldBeTrue)
		So(wireErr.Code, ShouldEqual, jsonrpc.CodeInternalError)
		So(wireErr.Message, ShouldEqual, "internal error")
	})
}
