package whatsapp

import (
	"errors"
	"net/url"
)

// ErrorClass is the cause of a WhatsApp failure. It decides the log level.
type ErrorClass string

const (
	// ErrorClassUnexpected: our request is wrong, the response is unreadable, or the code is unknown. Logged at Error.
	ErrorClassUnexpected ErrorClass = "unexpected"
	// ErrorClassRecipient: expected, caused by the recipient. Logged at Info.
	ErrorClassRecipient ErrorClass = "recipient"
	// ErrorClassServiceUnavailable: WhatsApp is down, overloaded or throttling. Logged at Warn.
	ErrorClassServiceUnavailable ErrorClass = "service_unavailable"
	// ErrorClassConfiguration: credentials, permissions, templates, account or webhook setup. Logged at Warn.
	ErrorClassConfiguration ErrorClass = "configuration"
)

// The codes are from https://developers.facebook.com/docs/whatsapp/cloud-api/support/error-codes
// A code not listed is not known, and is classified by the HTTP status.
var cloudAPIErrorCodeClasses = func() map[int]ErrorClass {
	m := map[int]ErrorClass{}
	add := func(class ErrorClass, codes ...int) {
		for _, c := range codes {
			m[c] = class
		}
	}
	add(ErrorClassRecipient,
		131026, // undeliverable
		131056, // too many messages to the same recipient
		131021, // sender is the recipient
		130403, // business blocked the user
	)
	add(ErrorClassServiceUnavailable,
		1, 2, 131000, 131016, 133004, 131057, 2494100,
		4, 80007, 130429, 131048, 131049, 131064, // throttling
	)
	add(ErrorClassConfiguration,
		0, 3, 10, 190, 131005, // token or permission
		132001, 132005, 132007, 132015, 132016, // template
		368, 130497, 131031, // account restricted
		131042,                     // payment
		33, 131037, 131045, 133010, // business phone number
	)
	// Our request is wrong. Listed so that they beat the HTTP status.
	add(ErrorClassUnexpected, 100, 131008, 131009, 131051, 132000, 132012, 135000)
	// 200-299 is the permission range.
	for c := 200; c <= 299; c++ {
		m[c] = ErrorClassConfiguration
	}
	return m
}()

func classifyCloudAPIErrorCode(code int) (ErrorClass, bool) {
	class, ok := cloudAPIErrorCodeClasses[code]
	return class, ok
}

// ClassifyError tells the cause of err, as returned from sending or as reported after sending.
func ClassifyError(err error) ErrorClass {
	if errors.Is(err, ErrInvalidWhatsappUser) {
		return ErrorClassRecipient
	}
	if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrNoAvailableWhatsappClient) {
		return ErrorClassConfiguration
	}

	var deliveryErr *MessageDeliveryFailedError
	if errors.As(err, &deliveryErr) {
		if deliveryErr.IsTimeout {
			// The webhook is missing or unreachable.
			return ErrorClassConfiguration
		}
		if len(deliveryErr.Errors) > 0 {
			if class, ok := classifyCloudAPIErrorCode(deliveryErr.Errors[0].Code); ok {
				return class
			}
		}
		return ErrorClassUnexpected
	}

	var apiErr *WhatsappAPIError
	if errors.As(err, &apiErr) {
		if apiErr.CloudAPIResponse != nil && apiErr.CloudAPIResponse.Error != nil {
			if class, ok := classifyCloudAPIErrorCode(apiErr.CloudAPIResponse.Error.Code); ok {
				return class
			}
		}
		switch {
		case apiErr.HTTPStatusCode >= 500:
			return ErrorClassServiceUnavailable
		case apiErr.HTTPStatusCode == 401 || apiErr.HTTPStatusCode == 403:
			return ErrorClassConfiguration
		default:
			return ErrorClassUnexpected
		}
	}

	// http.Client.Do wraps every transport failure in *url.Error.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return ErrorClassServiceUnavailable
	}

	return ErrorClassUnexpected
}
