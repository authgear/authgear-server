package declarative

import (
	"github.com/authgear/authgear-server/pkg/lib/config"
)

const (
	nameSignupProfileForm                  = "signup_profile"
	nameFormatStepSignupIdentifyAdditional = "%s_%s"
)

// SignupLoginIDsMode says whether sign-up asks for one of the login IDs or all of them.
type SignupLoginIDsMode string

const (
	SignupLoginIDsOneOf SignupLoginIDsMode = "one_of"
	SignupLoginIDsAllOf SignupLoginIDsMode = "all_of"
)

type GenerateOptions struct {
	// SignupLoginIDs is one_of when empty.
	SignupLoginIDs SignupLoginIDsMode
	// SignupFormFields adds a fill_form step to sign-up when non-empty.
	SignupFormFields []*config.AuthenticationFlowFormField
}

// GenerateStandardFlows returns the default flow of every type, marked as standard.
func GenerateStandardFlows(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowConfig {
	signup := GenerateSignupFlowConfigWithOptions(cfg, opts)
	signup.Standard = true
	promote := GeneratePromoteFlowConfigWithOptions(cfg, opts)
	promote.Standard = true
	login := GenerateLoginFlowConfig(cfg)
	login.Standard = true
	signupLogin := GenerateSignupLoginFlowConfig(cfg)
	signupLogin.Standard = true
	reauth := GenerateReauthFlowConfig(cfg)
	reauth.Standard = true

	flows := &config.AuthenticationFlowConfig{
		SignupFlows:      []*config.AuthenticationFlowSignupFlow{signup},
		PromoteFlows:     []*config.AuthenticationFlowSignupFlow{promote},
		LoginFlows:       []*config.AuthenticationFlowLoginFlow{login},
		SignupLoginFlows: []*config.AuthenticationFlowSignupLoginFlow{signupLogin},
		ReauthFlows:      []*config.AuthenticationFlowReauthFlow{reauth},
	}
	if accountRecovery := GenerateAccountRecoveryFlowConfigIfRecoverable(cfg); accountRecovery != nil {
		accountRecovery.Standard = true
		flows.AccountRecoveryFlows = []*config.AuthenticationFlowAccountRecoveryFlow{accountRecovery}
	}
	return flows
}
