package declarative

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity"
)

func TestCheckLoginIDFormatForIdentification(t *testing.T) {
	Convey("checkLoginIDFormatForIdentification", t, func() {
		ctx := context.Background()
		check := func(i model.AuthenticationFlowIdentification, v string) error {
			return checkLoginIDFormatForIdentification(ctx, i, v)
		}

		Convey("phone", func() {
			So(check(model.AuthenticationFlowIdentificationPhone, "+85223456789"), ShouldBeNil)
			So(check(model.AuthenticationFlowIdentificationPhone, "user+tag@example.com"), ShouldBeError)
			So(check(model.AuthenticationFlowIdentificationPhone, "alice"), ShouldBeError)
		})

		Convey("email", func() {
			So(check(model.AuthenticationFlowIdentificationEmail, "user+tag@example.com"), ShouldBeNil)
			So(check(model.AuthenticationFlowIdentificationEmail, "+85223456789"), ShouldBeError)
			So(check(model.AuthenticationFlowIdentificationEmail, "e2e_login"), ShouldBeError)
		})

		Convey("username is not checked", func() {
			So(check(model.AuthenticationFlowIdentificationUsername, "user@example.com"), ShouldBeNil)
		})
	})
}

func TestSortIdentitiesUsedFirst(t *testing.T) {
	Convey("sortIdentitiesUsedFirst", t, func() {
		a := &identity.Info{ID: "a"}
		b := &identity.Info{ID: "b"}
		c := &identity.Info{ID: "c"}
		ids := func(infos []*identity.Info) []string {
			var out []string
			for _, i := range infos {
				out = append(out, i.ID)
			}
			return out
		}

		Convey("moves the used identity to the front", func() {
			So(ids(sortIdentitiesUsedFirst([]*identity.Info{a, b, c}, []string{"c"})), ShouldResemble, []string{"c", "a", "b"})
		})

		Convey("keeps the order when nothing was used", func() {
			So(ids(sortIdentitiesUsedFirst([]*identity.Info{a, b, c}, nil)), ShouldResemble, []string{"a", "b", "c"})
		})

		Convey("ignores used identities that are not listed", func() {
			So(ids(sortIdentitiesUsedFirst([]*identity.Info{a, b}, []string{"x", "b"})), ShouldResemble, []string{"b", "a"})
		})
	})
}
