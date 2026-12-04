package declarative

import (
	"context"
	"fmt"

	"github.com/iawaknahc/jsonschema/pkg/jsonpointer"

	"github.com/authgear/authgear-server/pkg/api/model"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/identity"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/mail"
	"github.com/authgear/authgear-server/pkg/util/phone"
	"github.com/authgear/authgear-server/pkg/util/slice"
)

func init() {
	authflow.RegisterIntent(&IntentAccountLinking{})
}

type IntentAccountLinking struct {
	JSONPointer          jsonpointer.T             `json:"json_pointer,omitempty"`
	IncomingIdentitySpec *identity.Spec            `json:"incoming_identity_spec,omitempty"`
	Conflicts            []*AccountLinkingConflict `json:"conflicts,omitempty"`
}

var _ authflow.Intent = &IntentAccountLinking{}
var _ authflow.DataOutputer = &IntentAccountLinking{}
var _ authflow.Milestone = &IntentAccountLinking{}
var _ MilestoneFlowAccountLinking = &IntentAccountLinking{}
var _ MilestoneFlowCreateIdentity = &IntentAccountLinking{}

func (*IntentAccountLinking) Milestone()                   {}
func (*IntentAccountLinking) MilestoneFlowAccountLinking() {}
func (*IntentAccountLinking) MilestoneFlowCreateIdentity(flows authflow.Flows) (MilestoneDoCreateIdentity, authflow.Flows, bool) {
	return authflow.FindMilestoneInCurrentFlow[MilestoneDoCreateIdentity](flows)
}

func (*IntentAccountLinking) Kind() string {
	return "IntentAccountLinking"
}

func (i *IntentAccountLinking) OutputData(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows) (authflow.Data, error) {
	return NewAccountLinkingIdentifyData(i.getOptions(deps, flows)), nil
}

func (i *IntentAccountLinking) CanReactTo(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows) (authflow.InputSchema, error) {
	err := i.errorIfSomeConflictIsError()
	if err != nil {
		return nil, err
	}

	switch len(flows.Nearest.Nodes) {
	case 0: // Ask for identity to link
		flowRootObject, err := findNearestFlowObjectInFlow(deps, flows, i)
		if err != nil {
			return nil, err
		}
		return &InputSchemaAccountLinkingIdentification{
			FlowRootObject: flowRootObject,
			JSONPointer:    i.JSONPointer,
			Options:        i.getOptions(deps, flows),
		}, nil
	case 1: // Enter the login flow
		return nil, nil
	case 2: // Add NodeDoCreateIdentity
		return nil, nil
	}

	return nil, authflow.ErrEOF
}

