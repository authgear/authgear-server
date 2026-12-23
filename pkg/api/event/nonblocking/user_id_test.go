package nonblocking

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

// The event context is made before the payload is resolved,
// so UserID() must not depend on UserModel.
func TestAdminAPIMutationUserIDBeforeResolve(t *testing.T) {
	ref := model.UserRef{Meta: model.Meta{ID: "user-id"}}
	payloads := []event.NonBlockingPayload{
		&AdminAPIMutationAnonymizeUserExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationCreateAuthenticatorExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationCreateIdentityExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationCreateSessionExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationCreateUserExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationDeleteAuthenticatorExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationDeleteIdentityExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationSetPasswordExpiredExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationResetAccountLockoutExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationResetPasswordExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationRevokeAllSessionsExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationRevokeSessionExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationScheduleAccountAnonymizationExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationScheduleAccountDeletionExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationSetAccountValidFromExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationSetAccountValidPeriodExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationSetAccountValidUntilExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationSetDisabledStatusExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationUnscheduleAccountAnonymizationExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationUnscheduleAccountDeletionExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationUpdateIdentityExecutedEventPayload{UserRef: ref},
		&AdminAPIMutationUpdateUserExecutedEventPayload{UserRef: ref},
	}

	Convey("UserID is available before resolve", t, func() {
		for _, p := range payloads {
			Convey(fmt.Sprintf("%T", p), func() {
				So(p.UserID(), ShouldEqual, "user-id")
			})
		}
	})
}
