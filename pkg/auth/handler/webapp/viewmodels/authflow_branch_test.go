package viewmodels

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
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
	Convey("FallbackChannel", t, func() {
		sms := model.AuthenticatorOOBChannelSMS
		whatsapp := model.AuthenticatorOOBChannelWhatsapp
		email := model.AuthenticatorOOBChannelEmail
		both := []model.AuthenticatorOOBChannel{whatsapp, sms}

		So(FallbackChannel(whatsapp, both), ShouldEqual, sms)
		So(FallbackChannel(sms, both), ShouldBeEmpty)
		So(FallbackChannel(whatsapp, []model.AuthenticatorOOBChannel{whatsapp}), ShouldBeEmpty)
		So(FallbackChannel(email, []model.AuthenticatorOOBChannel{email}), ShouldBeEmpty)
		So(FallbackChannel(email, both), ShouldBeEmpty)
		So(FallbackChannel(sms, nil), ShouldBeEmpty)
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

	Convey("NewAuthflowBranchViewModelForEnterOOBOTP", t, func() {
		sms := model.AuthenticatorOOBChannelSMS
		whatsapp := model.AuthenticatorOOBChannelWhatsapp
		bothChannels := []model.AuthenticatorOOBChannel{whatsapp, sms}
		screenFor := func(data authflow.Data, takenIndex *int, sent model.AuthenticatorOOBChannel) *webapp.AuthflowScreenWithFlowResponse {
			return &webapp.AuthflowScreenWithFlowResponse{
				Screen:                       &webapp.AuthflowScreen{TakenBranchIndex: takenIndex, TakenChannel: sent},
				StateTokenFlowResponse:       &authflow.FlowResponse{Action: &authflow.FlowAction{}},
				BranchStateTokenFlowResponse: &authflow.FlowResponse{Action: &authflow.FlowAction{Data: data}},
			}
		}
		summarize := func(branches []AuthflowBranch) []string {
			out := []string{}
			for _, b := range branches {
				out = append(out, fmt.Sprintf("%d:%s", b.Index, b.Channel))
			}
			return out
		}

		Convey("authenticate step with two phones and a recovery code", func() {
			data := declarative.StepAuthenticateData{
				Options: []declarative.AuthenticateOptionForOutput{
					{Authentication: model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, Channels: bothChannels},
					{Authentication: model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, Channels: bothChannels},
					{Authentication: model.AuthenticationFlowAuthenticationRecoveryCode},
				},
			}
			first := 0

			Convey("a WhatsApp code falls back to SMS for the same phone", func() {
				vm := NewAuthflowBranchViewModelForEnterOOBOTP(screenFor(data, &first, whatsapp), whatsapp)
				So(summarize(vm.Branches), ShouldResemble, []string{"1:whatsapp", "2:"})
				So(vm.FallbackBranch.Index, ShouldEqual, 0)
				So(vm.FallbackBranch.Channel, ShouldEqual, sms)
			})

			Convey("an SMS code has no fallback and does not list WhatsApp for the same phone", func() {
				vm := NewAuthflowBranchViewModelForEnterOOBOTP(screenFor(data, &first, sms), sms)
				So(summarize(vm.Branches), ShouldResemble, []string{"1:whatsapp", "2:"})
				So(vm.FallbackBranch, ShouldBeNil)
			})
		})

		Convey("verify step", func() {
			data := declarative.SelectOOBOTPChannelsData{Channels: bothChannels}

			vm := NewAuthflowBranchViewModelForEnterOOBOTP(screenFor(data, nil, whatsapp), whatsapp)
			So(summarize(vm.Branches), ShouldResemble, []string{})
			So(vm.FallbackBranch.Channel, ShouldEqual, sms)
		})
	})
}
