package testrunner

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/beevik/etree"

	"github.com/authgear/authgear-server/e2e/pkg/e2eclient"
	"github.com/authgear/authgear-server/pkg/lib/authn/challenge"
)

var _ = TestCaseSchema.Add("AuthgearYAMLSource", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"extend": { "type": "string", "description": "Path to the base authgear.yaml" },
		"override": { "type": "string", "description": "Inline snippet to override the base authgear.yaml" }
	}
}
`)

type AuthgearYAMLSource struct {
	Extend   string `json:"extend"`
	Override string `json:"override"`
}

var _ = TestCaseSchema.Add("AuthgearFeaturesYAMLSource", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"override": { "type": "string", "description": "Inline snippet to override authgear.features.yaml" }
	}
}
`)

type AuthgearFeaturesYAMLSource struct {
	Override string `json:"override"`
}

type BeforeHookType string

const (
	BeforeHookTypeUserImport      BeforeHookType = "user_import"
	BeforeHookTypeCustomSQL       BeforeHookType = "custom_sql"
	BeforeHookTypeCustomAuditSQL  BeforeHookType = "custom_audit_sql"
	BeforeHookTypeCreateSession   BeforeHookType = "create_session"
	BeforeHookTypeCreateChallenge BeforeHookType = "create_challenge"
)

var _ = TestCaseSchema.Add("BeforeHookCustomSQL", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"path": { "type": "string", "description": "Path to the custom SQL script" }
	},
	"required": ["path"]
}
`)

type BeforeHookCustomSQL struct {
	Path string `json:"path"`
}

var _ = TestCaseSchema.Add("BeforeHookCustomAuditSQL", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"path": { "type": "string", "description": "Path to the custom SQL script for the audit database" }
	},
	"required": ["path"]
}
`)

type BeforeHookCustomAuditSQL struct {
	Path string `json:"path"`
}

var _ = TestCaseSchema.Add("BeforeHookCreateSession", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"session_type": { "type": "string", "enum": ["idp"], "description": "Session Type" },
		"session_id": { "type": "string", "description": "Session ID" },
		"token": { "type": "string", "description": "Token to access the session" },
		"select_user_id_sql":  { "type": "string", "description": "SQL to select an user id for the session" }
	},
	"required": ["session_type", "session_id", "token", "select_user_id_sql"]
}
`)

type BeforeHookCreateSession struct {
	SessionType     string `json:"session_type"`
	SessionID       string `json:"session_id"`
	Token           string `json:"token"`
	SelectUserIDSQL string `json:"select_user_id_sql"`
}

var _ = TestCaseSchema.Add("BeforeHookCreateChallenge", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"token": { "type": "string" },
		"purpose": {
			"type": "string",
			"enum": [
				"anonymous_request",
				"biometric_request",
				"app2app_request"
			]
		}
	},
	"required": ["token", "purpose"]
}
`)

type BeforeHookCreateChallenge struct {
	Token   string            `json:"token"`
	Purpose challenge.Purpose `json:"purpose"`
}

var _ = TestCaseSchema.Add("BeforeHook", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"type": { "type": "string", "enum": ["user_import", "custom_sql", "custom_audit_sql", "create_session", "create_challenge"] },
		"user_import": { "type": "string" },
		"custom_sql": { "$ref": "#/$defs/BeforeHookCustomSQL" },
		"custom_audit_sql": { "$ref": "#/$defs/BeforeHookCustomAuditSQL" },
		"create_session": { "$ref": "#/$defs/BeforeHookCreateSession" },
		"create_challenge": { "$ref": "#/$defs/BeforeHookCreateChallenge" }
	},
	"required": ["type"],
	"allOf": [
			{
				"if": { "properties": { "type": { "const": "user_import" } } },
				"then": {
					"required": ["user_import"]
				}
			},
			{
				"if": { "properties": { "type": { "const": "custom_sql" } } },
				"then": {
					"required": ["custom_sql"]
				}
			},
			{
				"if": { "properties": { "type": { "const": "custom_audit_sql" } } },
				"then": {
					"required": ["custom_audit_sql"]
				}
			},
			{
				"if": { "properties": { "type": { "const": "create_session" } } },
				"then": {
					"required": ["create_session"]
				}
			},
			{
				"if": { "properties": { "type": { "const": "create_challenge" } } },
				"then": {
					"required": ["create_challenge"]
				}
			}
		]
}
`)

type BeforeHook struct {
	Type            BeforeHookType             `json:"type"`
	UserImport      string                     `json:"user_import"`
	CustomSQL       *BeforeHookCustomSQL       `json:"custom_sql"`
	CustomAuditSQL  *BeforeHookCustomAuditSQL  `json:"custom_audit_sql"`
	CreateSession   *BeforeHookCreateSession   `json:"create_session"`
	CreateChallenge *BeforeHookCreateChallenge `json:"create_challenge"`
}

var _ = TestCaseSchema.Add("SAMLBinding", `
{
	"type": "string",
	"enum": [
		"urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect",
		"urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
	]
}
`)

type AdminAPIRequest struct {
	Query     string `json:"query"`
	Variables string `json:"variables"`
}

var _ = TestCaseSchema.Add("AdminAPIRequest", `
{
    "type": "object",
    "properties": {
        "query": { "type": "string" },
        "variables": { "type": "string" }
    },
    "required": ["query", "variables"]
}
`)

var _ = TestCaseSchema.Add("AdminAPIOutput", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"result": { "type": "string" }
	}
}
`)