func (i *IntentAccountLinking) ReactTo(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows, input authflow.Input) (authflow.ReactToResult, error) {
	if len(flows.Nearest.Nodes) == 0 {
		var inputTakeAccountLinkingIdentification inputTakeAccountLinkingIdentification
		if authflow.AsInput(input, &inputTakeAccountLinkingIdentification) {
			idx := inputTakeAccountLinkingIdentification.GetAccountLinkingIdentificationIndex()
			redirectURI := inputTakeAccountLinkingIdentification.GetAccountLinkingOAuthRedirectURI()
			responseMode := inputTakeAccountLinkingIdentification.GetAccountLinkingOAuthResponseMode()
			selectedOption := i.getOptions(deps, flows)[idx]
			var botProtection *InputTakeBotProtectionBody
			var inputTakeBotProtection inputTakeBotProtection
			if authflow.AsInput(input, &inputTakeBotProtection) {
				botProtection = inputTakeBotProtection.GetBotProtectionProvider()
			}

			return authflow.NewNodeSimple(&NodeUseAccountLinkingIdentification{
				Option:        selectedOption.AccountLinkingIdentificationOption,
				Conflict:      selectedOption.Conflict,
				BotProtection: botProtection,
				RedirectURI:   redirectURI,
				ResponseMode:  responseMode,
			}), nil
		}
		return nil, authflow.ErrIncompatibleInput
	}

	milestone, _, ok := authflow.FindMilestoneInCurrentFlow[MilestoneUseAccountLinkingIdentification](flows)
	if !ok {
		panic(fmt.Errorf("expected milestone MilestoneUseAccountLinkingIdentification not found"))
	}

	// A login flow has no user until the login completes, so it is rebuilt into a login of the selected user instead.
	if loginFlow, ok := flows.Root.Intent.(*IntentLoginFlow); ok {
		return i.rewriteLoginFlowIntoConflictedUser(flows, loginFlow, milestone)
	}

	flowUserID, err := getUserID(flows)
	selectedConflict := milestone.MilestoneUseAccountLinkingIdentification()
	conflictedIdentity := selectedConflict.Identity
	conflictedUserID := conflictedIdentity.UserID
	if err != nil {
		return nil, err
	}
	if flowUserID != conflictedUserID {
		return i.rewriteFlowIntoUserIDOfConflictedIdentity(ctx, deps, flows, milestone)
	}

	switch len(flows.Nearest.Nodes) {
	case 1:
		var skipLogin bool
		var loginFlow string = selectedConflict.LoginFlow
		switch selectedConflict.Action {
		case config.AccountLinkingActionError:
			panic(fmt.Errorf("unexpected: conflict should be be choosable if action is error"))
			// When we support actions which can skip login, set skipLogin to true
		case config.AccountLinkingActionLoginAndLink:
			if loginFlow == "" {
				// Use the current flow name if it is not specified
				loginFlow = authflow.FindCurrentFlowReference(flows.Root).Name
			}
		default:
			skipLogin = false
		}
		if skipLogin {
			return authflow.NewNodeSimple(&NodeSentinel{}), nil
		}
		if loginFlow == "" {
			panic(fmt.Errorf("login_flow must be specified"))
		}
		flowReference := authflow.FlowReference{
			Type: authflow.FlowTypeLogin,
			Name: loginFlow,
		}
		loginIntent := IntentLoginFlow{
			TargetUserID:  conflictedUserID,
			FlowReference: flowReference,
		}
		return authflow.NewSubFlow(&loginIntent), nil
	case 2:
		info, err := newIdentityInfo(ctx, deps, conflictedIdentity.UserID, i.IncomingIdentitySpec)
		if err != nil {
			return nil, err
		}
		return NewNodeDoCreateIdentityReactToResult(ctx, deps, flows, NodeDoCreateIdentityOptions{
			SkipCreate:   false,
			Identity:     info,
			IdentitySpec: i.IncomingIdentitySpec,
		})
	}

	return nil, authflow.ErrIncompatibleInput
}

func (i *IntentAccountLinking) rewriteFlowIntoUserIDOfConflictedIdentity(
	ctx context.Context,
	deps *authflow.Dependencies,
	flows authflow.Flows,
	milestone MilestoneUseAccountLinkingIdentification) (*authflow.Node, error) {

	conflictedIdentity := milestone.MilestoneUseAccountLinkingIdentification().Identity
	conflictedUserID := conflictedIdentity.UserID
	err := authflow.TraverseFlow(authflow.Traverser{
		NodeSimple: func(nodeSimple authflow.NodeSimple, w *authflow.Flow) error {
			milestone, ok := nodeSimple.(MilestoneSwitchToExistingUser)
			if ok {
				err := milestone.MilestoneSwitchToExistingUser(ctx, deps, flows.Replace(w), conflictedUserID)
				if err != nil {
					return err
				}
			}
			return nil
		},
		Intent: func(intent authflow.Intent, w *authflow.Flow) error {
			milestone, ok := intent.(MilestoneSwitchToExistingUser)
			if ok {
				err := milestone.MilestoneSwitchToExistingUser(ctx, deps, flows.Replace(w), conflictedUserID)
				if err != nil {
					return err
				}
			}
			return nil
		},
	}, flows.Root)
	if err != nil {
		return nil, err
	}
	// Use synthetic input to auto select the conflicted identity in the login flow
	return nil, &authflow.ErrorRewriteFlow{
		Intent:         flows.Root.Intent,
		Nodes:          flows.Root.Nodes,
		SyntheticInput: i.createSyntheticInputOAuthConflict(milestone, i.IncomingIdentitySpec, conflictedIdentity),
	}
}

