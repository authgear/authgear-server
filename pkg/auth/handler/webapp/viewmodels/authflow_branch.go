package viewmodels

import (
	"slices"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/authn/otp"
)

type AuthflowBranch struct {
	Authentication        model.AuthenticationFlowAuthentication
	Index                 int
	Channel               model.AuthenticatorOOBChannel
	MaskedClaimValue      string
	OTPForm               otp.Form
	VerificationSkippable bool
	BotProtectionRequired bool
}

func isAuthflowBranchSame(a AuthflowBranch, b AuthflowBranch) bool {
	return a.Index == b.Index && a.Channel == b.Channel
}

type AuthflowBranchViewModel struct {
	// FlowType is mainly for pages to tell if the flow is reauthentication or not.
	FlowType           authflow.FlowType
	ActionType         authflow.FlowActionType
	DeviceTokenEnabled bool
	Branches           []AuthflowBranch
}

type AuthflowBranchFilter func([]AuthflowBranch) []AuthflowBranch

func NewAuthflowBranchViewModel(
	screen *webapp.AuthflowScreenWithFlowResponse,
	filters ...AuthflowBranchFilter) AuthflowBranchViewModel {
	branchFlowResponse := screen.BranchStateTokenFlowResponse

	deviceTokenEnabled := false
	var branches []AuthflowBranch
	if branchFlowResponse != nil {
		switch branchData := branchFlowResponse.Action.Data.(type) {
		case declarative.StepAuthenticateData:
			deviceTokenEnabled = branchData.DeviceTokenEnabled
			branches = newAuthflowBranchViewModelStepAuthenticate(screen, branchData)
		case declarative.CreateAuthenticatorData:
			branches = newAuthflowBranchViewModelStepCreateAuthenticator(screen, branchData)
		case declarative.SelectOOBOTPChannelsData:
			branches = newAuthflowBranchViewModelVerify(screen, branchData)
		}
	}

	for _, filter := range filters {
		branches = filter(branches)
	}

	branches = reorderBranches(branches)

	return AuthflowBranchViewModel{
		FlowType:           screen.StateTokenFlowResponse.Type,
		ActionType:         screen.StateTokenFlowResponse.Action.Type,
		DeviceTokenEnabled: deviceTokenEnabled,
		Branches:           branches,
	}
}

func reorderBranches(branches []AuthflowBranch) []AuthflowBranch {
	// Put passkey branches at the end
	result := []AuthflowBranch{}
	for idx := range branches {
		b := branches[len(branches)-idx-1]
		if b.Authentication == model.AuthenticationFlowAuthenticationPrimaryPasskey {
			// Put to the beginning of the reversed slice
			result = append([]AuthflowBranch{b}, result...)
		} else {
			result = append(result, b)
		}
	}

	slices.Reverse(result)
	return result
}

func newAuthflowBranchViewModelStepAuthenticate(screen *webapp.AuthflowScreenWithFlowResponse, branchData declarative.StepAuthenticateData) []AuthflowBranch {
	takenBranchIndex := *screen.Screen.TakenBranchIndex
	takenBranch := AuthflowBranch{
		Authentication: branchData.Options[takenBranchIndex].Authentication,
		Index:          takenBranchIndex,
		Channel:        screen.Screen.TakenChannel,
	}

	branches := []AuthflowBranch{}

	addIndexBranch := func(idx int, o declarative.AuthenticateOptionForOutput) {
		branch := AuthflowBranch{
			Authentication: o.Authentication,
			Index:          idx,
		}
		if !isAuthflowBranchSame(branch, takenBranch) {
			branches = append(branches, branch)
		}
	}

	addChannelBranch := func(idx int, o declarative.AuthenticateOptionForOutput) {
		for _, channel := range o.Channels {
			// Offer each phone once, via WhatsApp. SMS stays reachable from the
			// WhatsApp code page, and for the current phone it backs that page's fallback.
			if channel == model.AuthenticatorOOBChannelSMS &&
				slices.Contains(o.Channels, model.AuthenticatorOOBChannelWhatsapp) &&
				idx != takenBranchIndex {
				continue
			}
			branch := AuthflowBranch{
				Authentication:   o.Authentication,
				Index:            idx,
				Channel:          channel,
				MaskedClaimValue: o.MaskedDisplayName,
				OTPForm:          o.OTPForm,
				// only add bot protection for channel branch
				BotProtectionRequired: o.BotProtection.IsRequired(),
			}
			if !isAuthflowBranchSame(branch, takenBranch) {
				branches = append(branches, branch)
			}
		}
	}

	for idx, o := range branchData.Options {
		switch o.Authentication {
		case model.AuthenticationFlowAuthenticationPrimaryPassword:
			addIndexBranch(idx, o)
		case model.AuthenticationFlowAuthenticationPrimaryPasskey:
			addIndexBranch(idx, o)
		case model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail:
			addChannelBranch(idx, o)
		case model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS:
			addChannelBranch(idx, o)
		case model.AuthenticationFlowAuthenticationSecondaryPassword:
			addIndexBranch(idx, o)
		case model.AuthenticationFlowAuthenticationSecondaryOOBOTPEmail:
			addChannelBranch(idx, o)
		case model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS:
			addChannelBranch(idx, o)
		case model.AuthenticationFlowAuthenticationSecondaryTOTP:
			addIndexBranch(idx, o)
		case model.AuthenticationFlowAuthenticationRecoveryCode:
			addIndexBranch(idx, o)
		default:
			// Ignore other authentications.
			break
		}
	}

	return branches
}

