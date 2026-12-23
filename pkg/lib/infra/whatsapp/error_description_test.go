package whatsapp_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/infra/whatsapp"
)

func TestDescribeError(t *testing.T) {
	Convey("DescribeError", t, func() {
		cloudErr := func(status int, code int, message string) error {
			return &whatsapp.WhatsappAPIError{
				HTTPStatusCode: status,
				DumpedResponse: []byte("SECRET-DUMP"),
				CloudAPIResponse: &whatsapp.WhatsappCloudAPIErrorResponse{
					Error: &whatsapp.WhatsappCloudAPIErrorResponseError{Code: code, Message: message},
				},
			}
		}

		cases := []struct {
			name string
			err  error
			want string
		}{
			{"invalid user", errors.Join(whatsapp.ErrInvalidWhatsappUser, &whatsapp.WhatsappAPIError{HTTPStatusCode: 400}),
				"The recipient is not a valid WhatsApp user."},
			{"no client", whatsapp.ErrNoAvailableWhatsappClient,
				"No WhatsApp client is available. Please check the WhatsApp configuration of the project."},
			{"401", errors.Join(whatsapp.ErrUnauthorized, &whatsapp.WhatsappAPIError{HTTPStatusCode: 401, DumpedResponse: []byte("SECRET-DUMP")}),
				"WhatsApp rejected the request as unauthorized (HTTP 401). Please check the configured WhatsApp credential."},
			{"401 without ErrUnauthorized", &whatsapp.WhatsappAPIError{HTTPStatusCode: 401},
				"WhatsApp rejected the request as unauthorized (HTTP 401). Please check the configured WhatsApp credential."},
			{"500", &whatsapp.WhatsappAPIError{HTTPStatusCode: 500, DumpedResponse: []byte("SECRET-DUMP")},
				"WhatsApp API returned an error (HTTP 500)."},
			{"cloud api token code", cloudErr(400, 190, "Invalid OAuth access token."),
				"WhatsApp API returned an error (HTTP 400, code 190): Invalid OAuth access token. Please check the configured WhatsApp credential."},
			{"cloud api template code", cloudErr(400, 132001, "Template does not exist"),
				"WhatsApp API returned an error (HTTP 400, code 132001): Template does not exist. Please check the WhatsApp configuration of the project."},
			{"cloud api unexpected code", cloudErr(400, 100, "Invalid parameter"),
				"WhatsApp API returned an error (HTTP 400, code 100): Invalid parameter."},
			{"transport error", &url.Error{Op: "Post", URL: "https://graph.facebook.com/v1/12345/messages", Err: context.DeadlineExceeded},
				"Could not reach the WhatsApp API."},
			{"delivery timeout", &whatsapp.MessageDeliveryFailedError{MessageID: "wamid.X", IsTimeout: true},
				"WhatsApp did not report the delivery status of message wamid.X in time. Please check the webhook configuration of the WhatsApp Cloud API."},
			{"delivery failed provider", &whatsapp.MessageDeliveryFailedError{MessageID: "wamid.X", Errors: []whatsapp.WhatsappStatusError{{Code: 131000, Title: "Something went wrong"}}},
				"WhatsApp failed to deliver message wamid.X (code 131000: Something went wrong)."},
			{"delivery failed template", &whatsapp.MessageDeliveryFailedError{MessageID: "wamid.X", Errors: []whatsapp.WhatsappStatusError{{Code: 132001, Title: "Template does not exist"}}},
				"WhatsApp failed to deliver message wamid.X (code 132001: Template does not exist). Please check the WhatsApp configuration of the project."},
			{"other", errors.New("boom: +85212345678"),
				"An unexpected error occurred while sending the WhatsApp message."},
		}
		for _, c := range cases {
			Convey(c.name, func() {
				got := whatsapp.DescribeError(c.err)
				So(got, ShouldEqual, c.want)
				So(got, ShouldNotContainSubstring, "SECRET-DUMP")
			})
		}
	})
}
