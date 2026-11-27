package configsource

import (
	"context"
	"errors"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/afero"

	"github.com/authgear/authgear-server/pkg/util/resource"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

func TestLoadConfig(t *testing.T) {
	Convey("LoadConfig", t, func() {
		ctx := context.Background()

		Convey("wraps ErrInvalidSecretConfig when a secret the config needs is missing", func() {
			fs := afero.NewMemMapFs()
			_ = afero.WriteFile(fs, AuthgearYAML, []byte("id: test\nhttp:\n  public_origin: http://test\n"), 0666)
			_ = afero.WriteFile(fs, AuthgearSecretYAML, []byte(`secrets:
- key: db
  data:
    database_url: postgres://localhost/test
    database_schema: public
`), 0666)
			manager := resource.NewManager(resource.DefaultRegistry, []resource.Fs{
				resource.LeveledAferoFs{Fs: fs, FsLevel: resource.FsLevelApp},
			})

			_, err := LoadConfig(ctx, manager)
			So(errors.Is(err, ErrInvalidSecretConfig), ShouldBeTrue)

			var aggErr *validation.AggregatedError
			So(errors.As(err, &aggErr), ShouldBeTrue)
			So(strings.HasPrefix(err.Error(), "invalid secret config: invalid secrets:"), ShouldBeTrue)
		})
	})
}
