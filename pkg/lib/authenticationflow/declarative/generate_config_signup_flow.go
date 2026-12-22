package declarative

import (
	"fmt"
	"slices"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
)

func GenerateSignupFlowConfig(cfg *config.AppConfig) *config.AuthenticationFlowSignupFlow {
	return GenerateSignupFlowConfigWithOptions(cfg, GenerateOptions{})
}

func GenerateSignupFlowConfigWithOptions(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowSignupFlow {
	flow := &config.AuthenticationFlowSignupFlow{
		Name: nameGeneratedFlow,
		Steps: []*config.AuthenticationFlowSignupFlowStep{
			generateSignupFlowStepIdentify(cfg, opts),
		},
	}

	if len(opts.SignupFormFields) > 0 {
		flow.Steps = append(flow.Steps, &config.AuthenticationFlowSignupFlowStep{
			Type: config.AuthenticationFlowSignupFlowStepTypeFillForm,
			Form: &config.AuthenticationFlowForm{
				Name:   nameSignupProfileForm,
				Fields: opts.SignupFormFields,
			},
		})
	}

	if step, ok := generateSignupFlowStepPromptCreatePasskey(cfg); ok {
		flow.Steps = append(flow.Steps, step)
	}

	return flow
}

func generateSignupFlowStepIdentify(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowSignupFlowStep {
	step := &config.AuthenticationFlowSignupFlowStep{
		Name: nameStepIdentify(config.AuthenticationFlowTypeSignup),
		Type: config.AuthenticationFlowSignupFlowStepTypeIdentify,
	}

	for _, identityType := range cfg.Authentication.Identities {
		switch identityType {
		case model.IdentityTypeLoginID:
			oneOf := generateSignupFlowStepIdentifyLoginID(cfg, step.Name, opts)
			step.OneOf = append(step.OneOf, oneOf...)
		case model.IdentityTypeOAuth:
			oneOf := generateSignupFlowStepIdentifyOAuth(cfg, opts)
			step.OneOf = append(step.OneOf, oneOf...)
		case model.IdentityTypePasskey:
			// Cannot create paskey in this step.
			break
		case model.IdentityTypeLDAP:
			oneOf := generateSignupFlowStepIdentifyLDAP(cfg)
			step.OneOf = append(step.OneOf, oneOf...)
		}
	}

	return step
}

func generateSignupFlowStepIdentifyLoginID(cfg *config.AppConfig, stepName string, opts GenerateOptions) []*config.AuthenticationFlowSignupFlowOneOf {
	var output []*config.AuthenticationFlowSignupFlowOneOf

	identifications := signupLoginIDIdentifications(cfg)
	if opts.SignupLoginIDs == SignupLoginIDsAllOf && len(identifications) > 0 {
		// The first login ID is the entry point; the rest are collected after it.
		var additionalSteps []*config.AuthenticationFlowSignupFlowStep
		for _, identification := range identifications[1:] {
			additionalSteps = append(additionalSteps, generateSignupFlowStepsAdditionalLoginID(cfg, identification)...)
		}
		output = append(output, generateSignupFlowStepIdentifyLoginIDIdentification(cfg, stepName, identifications[0], additionalSteps))
	} else {
		for _, identification := range identifications {
			output = append(output, generateSignupFlowStepIdentifyLoginIDIdentification(cfg, stepName, identification, nil))
		}
	}
	if bp, ok := getBotProtectionRequirementsSignupOrLogin(cfg); ok {
		for _, oneOf := range output {
			if oneOf.BotProtection == nil {
				oneOf.BotProtection = bp
			} else {
				oneOf.BotProtection = config.GetStrictestAuthFlowBotProtection(bp, oneOf.BotProtection)
			}
		}
	}

	return output
}

// signupLoginIDIdentifications lists one identification per login ID type, in identity.login_id.keys order.
func signupLoginIDIdentifications(cfg *config.AppConfig) []model.AuthenticationFlowIdentification {
	var output []model.AuthenticationFlowIdentification
	seen := map[model.LoginIDKeyType]bool{}
	for _, keyConfig := range cfg.Identity.LoginID.Keys {
		if seen[keyConfig.Type] {
			continue
		}
		switch keyConfig.Type {
		case model.LoginIDKeyTypeEmail:
			output = append(output, model.AuthenticationFlowIdentificationEmail)
		case model.LoginIDKeyTypePhone:
			output = append(output, model.AuthenticationFlowIdentificationPhone)
		case model.LoginIDKeyTypeUsername:
			output = append(output, model.AuthenticationFlowIdentificationUsername)
		default:
			continue
		}
		seen[keyConfig.Type] = true
	}
	return output
}

func generateSignupFlowStepIdentifyLoginIDIdentification(
	cfg *config.AppConfig,
	stepName string,
	identification model.AuthenticationFlowIdentification,
	additionalSteps []*config.AuthenticationFlowSignupFlowStep,
) *config.AuthenticationFlowSignupFlowOneOf {
	switch identification {
	case model.AuthenticationFlowIdentificationEmail:
		return generateSignupFlowStepIdentifyLoginIDIdentificationEmail(cfg, stepName, additionalSteps)
	case model.AuthenticationFlowIdentificationPhone:
		return generateSignupFlowStepIdentifyLoginIDIdentificationPhone(cfg, stepName, additionalSteps)
	case model.AuthenticationFlowIdentificationUsername:
		return generateSignupFlowStepIdentifyLoginIDIdentificationUsername(cfg, additionalSteps)
	default:
		panic(fmt.Errorf("unexpected login ID identification: %v", identification))
	}
}

// generateSignupFlowStepsAdditionalLoginID collects another login ID in all_of mode,
// with its verification and its OOB-OTP authenticator when those apply.
func generateSignupFlowStepsAdditionalLoginID(cfg *config.AppConfig, identification model.AuthenticationFlowIdentification) []*config.AuthenticationFlowSignupFlowStep {
	stepName := fmt.Sprintf(nameFormatStepSignupIdentifyAdditional, nameStepIdentify(config.AuthenticationFlowTypeSignup), identification)
	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: identification,
	}
	steps := []*config.AuthenticationFlowSignupFlowStep{
		{
			Name:  stepName,
			Type:  config.AuthenticationFlowSignupFlowStepTypeIdentify,
			OneOf: []*config.AuthenticationFlowSignupFlowOneOf{oneOf},
		},
	}

	var claim *config.VerificationClaimConfig
	var oobAuthenticatorType model.AuthenticatorType
	var oobAuthentication model.AuthenticationFlowAuthentication
	var oobBotProtection func(*config.AppConfig) (*config.AuthenticationFlowBotProtection, bool)
	switch identification {
	case model.AuthenticationFlowIdentificationEmail:
		claim = cfg.Verification.Claims.Email
		oobAuthenticatorType = model.AuthenticatorTypeOOBEmail
		oobAuthentication = model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail
		oobBotProtection = getBotProtectionRequirementsOOBOTPEmail
	case model.AuthenticationFlowIdentificationPhone:
		claim = cfg.Verification.Claims.PhoneNumber
		oobAuthenticatorType = model.AuthenticatorTypeOOBSMS
		oobAuthentication = model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS
		oobBotProtection = getBotProtectionRequirementsOOBOTPSMS
	}

	if claim != nil && *claim.Enabled && *claim.Required {
		steps = append(steps, &config.AuthenticationFlowSignupFlowStep{
			Type:       config.AuthenticationFlowSignupFlowStepTypeVerify,
			TargetStep: stepName,
		})
		if bp, ok := oobBotProtection(cfg); ok {
			oneOf.BotProtection = bp
		}
	}
	if bp, ok := getBotProtectionRequirementsSignupOrLogin(cfg); ok {
		if oneOf.BotProtection == nil {
			oneOf.BotProtection = bp
		} else {
			oneOf.BotProtection = config.GetStrictestAuthFlowBotProtection(bp, oneOf.BotProtection)
		}
	}

	if oobAuthenticatorType != "" && slices.Contains(*cfg.Authentication.PrimaryAuthenticators, oobAuthenticatorType) {
		oobOneOf := &config.AuthenticationFlowSignupFlowOneOf{
			Authentication: oobAuthentication,
			TargetStep:     stepName,
		}
		if bp, ok := oobBotProtection(cfg); ok {
			oobOneOf.BotProtection = bp
		}
		steps = append(steps, &config.AuthenticationFlowSignupFlowStep{
			Name:  fmt.Sprintf(nameFormatStepAuthenticatePrimary, identification),
			Type:  config.AuthenticationFlowSignupFlowStepTypeCreateAuthenticator,
			OneOf: []*config.AuthenticationFlowSignupFlowOneOf{oobOneOf},
		})
	}

	return steps
}

func generateSignupFlowStepIdentifyLoginIDIdentificationEmail(cfg *config.AppConfig, stepName string, additionalSteps []*config.AuthenticationFlowSignupFlowStep) *config.AuthenticationFlowSignupFlowOneOf {
	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: model.AuthenticationFlowIdentificationEmail,
	}

	// Add verify step if necessary
	if *cfg.Verification.Claims.Email.Enabled && *cfg.Verification.Claims.Email.Required {
		oneOf.Steps = append(oneOf.Steps, &config.AuthenticationFlowSignupFlowStep{
			Type:       config.AuthenticationFlowSignupFlowStepTypeVerify,
			TargetStep: stepName,
		})
		// Add bot protection to identify step if
		//   1. verification is required
		//   2. bot protection is required
		if bp, ok := getBotProtectionRequirementsOOBOTPEmail(cfg); ok {
			oneOf.BotProtection = bp
		}
	}

	oneOf.Steps = append(oneOf.Steps, additionalSteps...)

	// Add authenticate step primary if necessary
	if stepAuthenticatePrimary, ok := generateSignupFlowStepCreateAuthenticatorPrimary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticatePrimary)
	}

	// Add authenticate step secondary if necessary
	if stepAuthenticateSecondary, ok := generateSignupFlowStepCreateAuthenticatorSecondary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticateSecondary)
	}
	return oneOf
}

