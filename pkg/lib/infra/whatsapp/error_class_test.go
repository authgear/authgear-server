package whatsapp_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/infra/whatsapp"
)

func TestClassifyError(t *testing.T) {
	Convey("ClassifyError", t, func() {
		cloudErr := func(status int, code int) error {
			return &whatsapp.WhatsappAPIError{
				HTTPStatusCode: status,
				CloudAPIResponse: &whatsapp.WhatsappCloudAPIErrorResponse{
					Error: &whatsapp.WhatsappCloudAPIErrorResponseError{Code: code},
				},
			}
		}
		delivery := func(code int) error {
			return &whatsapp.MessageDeliveryFailedError{
				MessageID: "id",
				Errors:    []whatsapp.WhatsappStatusError{{Code: code}},
			}
		}

		cases := []struct {
			name string
			err  error
			want whatsapp.ErrorClass
		}{
			{"invalid user", errors.Join(whatsapp.ErrInvalidWhatsappUser, &whatsapp.WhatsappAPIError{HTTPStatusCode: 400}), whatsapp.ErrorClassRecipient},
			{"unauthorized", errors.Join(whatsapp.ErrUnauthorized, &whatsapp.WhatsappAPIError{HTTPStatusCode: 401}), whatsapp.ErrorClassConfiguration},
			{"no client", whatsapp.ErrNoAvailableWhatsappClient, whatsapp.ErrorClassConfiguration},
			{"500", &whatsapp.WhatsappAPIError{HTTPStatusCode: 500}, whatsapp.ErrorClassServiceUnavailable},
			{"503", &whatsapp.WhatsappAPIError{HTTPStatusCode: 503}, whatsapp.ErrorClassServiceUnavailable},
			{"code 190", cloudErr(400, 190), whatsapp.ErrorClassConfiguration},
			{"code 250 (range)", cloudErr(400, 250), whatsapp.ErrorClassConfiguration},
			{"code 132001", cloudErr(400, 132001), whatsapp.ErrorClassConfiguration},
			{"code 130429", cloudErr(400, 130429), whatsapp.ErrorClassServiceUnavailable},
			{"code 131000", cloudErr(400, 131000), whatsapp.ErrorClassServiceUnavailable},
			{"code 100", cloudErr(400, 100), whatsapp.ErrorClassUnexpected},
			{"code 132000", cloudErr(400, 132000), whatsapp.ErrorClassUnexpected},
			{"unknown code", cloudErr(400, 999999), whatsapp.ErrorClassUnexpected},
			{"known code beats 500", cloudErr(500, 100), whatsapp.ErrorClassUnexpected},
			{"403", &whatsapp.WhatsappAPIError{HTTPStatusCode: 403}, whatsapp.ErrorClassConfiguration},
			{"unexpected 2xx body", errors.Join(whatsapp.ErrUnexpectedLoginResponse, &whatsapp.WhatsappAPIError{HTTPStatusCode: 200}), whatsapp.ErrorClassUnexpected},
			{"cloud response without error", &whatsapp.WhatsappAPIError{HTTPStatusCode: 400, CloudAPIResponse: &whatsapp.WhatsappCloudAPIErrorResponse{}}, whatsapp.ErrorClassUnexpected},
			{"transport error", &url.Error{Op: "Post", URL: "https://graph.facebook.com", Err: context.DeadlineExceeded}, whatsapp.ErrorClassServiceUnavailable},
			{"delivery timeout", &whatsapp.MessageDeliveryFailedError{IsTimeout: true}, whatsapp.ErrorClassConfiguration},
			{"delivery 131026", delivery(131026), whatsapp.ErrorClassRecipient},
			{"delivery 131056", delivery(131056), whatsapp.ErrorClassRecipient},
			{"delivery 131021", delivery(131021), whatsapp.ErrorClassRecipient},
			{"delivery 130403", delivery(130403), whatsapp.ErrorClassRecipient},
			{"delivery 131016", delivery(131016), whatsapp.ErrorClassServiceUnavailable},
			{"delivery unknown code", delivery(999999), whatsapp.ErrorClassUnexpected},
			{"delivery without errors", &whatsapp.MessageDeliveryFailedError{MessageID: "id"}, whatsapp.ErrorClassUnexpected},
			{"other", errors.New("boom"), whatsapp.ErrorClassUnexpected},
		}
		for _, c := range cases {
			Convey(c.name, func() {
				So(whatsapp.ClassifyError(c.err), ShouldEqual, c.want)
			})
		}
	})
}

func TestMessageDeliveryFailedErrorError(t *testing.T) {
	Convey("MessageDeliveryFailedError.Error", t, func() {
		Convey("timeout", func() {
			err := &whatsapp.MessageDeliveryFailedError{MessageID: "wamid.X", IsTimeout: true}
			So(err.Error(), ShouldEqual, "whatsapp: no delivery status received for message wamid.X before the callback timeout; check the webhook configuration")
		})
		Convey("reported by the webhook", func() {
			err := &whatsapp.MessageDeliveryFailedError{
				MessageID: "wamid.X",
				Errors:    []whatsapp.WhatsappStatusError{{Code: 131000, Title: "Something went wrong", Message: "Something went wrong"}},
			}
			So(err.Error(), ShouldEqual, `whatsapp: delivery of message wamid.X failed: [{"code":131000,"title":"Something went wrong","message":"Something went wrong"}]`)
		})
	})
}
