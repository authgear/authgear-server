package whatsapp_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/whatsapp"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/uuid"
)

func TestServiceSendAuthenticationOTP(t *testing.T) {
	Convey("TestServiceSendAuthenticationOTP", t, func() {

		ctx := context.Background()

		localizationConfig := &config.LocalizationConfig{
			SupportedLanguages: []string{"en"},
			FallbackLanguage:   func() *string { s := "en"; return &s }(),
		}

		Convey("should send authentication OTP via CloudAPI", func() {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockCloudAPIClient := NewMockServiceCloudAPIClient(ctrl)
			mockMessageStore := NewMockServiceMessageStore(ctrl)

			cfg := &config.WhatsappConfig{
				APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
				MessageSentCallbackTimeout: "1ms",
			}
			credentials := &config.WhatsappCloudAPICredentials{
				Webhook: &config.WhatsappCloudAPIWebhook{
					VerifyToken: "some-token",
				},
			}

			s := &whatsapp.Service{
				Clock:                 clock.NewSystemClock(),
				WhatsappConfig:        cfg,
				LocalizationConfig:    localizationConfig,
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				CloudAPIClient:        mockCloudAPIClient,
				MessageStore:          mockMessageStore,
				Credentials:           credentials,
			}

			opts := &whatsapp.SendAuthenticationOTPOptions{
				OTP: "123456",
				To:  "+1234567890",
			}

			messageID := uuid.New()
			sendResult := &whatsapp.CloudAPISendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			}

			mockCloudAPIClient.EXPECT().GetLanguages().Return([]string{"en"}).Times(1)
			mockCloudAPIClient.EXPECT().SendAuthenticationOTP(
				ctx,
				opts,
				"en",
			).Return(sendResult, nil).Times(1)

			mockMessageStore.EXPECT().SetMessageStatusIfNotExist(
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
			).Return(true, nil).AnyTimes()

			result, err := s.SendAuthenticationOTP(ctx, opts)
			So(err, ShouldBeNil)
			So(result, ShouldResemble, &whatsapp.SendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			})
		})

		Convey("should return error if CloudAPIClient is nil", func() {
			cfg := &config.WhatsappConfig{
				APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
				MessageSentCallbackTimeout: "5s",
			}

			s := &whatsapp.Service{
				WhatsappConfig:        cfg,
				LocalizationConfig:    localizationConfig,
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				CloudAPIClient:        nil,
			}

			opts := &whatsapp.SendAuthenticationOTPOptions{
				OTP: "123456",
				To:  "+1234567890",
			}

			_, err := s.SendAuthenticationOTP(ctx, opts)
			So(err, ShouldBeError, whatsapp.ErrNoAvailableWhatsappClient)
		})

		Convey("should return error if SendAuthenticationOTP fails", func() {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockCloudAPIClient := NewMockServiceCloudAPIClient(ctrl)

			cfg := &config.WhatsappConfig{
				APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
				MessageSentCallbackTimeout: "5s",
			}

			s := &whatsapp.Service{
				WhatsappConfig:        cfg,
				LocalizationConfig:    localizationConfig,
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				CloudAPIClient:        mockCloudAPIClient,
			}

			opts := &whatsapp.SendAuthenticationOTPOptions{
				OTP: "123456",
				To:  "+1234567890",
			}

			expectedError := errors.New("failed to send OTP")
			mockCloudAPIClient.EXPECT().GetLanguages().Return([]string{"en"}).Times(1)
			mockCloudAPIClient.EXPECT().SendAuthenticationOTP(
				ctx,
				opts,
				"en",
			).Return(nil, expectedError).Times(1)

			_, err := s.SendAuthenticationOTP(ctx, opts)
			So(err, ShouldBeError, expectedError)
		})

		Convey("should not wait for the webhook in SendAuthenticationOTP", func() {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockCloudAPIClient := NewMockServiceCloudAPIClient(ctrl)
			mockMessageStore := NewMockServiceMessageStore(ctrl)

			cfg := &config.WhatsappConfig{
				APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
				MessageSentCallbackTimeout: "1s",
			}
			credentials := &config.WhatsappCloudAPICredentials{
				Webhook: &config.WhatsappCloudAPIWebhook{
					VerifyToken: "some-token",
				},
			}

			s := &whatsapp.Service{
				Clock:                 clock.NewSystemClock(),
				WhatsappConfig:        cfg,
				LocalizationConfig:    localizationConfig,
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				CloudAPIClient:        mockCloudAPIClient,
				MessageStore:          mockMessageStore,
				Credentials:           credentials,
			}

			opts := &whatsapp.SendAuthenticationOTPOptions{
				OTP: "123456",
				To:  "+1234567890",
			}

			messageID := uuid.New()
			sendResult := &whatsapp.CloudAPISendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			}

			mockCloudAPIClient.EXPECT().GetLanguages().Return([]string{"en"}).Times(1)
			mockCloudAPIClient.EXPECT().SendAuthenticationOTP(
				ctx,
				opts,
				"en",
			).Return(sendResult, nil).Times(1)

			result, err := s.SendAuthenticationOTP(ctx, opts)
			So(err, ShouldBeNil)
			So(result, ShouldResemble, &whatsapp.SendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			})
		})

		Convey("should call SetMessageStatusIfNotExist to set status to WhatsappMessageStatusDelivered immediately if webhook is not configured", func() {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockCloudAPIClient := NewMockServiceCloudAPIClient(ctrl)
			mockMessageStore := NewMockServiceMessageStore(ctrl)

			cfg := &config.WhatsappConfig{
				APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
				MessageSentCallbackTimeout: "5s",
			}
			credentials := &config.WhatsappCloudAPICredentials{
				Webhook: nil,
			}

			s := &whatsapp.Service{
				Clock:                 clock.NewSystemClock(),
				WhatsappConfig:        cfg,
				LocalizationConfig:    localizationConfig,
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				CloudAPIClient:        mockCloudAPIClient,
				MessageStore:          mockMessageStore,
				Credentials:           credentials,
			}

			opts := &whatsapp.SendAuthenticationOTPOptions{
				OTP: "123456",
				To:  "+1234567890",
			}

			messageID := uuid.New()
			sendResult := &whatsapp.CloudAPISendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			}

			mockCloudAPIClient.EXPECT().GetLanguages().Return([]string{"en"}).Times(1)
			mockCloudAPIClient.EXPECT().SendAuthenticationOTP(
				ctx,
				opts,
				"en",
			).Return(sendResult, nil).Times(1)

			mockMessageStore.EXPECT().SetMessageStatusIfNotExist(
				ctx,
				messageID,
				&whatsapp.WhatsappMessageStatusData{
					Status:    whatsapp.WhatsappMessageStatusDelivered,
					IsTimeout: false, // Should not be timeout if no webhook
				},
			).Return(true, nil).Times(1)

			result, err := s.SendAuthenticationOTP(ctx, opts)
			So(err, ShouldBeNil)
			So(result, ShouldResemble, &whatsapp.SendAuthenticationOTPResult{
				MessageID:     messageID,
				MessageStatus: whatsapp.WhatsappMessageStatusAccepted,
			})
		})
	})
}