func generateSignupFlowStepIdentifyLoginIDIdentificationPhone(cfg *config.AppConfig, stepName string, additionalSteps []*config.AuthenticationFlowSignupFlowStep) *config.AuthenticationFlowSignupFlowOneOf {
	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: model.AuthenticationFlowIdentificationPhone,
	}

	// Add verify step if necessary
	if *cfg.Verification.Claims.PhoneNumber.Enabled && *cfg.Verification.Claims.PhoneNumber.Required {
		oneOf.Steps = append(oneOf.Steps, &config.AuthenticationFlowSignupFlowStep{
			Type:       config.AuthenticationFlowSignupFlowStepTypeVerify,
			TargetStep: stepName,
		})
		// Add bot protection to identify step if
		//   1. verification is required
		//   2. bot protection is required
		if bp, ok := getBotProtectionRequirementsOOBOTPSMS(cfg); ok {
			oneOf.BotProtection = bp
		}
	}

	oneOf.Steps = append(oneOf.Steps, additionalSteps...)

	// Add authenticate step primary if necessary
	if stepAuthenticatePrimary, ok := generateSignupFlowStepCreateAuthenticatorPrimary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticatePrimary)
	}

	// Add authenticate step secondary if necessary
	if stepAuthenticateSecondary, ok := generateSignupFlowStepCreateAuthenticatorSecondary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticateSecondary)
	}
	return oneOf
}

