package viewmodels

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
)

func TestAuthflowBranchViewModel(t *testing.T) {
	Convey("reorderBranches", t, func() {
		input := []AuthflowBranch{
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS,
				Index:          0,
			},
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryPasskey,
				Index:          1,
			},
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
				Index:          2,
			},
		}
		reordered := reorderBranches(input)

		expected := []AuthflowBranch{
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS,
				Index:          0,
			},
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
				Index:          2,
			},
			{
				Authentication: model.AuthenticationFlowAuthenticationPrimaryPasskey,
				Index:          1,
			},
		}

		So(reordered, ShouldResemble, expected)
	})
	Convey("FindSMSFallbackBranch", t, func() {
		sms := model.AuthenticatorOOBChannelSMS
		whatsapp := model.AuthenticatorOOBChannelWhatsapp
		intPtr := func(i int) *int { return &i }
		// Two phones (index 0 and 1) and a recovery code (index 2).
		branches := []AuthflowBranch{
			{Index: 0, Channel: whatsapp},
			{Index: 0, Channel: sms},
			{Index: 1, Channel: sms},
			{Index: 2},
		}

		Convey("returns only the SMS branch of the same target", func() {
			So(FindSMSFallbackBranch(intPtr(1), whatsapp, branches), ShouldResemble, &AuthflowBranch{Index: 1, Channel: sms})
			So(FindSMSFallbackBranch(intPtr(0), whatsapp, branches), ShouldResemble, &AuthflowBranch{Index: 0, Channel: sms})
		})

		Convey("returns nil when the code was not sent via WhatsApp", func() {
			So(FindSMSFallbackBranch(intPtr(0), sms, branches), ShouldBeNil)
		})

		Convey("returns nil when the target has no SMS branch", func() {
			So(FindSMSFallbackBranch(intPtr(2), whatsapp, branches), ShouldBeNil)
		})

		Convey("matches the single target of the verify step", func() {
			verifyBranches := []AuthflowBranch{{Channel: sms}}
			So(FindSMSFallbackBranch(nil, whatsapp, verifyBranches), ShouldResemble, &AuthflowBranch{Channel: sms})
		})
	})
}
