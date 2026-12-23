package whatsapp

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/util/slogutil"
)

var InvalidWhatsappUser = apierrors.BadRequest.
	WithReason("InvalidWhatsappUser")
var ErrInvalidWhatsappUser = InvalidWhatsappUser.
	New("invalid whatsapp user")
var WhatsappUndeliverable = apierrors.BadRequest.
	WithReason("WhatsappUndeliverable")
var ErrWhatsappUndeliverable = WhatsappUndeliverable.
	New("whatsapp undeliverable")
var WhatsappUnavailable = apierrors.ServiceUnavailable.
	WithReason("WhatsappUnavailable")
var ErrWhatsappUnavailable = WhatsappUnavailable.
	New("whatsapp is unavailable")
var ErrNoAvailableWhatsappClient = apierrors.BadRequest.
	WithReason("NoAvailableWhatsappClient").
	New("no available whatsapp client")
var ErrUnexpectedWhatsappMessageStatusError = apierrors.InternalError.
	WithReason("UnexpectedWhatsappMessageStatusError").
	New("unexpected whatsapp status error")
var WhatsappMessageStatusCallbackTimeout = apierrors.InternalError.
	WithReason("WhatsappMessageStatusCallbackTimeout")
var ErrWhatsappMessageStatusCallbackTimeout = WhatsappMessageStatusCallbackTimeout.
	New("whatsapp message status update not received within configured timeout")

var ErrUnauthorized = errors.New("whatsapp: unauthorized")
var ErrBadRequest = errors.New("whatsapp: bad request")
var ErrUnexpectedLoginResponse = errors.New("whatsapp: unexpected login response body")

const (
	onPremisesErrorCodeInvalidUser = 1013
	// The list of error codes.
	// https://developers.facebook.com/docs/whatsapp/cloud-api/support/error-codes/
	// This code could possibly means invalid whatsapp user.
	// However, in my own testing, the response is still successful even if I send to
	// non-whatsapp number.
	cloudAPIErrorCodeMaybeInvalidUser = 131026
)

type WhatsappAPIError struct {
	HTTPStatusCode     int                                 `json:"http_status_code,omitempty"`
	DumpedResponse     []byte                              `json:"dumped_response,omitempty"`
	OnPremisesResponse *WhatsappOnPremisesAPIErrorResponse `json:"-"`
	CloudAPIResponse   *WhatsappCloudAPIErrorResponse      `json:"-"`
}

func (e *WhatsappAPIError) GetErrorCode() (int, bool) {
	if e.OnPremisesResponse != nil {
		return e.OnPremisesResponse.FirstErrorCode()
	}
	if e.CloudAPIResponse != nil {
		return e.CloudAPIResponse.Error.Code, true
	}
	return -1, false
}

func (e *WhatsappAPIError) GetErrorSubcode() (int, bool) {
	if e.CloudAPIResponse != nil {
		if e.CloudAPIResponse.Error.ErrorSubcode != 0 {
			return e.CloudAPIResponse.Error.ErrorSubcode, true
		}
	}
	return -1, false
}

var _ error = &WhatsappAPIError{}

func (e *WhatsappAPIError) Error() string {
	jsonText, _ := json.Marshal(e)
	return fmt.Sprintf("whatsapp api error: %s", string(jsonText))
}

var _ slogutil.LoggingSkippable = &WhatsappAPIError{}

func (e *WhatsappAPIError) SkipLogging() bool {
	switch e.HTTPStatusCode {
	case 401:
		return true
	default:
		if e.OnPremisesResponse != nil {
			if firstErrorCode, ok := e.OnPremisesResponse.FirstErrorCode(); ok {
				if firstErrorCode == onPremisesErrorCodeInvalidUser {
					return true
				}
			}
		}
		if e.CloudAPIResponse != nil {
			if e.CloudAPIResponse.Error.Code == cloudAPIErrorCodeMaybeInvalidUser {
				return true
			}
		}

	}
	return false
}

// MessageDeliveryFailedError is a failure known only after sending: reported by the webhook, or by its absence.
type MessageDeliveryFailedError struct {
	MessageID string                `json:"message_id"`
	IsTimeout bool                  `json:"is_timeout,omitempty"`
	Errors    []WhatsappStatusError `json:"errors,omitempty"`
}

var _ error = &MessageDeliveryFailedError{}

func (e *MessageDeliveryFailedError) Error() string {
	if e.IsTimeout {
		return fmt.Sprintf("whatsapp: no delivery status received for message %s before the callback timeout; check the webhook configuration", e.MessageID)
	}
	jsonText, _ := json.Marshal(e.Errors)
	return fmt.Sprintf("whatsapp: delivery of message %s failed: %s", e.MessageID, string(jsonText))
}
