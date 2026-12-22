package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"gopkg.in/gomail.v2"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/event/nonblocking"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/infra/mail"
	"github.com/authgear/authgear-server/pkg/lib/infra/sms"
	"github.com/authgear/authgear-server/pkg/lib/infra/sms/smsapi"
	"github.com/authgear/authgear-server/pkg/lib/infra/whatsapp"
	"github.com/authgear/authgear-server/pkg/lib/otelauthgear"
	"github.com/authgear/authgear-server/pkg/lib/translation"
	"github.com/authgear/authgear-server/pkg/util/otelutil"
	"github.com/authgear/authgear-server/pkg/util/panicutil"
	"github.com/authgear/authgear-server/pkg/util/phone"
	"github.com/authgear/authgear-server/pkg/util/slogutil"
)

var SenderLogger = slogutil.NewLogger("messaging")

type EventService interface {
	DispatchEventImmediately(ctx context.Context, payload event.NonBlockingPayload) error
}

type FraudProtectionService interface {
	CheckAndRecord(ctx context.Context, phoneNumber, messageType string) error
}

type MailSender interface {
	PrepareMessage(opts mail.SendOptions) (*gomail.Message, error)
	Send(*gomail.Message) error
}

type SMSSender interface {
	Send(ctx context.Context, client smsapi.Client, opts sms.SendOptions) error
	ResolveClient() (smsapi.Client, error)
}

type WhatsappSender interface {
	SendAuthenticationOTP(ctx context.Context, opts *whatsapp.SendAuthenticationOTPOptions) (*whatsapp.SendAuthenticationOTPResult, error)
	SendSuppressedAuthenticationOTP(ctx context.Context, opts *whatsapp.SendAuthenticationOTPOptions) (*whatsapp.SendAuthenticationOTPResult, error)
	WaitForMessageStatus(ctx context.Context, messageID string) (*whatsapp.WhatsappMessageStatusData, error)
}

type Sender struct {
	Limits          Limits
	Events          EventService
	FraudProtection FraudProtectionService
	MailSender      MailSender
	SMSSender       SMSSender
	WhatsappSender  WhatsappSender
	Database        *appdb.Handle

	DevMode config.DevMode

	MessagingFeatureConfig *config.MessagingFeatureConfig

	FeatureTestModeEmailSuppressed config.FeatureTestModeEmailSuppressed
	TestModeEmailConfig            *config.TestModeEmailConfig

	FeatureTestModeSMSSuppressed config.FeatureTestModeSMSSuppressed
	TestModeSMSConfig            *config.TestModeSMSConfig

	FeatureTestModeWhatsappSuppressed config.FeatureTestModeWhatsappSuppressed
	TestModeWhatsappConfig            *config.TestModeWhatsappConfig
}

type SendWhatsappResult struct {
	MessageID     string
	MessageStatus whatsapp.WhatsappMessageStatus
}

type SendWhatsappResultCallback func(ctx context.Context, result *SendWhatsappResult)
type SendWhatsappErrorCallback func(ctx context.Context, err error)