type AdminAPIUserImportRequest struct {
	JSONDocument string `json:"json_document"`
}

var _ = TestCaseSchema.Add("AdminAPIUserImportRequest", `
{
    "type": "object",
    "properties": {
        "json_document": { "type": "string" }
    },
    "required": ["json_document"]
}
`)

var _ = TestCaseSchema.Add("AdminAPIUserImportOutput", `
{
	"type": "object",
	"properties": {
		"result": { "type": "string" },
		"error": { "type": "string" }
	}
}
`)

var _ = TestCaseSchema.Add("Step", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"name": { "type": "string" },
		"action": { "type": "string", "enum": [
			"sleep",
			"create",
			"input",
			"oauth_redirect",
			"generate_totp_code",
			"query",
			"audit_query",
			"saml_request",
			"http_request",
			"hook_server_query",
			"smtp_log_query",
			"syslog_server_query",
			"oauth_setup",
			"oauth_approve_consent",
			"oauth_exchange_code",
			"oauth_refresh_token",
			"admin_api_graphql",
			"admin_api_user_import_create",
			"admin_api_user_import_get",
			"generate_app_session_token",
			"generate_refresh_token",
			"generate_pkce",
			"clear_cookies",
			"run_cli",
			"go_test"
		]},
		"sleep_for": { "type": "string", "format": "x_duration_string" },
		"input": { "type": "string" },
		"state_token": { "type": "string" },
		"session_cookie": { "$ref": "#/$defs/SessionCookie" },
		"to": { "type": "string" },
		"redirect_uri": { "type": "string" },
		"totp_secret": { "type": "string" },
		"output": { "$ref": "#/$defs/Output" },
		"query": { "type": "string" },
		"query_output": { "$ref": "#/$defs/QueryOutput" },
		"audit_query": { "type": "string" },
		"audit_query_output": { "$ref": "#/$defs/QueryOutput" },
		"saml_output": { "$ref": "#/$defs/SAMLOutput" },
		"saml_element": { "type": "string" },
		"saml_element_name": { "type": "string", "enum": ["SAMLRequest", "SAMLResponse"] },
		"saml_request_destination": { "type": "string" },
		"saml_request_binding": { "$ref": "#/$defs/SAMLBinding" },
		"saml_request_relay_state": { "type": "string" },
		"saml_request_session_cookie": { "$ref": "#/$defs/SessionCookie" },
		"http_request_method": { "type": "string" },
		"http_request_url": { "type": "string" },
		"http_request_query": {
			"type": "object",
			"additionalProperties": { "type": "string" }
		},
		"http_request_headers": { "type": "object" },
		"http_request_body": { "type": "string" },
		"http_request_form_urlencoded_body": { "type": "object" },
		"http_request_follow_redirects": { "type": "boolean", "default": true },
		"http_request_session_cookie": { "$ref": "#/$defs/SessionCookie" },
		"http_output": { "$ref": "#/$defs/HTTPOutput" },
		"hook_server_path": { "type": "string" },
		"hook_server_min_count": { "type": "integer" },
		"hook_server_output": { "$ref": "#/$defs/QueryOutput" },
		"smtp_log_subject": { "type": "string" },
		"smtp_log_recipient": { "type": "string" },
		"smtp_log_text_contains": { "type": "array", "items": { "type": "string" } },
		"smtp_log_output": { "$ref": "#/$defs/QueryOutput" },
		"syslog_server_port": { "type": "integer" },
		"syslog_server_min_count": { "type": "integer" },
		"syslog_server_output": { "$ref": "#/$defs/QueryOutput" },
		"oauth_setup_client_id": { "type": "string" },
		"oauth_setup_scope": {
			"type": "array",
			"items": { "type": "string" }
		},
		"oauth_setup_sso_enabled": { "type": "boolean" },
		"oauth_setup_sso_enabled_omitted": { "type": "boolean" },
		"oauth_setup_resource": { "type": "string" },
		"oauth_approve_consent_redirect_uri": { "type": "string" },
		"clear_cookies_names": {
			"type": "array",
			"items": { "type": "string" }
		},
		"oauth_exchange_code_code_verifier": { "type": "string" },
		"oauth_exchange_code_redirect_uri": { "type": "string" },
		"oauth_exchange_code_code": { "type": "string" },
		"oauth_exchange_code_client_id": { "type": "string" },
		"oauth_exchange_code_client_secret": { "type": "string" },
		"oauth_refresh_token_refresh_token": { "type": "string" },
		"oauth_refresh_token_client_id": { "type": "string" },
		"oauth_refresh_token_resource": { "type": "string" },
		"admin_api_request": { "$ref": "#/$defs/AdminAPIRequest" },
		"admin_api_output": { "$ref": "#/$defs/AdminAPIOutput" },
		"admin_api_user_import_request": { "$ref": "#/$defs/AdminAPIUserImportRequest" },
		"admin_api_user_import_output": { "$ref": "#/$defs/AdminAPIUserImportOutput" },
		"admin_api_user_import_id": { "type": "string" },
		"generate_app_session_token_refresh_token": { "type": "string" },
		"generate_refresh_token_user_id": { "type": "string" },
		"generate_refresh_token_client_id": { "type": "string" },
		"generate_refresh_token_resource": { "type": "string" },
		"generate_refresh_token_scope": { "type": "array", "items": { "type": "string" } },
		"run_cli_binary": { "type": "string", "enum": ["authgear", "authgear-portal"] },
		"run_cli_args": {
			"type": "array",
			"items": { "type": "string" }
		},
		"run_cli_output": { "$ref": "#/$defs/CLIOutput" },
		"go_test_package": { "type": "string" },
		"go_test_run": { "type": "string" }
	},
	"allOf": [
		{
			"if": {
				"properties": {
					"action": { "const": "sleep" }
				}
			},
			"then": {
				"required": ["sleep_for"]
			}
		},
        {
            "if": {
                "properties": {
                    "action": { "const": "create" }
                }
            },
            "then": {
                "required": ["input"]
            }
        },
				{
					"if": {
							"properties": {
									"action": { "const": "input" }
							}
					},
					"then": {
							"required": ["input"]
					}
				},
        {
            "if": {
                "properties": {
                    "action": { "const": "oauth_redirect" }
                }
            },
            "then": {
                "required": ["to", "redirect_uri"]
            }
        },
				{
				  "if": {
							"properties": {
									"action": { "const": "generate_totp_code" }
							}
					},
					"then": {
							"required": ["totp_secret"]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "query" }
							}
					},
					"then": {
							"required": ["query"]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "audit_query" }
							}
					},
					"then": {
							"required": ["audit_query"]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "saml_request" }
							}
					},
					"then": {
							"required": [
								"saml_element",
								"saml_element_name",
								"saml_request_destination",
								"saml_request_binding"
							]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "http_request" }
							}
					},
					"then": {
							"required": [
								"http_request_method",
								"http_request_url"
							]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "hook_server_query" }
							}
					},
					"then": {
							"required": [
								"hook_server_path",
								"hook_server_output"
							]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "smtp_log_query" }
							}
					},
					"then": {
							"required": [
								"smtp_log_subject",
								"smtp_log_recipient",
								"smtp_log_output"
							]
					}
				},
				{
				  "if": {
							"properties": {
									"action": { "const": "syslog_server_query" }
							}
					},
					"then": {
							"required": [
								"syslog_server_port",
								"syslog_server_output"
							]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "oauth_approve_consent" }
						}
					},
					"then": {
						"required": ["oauth_approve_consent_redirect_uri"]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "oauth_exchange_code" }
						}
					},
					"then": {
						"required": ["oauth_exchange_code_code_verifier"],
						"anyOf": [
							{ "required": ["oauth_exchange_code_redirect_uri"] },
							{ "required": ["oauth_exchange_code_code"] }
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "oauth_refresh_token" }
						}
					},
					"then": {
						"required": [
							"oauth_refresh_token_refresh_token"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "admin_api_graphql" }
						}
					},
					"then": {
						"required": [
							"admin_api_request"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "admin_api_user_import_create" }
						}
					},
					"then": {
						"required": [
							"admin_api_user_import_request"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "admin_api_user_import_get" }
						}
					},
					"then": {
						"required": [
							"admin_api_user_import_id",
							"admin_api_user_import_output"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "generate_app_session_token" }
						}
					},
					"then": {
						"required": [
							"generate_app_session_token_refresh_token"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "generate_refresh_token" }
						}
					},
					"then": {
						"required": [
							"generate_refresh_token_user_id",
							"generate_refresh_token_client_id"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "run_cli" }
						}
					},
					"then": {
						"required": [
							"run_cli_binary",
							"run_cli_args"
						]
					}
				},
				{
					"if": {
						"properties": {
							"action": { "const": "go_test" }
						}
					},
					"then": {
						"required": [
							"go_test_package",
							"go_test_run"
						]
					}
				}
    ]
}
`)

type Step struct {
	Name   string     `json:"name"`
	Action StepAction `json:"action"`

	// `action` == "sleep"
	SleepFor string `json:"sleep_for,omitzero"`

	// `action` == "create" or "input"
	Input         string         `json:"input"`
	StateToken    string         `json:"state_token"`
	SessionCookie *SessionCookie `json:"session_cookie"`

	// `action` == "oauth_redirect"
	To          string `json:"to"`
	RedirectURI string `json:"redirect_uri"`

	// `action` == "generate_totp_code"
	TOTPSecret string `json:"totp_secret"`

	// `action` == "input"
	Output *Output `json:"output"`

	// `action` == "query"
	Query       string       `json:"query"`
	QueryOutput *QueryOutput `json:"query_output"`

	// `action` == "audit_query"
	AuditQuery       string       `json:"audit_query"`
	AuditQueryOutput *QueryOutput `json:"audit_query_output"`

	// `action` == "saml_request"
	SAMLElement              string                `json:"saml_element"`
	SAMLElementName          string                `json:"saml_element_name"`
	SAMLRequestDestination   string                `json:"saml_request_destination"`
	SAMLRequestBinding       e2eclient.SAMLBinding `json:"saml_request_binding"`
	SAMLRequestRelayState    string                `json:"saml_request_relay_state"`
	SAMLRequestSessionCookie *SessionCookie        `json:"saml_request_session_cookie"`
	SAMLOutput               *SAMLOutput           `json:"saml_output"`

	// `action` == "http_request"
	HTTPRequestMethod             string            `json:"http_request_method"`
	HTTPRequestURL                string            `json:"http_request_url"`
	HTTPRequestQuery              map[string]string `json:"http_request_query"`
	HTTPRequestHeaders            map[string]string `json:"http_request_headers"`
	HTTPRequestBody               string            `json:"http_request_body"`
	HTTPRequestFormURLEncodedBody map[string]string `json:"http_request_form_urlencoded_body"`
	HTTPRequestFollowRedirects    *bool             `json:"http_request_follow_redirects"`
	HTTPRequestSessionCookie      *SessionCookie    `json:"http_request_session_cookie"`
	HTTPOutput                    *HTTPOutput       `json:"http_output"`

	// `action` == "hook_server_query"
	HookServerPath     string       `json:"hook_server_path"`
	HookServerMinCount int          `json:"hook_server_min_count"`
	HookServerOutput   *QueryOutput `json:"hook_server_output"`

	// `action` == "smtp_log_query"
	SMTPLogSubject   string `json:"smtp_log_subject"`
	SMTPLogRecipient string `json:"smtp_log_recipient"`
	// SMTPLogTextContains, when set, matches only mails whose text body
	// contains every string. cmd/smtp records the bodies.
	SMTPLogTextContains []string     `json:"smtp_log_text_contains"`
	SMTPLogOutput       *QueryOutput `json:"smtp_log_output"`

	// `action` == "syslog_server_query"
	SyslogServerPort     int          `json:"syslog_server_port"`
	SyslogServerMinCount int          `json:"syslog_server_min_count"`
	SyslogServerOutput   *QueryOutput `json:"syslog_server_output"`

	// `action` == "oauth_setup"
	OAuthSetupClientID          string   `json:"oauth_setup_client_id"`
	OAuthSetupScope             []string `json:"oauth_setup_scope"`
	OAuthSetupSSOEnabled        bool     `json:"oauth_setup_sso_enabled"`
	OAuthSetupSSOEnabledOmitted bool     `json:"oauth_setup_sso_enabled_omitted"`
	// OAuthSetupResource is the RFC 8707 resource indicator, omitted from
	// /oauth2/authorize entirely when empty (not the same as an
	// explicitly-empty resource=, which this framework has no way to send).
	OAuthSetupResource string `json:"oauth_setup_resource"`

	// `action` == "oauth_approve_consent"
	OAuthApproveConsentRedirectURI string `json:"oauth_approve_consent_redirect_uri"`

	// `action` == "clear_cookies"
	ClearCookiesNames []string `json:"clear_cookies_names"`

	// `action` == "oauth_exchange_code"
	OAuthExchangeCodeCodeVerifier string `json:"oauth_exchange_code_code_verifier"`
	OAuthExchangeCodeRedirectURI  string `json:"oauth_exchange_code_redirect_uri"`
	// OAuthExchangeCodeCode is the code of an Authentication Flow created with
	// an authorization request. The token request has no redirect_uri.
	OAuthExchangeCodeCode         string `json:"oauth_exchange_code_code"`
	OAuthExchangeCodeClientID     string `json:"oauth_exchange_code_client_id"`
	OAuthExchangeCodeClientSecret string `json:"oauth_exchange_code_client_secret"`

	// `action` == "oauth_refresh_token"
	OAuthRefreshTokenRefreshToken string `json:"oauth_refresh_token_refresh_token"`
	OAuthRefreshTokenClientID     string `json:"oauth_refresh_token_client_id"`
	OAuthRefreshTokenResource     string `json:"oauth_refresh_token_resource"`

	// `action` == "admin_api_graphql"
	AdminAPIRequest *AdminAPIRequest `json:"admin_api_request"`
	AdminAPIOutput  *AdminAPIOutput  `json:"admin_api_output"`

	// `action` == "admin_api_user_import_create"
	AdminAPIUserImportRequest *AdminAPIUserImportRequest `json:"admin_api_user_import_request"`
	// `action` == "admin_api_user_import_get"
	AdminAPIUserImportID string `json:"admin_api_user_import_id"`
	// `action` == "admin_api_user_import_create" or "admin_api_user_import_get"
	AdminAPIUserImportOutput *AdminAPIUserImportOutput `json:"admin_api_user_import_output"`

	// `action` == "generate_app_session_token"
	GenerateAppSessionTokenRefreshToken string `json:"generate_app_session_token_refresh_token"`

	// `action` == "generate_refresh_token"
	GenerateRefreshTokenUserID   string `json:"generate_refresh_token_user_id"`
	GenerateRefreshTokenClientID string `json:"generate_refresh_token_client_id"`
	// GenerateRefreshTokenResource binds the grant to a Resource; empty binds none.
	GenerateRefreshTokenResource string `json:"generate_refresh_token_resource"`
	// GenerateRefreshTokenScope overrides the default scopes of the grant.
	GenerateRefreshTokenScope []string `json:"generate_refresh_token_scope"`

	// `action` == "run_cli"
	RunCLIBinary string     `json:"run_cli_binary"`
	RunCLIArgs   []string   `json:"run_cli_args"`
	RunCLIOutput *CLIOutput `json:"run_cli_output"`

	// `action` == "go_test"
	GoTestPackage string `json:"go_test_package"`
	GoTestRun     string `json:"go_test_run"`
}

func (s Step) ResolveHTTPRequestFollowRedirects() bool {
	if s.HTTPRequestFollowRedirects == nil {
		return true
	}
	return *s.HTTPRequestFollowRedirects
}

type StepAction string

const (
	StepActionSleep                    StepAction = "sleep"
	StepActionCreate                   StepAction = "create"
	StepActionInput                    StepAction = "input"
	StepActionOAuthRedirect            StepAction = "oauth_redirect"
	StepActionGenerateTOTPCode         StepAction = "generate_totp_code"
	StepActionQuery                    StepAction = "query"
	StepActionAuditQuery               StepAction = "audit_query"
	StepActionSAMLRequest              StepAction = "saml_request"
	StepActionHTTPRequest              StepAction = "http_request"
	StepActionHookServerQuery          StepAction = "hook_server_query"
	StepActionSMTPLogQuery             StepAction = "smtp_log_query"
	StepActionSyslogServerQuery        StepAction = "syslog_server_query"
	StepActionOAuthSetup               StepAction = "oauth_setup"
	StepActionOAuthApproveConsent      StepAction = "oauth_approve_consent"
	StepActionOAuthExchangeCode        StepAction = "oauth_exchange_code"
	StepActionOAuthRefreshToken        StepAction = "oauth_refresh_token"
	StepActionAdminAPIQuery            StepAction = "admin_api_graphql"
	StepActionAdminAPIUserImportCreate StepAction = "admin_api_user_import_create"
	StepActionAdminAPIUserImportGet    StepAction = "admin_api_user_import_get"
	StepActionGenerateAppSessionToken  StepAction = "generate_app_session_token"
	StepActionGenerateRefreshToken     StepAction = "generate_refresh_token"
	StepActionGeneratePKCE             StepAction = "generate_pkce"
	StepActionClearCookies             StepAction = "clear_cookies"
	StepActionRunCLI                   StepAction = "run_cli"
	StepActionGoTest                   StepAction = "go_test"
)

var _ = TestCaseSchema.Add("SessionCookie", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"idp_session_id": { "type": "string" },
		"idp_session_token": { "type": "string" }
	}
}
`)

