package transport

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/portal/model"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

type fakeSystemConfigProvider struct {
	mcpEnabled bool
	callTime   int
}

func (p *fakeSystemConfigProvider) SystemConfig(ctx context.Context) (*model.SystemConfig, error) {
	p.callTime++
	return &model.SystemConfig{MCPEnabled: p.mcpEnabled}, nil
}

func TestSystemConfigHandler(t *testing.T) {
	Convey("mcpEnabled is not cached across origins", t, func() {
		cache := httputil.NewFilesystemCache()
		registered := &fakeSystemConfigProvider{mcpEnabled: true}
		unregistered := &fakeSystemConfigProvider{mcpEnabled: false}

		serve := func(origin httputil.HTTPOrigin, p *fakeSystemConfigProvider) bool {
			h := &SystemConfigHandler{SystemConfig: p, FilesystemCache: cache, HTTPOrigin: origin}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/api/system-config.json", nil))
			var cfg model.SystemConfig
			So(json.Unmarshal(w.Body.Bytes(), &cfg), ShouldBeNil)
			return cfg.MCPEnabled
		}

		for range 2 {
			So(serve("http://unregistered", unregistered), ShouldBeFalse)
			So(serve("http://registered", registered), ShouldBeTrue)
		}
		So(unregistered.callTime, ShouldEqual, 1)
		So(registered.callTime, ShouldEqual, 1)
	})
}
