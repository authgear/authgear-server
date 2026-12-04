package declarative

import (
	"errors"
	"testing"

	"github.com/authgear/authgear-server/pkg/api/model"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity"
	"github.com/authgear/authgear-server/pkg/lib/config"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIntentAccountLinkingRewriteLoginFlowIntoConflictedUser(t *testing.T) {
	Convey("rewriteLoginFlowIntoConflictedUser", t, func() {
		preInitialize := authflow.NewNodeSimple(&NodePreInitialize{IsPreInitializeInvoked: true})
		steps := authflow.NewSubFlow(&IntentLoginFlowSteps{})
		loginFlow := &IntentLoginFlow{
			FlowReference: authflow.FlowReference{Type: authflow.FlowTypeLogin, Name: "default"},
		}
		flows := authflow.NewFlows(&authflow.Flow{
			Intent: loginFlow,
			Nodes:  []authflow.Node{*preInitialize, *steps},
		})

		incoming := &identity.Spec{Type: model.IdentityTypeOAuth}
		conflict := &AccountLinkingConflict{
			Identity: &identity.Info{
				UserID: "existing-user",
				Type:   model.IdentityTypeLoginID,
				LoginID: &identity.LoginID{
					LoginIDType: model.LoginIDKeyTypeEmail,
					LoginID:     "user@example.com",
				},
			},
			Action: config.AccountLinkingActionLoginAndLink,
		}
		intent := &IntentAccountLinking{IncomingIdentitySpec: incoming}

		rewrite := func() *authflow.ErrorRewriteFlow {
			_, err := intent.rewriteLoginFlowIntoConflictedUser(flows, loginFlow, &NodeUseAccountLinkingIdentification{Conflict: conflict})
			var errRewriteFlow *authflow.ErrorRewriteFlow
			So(errors.As(err, &errRewriteFlow), ShouldBeTrue)
			return errRewriteFlow
		}

		Convey("keeps only NodePreInitialize, so authentication.pre_initialize is not dispatched again", func() {
			r := rewrite()
			So(r.Nodes, ShouldHaveLength, 1)
			So(r.Nodes[0].Simple, ShouldEqual, preInitialize.Simple)
		})

		Convey("logs in as the user of the selected identity, and carries the incoming identity", func() {
			newRoot := rewrite().Intent.(*IntentLoginFlow)
			So(newRoot.TargetUserID, ShouldEqual, "existing-user")
			So(newRoot.AccountLinkingIdentitySpec, ShouldEqual, incoming)
		})

		Convey("selects the identity with a synthetic input", func() {
			input := rewrite().SyntheticInput.(*SyntheticInputAccountLinkingIdentify)
			So(input.Identification, ShouldEqual, model.AuthenticationFlowIdentificationEmail)
			So(input.LoginID, ShouldEqual, "user@example.com")
		})

		Convey("uses the current login flow when login_flow is not set", func() {
			newRoot := rewrite().Intent.(*IntentLoginFlow)
			So(newRoot.FlowReference, ShouldResemble, loginFlow.FlowReference)
		})

		Convey("uses the login flow named by login_flow", func() {
			conflict.LoginFlow = "other"
			newRoot := rewrite().Intent.(*IntentLoginFlow)
			So(newRoot.FlowReference, ShouldResemble, authflow.FlowReference{Type: authflow.FlowTypeLogin, Name: "other"})
		})
	})
}