func (s *Sender) SendEmailInNewGoroutine(ctx context.Context, msgType translation.MessageType, opts *mail.SendOptions) error {
	if s.TestModeEmailConfig.Enabled {
		if r, ok := s.TestModeEmailConfig.MatchTarget(opts.Recipient); ok && r.Suppressed {
			return s.testModeSendEmail(ctx, msgType, opts)
		}
	}

	err := s.Limits.checkEmail(ctx, opts.Recipient)
	if err != nil {
		return err
	}

	if s.FeatureTestModeEmailSuppressed {
		return s.testModeSendEmail(ctx, msgType, opts)
	}

	if s.DevMode {
		return s.devModeSendEmail(ctx, msgType, opts)
	}

	message, err := s.MailSender.PrepareMessage(*opts)
	if err != nil {
		return err
	}

	sendInTx := func(ctx context.Context) error {
		logger := SenderLogger.GetLogger(ctx)
		err := s.MailSender.Send(message)
		if err != nil {
			// Log the send error immediately.
			logger.WithError(err).With(
				slog.String("email", mail.MaskAddress(opts.Recipient)),
			).Error(ctx, "failed to send email")

			otelutil.IntCounterAddOne(
				ctx,
				otelauthgear.CounterEmailRequestCount,
				otelauthgear.WithStatusError(),
			)

			dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.EmailErrorEventPayload{
				Description: s.errorToDescription(ctx, err),
				Recipient:   opts.Recipient,
			})
			if dispatchErr != nil {
				logger.WithError(dispatchErr).Error(ctx, "failed to emit event", slog.String("event", string(nonblocking.EmailError)))
			}
			return err
		}

		otelutil.IntCounterAddOne(
			ctx,
			otelauthgear.CounterEmailRequestCount,
			otelauthgear.WithStatusOk(),
		)

		dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.EmailSentEventPayload{
			Sender:    opts.Sender,
			Recipient: opts.Recipient,
			Type:      string(msgType),
		})
		if dispatchErr != nil {
			logger.WithError(dispatchErr).Error(ctx, "failed to emit event", slog.String("event", string(nonblocking.EmailSent)))
		}
		return nil
	}

	// Detach the deadline so that the context is not canceled along with the request.
	ctxWithoutCancel := context.WithoutCancel(ctx)
	go func(ctx context.Context) {
		defer recoverSendPanic(ctx, "email")
		// Always use a new transaction to send in async routine
		// No need to handle the error as sendInTx is assumed to have handle it by logging.
		_ = s.Database.ReadOnly(ctx, func(ctx context.Context) error {
			return sendInTx(ctx)
		})
	}(ctxWithoutCancel)

	return nil
}

func (s *Sender) testModeSendEmail(ctx context.Context, msgType translation.MessageType, opts *mail.SendOptions) error {
	logger := SenderLogger.GetLogger(ctx)

	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.Recipient),
		slog.String("body", opts.TextBody),
		slog.String("sender", opts.Sender),
		slog.String("subject", opts.Subject),
		slog.String("reply_to", opts.ReplyTo),
	).Info(ctx, "email is suppressed by test mode")

	desc := fmt.Sprintf("email (%v) to %v is suppressed by test mode.", msgType, opts.Recipient)
	return s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.EmailSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.Recipient,
	})
}

func (s *Sender) devModeSendEmail(ctx context.Context, msgType translation.MessageType, opts *mail.SendOptions) error {
	logger := SenderLogger.GetLogger(ctx)

	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.Recipient),
		slog.String("body", opts.TextBody),
		slog.String("sender", opts.Sender),
		slog.String("subject", opts.Subject),
		slog.String("reply_to", opts.ReplyTo),
	).Info(ctx, "email is suppressed by development mode")

	desc := fmt.Sprintf("email (%v) to %v is suppressed by development mode", msgType, opts.Recipient)
	return s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.EmailSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.Recipient,
	})
}

func (s *Sender) SendSMSInNewGoroutine(ctx context.Context, msgType translation.MessageType, opts *sms.SendOptions) error {
	return s.sendSMS(ctx, msgType, opts, true)
}

func (s *Sender) SendSMSImmediately(ctx context.Context, msgType translation.MessageType, opts *sms.SendOptions) error {
	return s.sendSMS(ctx, msgType, opts, false)
}