func newAuthflowBranchViewModelStepCreateAuthenticator(screen *webapp.AuthflowScreenWithFlowResponse, branchData declarative.CreateAuthenticatorData) []AuthflowBranch {
	takenBranchIndex := *screen.Screen.TakenBranchIndex
	takenBranch := AuthflowBranch{
		Authentication: branchData.Options[takenBranchIndex].Authentication,
		Index:          takenBranchIndex,
		Channel:        screen.Screen.TakenChannel,
	}

	branches := []AuthflowBranch{}

	addIndexBranch := func(idx int, o declarative.CreateAuthenticatorOptionForOutput) {
		branch := AuthflowBranch{
			Authentication: o.Authentication,
			Index:          idx,
		}
		if !isAuthflowBranchSame(branch, takenBranch) {
			branches = append(branches, branch)
		}
	}

	addChannelBranch := func(idx int, o declarative.CreateAuthenticatorOptionForOutput) {
		for _, channel := range o.Channels {
			branch := AuthflowBranch{
				Authentication:   o.Authentication,
				Index:            idx,
				Channel:          channel,
				MaskedClaimValue: "",
				OTPForm:          o.OTPForm,
			}
			if !isAuthflowBranchSame(branch, takenBranch) {
				branches = append(branches, branch)
			}
		}
	}

	addSkipBranch := func(idx int, o declarative.CreateAuthenticatorOptionForOutput) {
		branch := AuthflowBranch{
			Authentication:        o.Authentication,
			Index:                 idx,
			MaskedClaimValue:      o.Target.MaskedDisplayName,
			OTPForm:               o.OTPForm,
			VerificationSkippable: true,
		}
		if !isAuthflowBranchSame(branch, takenBranch) {
			branches = append(branches, branch)
		}
	}

	for idx, o := range branchData.Options {
		switch o.Authentication {
		case model.AuthenticationFlowAuthenticationPrimaryPassword:
			addIndexBranch(idx, o)
		case model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail:
			fallthrough
		case model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS:
			fallthrough
		case model.AuthenticationFlowAuthenticationSecondaryOOBOTPEmail:
			fallthrough
		case model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS:
			if o.Target != nil && !o.Target.VerificationRequired {
				addSkipBranch(idx, o)
			} else {
				addChannelBranch(idx, o)
			}
		case model.AuthenticationFlowAuthenticationSecondaryTOTP:
			fallthrough
		case model.AuthenticationFlowAuthenticationSecondaryPassword:
			addIndexBranch(idx, o)
		default:
			// Ignore other authentications.
			break
		}
	}

	return branches
}

func newAuthflowBranchViewModelVerify(screen *webapp.AuthflowScreenWithFlowResponse, branchData declarative.SelectOOBOTPChannelsData) []AuthflowBranch {
	takenBranch := AuthflowBranch{
		Channel: screen.Screen.TakenChannel,
	}

	branches := []AuthflowBranch{}

	for _, channel := range branchData.Channels {
		branch := AuthflowBranch{
			Channel:          channel,
			MaskedClaimValue: branchData.MaskedClaimValue,
		}
		if !isAuthflowBranchSame(branch, takenBranch) {
			branches = append(branches, branch)
		}
	}

	return branches
}

// FindSMSFallbackBranch returns the SMS branch that sends to the same target
// as a code just sent via WhatsApp, so that other targets are not offered.
func FindSMSFallbackBranch(takenBranchIndex *int, sentChannel model.AuthenticatorOOBChannel, branches []AuthflowBranch) *AuthflowBranch {
	if sentChannel != model.AuthenticatorOOBChannelWhatsapp {
		return nil
	}
	// The verify step has a single target and leaves the index unset.
	index := 0
	if takenBranchIndex != nil {
		index = *takenBranchIndex
	}
	for _, b := range branches {
		if b.Channel == model.AuthenticatorOOBChannelSMS && b.Index == index {
			return &b
		}
	}
	return nil
}

// ExcludeTakenTargetBranches drops the other channels of the target a code
// was just sent to. The OTP page offers its own fallback for that target.
func ExcludeTakenTargetBranches(takenBranchIndex *int, branches []AuthflowBranch) []AuthflowBranch {
	// The verify step has a single target and leaves the index unset.
	index := 0
	if takenBranchIndex != nil {
		index = *takenBranchIndex
	}
	var out []AuthflowBranch
	for _, b := range branches {
		if b.Channel != "" && b.Index == index {
			continue
		}
		out = append(out, b)
	}
	return out
}
