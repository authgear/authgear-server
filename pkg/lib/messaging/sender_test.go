package messaging

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRecoverSendPanic(t *testing.T) {
	Convey("recoverSendPanic", t, func() {
		Convey("stops a panic from reaching the caller", func() {
			done := make(chan struct{})
			go func() {
				defer close(done)
				func() {
					defer recoverSendPanic(context.Background(), "test")
					panic("boom")
				}()
			}()
			<-done
		})
	})
}