func (s *Sender) sendSMS(ctx context.Context, msgType translation.MessageType, opts *sms.SendOptions, isAsync bool) error {
	logger := SenderLogger.GetLogger(ctx)

	if s.TestModeSMSConfig.Enabled {
		if r, ok := s.TestModeSMSConfig.MatchTarget(opts.To); ok && r.Suppressed {
			return s.testModeSendSMS(ctx, msgType, opts)
		}
	}

	err := s.Limits.checkSMS(ctx, opts.To)
	if err != nil {
		return err
	}

	err = s.FraudProtection.CheckAndRecord(ctx, opts.To, string(msgType))
	if err != nil {
		return err
	}

	if s.FeatureTestModeSMSSuppressed {
		return s.testModeSendSMS(ctx, msgType, opts)
	}

	if s.DevMode {
		return s.devModeSendSMS(ctx, msgType, opts)
	}

	client, err := s.SMSSender.ResolveClient()
	if err != nil {
		return err
	}

	sendInTx := func(ctx context.Context) error {
		logger := SenderLogger.GetLogger(ctx)

		err = s.SMSSender.Send(ctx, client, *opts)
		if err != nil {
			// Log the send error immediately.
			logger.WithError(err).With(
				slog.String("phone", phone.Mask(opts.To)),
			).Error(ctx, "failed to send SMS")

			var smsapiErr *smsapi.SendError
			metricOptions := []otelutil.MetricOption{
				otelauthgear.WithStatusError(),
			}
			if errors.As(err, &smsapiErr) {
				metricOptions = append(metricOptions, ApplySMSAPIErrorMetrics(smsapiErr)...)
			}

			otelutil.IntCounterAddOne(
				ctx,
				otelauthgear.CounterSMSRequestCount,
				metricOptions...,
			)

			dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.SMSErrorEventPayload{
				Description: s.errorToDescription(ctx, err),
				Recipient:   opts.To,
			})
			if dispatchErr != nil {
				logger.WithError(dispatchErr).Error(ctx, "failed to emit event", slog.String("event", string(nonblocking.SMSError)))
			}
			return err
		}
		return nil
	}

	if isAsync {
		// Detach the deadline so that the context is not canceled along with the request.
		ctxWithoutCancel := context.WithoutCancel(ctx)
		go func(ctx context.Context) {
			defer recoverSendPanic(ctx, "SMS")
			// Always use a new transaction to send in async routine
			// No need to handle the error as sendInTx is assumed to have handle it by logging.
			_ = s.Database.ReadOnly(ctx, func(ctx context.Context) error {
				return sendInTx(ctx)
			})
		}(ctxWithoutCancel)
	} else {
		err = sendInTx(ctx)
		if err != nil {
			return err
		}
	}

	otelutil.IntCounterAddOne(
		ctx,
		otelauthgear.CounterSMSRequestCount,
		otelauthgear.WithStatusOk(),
	)

	dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.SMSSentEventPayload{
		Sender:              opts.Sender,
		Recipient:           opts.To,
		Type:                string(msgType),
		IsNotCountedInUsage: *s.MessagingFeatureConfig.SMSUsageCountDisabled,
	})
	if dispatchErr != nil {
		logger.WithError(dispatchErr).Error(ctx, "failed to emit event", slog.String("event", string(nonblocking.SMSSent)))
	}

	return nil
}

func (s *Sender) testModeSendSMS(ctx context.Context, msgType translation.MessageType, opts *sms.SendOptions) error {
	logger := SenderLogger.GetLogger(ctx)
	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.To),
		slog.String("sender", opts.Sender),
		slog.String("body", opts.Body),
		slog.String("app_id", opts.AppID),
		slog.String("template_name", opts.TemplateName),
		slog.String("language_tag", opts.LanguageTag),
		slog.Any("template_variables", opts.TemplateVariables),
	).Info(ctx, "SMS is suppressed in test mode")

	desc := fmt.Sprintf("SMS (%v) to %v is suppressed by test mode.", msgType, opts.To)
	return s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.SMSSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.To,
	})
}

func (s *Sender) devModeSendSMS(ctx context.Context, msgType translation.MessageType, opts *sms.SendOptions) error {
	logger := SenderLogger.GetLogger(ctx)
	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.To),
		slog.String("sender", opts.Sender),
		slog.String("body", opts.Body),
		slog.String("app_id", opts.AppID),
		slog.String("template_name", opts.TemplateName),
		slog.String("language_tag", opts.LanguageTag),
		slog.Any("template_variables", opts.TemplateVariables),
	).Info(ctx, "SMS is suppressed in development mode")

	desc := fmt.Sprintf("SMS (%v) to %v is suppressed by development mode.", msgType, opts.To)
	return s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.SMSSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.To,
	})
}