type SessionCookie struct {
	IDPSessionID    string `json:"idp_session_id"`
	IDPSessionToken string `json:"idp_session_token"`
}

var _ = TestCaseSchema.Add("SAMLOutput", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"http_status": { "type": "integer" },
		"redirect_path": { "type": "string" },
		"saml_element": { "$ref": "#/$defs/OuputSAMLElement" }
	}
}
`)

type SAMLOutput struct {
	HTTPStatus   *float64          `json:"http_status"`
	RedirectPath *string           `json:"redirect_path"`
	SAMLElement  *OuputSAMLElement `json:"saml_element"`
}

var _ = TestCaseSchema.Add("HTTPOutput", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"http_status": { "type": "integer" },
		"redirect_path": { "type": "string" },
		"saml_element": { "$ref": "#/$defs/OuputSAMLElement" },
		"json_body": { "type": "string" },
		"access_token_claims": { "type": "string" },
		"app_access_token_cookie_claims": { "type": "string" },
		"html_xpath_exists": { "type": "array", "items": { "type": "string" } },
		"html_text_contains": { "type": "array", "items": { "type": "string" } },
		"html_text_not_contains": { "type": "array", "items": { "type": "string" } },
		"location_not_contains": { "type": "array", "items": { "type": "string" } },
		"location_contains": { "type": "array", "items": { "type": "string" } },
		"headers": {
			"type": "object",
			"additionalProperties": { "type": "string" }
		}
	}
}
`)

