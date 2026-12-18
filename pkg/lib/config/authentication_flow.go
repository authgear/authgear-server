package config

import (
	"fmt"

	"github.com/authgear/authgear-server/pkg/api/model"
)

var _ = Schema.Add("AuthenticationFlowConfig", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"signup_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlow" }
		},
		"promote_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlow" }
		},
		"login_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlow" }
		},
		"signup_login_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupLoginFlow" }
		},
		"reauth_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlow" }
		},
		"account_recovery_flows": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountRecoveryFlow" }
		},
		"rate_limits": { "$ref": "#/$defs/AuthenticationFlowRateLimitsConfig" }
	}
}
`)

// A label for the portal; flows are found by name, never by this.
var _ = Schema.Add("AuthenticationFlowDisplayName", `
{
	"type": "string",
	"minLength": 1,
	"maxLength": 100
}
`)

var _ = Schema.Add("AuthenticationFlowObjectName", `
{
	"type": "string",
	"pattern": "^[a-zA-Z_][a-zA-Z0-9_]*$"
}
`)

var _ = Schema.Add("AuthenticationFlowSignupFlow", `
{
	"type": "object",
	"required": ["name", "steps"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"display_name": { "$ref": "#/$defs/AuthenticationFlowDisplayName" },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowSignupFlowStep", `
{
	"type": "object",
	"required": ["type"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"type": {
			"type": "string",
			"enum": [
				"identify",
				"create_authenticator",
				"verify",
				"fill_in_user_profile",
				"fill_form",
				"view_recovery_code",
				"prompt_create_passkey"
			]
		}
	},
	"allOf": [
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "fill_form" }
				}
			},
			"then": {
				"required": ["form"],
				"properties": {
					"form": { "$ref": "#/$defs/AuthenticationFlowForm" }
				}
			},
			"else": {
				"not": { "required": ["form"] }
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "identify" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowIdentify" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "create_authenticator" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowAuthenticate" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "verify" }
				}
			},
			"then": {
				"required": ["target_step"],
				"properties": {
					"target_step": { "$ref": "#/$defs/AuthenticationFlowObjectName" }
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "fill_in_user_profile" }
				}
			},
			"then": {
				"required": ["user_profile"],
				"properties": {
					"user_profile": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowUserProfile" }
					}
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowForm", `
{
	"type": "object",
	"additionalProperties": false,
	"required": ["fields"],
	"properties": {
		"name": {
			"type": "string",
			"pattern": "^[a-zA-Z_][a-zA-Z0-9_]*$",
			"not": { "const": "default" }
		},
		"fields": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowFormField" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowFormField", `
{
	"type": "object",
	"additionalProperties": false,
	"minProperties": 1,
	"maxProperties": 1,
	"properties": {
		"user_profile": {
			"type": "object",
			"additionalProperties": false,
			"required": ["pointer"],
			"properties": {
				"pointer": {
					"type": "string",
					"format": "json-pointer"
				},
				"required": { "type": "boolean" }
			}
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowSignupFlowIdentify", `
{
	"type": "object",
	"required": ["identification"],
	"properties": {
		"identification": {
			"type": "string",
			"enum": [
				"email",
				"phone",
				"username",
				"oauth",
				"passkey",
				"ldap"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"form": { "$ref": "#/$defs/AuthenticationFlowForm" },
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowStep" }
		},
		"account_linking": { "$ref": "#/$defs/AuthenticationFlowAccountLinking" }
	},
	"allOf": [
		{
			"if": {
				"required": ["form"]
			},
			"then": {
				"properties": {
					"identification": { "enum": ["email", "phone", "username"] }
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowSignupFlowAuthenticate", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["authentication"],
	"properties": {
		"authentication": {
			"type": "string",
			"enum": [
				"primary_password",
				"primary_oob_otp_email",
				"primary_oob_otp_sms",
				"secondary_password",
				"secondary_totp",
				"secondary_oob_otp_email",
				"secondary_oob_otp_sms"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"target_step": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"verification_required": { "type": "boolean" },
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowSignupFlowUserProfile", `
{
	"type": "object",
	"required": ["pointer", "required"],
	"properties": {
		"pointer": {
			"type": "string",
			"format": "json-pointer"
		},
		"required": { "type": "boolean" }
	}
}
`)

var _ = Schema.Add("AuthenticationFlowLoginFlow", `
{
	"type": "object",
	"required": ["name", "steps"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"display_name": { "$ref": "#/$defs/AuthenticationFlowDisplayName" },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowLoginFlowStep", `
{
	"type": "object",
	"required": ["type"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"type": {
			"type": "string",
			"enum": [
				"identify",
				"authenticate",
				"check_account_status",
				"terminate_other_sessions",
				"change_password",
				"prompt_create_passkey",
				"fill_form"
			]
		}
	},
	"allOf": [
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "fill_form" }
				}
			},
			"then": {
				"required": ["form"],
				"properties": {
					"form": { "$ref": "#/$defs/AuthenticationFlowForm" }
				}
			},
			"else": {
				"not": { "required": ["form"] }
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "identify" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlowIdentify" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "authenticate" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"optional": { "type": "boolean" },
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlowAuthenticate" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "change_password" }
				}
			},
			"then": {
				"required": ["target_step"],
				"properties": {
					"target_step": { "$ref": "#/$defs/AuthenticationFlowObjectName" }
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowLoginFlowIdentify", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["identification"],
	"properties": {
		"identification": {
			"type": "string",
			"enum": [
				"email",
				"phone",
				"username",
				"oauth",
				"passkey",
				"ldap",
				"id_token",
				"select_account"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlowStep" }
		},
		"account_linking": { "$ref": "#/$defs/AuthenticationFlowLoginFlowAccountLinking" }
	},
	"allOf": [
		{
			"if": {
				"properties": {
					"identification": { "not": { "const": "oauth" } }
				}
			},
			"then": {
				"not": { "required": ["account_linking"] }
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowLoginFlowAuthenticate", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["authentication"],
	"properties": {
		"authentication": {
			"type": "string",
			"enum": [
				"primary_password",
				"primary_passkey",
				"primary_oob_otp_email",
				"primary_oob_otp_sms",
				"secondary_password",
				"secondary_totp",
				"secondary_oob_otp_email",
				"secondary_oob_otp_sms",
				"recovery_code",
				"device_token"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"target_step": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowLoginFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowSignupLoginFlow", `
{
	"type": "object",
	"required": ["name", "steps"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"display_name": { "$ref": "#/$defs/AuthenticationFlowDisplayName" },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowSignupLoginFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowSignupLoginFlowStep", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["type"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"type": {
			"type": "string",
			"enum": ["identify"]
		}
	},
	"allOf": [
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "identify" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowSignupLoginFlowIdentify" }
					}
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowSignupLoginFlowIdentify", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["identification"],
	"properties": {
		"identification": {
			"type": "string",
			"enum": [
				"email",
				"phone",
				"username",
				"oauth",
				"passkey",
				"ldap",
				"id_token",
				"select_account"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"signup_flow": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"login_flow": { "$ref": "#/$defs/AuthenticationFlowObjectName" }
	},
	"allOf": [
		{
			"if": {
				"properties": {
					"identification": { "const": "select_account" }
				}
			},
			"then": {
				"required": ["login_flow"],
				"not": { "required": ["signup_flow"] }
			}
		},
		{
			"if": {
				"properties": {
					"identification": { "const": "passkey" }
				}
			},
			"then": {
				"required": ["login_flow"]
			}
		},
		{
			"if": {
				"properties": {
					"identification": { "enum": ["select_account", "passkey"] }
				}
			},
			"else": {
				"required": ["signup_flow", "login_flow"]
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowReauthFlow", `
{
	"type": "object",
	"required": ["name", "steps"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"display_name": { "$ref": "#/$defs/AuthenticationFlowDisplayName" },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowReauthFlowStep", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["type"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"type": {
			"type": "string",
			"enum": [
				"identify",
				"authenticate"
			]
		}
	},
	"allOf": [
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "identify" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlowIdentify" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "authenticate" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlowAuthenticate" }
					}
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowReauthFlowIdentify", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["identification"],
	"properties": {
		"identification": {
			"type": "string",
			"enum": [
				"id_token"
			]
		},
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowReauthFlowAuthenticate", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["authentication"],
	"properties": {
		"authentication": {
			"type": "string",
			"enum": [
				"primary_password",
				"primary_passkey",
				"primary_oob_otp_email",
				"primary_oob_otp_sms",
				"secondary_password",
				"secondary_totp",
				"secondary_oob_otp_email",
				"secondary_oob_otp_sms"
			]
		},
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"steps": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowReauthFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowAccountRecoveryFlow", `
{
	"type": "object",
	"required": ["name", "steps"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"display_name": { "$ref": "#/$defs/AuthenticationFlowDisplayName" },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountRecoveryFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowAccountRecoveryFlowStep", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["type"],
	"properties": {
		"name": { "$ref": "#/$defs/AuthenticationFlowObjectName" },
		"type": {
			"type": "string",
			"enum": [
				"identify",
				"select_destination",
				"verify_account_recovery_code",
				"reset_password"
			]
		}
	},
	"allOf": [
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "identify" }
				}
			},
			"then": {
				"required": ["one_of"],
				"properties": {
					"one_of": {
						"type": "array",
						"items": { "$ref": "#/$defs/AuthenticationFlowAccountRecoveryFlowOneOf" }
					}
				}
			}
		},
		{
			"if": {
				"required": ["type"],
				"properties": {
					"type": { "const": "select_destination" }
				}
			},
			"then": {
				"properties": {
					"enumerate_destinations": {
						"type": "boolean"
					},
					"allowed_channels": {
						"type": "array",
						"items": { "$ref": "#/$defs/AccountRecoveryChannel" }
					}
				}
			}
		}
	]
}
`)

var _ = Schema.Add("AuthenticationFlowAccountRecoveryFlowOneOf", `
{
	"type": "object",
	"not": { "required": ["form"] },
	"required": ["identification"],
	"properties": {
		"identification": { "$ref": "#/$defs/AuthenticationFlowAccountRecoveryIdentification" },
		"bot_protection": { "$ref": "#/$defs/AuthenticationFlowBotProtection" },
		"on_failure": { "type": "string", "enum": [ "error", "ignore"] },
		"steps": {
			"type": "array",
			"minItems": 1,
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountRecoveryFlowStep" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowAccountRecoveryIdentification", `
{
	"type": "string",
	"enum": [
		"email",
		"phone",
		"username"
	]
}
`)

var _ = Schema.Add("AuthenticationFlowAccountLinking", `
{
	"type": "object",
	"properties": {
		"oauth": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountLinkingOAuthItem" }
		},
		"login_id": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountLinkingLoginIDItem" }
		}
	}
}
`)

// Only OAuth identities are linked in a login flow.
var _ = Schema.Add("AuthenticationFlowLoginFlowAccountLinking", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"oauth": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountLinkingOAuthItem" }
		}
	}
}
`)

var _ = Schema.Add("AuthenticationFlowAccountLinkingOAuthItem", `
{
	"type": "object",
	"required": ["name"],
	"properties": {
		"name": { "type": "string" },
		"action": { "$ref": "#/$defs/AccountLinkingAction" },
		"login_flow": { "type": "string" }
	}
}
`)

var _ = Schema.Add("AuthenticationFlowAccountLinkingLoginIDItem", `
{
	"type": "object",
	"required": ["name"],
	"properties": {
		"name": { "type": "string" },
		"action": { "$ref": "#/$defs/AccountLinkingAction" },
		"login_flow": { "type": "string" }
	}
}
`)

type AuthenticationFlowObject interface {
	IsFlowObject()
}

type AuthenticationFlowStepsObject interface {
	AuthenticationFlowObject
	GetSteps() []AuthenticationFlowObject
}

type AuthenticationFlowObjectFlowRoot interface {
	AuthenticationFlowObject
	AuthenticationFlowStepsObject
	GetName() string
}

type AuthenticationFlowType string

const (
	AuthenticationFlowTypeSignup          AuthenticationFlowType = "signup"
	AuthenticationFlowTypePromote         AuthenticationFlowType = "promote"
	AuthenticationFlowTypeLogin           AuthenticationFlowType = "login"
	AuthenticationFlowTypeSignupLogin     AuthenticationFlowType = "signup_login"
	AuthenticationFlowTypeReauth          AuthenticationFlowType = "reauth"
	AuthenticationFlowTypeAccountRecovery AuthenticationFlowType = "account_recovery"
)

type AuthenticationFlowObjectFlowStep interface {
	AuthenticationFlowObject
	GetName() string
	GetType() AuthenticationFlowStepType
	GetOneOf() []AuthenticationFlowObject
}

type AuthenticationFlowObjectFlowBranchInfo struct {
	Identification model.AuthenticationFlowIdentification `json:"identification,omitempty"`
	Authentication model.AuthenticationFlowAuthentication `json:"authentication,omitempty"`
}

type AuthenticationFlowObjectFlowBranch interface {
	AuthenticationFlowObject
	AuthenticationFlowStepsObject
	GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo
}

type AuthenticationFlowStepType string

const (
	AuthenticationFlowStepTypeIdentify            AuthenticationFlowStepType = "identify"
	AuthenticationFlowStepTypeAuthenticate        AuthenticationFlowStepType = "authenticate"
	AuthenticationFlowStepTypeCreateAuthenticator AuthenticationFlowStepType = "create_authenticator"
	AuthenticationFlowStepTypeVerify              AuthenticationFlowStepType = "verify"
	// Deprecated: Use AuthenticationFlowStepTypeFillForm.
	AuthenticationFlowStepTypeFillInUserProfile         AuthenticationFlowStepType = "fill_in_user_profile"
	AuthenticationFlowStepTypeFillForm                  AuthenticationFlowStepType = "fill_form"
	AuthenticationFlowStepTypeViewRecoveryCode          AuthenticationFlowStepType = "view_recovery_code"
	AuthenticationFlowStepTypePromptCreatePasskey       AuthenticationFlowStepType = "prompt_create_passkey"
	AuthenticationFlowStepTypeTerminateOtherSessions    AuthenticationFlowStepType = "terminate_other_sessions"
	AuthenticationFlowStepTypeCheckAccountStatus        AuthenticationFlowStepType = "check_account_status"
	AuthenticationFlowStepTypeChangePassword            AuthenticationFlowStepType = "change_password"
	AuthenticationFlowStepTypeSelectDestination         AuthenticationFlowStepType = "select_destination"
	AuthenticationFlowStepTypeVerifyAccountRecoveryCode AuthenticationFlowStepType = "verify_account_recovery_code"
	AuthenticationFlowStepTypeResetPassword             AuthenticationFlowStepType = "reset_password"
)

type AuthenticationFlowConfig struct {
	SignupFlows []*AuthenticationFlowSignupFlow `json:"signup_flows,omitempty"`
	// PromoteFlows is intentionally of type AuthenticationFlowSignupFlow
	PromoteFlows         []*AuthenticationFlowSignupFlow          `json:"promote_flows,omitempty"`
	LoginFlows           []*AuthenticationFlowLoginFlow           `json:"login_flows,omitempty"`
	SignupLoginFlows     []*AuthenticationFlowSignupLoginFlow     `json:"signup_login_flows,omitempty"`
	ReauthFlows          []*AuthenticationFlowReauthFlow          `json:"reauth_flows,omitempty"`
	AccountRecoveryFlows []*AuthenticationFlowAccountRecoveryFlow `json:"account_recovery_flows,omitempty"`

	RateLimits *AuthenticationFlowRateLimitsConfig `json:"rate_limits,omitempty"`
}

type AuthenticationFlowSignupFlow struct {
	Name        string                              `json:"name,omitempty"`
	DisplayName string                              `json:"display_name,omitempty"`
	Steps       []*AuthenticationFlowSignupFlowStep `json:"steps,omitempty"`
}

var _ AuthenticationFlowObjectFlowRoot = &AuthenticationFlowSignupFlow{}

func (f *AuthenticationFlowSignupFlow) IsFlowObject()   {}
func (f *AuthenticationFlowSignupFlow) GetName() string { return f.Name }
func (f *AuthenticationFlowSignupFlow) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

type AuthenticationFlowSignupFlowStepType string

const (
	AuthenticationFlowSignupFlowStepTypeIdentify            = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeIdentify)
	AuthenticationFlowSignupFlowStepTypeCreateAuthenticator = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeCreateAuthenticator)
	AuthenticationFlowSignupFlowStepTypeVerify              = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeVerify)
	// Deprecated: Use AuthenticationFlowSignupFlowStepTypeFillForm.
	AuthenticationFlowSignupFlowStepTypeFillInUserProfile   = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeFillInUserProfile)
	AuthenticationFlowSignupFlowStepTypeFillForm            = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeFillForm)
	AuthenticationFlowSignupFlowStepTypeViewRecoveryCode    = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypeViewRecoveryCode)
	AuthenticationFlowSignupFlowStepTypePromptCreatePasskey = AuthenticationFlowSignupFlowStepType(AuthenticationFlowStepTypePromptCreatePasskey)
)

type AuthenticationFlowSignupFlowStep struct {
	Name string                               `json:"name,omitempty"`
	Type AuthenticationFlowSignupFlowStepType `json:"type,omitempty"`

	// OneOf is relevant when Type is identify or authenticate.
	OneOf []*AuthenticationFlowSignupFlowOneOf `json:"one_of,omitempty"`
	// TargetStep is relevant when Type is verify.
	TargetStep string `json:"target_step,omitempty"`
	// UserProfile is relevant when Type is fill_in_user_profile.
	//
	// Deprecated: Use Form with the fill_form step.
	UserProfile []*AuthenticationFlowSignupFlowUserProfile `json:"user_profile,omitempty"`
	// Form is relevant when Type is fill_form.
	Form *AuthenticationFlowForm `json:"form,omitempty" nullable:"true"`
}

var (
	_ AuthenticationFlowObjectFlowStep                  = &AuthenticationFlowSignupFlowStep{}
	_ AuthenticationFlowObjectSignupFlowOrLoginFlowStep = &AuthenticationFlowSignupFlowStep{}
	_ AuthenticationFlowObjectFormProvider              = &AuthenticationFlowSignupFlowStep{}
)

func (s *AuthenticationFlowSignupFlowStep) IsFlowObject()   {}
func (s *AuthenticationFlowSignupFlowStep) GetName() string { return s.Name }
func (s *AuthenticationFlowSignupFlowStep) GetType() AuthenticationFlowStepType {
	return AuthenticationFlowStepType(s.Type)
}

func (s *AuthenticationFlowSignupFlowStep) GetTargetStepName() string { return s.TargetStep }

func (s *AuthenticationFlowSignupFlowStep) GetForm() *AuthenticationFlowForm { return s.Form }

func (s *AuthenticationFlowSignupFlowStep) GetOneOf() []AuthenticationFlowObject {
	switch s.Type {
	case AuthenticationFlowSignupFlowStepTypeIdentify:
		fallthrough
	case AuthenticationFlowSignupFlowStepTypeCreateAuthenticator:
		out := make([]AuthenticationFlowObject, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

func (s *AuthenticationFlowSignupFlowStep) GetSignupFlowOrLoginFlowOneOf() []AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf {
	switch s.Type {
	case AuthenticationFlowSignupFlowStepTypeIdentify:
		fallthrough
	case AuthenticationFlowSignupFlowStepTypeCreateAuthenticator:
		out := make([]AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

type AuthenticationFlowSignupFlowOneOf struct {
	// Identification is specific to identify.
	Identification model.AuthenticationFlowIdentification `json:"identification,omitempty"`
	// AccountLinking is specific to identify.
	AccountLinking *AuthenticationFlowAccountLinking `json:"account_linking,omitempty"`
	// Form is specific to identify, with email, phone or username.
	Form *AuthenticationFlowForm `json:"form,omitempty" nullable:"true"`

	// Authentication is specific to authenticate.
	Authentication model.AuthenticationFlowAuthentication `json:"authentication,omitempty"`
	// TargetStep is specific to authenticate.
	TargetStep string `json:"target_step,omitempty"`
	// VerificationRequired is specific to OOB.
	VerificationRequired *bool `json:"verification_required,omitempty"`

	// BotProtection is specific to identify & create_authenticator
	BotProtection *AuthenticationFlowBotProtection `json:"bot_protection,omitempty" nullable:"true"`

	// Steps are common.
	Steps []*AuthenticationFlowSignupFlowStep `json:"steps,omitempty"`
}

var (
	_ AuthenticationFlowObjectFlowBranch                   = &AuthenticationFlowSignupFlowOneOf{}
	_ AuthenticationFlowObjectAccountLinkingConfigProvider = &AuthenticationFlowSignupFlowOneOf{}
	_ AuthenticationFlowObjectBotProtectionConfigProvider  = &AuthenticationFlowSignupFlowOneOf{}
	_ AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf   = &AuthenticationFlowSignupFlowOneOf{}
	_ AuthenticationFlowObjectFormProvider                 = &AuthenticationFlowSignupFlowOneOf{}
)

func (f *AuthenticationFlowSignupFlowOneOf) IsFlowObject() {}

func (f *AuthenticationFlowSignupFlowOneOf) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

func (f *AuthenticationFlowSignupFlowOneOf) GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo {
	return AuthenticationFlowObjectFlowBranchInfo{
		Identification: f.Identification,
		Authentication: f.Authentication,
	}
}

func (f *AuthenticationFlowSignupFlowOneOf) GetAuthentication() model.AuthenticationFlowAuthentication {
	return f.Authentication
}

func (f *AuthenticationFlowSignupFlowOneOf) IsVerificationRequired() bool {
	// If it is unspecified (i.e. nil), then verification is required.
	return f.VerificationRequired == nil || *f.VerificationRequired
}

func (f *AuthenticationFlowSignupFlowOneOf) GetTargetStepName() string {
	return f.TargetStep
}

func (f *AuthenticationFlowSignupFlowOneOf) GetAccountLinkingConfig() *AuthenticationFlowAccountLinking {
	return f.AccountLinking
}

func (f *AuthenticationFlowSignupFlowOneOf) GetBotProtectionConfig() *AuthenticationFlowBotProtection {
	return f.BotProtection
}

func (f *AuthenticationFlowSignupFlowOneOf) GetForm() *AuthenticationFlowForm {
	return f.Form
}

type AuthenticationFlowSignupFlowUserProfile struct {
	Pointer  string `json:"pointer,omitempty"`
	Required bool   `json:"required,omitempty"`
}

type AuthenticationFlowLoginFlow struct {
	Name        string                             `json:"name,omitempty"`
	DisplayName string                             `json:"display_name,omitempty"`
	Steps       []*AuthenticationFlowLoginFlowStep `json:"steps,omitempty"`
}

var _ AuthenticationFlowObjectFlowRoot = &AuthenticationFlowLoginFlow{}

func (f *AuthenticationFlowLoginFlow) IsFlowObject() {}

func (f *AuthenticationFlowLoginFlow) GetName() string {
	return f.Name
}

func (f *AuthenticationFlowLoginFlow) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

type AuthenticationFlowLoginFlowStepType string

const (
	AuthenticationFlowLoginFlowStepTypeIdentify               = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeIdentify)
	AuthenticationFlowLoginFlowStepTypeAuthenticate           = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeAuthenticate)
	AuthenticationFlowLoginFlowStepTypeCheckAccountStatus     = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeCheckAccountStatus)
	AuthenticationFlowLoginFlowStepTypeTerminateOtherSessions = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeTerminateOtherSessions)
	AuthenticationFlowLoginFlowStepTypeChangePassword         = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeChangePassword)
	AuthenticationFlowLoginFlowStepTypePromptCreatePasskey    = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypePromptCreatePasskey)
	AuthenticationFlowLoginFlowStepTypeFillForm               = AuthenticationFlowLoginFlowStepType(AuthenticationFlowStepTypeFillForm)
)

type AuthenticationFlowLoginFlowStep struct {
	Name string                              `json:"name,omitempty"`
	Type AuthenticationFlowLoginFlowStepType `json:"type,omitempty"`

	// Optional is relevant when Type is authenticate.
	Optional *bool `json:"optional,omitempty"`

	// OneOf is relevant when Type is identify or authenticate.
	OneOf []*AuthenticationFlowLoginFlowOneOf `json:"one_of,omitempty"`

	// TargetStep is relevant when Type is change_password.
	TargetStep string `json:"target_step,omitempty"`

	// Form is relevant when Type is fill_form.
	Form *AuthenticationFlowForm `json:"form,omitempty" nullable:"true"`
}

var (
	_ AuthenticationFlowObjectFlowStep                  = &AuthenticationFlowLoginFlowStep{}
	_ AuthenticationFlowObjectSignupFlowOrLoginFlowStep = &AuthenticationFlowLoginFlowStep{}
	_ AuthenticationFlowObjectFormProvider              = &AuthenticationFlowLoginFlowStep{}
)

func (s *AuthenticationFlowLoginFlowStep) IsFlowObject()   {}
func (s *AuthenticationFlowLoginFlowStep) GetName() string { return s.Name }
func (s *AuthenticationFlowLoginFlowStep) GetType() AuthenticationFlowStepType {
	return AuthenticationFlowStepType(s.Type)
}

func (s *AuthenticationFlowLoginFlowStep) GetTargetStepName() string { return s.TargetStep }

func (s *AuthenticationFlowLoginFlowStep) GetForm() *AuthenticationFlowForm { return s.Form }

func (s *AuthenticationFlowLoginFlowStep) GetOneOf() []AuthenticationFlowObject {
	switch s.Type {
	case AuthenticationFlowLoginFlowStepTypeIdentify:
		fallthrough
	case AuthenticationFlowLoginFlowStepTypeAuthenticate:
		out := make([]AuthenticationFlowObject, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

func (s *AuthenticationFlowLoginFlowStep) GetSignupFlowOrLoginFlowOneOf() []AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf {
	switch s.Type {
	case AuthenticationFlowLoginFlowStepTypeIdentify:
		fallthrough
	case AuthenticationFlowLoginFlowStepTypeAuthenticate:
		out := make([]AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

func (s *AuthenticationFlowLoginFlowStep) IsOptional() bool {
	if s.Optional != nil && *s.Optional {
		return true
	}
	return false
}

type AuthenticationFlowLoginFlowOneOf struct {
	// Identification is specific to identify.
	Identification model.AuthenticationFlowIdentification `json:"identification,omitempty"`

	// Authentication is specific to authenticate.
	Authentication model.AuthenticationFlowAuthentication `json:"authentication,omitempty"`
	// TargetStep is specific to authenticate.
	TargetStep string `json:"target_step,omitempty"`

	// BotProtection is common
	BotProtection *AuthenticationFlowBotProtection `json:"bot_protection,omitempty" nullable:"true"`

	// Steps are common.
	Steps []*AuthenticationFlowLoginFlowStep `json:"steps,omitempty"`

	// AccountLinking is specific to identify.
	// It is nullable because the schema allows it only on an oauth branch.
	AccountLinking *AuthenticationFlowAccountLinking `json:"account_linking,omitempty" nullable:"true"`
}

var (
	_ AuthenticationFlowObjectFlowBranch                   = &AuthenticationFlowLoginFlowOneOf{}
	_ AuthenticationFlowObjectBotProtectionConfigProvider  = &AuthenticationFlowLoginFlowOneOf{}
	_ AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf   = &AuthenticationFlowLoginFlowOneOf{}
	_ AuthenticationFlowObjectAccountLinkingConfigProvider = &AuthenticationFlowLoginFlowOneOf{}
)

func (f *AuthenticationFlowLoginFlowOneOf) IsFlowObject() {}

func (f *AuthenticationFlowLoginFlowOneOf) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

func (f *AuthenticationFlowLoginFlowOneOf) GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo {
	return AuthenticationFlowObjectFlowBranchInfo{
		Identification: f.Identification,
		Authentication: f.Authentication,
	}
}

func (f *AuthenticationFlowLoginFlowOneOf) GetBotProtectionConfig() *AuthenticationFlowBotProtection {
	return f.BotProtection
}

func (f *AuthenticationFlowLoginFlowOneOf) GetAccountLinkingConfig() *AuthenticationFlowAccountLinking {
	return f.AccountLinking
}

func (f *AuthenticationFlowLoginFlowOneOf) GetAuthentication() model.AuthenticationFlowAuthentication {
	return f.Authentication
}

func (f *AuthenticationFlowLoginFlowOneOf) IsVerificationRequired() bool {
	return true
}

func (f *AuthenticationFlowLoginFlowOneOf) GetTargetStepName() string {
	return f.TargetStep
}

type AuthenticationFlowSignupLoginFlow struct {
	Name        string                                   `json:"name,omitempty"`
	DisplayName string                                   `json:"display_name,omitempty"`
	Steps       []*AuthenticationFlowSignupLoginFlowStep `json:"steps,omitempty"`
}

var _ AuthenticationFlowObjectFlowRoot = &AuthenticationFlowSignupLoginFlow{}

func (f *AuthenticationFlowSignupLoginFlow) IsFlowObject()   {}
func (f *AuthenticationFlowSignupLoginFlow) GetName() string { return f.Name }

func (f *AuthenticationFlowSignupLoginFlow) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

type AuthenticationFlowSignupLoginFlowStep struct {
	Name  string                                    `json:"name,omitempty"`
	Type  AuthenticationFlowSignupLoginFlowStepType `json:"type,omitempty"`
	OneOf []*AuthenticationFlowSignupLoginFlowOneOf `json:"one_of,omitempty"`
}

var _ AuthenticationFlowObjectFlowStep = &AuthenticationFlowSignupLoginFlowStep{}

func (s *AuthenticationFlowSignupLoginFlowStep) IsFlowObject()   {}
func (s *AuthenticationFlowSignupLoginFlowStep) GetName() string { return s.Name }
func (s *AuthenticationFlowSignupLoginFlowStep) GetType() AuthenticationFlowStepType {
	return AuthenticationFlowStepType(s.Type)
}

func (s *AuthenticationFlowSignupLoginFlowStep) GetOneOf() []AuthenticationFlowObject {
	switch s.Type {
	case AuthenticationFlowSignupLoginFlowStepTypeIdentify:
		out := make([]AuthenticationFlowObject, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

type AuthenticationFlowSignupLoginFlowStepType string

const (
	AuthenticationFlowSignupLoginFlowStepTypeIdentify = AuthenticationFlowSignupLoginFlowStepType(AuthenticationFlowStepTypeIdentify)
)

type AuthenticationFlowSignupLoginFlowOneOf struct {
	Identification model.AuthenticationFlowIdentification `json:"identification,omitempty"`
	BotProtection  *AuthenticationFlowBotProtection       `json:"bot_protection,omitempty" nullable:"true"`
	SignupFlow     string                                 `json:"signup_flow,omitempty"`
	LoginFlow      string                                 `json:"login_flow,omitempty"`
}

var (
	_ AuthenticationFlowObjectFlowBranch                  = &AuthenticationFlowSignupLoginFlowOneOf{}
	_ AuthenticationFlowObjectBotProtectionConfigProvider = &AuthenticationFlowSignupLoginFlowOneOf{}
)

func (s *AuthenticationFlowSignupLoginFlowOneOf) IsFlowObject() {}

func (s *AuthenticationFlowSignupLoginFlowOneOf) GetSteps() []AuthenticationFlowObject {
	return nil
}

func (s *AuthenticationFlowSignupLoginFlowOneOf) GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo {
	return AuthenticationFlowObjectFlowBranchInfo{
		Identification: s.Identification,
	}
}

func (s *AuthenticationFlowSignupLoginFlowOneOf) GetBotProtectionConfig() *AuthenticationFlowBotProtection {
	return s.BotProtection
}

type AuthenticationFlowReauthFlow struct {
	Name        string                              `json:"name,omitempty"`
	DisplayName string                              `json:"display_name,omitempty"`
	Steps       []*AuthenticationFlowReauthFlowStep `json:"steps,omitempty"`
}

var _ AuthenticationFlowObjectFlowRoot = &AuthenticationFlowReauthFlow{}

func (f *AuthenticationFlowReauthFlow) IsFlowObject()   {}
func (f *AuthenticationFlowReauthFlow) GetName() string { return f.Name }

func (f *AuthenticationFlowReauthFlow) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

type AuthenticationFlowReauthFlowStepType string

const (
	AuthenticationFlowReauthFlowStepTypeIdentify     = AuthenticationFlowReauthFlowStepType(AuthenticationFlowStepTypeIdentify)
	AuthenticationFlowReauthFlowStepTypeAuthenticate = AuthenticationFlowReauthFlowStepType(AuthenticationFlowStepTypeAuthenticate)
)

type AuthenticationFlowReauthFlowStep struct {
	Name string                               `json:"name,omitempty"`
	Type AuthenticationFlowReauthFlowStepType `json:"type,omitempty"`

	// OneOf is relevant when Type is identify or authenticate.
	OneOf []*AuthenticationFlowReauthFlowOneOf `json:"one_of,omitempty"`
}

var _ AuthenticationFlowObjectFlowStep = &AuthenticationFlowReauthFlowStep{}

func (s *AuthenticationFlowReauthFlowStep) IsFlowObject()   {}
func (s *AuthenticationFlowReauthFlowStep) GetName() string { return s.Name }
func (s *AuthenticationFlowReauthFlowStep) GetType() AuthenticationFlowStepType {
	return AuthenticationFlowStepType(s.Type)
}

func (s *AuthenticationFlowReauthFlowStep) GetOneOf() []AuthenticationFlowObject {
	switch s.Type {
	case AuthenticationFlowReauthFlowStepTypeIdentify:
		fallthrough
	case AuthenticationFlowReauthFlowStepTypeAuthenticate:
		out := make([]AuthenticationFlowObject, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

type AuthenticationFlowReauthFlowOneOf struct {
	// Identification is specific to identify.
	Identification model.AuthenticationFlowIdentification `json:"identification,omitempty"`

	// BotProtection is specific to authenticate.
	BotProtection *AuthenticationFlowBotProtection `json:"bot_protection,omitempty" nullable:"true"`

	// Authentication is specific to authenticate.
	Authentication model.AuthenticationFlowAuthentication `json:"authentication,omitempty"`

	// Steps are common.
	Steps []*AuthenticationFlowReauthFlowStep `json:"steps,omitempty"`
}

var (
	_ AuthenticationFlowObjectFlowBranch                  = &AuthenticationFlowReauthFlowOneOf{}
	_ AuthenticationFlowObjectBotProtectionConfigProvider = &AuthenticationFlowReauthFlowOneOf{}
)

func (f *AuthenticationFlowReauthFlowOneOf) IsFlowObject() {}

func (f *AuthenticationFlowReauthFlowOneOf) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

func (f *AuthenticationFlowReauthFlowOneOf) GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo {
	return AuthenticationFlowObjectFlowBranchInfo{
		Identification: f.Identification,
		Authentication: f.Authentication,
	}
}

func (f *AuthenticationFlowReauthFlowOneOf) GetBotProtectionConfig() *AuthenticationFlowBotProtection {
	return f.BotProtection
}

type AuthenticationFlowAccountRecoveryFlow struct {
	Name        string                                       `json:"name,omitempty"`
	DisplayName string                                       `json:"display_name,omitempty"`
	Steps       []*AuthenticationFlowAccountRecoveryFlowStep `json:"steps,omitempty"`
}

var _ AuthenticationFlowObjectFlowRoot = &AuthenticationFlowAccountRecoveryFlow{}

func (f *AuthenticationFlowAccountRecoveryFlow) IsFlowObject() {}

func (f *AuthenticationFlowAccountRecoveryFlow) GetName() string {
	return f.Name
}

func (f *AuthenticationFlowAccountRecoveryFlow) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

type AccountRecoveryCodeChannel string

const (
	AccountRecoveryCodeChannelSMS      AccountRecoveryCodeChannel = "sms"
	AccountRecoveryCodeChannelEmail    AccountRecoveryCodeChannel = "email"
	AccountRecoveryCodeChannelWhatsapp AccountRecoveryCodeChannel = "whatsapp"
)

type AccountRecoveryCodeForm string

const (
	AccountRecoveryCodeFormLink AccountRecoveryCodeForm = "link"
	AccountRecoveryCodeFormCode AccountRecoveryCodeForm = "code"
)

type AccountRecoveryChannel struct {
	Channel AccountRecoveryCodeChannel `json:"channel,omitempty"`
	OTPForm AccountRecoveryCodeForm    `json:"otp_form,omitempty"`
}

func GetAllAccountRecoveryChannel() []*AccountRecoveryChannel {
	return []*AccountRecoveryChannel{
		{
			Channel: AccountRecoveryCodeChannelEmail,
			OTPForm: AccountRecoveryCodeFormLink,
		},
		{
			Channel: AccountRecoveryCodeChannelEmail,
			OTPForm: AccountRecoveryCodeFormCode,
		},
		{
			Channel: AccountRecoveryCodeChannelSMS,
			OTPForm: AccountRecoveryCodeFormCode,
		},
		{
			Channel: AccountRecoveryCodeChannelSMS,
			OTPForm: AccountRecoveryCodeFormLink,
		},
		{
			Channel: AccountRecoveryCodeChannelWhatsapp,
			OTPForm: AccountRecoveryCodeFormCode,
		},
	}
}

type AuthenticationFlowAccountRecoveryFlowStep struct {
	Name string                                    `json:"name,omitempty"`
	Type AuthenticationFlowAccountRecoveryFlowType `json:"type,omitempty"`
	// OneOf is relevant when Type is identify.
	OneOf []*AuthenticationFlowAccountRecoveryFlowOneOf `json:"one_of,omitempty"`
	// EnumerateDestinations is specific to select_destination.
	EnumerateDestinations bool `json:"enumerate_destinations,omitempty"`
	// AllowedChannels is specific to select_destination.
	AllowedChannels []*AccountRecoveryChannel `json:"allowed_channels,omitempty"`
}

var _ AuthenticationFlowObjectFlowStep = &AuthenticationFlowAccountRecoveryFlowStep{}

func (s *AuthenticationFlowAccountRecoveryFlowStep) IsFlowObject()   {}
func (s *AuthenticationFlowAccountRecoveryFlowStep) GetName() string { return s.Name }
func (s *AuthenticationFlowAccountRecoveryFlowStep) GetType() AuthenticationFlowStepType {
	return AuthenticationFlowStepType(s.Type)
}

func (s *AuthenticationFlowAccountRecoveryFlowStep) GetOneOf() []AuthenticationFlowObject {
	switch s.Type {
	case AuthenticationFlowAccountRecoveryFlowTypeIdentify:
		out := make([]AuthenticationFlowObject, len(s.OneOf))
		for i, v := range s.OneOf {
			out[i] = v
		}
		return out
	default:
		return nil
	}
}

type AuthenticationFlowAccountRecoveryFlowType string

const (
	AuthenticationFlowAccountRecoveryFlowTypeIdentify                  = AuthenticationFlowAccountRecoveryFlowType(AuthenticationFlowStepTypeIdentify)
	AuthenticationFlowAccountRecoveryFlowTypeSelectDestination         = AuthenticationFlowAccountRecoveryFlowType(AuthenticationFlowStepTypeSelectDestination)
	AuthenticationFlowAccountRecoveryFlowTypeVerifyAccountRecoveryCode = AuthenticationFlowAccountRecoveryFlowType(AuthenticationFlowStepTypeVerifyAccountRecoveryCode)
	AuthenticationFlowAccountRecoveryFlowTypeResetPassword             = AuthenticationFlowAccountRecoveryFlowType(AuthenticationFlowStepTypeResetPassword)
)

type AuthenticationFlowAccountRecoveryFlowOneOf struct {
	Identification      AuthenticationFlowAccountRecoveryIdentification          `json:"identification,omitempty"`
	BotProtection       *AuthenticationFlowBotProtection                         `json:"bot_protection,omitempty" nullable:"true"`
	OnFailure_WriteOnly AuthenticationFlowAccountRecoveryIdentificationOnFailure `json:"on_failure,omitempty"`
	Steps               []*AuthenticationFlowAccountRecoveryFlowStep             `json:"steps,omitempty"`
}

func (o *AuthenticationFlowAccountRecoveryFlowOneOf) GetOnFailure() AuthenticationFlowAccountRecoveryIdentificationOnFailure {
	if o.OnFailure_WriteOnly != "" {
		return o.OnFailure_WriteOnly
	}
	return AuthenticationFlowAccountRecoveryIdentificationOnFailureIgnore
}

var (
	_ AuthenticationFlowObjectFlowBranch                  = &AuthenticationFlowAccountRecoveryFlowOneOf{}
	_ AuthenticationFlowObjectBotProtectionConfigProvider = &AuthenticationFlowAccountRecoveryFlowOneOf{}
)

func (f *AuthenticationFlowAccountRecoveryFlowOneOf) IsFlowObject() {}
func (f *AuthenticationFlowAccountRecoveryFlowOneOf) GetSteps() []AuthenticationFlowObject {
	out := make([]AuthenticationFlowObject, len(f.Steps))
	for i, v := range f.Steps {
		out[i] = v
	}
	return out
}

func (f *AuthenticationFlowAccountRecoveryFlowOneOf) GetBranchInfo() AuthenticationFlowObjectFlowBranchInfo {
	return AuthenticationFlowObjectFlowBranchInfo{
		Identification: model.AuthenticationFlowIdentification(f.Identification),
	}
}

func (f *AuthenticationFlowAccountRecoveryFlowOneOf) GetBotProtectionConfig() *AuthenticationFlowBotProtection {
	return f.BotProtection
}

type AuthenticationFlowAccountRecoveryIdentification model.AuthenticationFlowIdentification

const (
	AuthenticationFlowAccountRecoveryIdentificationEmail    = AuthenticationFlowAccountRecoveryIdentification(model.AuthenticationFlowIdentificationEmail)
	AuthenticationFlowAccountRecoveryIdentificationPhone    = AuthenticationFlowAccountRecoveryIdentification(model.AuthenticationFlowIdentificationPhone)
	AuthenticationFlowAccountRecoveryIdentificationUsername = AuthenticationFlowAccountRecoveryIdentification(model.AuthenticationFlowIdentificationUsername)
)

func (i AuthenticationFlowAccountRecoveryIdentification) AuthenticationFlowIdentification() model.AuthenticationFlowIdentification {
	return model.AuthenticationFlowIdentification(i)
}

type AuthenticationFlowAccountRecoveryIdentificationOnFailure string

const (
	AuthenticationFlowAccountRecoveryIdentificationOnFailureError  = AuthenticationFlowAccountRecoveryIdentificationOnFailure("error")
	AuthenticationFlowAccountRecoveryIdentificationOnFailureIgnore = AuthenticationFlowAccountRecoveryIdentificationOnFailure("ignore")
)

type AuthenticationFlowAccountLinking struct {
	OAuth   []*AuthenticationFlowAccountLinkingOAuthItem   `json:"oauth,omitempty"`
	LoginID []*AuthenticationFlowAccountLinkingLoginIDItem `json:"login_id,omitempty"`
}

type AuthenticationFlowAccountLinkingOAuthItem struct {
	Name      string               `json:"name,omitempty"`
	Action    AccountLinkingAction `json:"action,omitempty"`
	LoginFlow string               `json:"login_flow,omitempty"`
}

type AuthenticationFlowAccountLinkingLoginIDItem struct {
	Name      string               `json:"name,omitempty"`
	Action    AccountLinkingAction `json:"action,omitempty"`
	LoginFlow string               `json:"login_flow,omitempty"`
}

type AuthenticationFlowObjectAccountLinkingConfigProvider interface {
	GetAccountLinkingConfig() *AuthenticationFlowAccountLinking
}

type AuthenticationFlowObjectBotProtectionConfigProvider interface {
	GetBotProtectionConfig() *AuthenticationFlowBotProtection
}

type AuthenticationFlowObjectSignupFlowOrLoginFlowStep interface {
	GetSignupFlowOrLoginFlowOneOf() []AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf
}

type AuthenticationFlowObjectSignupFlowOrLoginFlowOneOf interface {
	AuthenticationFlowObjectBotProtectionConfigProvider
	GetAuthentication() model.AuthenticationFlowAuthentication
	IsVerificationRequired() bool
	GetTargetStepName() string
}

func init() {
	accountRecoveryChannelsOneOf := ""
	addAccountRecoveryChannel := func(channel AccountRecoveryCodeChannel, otpForm AccountRecoveryCodeForm) {
		newChannel := fmt.Sprintf(`
		{
			"properties": {
				"channel": { "const": "%s" },
				"otp_form": { "const": "%s" }
			},
			"required": ["channel", "otp_form"]
		}`, channel, otpForm)
		if accountRecoveryChannelsOneOf == "" {
			accountRecoveryChannelsOneOf = newChannel
		} else {
			accountRecoveryChannelsOneOf = fmt.Sprintf(`
		%s,
		%s`, accountRecoveryChannelsOneOf, newChannel)
		}
	}
	for _, c := range GetAllAccountRecoveryChannel() {
		addAccountRecoveryChannel(c.Channel, c.OTPForm)
	}
	schema := fmt.Sprintf(`
	{
		"type": "object",
		"oneOf": [
%s
		]
	}`, accountRecoveryChannelsOneOf)
	_ = Schema.Add("AccountRecoveryChannel", schema)
}