func (s *Sender) SendWhatsappInNewGoroutine(ctx context.Context, msgType translation.MessageType, opts *whatsapp.SendAuthenticationOTPOptions, resultCallback SendWhatsappResultCallback, errorCallback SendWhatsappErrorCallback) error {
	logger := SenderLogger.GetLogger(ctx)

	if s.TestModeWhatsappConfig.Enabled {
		if r, ok := s.TestModeWhatsappConfig.MatchTarget(opts.To); ok && r.Suppressed {
			result, err := s.testModeSendWhatsapp(ctx, msgType, opts)
			if err != nil {
				return err
			}
			resultCallback(ctx, result)
			return nil
		}
	}

	err := s.Limits.checkWhatsapp(ctx, opts.To)
	if err != nil {
		return err
	}

	if s.FeatureTestModeWhatsappSuppressed {
		result, err := s.testModeSendWhatsapp(ctx, msgType, opts)
		if err != nil {
			return err
		}
		resultCallback(ctx, result)
		return nil
	}

	if s.DevMode {
		result, err := s.devModeSendWhatsapp(ctx, msgType, opts)
		if err != nil {
			return err
		}
		resultCallback(ctx, result)
		return nil
	}

	sendSync := func(ctx context.Context) error {
		result, err := s.sendWhatsapp(ctx, opts)
		if err != nil {
			s.reportWhatsappFailure(ctx, opts.To, err)
			return err
		}

		dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.WhatsappSentEventPayload{
			Recipient:           opts.To,
			Type:                string(msgType),
			IsNotCountedInUsage: *s.MessagingFeatureConfig.WhatsappUsageCountDisabled,
		})
		if dispatchErr != nil {
			logger.WithError(dispatchErr).Error(ctx, "failed to emit %v event", slog.String("event", string(nonblocking.WhatsappSent)))
		}

		resultCallback(ctx, result)

		s.watchWhatsappDelivery(ctx, opts.To, result.MessageID)
		return nil
	}

	// Send in new goroutine.
	ctxWithoutCancel := context.WithoutCancel(ctx)
	go func(ctx context.Context) {
		defer recoverSendPanic(ctx, "Whatsapp")

		err := sendSync(ctx)
		if err != nil {
			errorCallback(ctx, err)
		}
	}(ctxWithoutCancel)

	return nil
}

// watchWhatsappDelivery reports the message if its delivery failed.
// With a webhook, it returns after MessageSentCallbackTimeout.
func (s *Sender) watchWhatsappDelivery(ctx context.Context, to string, messageID string) {
	data, err := s.WhatsappSender.WaitForMessageStatus(ctx, messageID)
	if err != nil {
		SenderLogger.GetLogger(ctx).WithError(err).Error(ctx, "failed to get whatsapp message status")
		return
	}
	if data == nil || data.Status != whatsapp.WhatsappMessageStatusFailed {
		return
	}
	s.reportWhatsappFailure(ctx, to, &whatsapp.MessageDeliveryFailedError{
		MessageID: messageID,
		IsTimeout: data.IsTimeout,
		Errors:    data.Errors,
	})
}

// reportWhatsappFailure logs the failure at a level by its cause, and records it in the audit log.
func (s *Sender) reportWhatsappFailure(ctx context.Context, to string, err error) {
	logger := SenderLogger.GetLogger(ctx)
	class := whatsapp.ClassifyError(err)
	l := logger.WithError(err).With(
		slog.String("phone", phone.Mask(to)),
		slog.String("whatsapp_error_class", string(class)),
	)
	switch class {
	case whatsapp.ErrorClassRecipient:
		l.Info(ctx, "failed to send Whatsapp")
	case whatsapp.ErrorClassServiceUnavailable, whatsapp.ErrorClassConfiguration:
		l.Warn(ctx, "failed to send Whatsapp")
	default:
		l.Error(ctx, "failed to send Whatsapp")
	}

	dispatchErr := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.WhatsappErrorEventPayload{
		Description: s.errorToDescription(ctx, err),
		Recipient:   to,
	})
	if dispatchErr != nil {
		logger.WithError(dispatchErr).Error(ctx, "failed to emit event", slog.String("event", string(nonblocking.WhatsappError)))
	}
}