type HTTPOutput struct {
	HTTPStatus   *float64          `json:"http_status"`
	RedirectPath *string           `json:"redirect_path"`
	SAMLElement  *OuputSAMLElement `json:"saml_element"`
	JSONBody     *string           `json:"json_body"`
	// AccessTokenClaims matches the claims of the response body's
	// access_token, which must be a JWT. It lets a test assert the aud and
	// scope a grant issued, which a raw http_request step cannot decode.
	AccessTokenClaims *string `json:"access_token_claims"`
	// AppAccessTokenCookieClaims is the same for the access token in the
	// response's app_access_token cookie.
	AppAccessTokenCookieClaims *string  `json:"app_access_token_cookie_claims"`
	LocationNotContains        []string `json:"location_not_contains"`
	LocationContains           []string `json:"location_contains"`
	HTMLXPathExists            []string `json:"html_xpath_exists"`
	HTMLTextContains           []string `json:"html_text_contains"`
	HTMLTextNotContains        []string `json:"html_text_not_contains"`
	// Headers asserts exact values of specific response headers (e.g. the
	// resolver endpoint's X-Authgear-Session-Valid, which -- unlike every
	// other action in this file -- signals its result purely through a
	// response header on an always-200 response, not the status code or
	// body). Headers not listed here are ignored.
	Headers map[string]string `json:"headers"`
}

