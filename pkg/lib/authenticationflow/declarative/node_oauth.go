package declarative

import (
	"context"

	"github.com/iawaknahc/jsonschema/pkg/jsonpointer"

	"github.com/authgear/authgear-server/pkg/api"
	"github.com/authgear/authgear-server/pkg/api/apierrors"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity"
)

func init() {
	authflow.RegisterNode(&NodeOAuth{})
}

type NodeOAuth struct {
	JSONPointer  jsonpointer.T `json:"json_pointer,omitempty"`
	NewUserID    string        `json:"new_user_id,omitempty"`
	Alias        string        `json:"alias,omitempty"`
	RedirectURI  string        `json:"redirect_uri,omitempty"`
	ResponseMode string        `json:"response_mode,omitempty"`
}

var _ authflow.NodeSimple = &NodeOAuth{}
var _ authflow.InputReactor = &NodeOAuth{}
var _ authflow.DataOutputer = &NodeOAuth{}

func (*NodeOAuth) Kind() string {
	return "NodeOAuth"
}

func (n *NodeOAuth) CanReactTo(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows) (authflow.InputSchema, error) {
	flowRootObject, err := findNearestFlowObjectInFlow(deps, flows, n)
	if err != nil {
		return nil, err
	}
	return &InputSchemaTakeOAuthAuthorizationResponse{
		FlowRootObject: flowRootObject,
		JSONPointer:    n.JSONPointer,
	}, nil
}

func (n *NodeOAuth) ReactTo(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows, input authflow.Input) (authflow.ReactToResult, error) {
	var syntheticInputOAuth syntheticInputOAuth
	var inputOAuth inputTakeOAuthAuthorizationResponse
	// The order of the cases is important.
	// We must handle the synthetic input first.
	// It is because if it is synthetic input,
	// then the code has been consumed.
	// Using the code again will definitely fail.
	switch {
	case authflow.AsInput(input, &syntheticInputOAuth):
		spec := syntheticInputOAuth.GetIdentitySpec()
		return n.reactTo(ctx, deps, flows, spec)
	case authflow.AsInput(input, &inputOAuth):
		spec, err := handleOAuthAuthorizationResponse(ctx, deps, HandleOAuthAuthorizationResponseOptions{
			Alias:       n.Alias,
			RedirectURI: n.RedirectURI,
		}, inputOAuth)
		if err != nil {
			return nil, err
		}

		return n.reactTo(ctx, deps, flows, spec)
	}

	return nil, authflow.ErrIncompatibleInput
}

func (n *NodeOAuth) OutputData(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows) (authflow.Data, error) {
	data, err := getOAuthData(ctx, deps, GetOAuthDataOptions{
		RedirectURI:  n.RedirectURI,
		Alias:        n.Alias,
		ResponseMode: n.ResponseMode,
	})
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (n *NodeOAuth) reactTo(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows, spec *identity.Spec) (authflow.ReactToResult, error) {
	// signup
	if n.NewUserID != "" {
		return authflow.NewSubFlow(&IntentCheckConflictAndCreateIdenity{
			JSONPointer: n.JSONPointer,
			UserID:      n.NewUserID,
			Request:     NewCreateOAuthIdentityRequest(spec),
		}), nil
	}
	// Else login

	exactMatch, err := findExactOneIdentityInfo(ctx, deps, spec)
	// Only a login flow at the root that is not linking yet links: never a login nested in signup account linking,
	// and never again in a login that cannot log in with the selected identity, which would otherwise loop.
	loginFlow, isLoginFlow := flows.Root.Intent.(*IntentLoginFlow)
	if apierrors.IsKind(err, api.UserNotFound) && isLoginFlow && loginFlow.AccountLinkingIdentitySpec == nil {
		conflicts, linkErr := linkByIncomingOAuthSpec(ctx, deps, flows, "", NewCreateOAuthIdentityRequest(spec).OAuth, n.JSONPointer, n)
		if linkErr != nil {
			return nil, linkErr
		}
		if isLoginAndLinkConflicts(conflicts) {
			return authflow.NewSubFlow(&IntentAccountLinking{
				JSONPointer:          n.JSONPointer,
				Conflicts:            conflicts,
				IncomingIdentitySpec: spec,
			}), nil
		}
	}
	if err != nil {
		return nil, err
	}

	return NewNodeDoUseIdentityWithUpdate(ctx, deps, flows, exactMatch, spec)
}
