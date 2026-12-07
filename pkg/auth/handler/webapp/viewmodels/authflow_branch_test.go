package viewmodels

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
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
	Convey("newAuthflowBranchViewModelStepAuthenticate offers each phone once", t, func() {
		bothChannels := []model.AuthenticatorOOBChannel{model.AuthenticatorOOBChannelWhatsapp, model.AuthenticatorOOBChannelSMS}
		data := declarative.StepAuthenticateData{
			Options: []declarative.AuthenticateOptionForOutput{
				{Authentication: model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, MaskedDisplayName: "+1***0177", Channels: bothChannels},
				{Authentication: model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, MaskedDisplayName: "+1***0199", Channels: bothChannels},
				{Authentication: model.AuthenticationFlowAuthenticationRecoveryCode},
			},
		}
		screenAt := func(index int, channel model.AuthenticatorOOBChannel) *webapp.AuthflowScreenWithFlowResponse {
			return &webapp.AuthflowScreenWithFlowResponse{
				Screen: &webapp.AuthflowScreen{TakenBranchIndex: &index, TakenChannel: channel},
			}
		}
		summarize := func(branches []AuthflowBranch) []string {
			var out []string
			for _, b := range branches {
				out = append(out, fmt.Sprintf("%d:%s", b.Index, b.Channel))
			}
			return out
		}

		Convey("keeps the SMS branch of the phone a WhatsApp code was sent to", func() {
			branches := newAuthflowBranchViewModelStepAuthenticate(screenAt(0, model.AuthenticatorOOBChannelWhatsapp), data)
			So(summarize(branches), ShouldResemble, []string{"0:sms", "1:whatsapp", "2:"})
		})

		Convey("offers every phone via WhatsApp from another method", func() {
			branches := newAuthflowBranchViewModelStepAuthenticate(screenAt(2, ""), data)
			So(summarize(branches), ShouldResemble, []string{"0:whatsapp", "1:whatsapp"})
		})

		Convey("keeps SMS for a phone without WhatsApp", func() {
			smsOnly := declarative.StepAuthenticateData{
				Options: []declarative.AuthenticateOptionForOutput{
					{Authentication: model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, Channels: []model.AuthenticatorOOBChannel{model.AuthenticatorOOBChannelSMS}},
					{Authentication: model.AuthenticationFlowAuthenticationRecoveryCode},
				},
			}
			branches := newAuthflowBranchViewModelStepAuthenticate(screenAt(1, ""), smsOnly)
			So(summarize(branches), ShouldResemble, []string{"0:sms"})
		})
	})

	Convey("ExcludeTakenTargetBranches", t, func() {
		intPtr := func(i int) *int { return &i }
		branches := []AuthflowBranch{
			{Index: 0, Channel: model.AuthenticatorOOBChannelSMS},
			{Index: 1, Channel: model.AuthenticatorOOBChannelWhatsapp},
			{Index: 2},
		}

		Convey("drops only the channels of the current target", func() {
			So(ExcludeTakenTargetBranches(intPtr(0), branches), ShouldResemble, []AuthflowBranch{
				{Index: 1, Channel: model.AuthenticatorOOBChannelWhatsapp},
				{Index: 2},
			})
		})

		Convey("drops the other channels of the single verify target", func() {
			verifyBranches := []AuthflowBranch{{Channel: model.AuthenticatorOOBChannelSMS}}
			So(ExcludeTakenTargetBranches(nil, verifyBranches), ShouldBeEmpty)
		})
	})
}