// rewriteLoginFlowIntoConflictedUser restarts the login flow as a login of the user of the selected identity.
// The incoming identity is added to that user when the login completes.
func (i *IntentAccountLinking) rewriteLoginFlowIntoConflictedUser(
	flows authflow.Flows,
	loginFlow *IntentLoginFlow,
	milestone MilestoneUseAccountLinkingIdentification) (authflow.ReactToResult, error) {
	selectedConflict := milestone.MilestoneUseAccountLinkingIdentification()

	flowReference := loginFlow.FlowReference
	if selectedConflict.LoginFlow != "" {
		flowReference = authflow.FlowReference{
			Type: authflow.FlowTypeLogin,
			Name: selectedConflict.LoginFlow,
		}
	}

	return nil, &authflow.ErrorRewriteFlow{
		Intent: &IntentLoginFlow{
			FlowReference:              flowReference,
			TargetUserID:               selectedConflict.Identity.UserID,
			AccountLinkingIdentitySpec: i.IncomingIdentitySpec,
		},
		// Keep NodePreInitialize so that authentication.pre_initialize is not dispatched again.
		Nodes:          flows.Root.Nodes[:1],
		SyntheticInput: i.createSyntheticInputOAuthConflict(milestone, i.IncomingIdentitySpec, selectedConflict.Identity),
	}
}

func (i *IntentAccountLinking) createSyntheticInputOAuthConflict(
	milestone MilestoneUseAccountLinkingIdentification,
	oauthIden *identity.Spec,
	conflictedInfo *identity.Info) *SyntheticInputAccountLinkingIdentify {
	input := &SyntheticInputAccountLinkingIdentify{}

	switch conflictedInfo.Type {
	case model.IdentityTypeLoginID:
		input.LoginID = conflictedInfo.LoginID.LoginID
		switch conflictedInfo.LoginID.LoginIDType {
		case model.LoginIDKeyTypeEmail:
			input.Identification = model.AuthenticationFlowIdentificationEmail
		case model.LoginIDKeyTypePhone:
			input.Identification = model.AuthenticationFlowIdentificationPhone
		case model.LoginIDKeyTypeUsername:
			input.Identification = model.AuthenticationFlowIdentificationUsername
		}
	case model.IdentityTypeOAuth:
		input.Identification = model.AuthenticationFlowIdentificationOAuth
		input.Alias = conflictedInfo.OAuth.ProviderAlias
		input.RedirectURI = milestone.MilestoneUseAccountLinkingIdentificationRedirectURI()
		input.ResponseMode = milestone.MilestoneUseAccountLinkingIdentificationResponseMode()
	default:
		// This is a panic because the node should not provide option that we don't know how to handle to the user
		panic(fmt.Errorf("unable to create synthetic input from identity type %v", conflictedInfo.Type))
	}
	input.BotProtection = milestone.MilestoneUseAccountLinkingIdentificationBotProtection()
	return input
}

