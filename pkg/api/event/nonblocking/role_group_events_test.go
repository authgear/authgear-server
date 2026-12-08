package nonblocking_test

import (
	"encoding/json"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/event/nonblocking"
	"github.com/authgear/authgear-server/pkg/api/model"
)

func TestRoleGroupEventPayloads(t *testing.T) {
	Convey("Role and group event payloads", t, func() {
		reader := &model.Role{Meta: model.Meta{ID: "role-reader"}, Key: "reader"}
		staff := &model.Group{Meta: model.Meta{ID: "group-staff"}, Key: "staff"}

		cases := []struct {
			payload   event.NonBlockingPayload
			eventType event.Type
		}{
			{nonblocking.NewRoleUserAddedEventPayload(nil, nil), "role.user.added"},
			{nonblocking.NewRoleUserRemovedEventPayload(nil, nil), "role.user.removed"},
			{nonblocking.NewGroupUserAddedEventPayload(nil, nil), "group.user.added"},
			{nonblocking.NewGroupUserRemovedEventPayload(nil, nil), "group.user.removed"},
			{nonblocking.NewGroupRoleAddedEventPayload(nil, nil), "group.role.added"},
			{nonblocking.NewGroupRoleRemovedEventPayload(nil, nil), "group.role.removed"},
			{&nonblocking.RoleUpdatedEventPayload{}, "role.updated"},
			{nonblocking.NewRoleDeletedEventPayload(reader, nil), "role.deleted"},
			{&nonblocking.GroupUpdatedEventPayload{}, "group.updated"},
			{nonblocking.NewGroupDeletedEventPayload(staff, nil), "group.deleted"},
		}

		Convey("are sent to hooks only, and are not about one user", func() {
			for _, c := range cases {
				So(c.payload.NonBlockingEventType(), ShouldEqual, c.eventType)
				So(c.payload.UserID(), ShouldEqual, "")
				So(c.payload.GetTriggeredBy(), ShouldEqual, event.TriggeredByTypeAdminAPI)
				So(c.payload.ForHook(), ShouldBeTrue)
				So(c.payload.ForAudit(), ShouldBeFalse)
				So(c.payload.RequireReindexUserIDs(), ShouldBeNil)
				So(c.payload.DeletedUserIDs(), ShouldBeNil)
			}
		})

		Convey("serialize empty lists as [], never null", func() {
			for _, c := range cases {
				b, err := json.Marshal(c.payload)
				So(err, ShouldBeNil)
				So(string(b), ShouldNotContainSubstring, "null")
			}

			b, err := json.Marshal(nonblocking.NewRoleUserAddedEventPayload(nil, nil))
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, `{"roles":[],"user_ids":[]}`)

			b, err = json.Marshal(nonblocking.NewGroupRoleAddedEventPayload(nil, nil))
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, `{"groups":[],"roles":[]}`)
		})

		Convey("remove duplicate user IDs and keep the request order", func() {
			p := nonblocking.NewGroupUserAddedEventPayload([]*model.Group{staff}, []string{"b", "a", "b"})
			So(p.UserIDs, ShouldResemble, []string{"b", "a"})
		})

		Convey("omit the name and description of a role when unset", func() {
			name := "Reader"
			renamed := *reader
			renamed.Name = &name
			b, err := json.Marshal(&nonblocking.RoleUpdatedEventPayload{OldRole: *reader, NewRole: renamed})
			So(err, ShouldBeNil)

			var m map[string]map[string]any
			So(json.Unmarshal(b, &m), ShouldBeNil)
			So(m["old_role"], ShouldNotContainKey, "name")
			So(m["new_role"]["name"], ShouldEqual, "Reader")
			So(m["new_role"]["key"], ShouldEqual, "reader")
			So(m["new_role"], ShouldNotContainKey, "description")
		})
	})
}