func generateSignupFlowStepIdentifyLoginIDIdentificationUsername(cfg *config.AppConfig, additionalSteps []*config.AuthenticationFlowSignupFlowStep) *config.AuthenticationFlowSignupFlowOneOf {
	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: model.AuthenticationFlowIdentificationUsername,
	}
	// Username cannot be verified.

	oneOf.Steps = append(oneOf.Steps, additionalSteps...)

	// Add authenticate step primary if necessary
	if stepAuthenticatePrimary, ok := generateSignupFlowStepCreateAuthenticatorPrimary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticatePrimary)
	}

	// Add authenticate step secondary if necessary
	if stepAuthenticateSecondary, ok := generateSignupFlowStepCreateAuthenticatorSecondary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticateSecondary)
	}
	return oneOf
}

func generateSignupFlowStepIdentifyOAuth(cfg *config.AppConfig, opts GenerateOptions) []*config.AuthenticationFlowSignupFlowOneOf {
	if len(cfg.Identity.OAuth.Providers) == 0 {
		return nil
	}

	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: model.AuthenticationFlowIdentificationOAuth,
	}

	// The provider usually supplies the email, so only phone and username are collected.
	if opts.SignupLoginIDs == SignupLoginIDsAllOf && slices.Contains(cfg.Authentication.Identities, model.IdentityTypeLoginID) {
		for _, identification := range signupLoginIDIdentifications(cfg) {
			if identification == model.AuthenticationFlowIdentificationEmail {
				continue
			}
			oneOf.Steps = append(oneOf.Steps, generateSignupFlowStepsAdditionalLoginID(cfg, identification)...)
		}
	}

	return []*config.AuthenticationFlowSignupFlowOneOf{oneOf}
}

