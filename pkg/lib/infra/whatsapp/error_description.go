package whatsapp

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	hintCredential    = "Please check the configured WhatsApp credential."
	hintConfiguration = "Please check the WhatsApp configuration of the project."
	hintWebhook       = "Please check the webhook configuration of the WhatsApp Cloud API."
)

// DescribeError describes a WhatsApp failure for the project owner, in the audit log.
// It never includes the raw response, the request, or anything the user typed.
// The full error is for the server log.
func DescribeError(err error) string {
	var apiErr *WhatsappAPIError
	hasAPIErr := errors.As(err, &apiErr)

	switch {
	case errors.Is(err, ErrInvalidWhatsappUser):
		return "The recipient is not a valid WhatsApp user."
	case errors.Is(err, ErrNoAvailableWhatsappClient):
		return "No WhatsApp client is available. " + hintConfiguration
	case errors.Is(err, ErrUnauthorized) || (hasAPIErr && (apiErr.HTTPStatusCode == 401 || apiErr.HTTPStatusCode == 403)):
		msg := "WhatsApp rejected the request as unauthorized"
		if hasAPIErr {
			msg += fmt.Sprintf(" (HTTP %d)", apiErr.HTTPStatusCode)
		}
		return msg + ". " + hintCredential
	}

	var deliveryErr *MessageDeliveryFailedError
	if errors.As(err, &deliveryErr) {
		if deliveryErr.IsTimeout {
			return fmt.Sprintf("WhatsApp did not report the delivery status of message %s in time. %s", deliveryErr.MessageID, hintWebhook)
		}
		msg := fmt.Sprintf("WhatsApp failed to deliver message %s", deliveryErr.MessageID)
		if len(deliveryErr.Errors) > 0 {
			first := deliveryErr.Errors[0]
			msg += fmt.Sprintf(" (code %d: %s)", first.Code, strings.TrimSpace(first.Title))
		}
		return msg + "." + hintForClass(ClassifyError(err), len(deliveryErr.Errors) > 0 && isCredentialCode(deliveryErr.Errors[0].Code))
	}

	if hasAPIErr {
		var msg string
		if apiErr.CloudAPIResponse != nil && apiErr.CloudAPIResponse.Error != nil {
			e := apiErr.CloudAPIResponse.Error
			msg = fmt.Sprintf("WhatsApp API returned an error (HTTP %d, code %d)", apiErr.HTTPStatusCode, e.Code)
			if m := strings.TrimSpace(e.Message); m != "" {
				msg += ": " + strings.TrimRight(m, ".")
			}
			msg += "."
			return msg + hintForClass(ClassifyError(err), isCredentialCode(e.Code))
		}
		return fmt.Sprintf("WhatsApp API returned an error (HTTP %d).", apiErr.HTTPStatusCode) + hintForClass(ClassifyError(err), false)
	}

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// url.Error contains the URL, which is not worth showing.
		return "Could not reach the WhatsApp API."
	}

	return "An unexpected error occurred while sending the WhatsApp message."
}

func isCredentialCode(code int) bool {
	return code == 0 || code == 3 || code == 10 || code == 190 || code == 131005 || (code >= 200 && code <= 299)
}

func hintForClass(class ErrorClass, credential bool) string {
	switch {
	case credential:
		return " " + hintCredential
	case class == ErrorClassConfiguration:
		return " " + hintConfiguration
	default:
		return ""
	}
}
