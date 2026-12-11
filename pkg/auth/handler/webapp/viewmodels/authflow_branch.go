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

type AuthflowOOBOTPWithFallbackViewModel struct {
	AuthflowBranchViewModel
	// FallbackBranch is offered after a delay, for the phone or email the code was sent to.
	FallbackBranch *AuthflowBranch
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
		for i, channel := range o.Channels {
			// Another phone or email is offered once, via its first channel.
			if idx != takenBranchIndex && i > 0 {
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
		for i, channel := range o.Channels {
			// Another phone or email is offered once, via its first channel.
			if idx != takenBranchIndex && i > 0 {
				continue
			}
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

// NewAuthflowBranchViewModelForEnterOOBOTP builds the alternatives for the page
// a code was just sent from, via sent. The other channels of that phone or email
// are not listed; the fallback one among them is set as FallbackBranch.
func NewAuthflowBranchViewModelForEnterOOBOTP(screen *webapp.AuthflowScreenWithFlowResponse, sent model.AuthenticatorOOBChannel) AuthflowOOBOTPWithFallbackViewModel {
	vm := AuthflowOOBOTPWithFallbackViewModel{
		AuthflowBranchViewModel: NewAuthflowBranchViewModel(screen),
	}
	isCurrentTarget, channels := currentTarget(screen)
	fallback := FallbackChannel(sent, channels)

	var branches []AuthflowBranch
	for _, b := range vm.Branches {
		if b.Channel == "" || !isCurrentTarget(b) {
			branches = append(branches, b)
			continue
		}
		if b.Channel == fallback {
			vm.FallbackBranch = &b
		}
	}
	vm.Branches = branches
	return vm
}

// FallbackChannel returns the channel to offer after a code was sent via sent,
// or "" for none. Channels are in configured order, so WhatsApp falls back to SMS.
func FallbackChannel(sent model.AuthenticatorOOBChannel, channels []model.AuthenticatorOOBChannel) model.AuthenticatorOOBChannel {
	i := slices.Index(channels, sent)
	if i < 0 || i+1 >= len(channels) {
		return ""
	}
	return channels[i+1]
}

// currentTarget reports which branches send to the phone or email in use, and its channels.
func currentTarget(screen *webapp.AuthflowScreenWithFlowResponse) (func(AuthflowBranch) bool, []model.AuthenticatorOOBChannel) {
	none := func(AuthflowBranch) bool { return false }
	if screen.BranchStateTokenFlowResponse == nil {
		return none, nil
	}
	sameIndex := func(idx int) func(AuthflowBranch) bool {
		return func(b AuthflowBranch) bool { return b.Index == idx }
	}
	switch data := screen.BranchStateTokenFlowResponse.Action.Data.(type) {
	case declarative.StepAuthenticateData:
		idx := *screen.Screen.TakenBranchIndex
		return sameIndex(idx), data.Options[idx].Channels
	case declarative.CreateAuthenticatorData:
		idx := *screen.Screen.TakenBranchIndex
		return sameIndex(idx), data.Options[idx].Channels
	case declarative.SelectOOBOTPChannelsData:
		// The verify step has a single target.
		return func(AuthflowBranch) bool { return true }, data.Channels
	}
	return none, nil
}