func TestServiceGetMessageStatusError(t *testing.T) {
	Convey("GetMessageStatus maps the reported error code", t, func() {
		ctx := context.Background()
		cases := []struct {
			name   string
			code   int
			reason string
		}{
			{"undeliverable", 131026, "WhatsappUndeliverable"},
			{"internal error of whatsapp", 131000, "WhatsappUnavailable"},
			{"throttled", 130429, "WhatsappUnavailable"},
			{"other", 131008, "UnexpectedWhatsappMessageStatusError"},
		}
		for _, c := range cases {
			Convey(c.name, func() {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				store := NewMockServiceMessageStore(ctrl)
				store.EXPECT().GetMessageStatus(gomock.Any(), "id").Return(&whatsapp.WhatsappMessageStatusData{
					Status: whatsapp.WhatsappMessageStatusFailed,
					Errors: []whatsapp.WhatsappStatusError{{Code: c.code}},
				}, nil)
				s := &whatsapp.Service{MessageStore: store}

				result, err := s.GetMessageStatus(ctx, "id")
				So(err, ShouldBeNil)
				So(result.APIError.Reason, ShouldEqual, c.reason)
			})
		}
	})
}

func TestServiceWaitForMessageStatus(t *testing.T) {
	Convey("TestServiceWaitForMessageStatus", t, func() {
		ctx := context.Background()

		var ctrl *gomock.Controller
		var mockMessageStore *MockServiceMessageStore
		newService := func(timeout string, webhook bool) *whatsapp.Service {
			ctrl = gomock.NewController(t)
			mockMessageStore = NewMockServiceMessageStore(ctrl)
			credentials := &config.WhatsappCloudAPICredentials{}
			if webhook {
				credentials.Webhook = &config.WhatsappCloudAPIWebhook{VerifyToken: "some-token"}
			}
			return &whatsapp.Service{
				Clock: clock.NewSystemClock(),
				WhatsappConfig: &config.WhatsappConfig{
					APIType_NoDefault:          config.WhatsappAPITypeCloudAPI,
					MessageSentCallbackTimeout: config.DurationString(timeout),
				},
				GlobalWhatsappAPIType: config.GlobalWhatsappAPIType(config.WhatsappAPITypeCloudAPI),
				MessageStore:          mockMessageStore,
				Credentials:           credentials,
			}
		}

		Convey("marks the message as failed by timeout when no status was reported", func() {
			s := newService("1s", true)
			defer ctrl.Finish()
			failed := &whatsapp.WhatsappMessageStatusData{Status: whatsapp.WhatsappMessageStatusFailed, IsTimeout: true}
			mockMessageStore.EXPECT().SetMessageStatusIfNotExist(gomock.Any(), "id", failed).Return(true, nil).Times(1)
			mockMessageStore.EXPECT().GetMessageStatus(gomock.Any(), "id").Return(failed, nil).Times(1)

			start := time.Now()
			data, err := s.WaitForMessageStatus(ctx, "id")
			So(err, ShouldBeNil)
			So(data, ShouldResemble, failed)
			So(time.Since(start), ShouldBeGreaterThanOrEqualTo, time.Second)
		})

		Convey("returns the status reported by the webhook", func() {
			s := newService("1ms", true)
			defer ctrl.Finish()
			reported := &whatsapp.WhatsappMessageStatusData{
				Status: whatsapp.WhatsappMessageStatusFailed,
				Errors: []whatsapp.WhatsappStatusError{{Code: 131000}},
			}
			mockMessageStore.EXPECT().SetMessageStatusIfNotExist(gomock.Any(), "id", gomock.Any()).Return(false, nil).Times(1)
			mockMessageStore.EXPECT().GetMessageStatus(gomock.Any(), "id").Return(reported, nil).Times(1)

			data, err := s.WaitForMessageStatus(ctx, "id")
			So(err, ShouldBeNil)
			So(data, ShouldResemble, reported)
		})

		Convey("only reads the status without webhook", func() {
			s := newService("1ms", false)
			defer ctrl.Finish()
			delivered := &whatsapp.WhatsappMessageStatusData{Status: whatsapp.WhatsappMessageStatusDelivered}
			mockMessageStore.EXPECT().GetMessageStatus(gomock.Any(), "id").Return(delivered, nil).Times(1)

			data, err := s.WaitForMessageStatus(ctx, "id")
			So(err, ShouldBeNil)
			So(data, ShouldResemble, delivered)
		})

		Convey("treats a suppressed message as sent", func() {
			s := newService("1ms", true)
			defer ctrl.Finish()

			data, err := s.WaitForMessageStatus(ctx, "_suppressed-message-id")
			So(err, ShouldBeNil)
			So(data, ShouldResemble, &whatsapp.WhatsappMessageStatusData{Status: whatsapp.WhatsappMessageStatusSent})
		})

		Convey("returns the store error", func() {
			s := newService("1ms", true)
			defer ctrl.Finish()
			storeErr := errors.New("redis down")
			mockMessageStore.EXPECT().SetMessageStatusIfNotExist(gomock.Any(), "id", gomock.Any()).Return(false, storeErr).Times(1)

			_, err := s.WaitForMessageStatus(ctx, "id")
			So(err, ShouldBeError, storeErr)
		})
	})
}
