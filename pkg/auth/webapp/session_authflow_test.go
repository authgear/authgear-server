package webapp

import (
	"context"
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/model"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/whatsapp"
	"github.com/authgear/authgear-server/pkg/util/clock"
)

func TestAuthflowScreenWithFlowResponseDefaultBranchIndex(t *testing.T) {
	Convey("AuthflowScreenWithFlowResponse.DefaultBranchIndex", t, func() {
		makeScreen := func(flowType authflow.FlowType, stepType config.AuthenticationFlowStepType, data authflow.Data) *AuthflowScreenWithFlowResponse {
			return &AuthflowScreenWithFlowResponse{
				StateTokenFlowResponse: &authflow.FlowResponse{
					Type: flowType,
					Action: &authflow.FlowAction{
						Type: authflow.FlowActionTypeFromStepType(stepType),
						Data: data,
					},
				},
			}
		}
		makeData := func(authentications ...model.AuthenticationFlowAuthentication) declarative.StepAuthenticateData {
			options := []declarative.AuthenticateOptionForOutput{}
			for _, a := range authentications {
				options = append(options, declarative.AuthenticateOptionForOutput{Authentication: a})
			}
			return declarative.StepAuthenticateData{Options: options}
		}

		Convey("prefer passkey in login authenticate step", func() {
			s := makeScreen(authflow.FlowTypeLogin, config.AuthenticationFlowStepTypeAuthenticate, makeData(
				model.AuthenticationFlowAuthenticationPrimaryPassword,
				model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
				model.AuthenticationFlowAuthenticationPrimaryPasskey,
			))
			So(s.DefaultBranchIndex(), ShouldEqual, 2)
		})

		Convey("take the first branch if the user has no passkey", func() {
			s := makeScreen(authflow.FlowTypeLogin, config.AuthenticationFlowStepTypeAuthenticate, makeData(
				model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
				model.AuthenticationFlowAuthenticationPrimaryPassword,
			))
			So(s.DefaultBranchIndex(), ShouldEqual, 0)
		})

		Convey("take the first branch in secondary authentication", func() {
			s := makeScreen(authflow.FlowTypeLogin, config.AuthenticationFlowStepTypeAuthenticate, makeData(
				model.AuthenticationFlowAuthenticationSecondaryTOTP,
				model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS,
			))
			So(s.DefaultBranchIndex(), ShouldEqual, 0)
		})

		Convey("prefer passkey in reauth authenticate step", func() {
			s := makeScreen(authflow.FlowTypeReauth, config.AuthenticationFlowStepTypeAuthenticate, makeData(
				model.AuthenticationFlowAuthenticationPrimaryPassword,
				model.AuthenticationFlowAuthenticationPrimaryPasskey,
			))
			So(s.DefaultBranchIndex(), ShouldEqual, 1)
		})

		Convey("take the first branch in other flow types", func() {
			s := makeScreen(authflow.FlowTypeSignup, config.AuthenticationFlowStepTypeAuthenticate, makeData(
				model.AuthenticationFlowAuthenticationPrimaryPassword,
				model.AuthenticationFlowAuthenticationPrimaryPasskey,
			))
			So(s.DefaultBranchIndex(), ShouldEqual, 0)
		})

		Convey("take the first branch in create authenticator", func() {
			s := makeScreen(authflow.FlowTypeLogin, config.AuthenticationFlowStepTypeAuthenticate, declarative.CreateAuthenticatorData{
				Options: []declarative.CreateAuthenticatorOptionForOutput{
					{Authentication: model.AuthenticationFlowAuthenticationPrimaryPassword},
				},
			})
			So(s.DefaultBranchIndex(), ShouldEqual, 0)
		})
	})
}

type fakeAuthflowService struct {
	outputs []*authflow.ServiceOutput
}

func (f *fakeAuthflowService) Get(ctx context.Context, stateToken string) (*authflow.ServiceOutput, error) {
	o := f.outputs[0]
	f.outputs = f.outputs[1:]
	return o, nil
}

