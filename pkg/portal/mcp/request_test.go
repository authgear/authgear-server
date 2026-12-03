package mcp

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestScopeForRequest(t *testing.T) {
	Convey("ScopeForRequest", t, func() {
		test := func(body string, expectedScope string, expectedBatch bool) {
			scope, isBatch := ScopeForRequest([]byte(body))
			So(scope, ShouldEqual, expectedScope)
			So(isBatch, ShouldEqual, expectedBatch)
		}

		test(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_project_config"}}`, ScopeProjectsRead, false)
		test(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"update_project_config"}}`, ScopeProjectsWrite, false)
		test(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"unknown"}}`, "", false)
		test(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "", false)
		test(`not json`, "", false)
		test(` [{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"update_project_config"}}]`, "", true)
	})
}
