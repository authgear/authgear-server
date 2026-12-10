package configsource

import (
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/util/checksum"
)

func TestCheckResourceChecksums(t *testing.T) {
	Convey("checkResourceChecksums", t, func() {
		dbs := &DatabaseSource{
			Data: map[string][]byte{
				AuthgearYAML: []byte("id: a\n"),
			},
		}

		Convey("passes when every checksum matches the stored file", func() {
			err := checkResourceChecksums(dbs, map[string]string{
				AuthgearYAML: checksum.CRC32IEEEInHex([]byte("id: a\n")),
			})
			So(err, ShouldBeNil)
		})

		Convey("passes with no checksum", func() {
			So(checkResourceChecksums(dbs, nil), ShouldBeNil)
		})

		Convey("fails when the stored file has changed", func() {
			err := checkResourceChecksums(dbs, map[string]string{
				AuthgearYAML: checksum.CRC32IEEEInHex([]byte("id: b\n")),
			})
			So(errors.Is(err, ErrResourceUpdateConflict), ShouldBeTrue)
		})

		Convey("checks a file the row does not have against no data", func() {
			err := checkResourceChecksums(dbs, map[string]string{
				AuthgearSecretYAML: checksum.CRC32IEEEInHex(nil),
			})
			So(err, ShouldBeNil)
		})
	})
}