func (i *IntentAccountLinking) getOptions(deps *authflow.Dependencies, flows authflow.Flows) []AccountLinkingIdentificationOptionInternal {
	return slice.FlatMap(i.Conflicts, func(c *AccountLinkingConflict) []AccountLinkingIdentificationOptionInternal {
		var identifcation model.AuthenticationFlowIdentification
		var maskedDisplayName string
		var providerType string
		var providerAlias string
		var providerStatus OAuthProviderStatus
		var botProtection *BotProtectionData

		identity := c.Identity

		if c.Action == config.AccountLinkingActionError {
			// We don't show error as options
			return []AccountLinkingIdentificationOptionInternal{}
		}

		switch identity.Type {
		case model.IdentityTypeLoginID:
			switch identity.LoginID.LoginIDType {
			case model.LoginIDKeyTypeEmail:
				identifcation = model.AuthenticationFlowIdentificationEmail
				maskedDisplayName = mail.MaskAddress(identity.LoginID.LoginID)
			case model.LoginIDKeyTypePhone:
				identifcation = model.AuthenticationFlowIdentificationPhone
				maskedDisplayName = phone.Mask(identity.LoginID.LoginID)
			case model.LoginIDKeyTypeUsername:
				identifcation = model.AuthenticationFlowIdentificationUsername
				maskedDisplayName = identity.LoginID.LoginID
			}
		case model.IdentityTypeOAuth:
			identifcation = model.AuthenticationFlowIdentificationOAuth
			providerType = identity.OAuth.ProviderID.Type
			maskedDisplayName = identity.OAuth.GetDisplayName()
			providerAlias = identity.OAuth.ProviderAlias
			providerConfig, ok := deps.Config.Identity.OAuth.GetProviderConfig(providerAlias)
			if !ok {
				// For some reason the provider does not exist, so it is impossible to link this account.
				// Set provider_status to missing_credentials
				providerStatus = config.OAuthProviderStatusMissingCredentials
			} else {
				providerStatus = config.OAuthSSOProviderConfig(providerConfig).ComputeProviderStatus(deps.SSOOAuthDemoCredentials)
			}

		default:
			// Other types are not supported in account linking, exclude them in options
			return []AccountLinkingIdentificationOptionInternal{}
		}
		botProtection = i.resolveBotProtectionOptionData(deps, flows, c, identifcation)

		return []AccountLinkingIdentificationOptionInternal{{
			AccountLinkingIdentificationOption: AccountLinkingIdentificationOption{
				Identifcation:     identifcation,
				MaskedDisplayName: maskedDisplayName,
				BotProtection:     botProtection,
				ProviderType:      providerType,
				Alias:             providerAlias,
				ProviderStatus:    providerStatus,
				Action:            c.Action,
			},
			Conflict: c,
		}}
	})
}

func (i *IntentAccountLinking) resolveBotProtectionOptionData(
	deps *authflow.Dependencies,
	flows authflow.Flows,
	conflict *AccountLinkingConflict,
	identification model.AuthenticationFlowIdentification,
) *BotProtectionData {
	loginFlow := conflict.LoginFlow
	if loginFlow == "" {
		flowReference := authflow.FindCurrentFlowReference(flows.Root)
		if flowReference == nil {
			return nil
		}
		loginFlow = flowReference.Name
	}

	rootObject, err := flowRootObjectForLoginFlow(deps.Config, authflow.FlowReference{
		Type: authflow.FlowTypeLogin,
		Name: loginFlow,
	})
	if err != nil {
		return nil
	}

	loginFlowRoot, ok := rootObject.(*config.AuthenticationFlowLoginFlow)
	if !ok {
		return nil
	}

	for _, step := range loginFlowRoot.Steps {
		if step.Type != config.AuthenticationFlowLoginFlowStepTypeIdentify {
			continue
		}
		for _, oneOf := range step.OneOf {
			if oneOf.Identification != identification {
				continue
			}
			return GetBotProtectionData(flows, oneOf.BotProtection, deps.Config.BotProtection)
		}
		return nil
	}

	return nil
}

func (i *IntentAccountLinking) errorIfSomeConflictIsError() error {
	var errorConflicts []*AccountLinkingConflict = []*AccountLinkingConflict{}
	for _, conflict := range i.Conflicts {
		if conflict.Action == config.AccountLinkingActionError {
			errorConflicts = append(errorConflicts, conflict)
		}
	}

	// If there is at least one conflict with action=error,
	// return error
	if len(errorConflicts) > 0 {
		spec := i.IncomingIdentitySpec
		conflictSpecs := slice.Map(errorConflicts, func(c *AccountLinkingConflict) *identity.Spec {
			s := c.Identity.ToSpec()
			return &s
		})
		return identity.NewErrDuplicatedIdentityMany(spec, conflictSpecs)
	}

	return nil
}