var _ = TestCaseSchema.Add("OuputSAMLElement", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"element_name": { "type": "string" },
		"binding": { "$ref": "#/$defs/SAMLBinding" },
		"match": { "type": "string" }
	},
	"required": ["element_name", "binding", "match"]
}
`)

type OuputSAMLElement struct {
	ElementName string                `json:"element_name"`
	Binding     e2eclient.SAMLBinding `json:"binding"`
	Match       string                `json:"match"`
}

var _ = TestCaseSchema.Add("QueryOutput", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"rows": { "type": "string" }
	}
}
`)

type QueryOutput struct {
	Rows string `json:"rows"`
}

var _ = TestCaseSchema.Add("Output", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"result": { "type": "string" },
		"error": { "type": "string" }
	}
}
`)

type Output struct {
	Result string `json:"result"`
	Error  string `json:"error"`
}

var _ = TestCaseSchema.Add("CLIOutput", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"exit_code": { "type": "string" },
		"stdout": { "type": "string" },
		"stderr": { "type": "string" }
	}
}
`)

type CLIOutput struct {
	ExitCode string `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// AdminAPIOutput is used for admin_api_graphql output validation
type AdminAPIOutput struct {
	Result string `json:"result"`
}

type AdminAPIUserImportOutput struct {
	Result string `json:"result"`
	Error  string `json:"error"`
}

var _ = TestCaseSchema.Add("StepResult", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"result": { "type": "string" },
		"error": { "type": "string" }
	}
}
`)