func TestMakeVerifyOOBOTPOutputTransformer(t *testing.T) {
	Convey("makeVerifyOOBOTPOutputTransformer", t, func() {
		ctx := context.Background()
		wa := model.AuthenticatorOOBChannelWhatsapp
		sms := model.AuthenticatorOOBChannelSMS

		makeOutput := func(data declarative.VerifyOOBOTPData) *authflow.ServiceOutput {
			return &authflow.ServiceOutput{
				Flow:       &authflow.Flow{StateToken: "token"},
				FlowAction: &authflow.FlowAction{Data: data},
			}
		}
		toErr := func(err error) *apierrors.APIError {
			return apierrors.AsAPIErrorWithContext(ctx, err)
		}
		// Stands in for a WhatsApp 5xx or network error, as stored by updateCodeAfterSent.
		serverErr := toErr(errors.New("whatsapp api error: 500"))

		run := func(channels []model.AuthenticatorOOBChannel, output *authflow.ServiceOutput, inErr error, fake *fakeAuthflowService) (*authflow.ServiceOutput, error) {
			s := &AuthflowScreenWithFlowResponse{}
			transform := s.makeVerifyOOBOTPOutputTransformer(channels)
			return transform(ctx, output, inErr, TransformerDependencies{
				Clock:     clock.NewMockClock(),
				Authflows: fake,
			})
		}

		Convey("falls back when whatsapp failed with a server error", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: serverErr})
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, out, nil, nil)
			So(apierrors.IsKind(err, whatsapp.WhatsappUndeliverable), ShouldBeTrue)
		})

		Convey("falls back when whatsapp failed with an unexpected status error", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: toErr(whatsapp.ErrUnexpectedWhatsappMessageStatusError)})
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, out, nil, nil)
			So(apierrors.IsKind(err, whatsapp.WhatsappUndeliverable), ShouldBeTrue)
		})

		Convey("falls back when whatsapp timed out", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: toErr(whatsapp.ErrWhatsappMessageStatusCallbackTimeout)})
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, out, nil, nil)
			So(apierrors.IsKind(err, whatsapp.WhatsappUndeliverable), ShouldBeTrue)
		})

		Convey("returns the delivery error when whatsapp is the only channel", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: serverErr})
			_, err := run([]model.AuthenticatorOOBChannel{wa}, out, nil, nil)
			So(err, ShouldEqual, serverErr)
		})

		Convey("returns no error on timeout when whatsapp is the only channel", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: toErr(whatsapp.ErrWhatsappMessageStatusCallbackTimeout)})
			got, err := run([]model.AuthenticatorOOBChannel{wa}, out, nil, nil)
			So(err, ShouldBeNil)
			So(got, ShouldEqual, out)
		})

		Convey("does not turn a failed sms delivery into whatsapp undeliverable", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: sms, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: serverErr})
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, out, nil, nil)
			So(err, ShouldEqual, serverErr)
		})

		Convey("falls back after polling sees a failure", func() {
			sending := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusSending})
			failed := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusFailed, DeliveryError: serverErr})
			fake := &fakeAuthflowService{outputs: []*authflow.ServiceOutput{failed}}
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, sending, nil, fake)
			So(apierrors.IsKind(err, whatsapp.WhatsappUndeliverable), ShouldBeTrue)
		})

		Convey("returns no error when sent", func() {
			out := makeOutput(declarative.VerifyOOBOTPData{Channel: wa, DeliveryStatus: model.OTPDeliveryStatusSent})
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, out, nil, nil)
			So(err, ShouldBeNil)
		})

		Convey("passes an input error through", func() {
			inErr := errors.New("input error")
			_, err := run([]model.AuthenticatorOOBChannel{wa, sms}, nil, inErr, nil)
			So(err, ShouldEqual, inErr)
		})
	})
}

func TestMakeFallbackToSMSFromWhatsappRetryHandler(t *testing.T) {
	Convey("makeFallbackToSMSFromWhatsappRetryHandler", t, func() {
		wa := model.AuthenticatorOOBChannelWhatsapp
		sms := model.AuthenticatorOOBChannelSMS
		inputFactory := func(c model.AuthenticatorOOBChannel) map[string]any {
			return map[string]any{"channel": string(c)}
		}
		s := &AuthflowScreenWithFlowResponse{}

		Convey("falls back to sms on undeliverable", func() {
			h := s.makeFallbackToSMSFromWhatsappRetryHandler(inputFactory, []model.AuthenticatorOOBChannel{wa, sms}, false)
			So(h(whatsapp.ErrWhatsappUndeliverable), ShouldResemble, map[string]any{"channel": "sms"})
		})

		Convey("does not fall back when disabled", func() {
			h := s.makeFallbackToSMSFromWhatsappRetryHandler(inputFactory, []model.AuthenticatorOOBChannel{wa, sms}, true)
			So(h(whatsapp.ErrWhatsappUndeliverable), ShouldBeNil)
		})

		Convey("does not fall back without sms", func() {
			h := s.makeFallbackToSMSFromWhatsappRetryHandler(inputFactory, []model.AuthenticatorOOBChannel{wa}, false)
			So(h(whatsapp.ErrWhatsappUndeliverable), ShouldBeNil)
		})

		Convey("does not fall back on a generic internal error", func() {
			h := s.makeFallbackToSMSFromWhatsappRetryHandler(inputFactory, []model.AuthenticatorOOBChannel{wa, sms}, false)
			So(h(apierrors.NewInternalError("boom")), ShouldBeNil)
		})
	})
}