// recoverSendPanic must be deferred directly by a send goroutine.
// A panic in a goroutine is not caught by the request's recover, and would kill the process.
func recoverSendPanic(ctx context.Context, channel string) {
	if r := recover(); r != nil {
		SenderLogger.GetLogger(ctx).WithError(panicutil.MakeError(r)).Error(ctx, "panic occurred while sending "+channel)
	}
}

func (s *Sender) sendWhatsapp(ctx context.Context, opts *whatsapp.SendAuthenticationOTPOptions) (*SendWhatsappResult, error) {
	senderResult, err := s.WhatsappSender.SendAuthenticationOTP(ctx, opts)
	if err != nil {
		return nil, err
	}
	result := SendWhatsappResult(*senderResult)
	return &result, nil
}

func (s *Sender) testModeSendWhatsapp(ctx context.Context, msgType translation.MessageType, opts *whatsapp.SendAuthenticationOTPOptions) (*SendWhatsappResult, error) {
	logger := SenderLogger.GetLogger(ctx)
	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.To),
		slog.String("otp", opts.OTP),
	).Info(ctx, "Whatsapp is suppressed in test mode")

	desc := fmt.Sprintf("Whatsapp (%v) to %v is suppressed by test mode.", msgType, opts.To)
	err := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.WhatsappSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.To,
	})
	if err != nil {
		return nil, err
	}
	sendResult, err := s.WhatsappSender.SendSuppressedAuthenticationOTP(ctx, opts)
	if err != nil {
		return nil, err
	}
	result := SendWhatsappResult(*sendResult)
	return &result, nil
}

func (s *Sender) devModeSendWhatsapp(ctx context.Context, msgType translation.MessageType, opts *whatsapp.SendAuthenticationOTPOptions) (*SendWhatsappResult, error) {
	logger := SenderLogger.GetLogger(ctx)
	logger.With(
		slog.String("message_type", string(msgType)),
		slog.String("recipient", opts.To),
		slog.String("otp", opts.OTP),
	).Info(ctx, "Whatsapp is suppressed in development mode")

	desc := fmt.Sprintf("Whatsapp (%v) to %v is suppressed by development mode.", msgType, opts.To)
	err := s.DispatchEventImmediatelyWithTx(ctx, &nonblocking.WhatsappSuppressedEventPayload{
		Description: desc,
		Recipient:   opts.To,
	})
	if err != nil {
		return nil, err
	}
	sendResult, err := s.WhatsappSender.SendSuppressedAuthenticationOTP(ctx, opts)
	if err != nil {
		return nil, err
	}
	result := SendWhatsappResult(*sendResult)
	return &result, nil
}

func (s *Sender) DispatchEventImmediatelyWithTx(ctx context.Context, payload event.NonBlockingPayload) error {
	if s.Database.IsInTx(ctx) {
		return s.Events.DispatchEventImmediately(ctx, payload)
	}

	return s.Database.ReadOnly(ctx, func(ctx context.Context) error {
		return s.Events.DispatchEventImmediately(ctx, payload)
	})
}

func (s *Sender) errorToDescription(ctx context.Context, err error) string {
	// APIError.Error() shows message only, but we want to show the full content of it.
	// Modifying APIError.Error is another big change that I do not want to deal with here.
	if apierrors.IsAPIError(err) {
		apiError := apierrors.AsAPIErrorWithContext(ctx, err)
		b, err := json.Marshal(apiError)
		if err != nil {
			panic(err)
		}
		return string(b)
	}

	return err.Error()
}