func generateSignupFlowStepIdentifyLDAP(cfg *config.AppConfig) []*config.AuthenticationFlowSignupFlowOneOf {
	if len(cfg.Identity.LDAP.Servers) == 0 {
		return nil
	}

	oneOf := &config.AuthenticationFlowSignupFlowOneOf{
		Identification: model.AuthenticationFlowIdentificationLDAP,
	}

	// Add authenticate step secondary if necessary
	if stepAuthenticateSecondary, ok := generateSignupFlowStepCreateAuthenticatorSecondary(cfg, oneOf.Identification); ok {
		oneOf.Steps = append(oneOf.Steps, stepAuthenticateSecondary)
	}

	return []*config.AuthenticationFlowSignupFlowOneOf{
		oneOf,
	}
}

func generateSignupFlowStepCreateAuthenticatorPrimary(cfg *config.AppConfig, identification model.AuthenticationFlowIdentification) (*config.AuthenticationFlowSignupFlowStep, bool) {
	allowed := identification.PrimaryAuthentications()

	// This identification does not require primary authentication.
	if len(allowed) == 0 {
		return nil, false
	}

	allowedMap := make(map[model.AuthenticationFlowAuthentication]struct{})
	for _, a := range allowed {
		allowedMap[a] = struct{}{}
	}

	step := &config.AuthenticationFlowSignupFlowStep{
		Name: fmt.Sprintf(nameFormatStepAuthenticatePrimary, identification),
		Type: config.AuthenticationFlowSignupFlowStepTypeCreateAuthenticator,
	}

	for _, authenticatorType := range *cfg.Authentication.PrimaryAuthenticators {
		switch authenticatorType {
		case model.AuthenticatorTypePassword:
			am := model.AuthenticationFlowAuthenticationPrimaryPassword
			if _, ok := allowedMap[am]; ok {
				oneOf := &config.AuthenticationFlowSignupFlowOneOf{
					Authentication: am,
				}
				step.OneOf = append(step.OneOf, oneOf)
			}

		case model.AuthenticatorTypeOOBEmail:
			am := model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail
			if _, ok := allowedMap[am]; ok {
				oneOf := &config.AuthenticationFlowSignupFlowOneOf{
					Authentication: am,
					TargetStep:     nameStepIdentify(config.AuthenticationFlowTypeSignup),
				}
				if bp, ok := getBotProtectionRequirementsOOBOTPEmail(cfg); ok {
					oneOf.BotProtection = bp
				}
				step.OneOf = append(step.OneOf, oneOf)
			}

		case model.AuthenticatorTypeOOBSMS:
			am := model.AuthenticationFlowAuthenticationPrimaryOOBOTPSMS
			if _, ok := allowedMap[am]; ok {
				oneOf := &config.AuthenticationFlowSignupFlowOneOf{
					Authentication: am,
					TargetStep:     nameStepIdentify(config.AuthenticationFlowTypeSignup),
				}
				if bp, ok := getBotProtectionRequirementsOOBOTPSMS(cfg); ok {
					oneOf.BotProtection = bp
				}
				step.OneOf = append(step.OneOf, oneOf)
			}
		}
	}

	return step, true
}