type StepResult struct {
	Step   *Step       `json:"step"`
	Result interface{} `json:"result"`
	Error  error       `json:"error"`
}

type ResultHTTPResponse struct {
	HTTPResponseHeaders map[string]string `json:"http_response_headers"`
	HTTPJSONBody        map[string]any    `json:"http_json_body"`
	HTTPFinalURL        string            `json:"http_final_url"`
	SAMLRelayState      string            `json:"saml_relay_state"`
}

func NewResultHTTPResponse(r *http.Response) *ResultHTTPResponse {
	headers := map[string]string{}
	for key, _ := range r.Header {
		headers[strings.ToLower(key)] = r.Header.Get(key)
	}

	samlRelayState := extractRelayState(r)

	bodyBytes, err := io.ReadAll(r.Body)
	if err == nil {
		r.Body.Close()
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}
	var jsonBodyMap map[string]any
	// Just ignore the error if it is not a json
	_ = json.Unmarshal(bodyBytes, &jsonBodyMap)

	return &ResultHTTPResponse{
		HTTPResponseHeaders: headers,
		HTTPJSONBody:        jsonBodyMap,
		HTTPFinalURL:        r.Request.URL.String(),
		SAMLRelayState:      samlRelayState,
	}
}

func extractRelayState(r *http.Response) string {

	// Try to read relay state from redirect location or body
	if location := r.Header.Get("location"); location != "" {
		locationURL, err := url.Parse(location)
		if err == nil {
			relayState := locationURL.Query().Get("RelayState")
			if relayState != "" {
				return relayState
			}
		}
	}

	if r.Body != nil {
		bodyBytes, err := io.ReadAll(r.Body)
		if err == nil {
			// Allow later code to read the body again
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			doc := etree.NewDocument()
			err = doc.ReadFromString(string(bodyBytes))
			if err != nil {
				return ""
			}
			samlRelayStateEl := doc.FindElement("./html/body/form/input[@name='RelayState']")
			if samlRelayStateEl != nil {
				attrEl := samlRelayStateEl.SelectAttr("value")
				if attrEl != nil {
					return attrEl.Value
				}
			}
		}
	}

	return ""
}
