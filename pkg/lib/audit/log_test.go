package audit

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestLogTargetUserID(t *testing.T) {
	Convey("Log.TargetUserID", t, func() {
		payloadWithUser := map[string]any{
			"payload": map[string]any{
				"user": map[string]any{"id": "payload-user"},
			},
		}

		Convey("prefers UserID", func() {
			l := &Log{UserID: "user", Data: payloadWithUser}
			So(l.TargetUserID(), ShouldEqual, "user")
		})
		Convey("falls back to the payload", func() {
			l := &Log{Data: payloadWithUser}
			So(l.TargetUserID(), ShouldEqual, "payload-user")
		})
		Convey("is empty when the entry is not about a user", func() {
			So((&Log{}).TargetUserID(), ShouldEqual, "")
			So((&Log{Data: map[string]any{"payload": nil}}).TargetUserID(), ShouldEqual, "")
			So((&Log{Data: map[string]any{"payload": map[string]any{"user": "x"}}}).TargetUserID(), ShouldEqual, "")
		})
	})
}