func generateSignupFlowStepCreateAuthenticatorSecondary(cfg *config.AppConfig, identification model.AuthenticationFlowIdentification) (*config.AuthenticationFlowSignupFlowStep, bool) {
	// Do not need this step if mode is not required.
	if cfg.Authentication.SecondaryAuthenticationMode != config.SecondaryAuthenticationModeRequired {
		return nil, false
	}

	allowed := identification.SecondaryAuthentications()

	// This identification does not require secondary authentication.
	if len(allowed) == 0 {
		return nil, false
	}

	allowedMap := make(map[model.AuthenticationFlowAuthentication]struct{})
	for _, a := range allowed {
		allowedMap[a] = struct{}{}
	}

	var recoveryCodeStep *config.AuthenticationFlowSignupFlowStep
	if !*cfg.Authentication.RecoveryCode.Disabled {
		recoveryCodeStep = &config.AuthenticationFlowSignupFlowStep{
			Type: config.AuthenticationFlowSignupFlowStepTypeViewRecoveryCode,
		}
	}

	step := &config.AuthenticationFlowSignupFlowStep{
		Name: fmt.Sprintf(nameFormatStepAuthenticateSecondary, identification),
		Type: config.AuthenticationFlowSignupFlowStepTypeCreateAuthenticator,
	}

	addOneOf := func(am model.AuthenticationFlowAuthentication, bpGetter func(*config.AppConfig) (*config.AuthenticationFlowBotProtection, bool)) {
		if _, ok := allowedMap[am]; ok {
			oneOf := &config.AuthenticationFlowSignupFlowOneOf{
				Authentication: am,
			}

			if bpGetter != nil {
				if bp, ok := bpGetter(cfg); ok {
					oneOf.BotProtection = bp
				}
			}

			if recoveryCodeStep != nil {
				oneOf.Steps = append(oneOf.Steps, recoveryCodeStep)
			}

			step.OneOf = append(step.OneOf, oneOf)
		}
	}

	for _, authenticatorType := range *cfg.Authentication.SecondaryAuthenticators {
		switch authenticatorType {
		case model.AuthenticatorTypePassword:
			addOneOf(model.AuthenticationFlowAuthenticationSecondaryPassword, nil)
		case model.AuthenticatorTypeOOBEmail:
			addOneOf(model.AuthenticationFlowAuthenticationSecondaryOOBOTPEmail, getBotProtectionRequirementsOOBOTPEmail)
		case model.AuthenticatorTypeOOBSMS:
			addOneOf(model.AuthenticationFlowAuthenticationSecondaryOOBOTPSMS, getBotProtectionRequirementsOOBOTPSMS)
		case model.AuthenticatorTypeTOTP:
			addOneOf(model.AuthenticationFlowAuthenticationSecondaryTOTP, nil)
		}
	}

	return step, true
}

func generateSignupFlowStepPromptCreatePasskey(cfg *config.AppConfig) (*config.AuthenticationFlowSignupFlowStep, bool) {
	passkeyEnabled := false
	for _, typ := range *cfg.Authentication.PrimaryAuthenticators {
		if typ == model.AuthenticatorTypePasskey {
			passkeyEnabled = true
		}
	}

	if !passkeyEnabled {
		return nil, false
	}

	return &config.AuthenticationFlowSignupFlowStep{
		Type: config.AuthenticationFlowSignupFlowStepTypePromptCreatePasskey,
	}, true
}
