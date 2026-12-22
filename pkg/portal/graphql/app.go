package graphql

import (
	"context"
	"errors"
	"time"

	"github.com/graphql-go/graphql"

	relay "github.com/authgear/authgear-server/pkg/graphqlgo/relay"

	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/portal/model"
	"github.com/authgear/authgear-server/pkg/portal/service"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/resource"
)

var oauthSSOProviderClientSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "OAuthSSOProviderClientSecret",
	Description: "OAuth client secret",
	Fields: graphql.Fields{
		"alias": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"clientSecret": &graphql.Field{
			Type: graphql.String,
		},
	},
})

var webhookSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "WebhookSecret",
	Description: "Webhook secret",
	Fields: graphql.Fields{
		"secret": &graphql.Field{
			Type: graphql.String,
		},
	},
})

var adminAPISecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "AdminAPISecret",
	Description: "Admin API secret",
	Fields: graphql.Fields{
		"keyID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"createdAt": &graphql.Field{
			Type: graphql.DateTime,
		},
		"publicKeyPEM": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"privateKeyPEM": &graphql.Field{
			Type: graphql.String,
		},
	},
})

var oauthClientSecretKey = graphql.NewObject(graphql.ObjectConfig{
	Name:        "oauthClientSecretKey",
	Description: "OAuth client secret key",
	Fields: graphql.Fields{
		"keyID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"createdAt": &graphql.Field{
			Type: graphql.DateTime,
		},
		"key": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

var oauthClientSecretItem = graphql.NewObject(graphql.ObjectConfig{
	Name:        "oauthClientSecretItem",
	Description: "OAuth client secret item",
	Fields: graphql.Fields{
		"clientID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"keys": &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(oauthClientSecretKey)),
		},
	},
})

var smtpSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SMTPSecret",
	Description: "SMTP secret",
	Fields: graphql.Fields{
		"host": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"port": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"username": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"password": &graphql.Field{
			Type: graphql.String,
		},
		"sender": &graphql.Field{
			Type: graphql.String,
		},
	},
})

var telemetryAuditLogStreamDatadogSecret = graphql.NewObject(graphql.ObjectConfig{
	Name: "TelemetryAuditLogStreamDatadogSecret",
	Fields: graphql.Fields{
		"streamName": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"apiKey":     &graphql.Field{Type: graphql.String},
	},
})

var telemetryAuditLogStreamSecrets = graphql.NewObject(graphql.ObjectConfig{
	Name: "TelemetryAuditLogStreamSecrets",
	Fields: graphql.Fields{
		"datadog": &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(telemetryAuditLogStreamDatadogSecret)),
		},
	},
})

var botProtectionProviderSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "BotProtectionProviderSecret",
	Description: "Bot protection provider secret",
	Fields: graphql.Fields{
		"secretKey": &graphql.Field{
			Type: graphql.String,
		},
		"type": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

var samlIdpSigningCertificate = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SAMLIdpSigningCertificate",
	Description: "SAML Identity Provider signing certificate",
	Fields: graphql.Fields{
		"keyID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"certificateFingerprint": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"certificatePEM": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

var samlIdpSigningSecrets = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SAMLIdpSigningSecrets",
	Description: "SAML Identity Provider signing secrets",
	Fields: graphql.Fields{
		"certificates": &graphql.Field{
			Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(samlIdpSigningCertificate))),
		},
	},
})

var samlSpSigningCertificate = graphql.NewObject(graphql.ObjectConfig{
	Name:        "samlSpSigningCertificate",
	Description: "SAML Identity Provider signing certificate",
	Fields: graphql.Fields{
		"certificateFingerprint": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"certificatePEM": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

var samlSpSigningSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SAMLSpSigningSecrets",
	Description: "SAML Service Provider signing secrets",
	Fields: graphql.Fields{
		"clientID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"certificates": &graphql.Field{
			Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(samlSpSigningCertificate))),
		},
	},
})

var twilioCredentialType = graphql.NewEnum(graphql.EnumConfig{
	Name: "TwilioCredentialType",
	Values: graphql.EnumValueConfigMap{
		string(config.TwilioCredentialTypeAPIKey): &graphql.EnumValueConfig{
			Value: config.TwilioCredentialTypeAPIKey,
		},
		string(config.TwilioCredentialTypeAuthToken): &graphql.EnumValueConfig{
			Value: config.TwilioCredentialTypeAuthToken,
		},
	},
})

var smsProviderTwilioCredentials = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SMSProviderTwilioCredentials",
	Description: "Twilio credentials",
	Fields: graphql.Fields{
		"credentialType": &graphql.Field{
			Type: graphql.NewNonNull(twilioCredentialType),
		},
		"accountSID": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"authToken": &graphql.Field{
			Type: graphql.String,
		},
		"apiKeySID": &graphql.Field{
			Type: graphql.String,
		},
		"apiKeySecret": &graphql.Field{
			Type: graphql.String,
		},
		"messagingServiceSID": &graphql.Field{
			Type: graphql.String,
		},
		"from": &graphql.Field{
			Type: graphql.String,
		},
	},
})

var smsProviderCustomSmsProviderSecrets = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SMSProviderCustomSMSProviderSecrets",
	Description: "Custom SMS Provider configs",
	Fields: graphql.Fields{
		"url": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"timeout": &graphql.Field{
			Type: graphql.Int,
		},
	},
})

var smsProviderSecret = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SMSProviderSecrets",
	Description: "SMS Provider secrets",
	Fields: graphql.Fields{
		"twilioCredentials": &graphql.Field{
			Type: smsProviderTwilioCredentials,
		},
		"customSMSProviderCredentials": &graphql.Field{
			Type: smsProviderCustomSmsProviderSecrets,
		},
	},
})

type AppSecretKey string

const (
	AppSecretKeyOauthSSOProviderClientSecrets  AppSecretKey = "oauthSSOProviderClientSecrets" // nolint:gosec
	AppSecretKeyWebhookSecret                  AppSecretKey = "webhookSecret"
	AppSecretKeyAdminAPISecrets                AppSecretKey = "adminAPISecrets"
	AppSecretKeySmtpSecret                     AppSecretKey = "smtpSecret"
	AppSecretKeyOauthClientSecrets             AppSecretKey = "oauthClientSecrets" // nolint:gosec
	AppSecretKeyBotProtectionProviderSecret    AppSecretKey = "botProtectionProviderSecret"
	AppSecretKeySAMLIdpSigningSecrets          AppSecretKey = "samlIdpSigningSecrets"          // nolint:gosec
	AppSecretKeySAMLSpSigningSecrets           AppSecretKey = "samlSpSigningSecrets"           // nolint:gosec
	AppSecretKeySMSProviderSecrets             AppSecretKey = "smsProviderSecrets"             // nolint:gosec
	AppSecretKeyTelemetryAuditLogStreamSecrets AppSecretKey = "telemetryAuditLogStreamSecrets" // nolint:gosec
)

var secretConfig = graphql.NewObject(graphql.ObjectConfig{
	Name:        "SecretConfig",
	Description: "The content of authgear.secrets.yaml",
	Fields: graphql.Fields{
		string(AppSecretKeyOauthSSOProviderClientSecrets): &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(oauthSSOProviderClientSecret)),
		},
		string(AppSecretKeyWebhookSecret): &graphql.Field{
			Type: webhookSecret,
		},
		string(AppSecretKeyAdminAPISecrets): &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(adminAPISecret)),
		},
		string(AppSecretKeySmtpSecret): &graphql.Field{
			Type: smtpSecret,
		},
		string(AppSecretKeyOauthClientSecrets): &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(oauthClientSecretItem)),
		},
		string(AppSecretKeyBotProtectionProviderSecret): &graphql.Field{
			Type: botProtectionProviderSecret,
		},
		string(AppSecretKeySAMLIdpSigningSecrets): &graphql.Field{
			Type: samlIdpSigningSecrets,
		},
		string(AppSecretKeySAMLSpSigningSecrets): &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(samlSpSigningSecret)),
		},
		string(AppSecretKeySMSProviderSecrets): &graphql.Field{
			Type: smsProviderSecret,
		},
		string(AppSecretKeyTelemetryAuditLogStreamSecrets): &graphql.Field{
			Type: telemetryAuditLogStreamSecrets,
		},
	},
})

var appSecretKey = graphql.NewEnum(graphql.EnumConfig{
	Name: "AppSecretKey",
	Values: graphql.EnumValueConfigMap{
		"OAUTH_SSO_PROVIDER_CLIENT_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeyOauthSSOProviderClientSecrets,
		},
		"WEBHOOK_SECRET": &graphql.EnumValueConfig{
			Value: AppSecretKeyWebhookSecret,
		},
		"ADMIN_API_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeyAdminAPISecrets,
		},
		"SMTP_SECRET": &graphql.EnumValueConfig{
			Value: AppSecretKeySmtpSecret,
		},
		"OAUTH_CLIENT_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeyOauthClientSecrets,
		},
		"BOT_PROTECTION_PROVIDER_SECRET": &graphql.EnumValueConfig{
			Value: AppSecretKeyBotProtectionProviderSecret,
		},
		"SAML_IDP_SIGNING_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeySAMLIdpSigningSecrets,
		},
		"SAML_SP_SIGNING_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeySAMLSpSigningSecrets,
		},
		"SMS_PROVIDER_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeySMSProviderSecrets,
		},
		"TELEMETRY_AUDIT_LOG_STREAM_SECRETS": &graphql.EnumValueConfig{
			Value: AppSecretKeyTelemetryAuditLogStreamSecrets,
		},
	},
})

var effectiveSecretConfig = graphql.NewObject(graphql.ObjectConfig{
	Name:        "EffectiveSecretConfig",
	Description: "Effective secret config",
	Fields: graphql.Fields{
		"oauthSSOProviderDemoSecrets": &graphql.Field{
			Type: graphql.NewList(graphql.NewNonNull(oauthSSOProviderDemoSecretItem)),
		},
	},
})

var oauthSSOProviderDemoSecretItem = graphql.NewObject(graphql.ObjectConfig{
	Name:        "OAuthSSOProviderDemoSecretItem",
	Description: "OAuth SSO Provider demo secret item",
	Fields: graphql.Fields{
		"type": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

// Each field generates only its own flow, from the *config.AppConfig source.
var generatedAuthenticationFlows = graphql.NewObject(graphql.ObjectConfig{
	Name:        "GeneratedAuthenticationFlows",
	Description: "The authentication flow of each type that Authgear generates from the app's settings",
	Fields: graphql.Fields{
		"signupFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowSignupFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return declarative.GenerateSignupFlowConfig(p.Source.(*config.AppConfig)), nil
			},
		},
		"loginFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowLoginFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return declarative.GenerateLoginFlowConfig(p.Source.(*config.AppConfig)), nil
			},
		},
		"signupLoginFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowSignupLoginFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return declarative.GenerateSignupLoginFlowConfig(p.Source.(*config.AppConfig)), nil
			},
		},
		"reauthFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowReauthFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return declarative.GenerateReauthFlowConfig(p.Source.(*config.AppConfig)), nil
			},
		},
		"accountRecoveryFlow": &graphql.Field{
			Description: "Null when the app's settings give no way to recover an account.",
			Type:        AuthenticationFlowAccountRecoveryFlow,
			Resolve: func(p graphql.ResolveParams) (any, error) {
				flow := declarative.GenerateAccountRecoveryFlowConfigIfRecoverable(p.Source.(*config.AppConfig))
				// Return an untyped nil so that a nil flow resolves to null.
				if flow == nil {
					return nil, nil
				}
				return flow, nil
			},
		},
	},
})

var secretKeyToConfigKeyMap map[AppSecretKey][]config.SecretKey = map[AppSecretKey][]config.SecretKey{
	AppSecretKeyOauthSSOProviderClientSecrets:  {config.OAuthSSOProviderCredentialsKey},
	AppSecretKeyWebhookSecret:                  {config.WebhookKeyMaterialsKey},
	AppSecretKeyAdminAPISecrets:                {config.AdminAPIAuthKeyKey},
	AppSecretKeySmtpSecret:                     {config.SMTPServerCredentialsKey},
	AppSecretKeyOauthClientSecrets:             {config.OAuthClientCredentialsKey},
	AppSecretKeyBotProtectionProviderSecret:    {config.BotProtectionProviderCredentialsKey},
	AppSecretKeySMSProviderSecrets:             {config.TwilioCredentialsKey, config.CustomSMSProviderConfigKey},
	AppSecretKeyTelemetryAuditLogStreamSecrets: {config.TelemetryAuditLogStreamDatadogCredentialsKey},
}

const typeApp = "App"

var nodeApp = node(
	graphql.NewObject(graphql.ObjectConfig{
		Name:        typeApp,
		Description: "Authgear app",
		Interfaces: []*graphql.Interface{
			nodeDefs.NodeInterface,
		},
		Fields: graphql.Fields{
			"id": relay.GlobalIDField(typeApp, func(obj any, info graphql.ResolveInfo, ctx context.Context) (string, error) {
				return obj.(*model.App).ID, nil
			}),
			"resources": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(appResource))),
				Args: graphql.FieldConfigArgument{
					"paths": &graphql.ArgumentConfig{
						Type: graphql.NewList(graphql.NewNonNull(graphql.String)),
					},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					var paths []string
					if argPaths, ok := p.Args["paths"]; ok {
						for _, path := range argPaths.([]any) {
							path := path.(string)
							// Note we do not block direct access to authgear.yaml
							if path == configsource.AuthgearSecretYAML {
								return nil, errors.New("direct access on authgear.secrets.yaml is disallowed")
							}
							paths = append(paths, path)
						}
					}

					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					appResMgr := gqlCtx.AppResMgrFactory.NewManagerWithAppContext(app.Context)
					if len(paths) == 0 {
						return []*model.AppResource{}, nil
					}
					descriptedPaths, err := appResMgr.AssociateDescriptor(paths...)
					if err != nil {
						return nil, err
					}

					var appRes []*model.AppResource
					for _, p := range descriptedPaths {
						appRes = append(appRes, &model.AppResource{
							Context:        app.Context,
							DescriptedPath: resource.DescriptedPath(p),
						})
					}
					return appRes, nil
				},
			},
			"rawAppConfig": &graphql.Field{
				Type: graphql.NewNonNull(AppConfig),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					config, _, err := gqlCtx.AppService.LoadRawAppConfig(ctx, app)
					return config, err
				},
			},
			"rawAppConfigChecksum": &graphql.Field{
				Type: graphql.NewNonNull(graphql.String),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					_, checksum, err := gqlCtx.AppService.LoadRawAppConfig(ctx, app)
					return checksum, err
				},
			},
			"secretConfig": &graphql.Field{
				Type: graphql.NewNonNull(secretConfig),
				Args: graphql.FieldConfigArgument{
					"token": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					var token string
					if tokenRaw, ok := p.Args["token"]; ok {
						if t, ok := tokenRaw.(string); ok {
							token = t
						}
					}
					app := p.Source.(*model.App)
					sessionInfo := session.GetValidSessionInfo(ctx)
					if sessionInfo == nil {
						return nil, Unauthenticated.New("only authenticated users can view app secret")
					}

					secretConfig, _, err := gqlCtx.AppService.LoadAppSecretConfig(ctx, app, sessionInfo, token)
					if err != nil {
						return nil, err
					}

					return secretConfig, nil
				},
			},
			"secretConfigChecksum": &graphql.Field{
				Type: graphql.NewNonNull(graphql.String),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					var token string
					if tokenRaw, ok := p.Args["token"]; ok {
						if t, ok := tokenRaw.(string); ok {
							token = t
						}
					}
					app := p.Source.(*model.App)
					sessionInfo := session.GetValidSessionInfo(ctx)
					if sessionInfo == nil {
						return nil, Unauthenticated.New("only authenticated users can view app secret checksum")
					}

					_, checksum, err := gqlCtx.AppService.LoadAppSecretConfig(ctx, app, sessionInfo, token)
					if err != nil {
						return nil, err
					}
					return checksum, nil
				},
			},
			"effectiveSecretConfig": &graphql.Field{
				Type: graphql.NewNonNull(effectiveSecretConfig),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					sessionInfo := session.GetValidSessionInfo(ctx)
					if sessionInfo == nil {
						return nil, Unauthenticated.New("only authenticated users can view app secret")
					}
					effectiveSecretConfig, err := gqlCtx.AppService.LoadEffectiveSecretConfig(ctx, app)
					if err != nil {
						return nil, err
					}
					return effectiveSecretConfig, nil
				},
			},
			"effectiveAppConfig": &graphql.Field{
				Type: graphql.NewNonNull(AppConfig),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return p.Source.(*model.App).Context.Config.AppConfig, nil
				},
			},
			"effectiveFeatureConfig": &graphql.Field{
				Type: graphql.NewNonNull(FeatureConfig),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return model.NewPortalFeatureConfig(p.Source.(*model.App).Context.Config.FeatureConfig), nil
				},
			},
			"generatedAuthenticationFlows": &graphql.Field{
				Description: "The authentication flows generated from the app's settings. A custom flow named \"default\" replaces the generated flow of its type.",
				Type:        graphql.NewNonNull(generatedAuthenticationFlows),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return p.Source.(*model.App).Context.Config.AppConfig, nil
				},
			},
			"standardAuthenticationFlows": &graphql.Field{
				Description: "The standard authentication flows generated from the given app config and options.",
				Type:        graphql.NewNonNull(standardAuthenticationFlows),
				Args:        standardAuthenticationFlowsArgs,
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return resolveStandardAuthenticationFlows(p.Context, p.Args)
				},
			},
			"usage": &graphql.Field{
				Type: usage,
				Args: graphql.FieldConfigArgument{
					"date": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.DateTime),
					},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					appID := p.Source.(*model.App).ID
					date := p.Args["date"].(time.Time)

					usage, err := gqlCtx.UsageService.GetUsage(ctx, appID, date)
					if err != nil {
						return nil, err
					}

					return usage, nil
				},
			},
			"planName": &graphql.Field{
				Type: graphql.NewNonNull(graphql.String),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return p.Source.(*model.App).Context.PlanName, nil
				},
			},
			"subscriptionUsage": &graphql.Field{
				Type: subscriptionUsage,
				Args: graphql.FieldConfigArgument{
					"date": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.DateTime),
					},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					appID := p.Source.(*model.App).ID
					planName := p.Source.(*model.App).Context.PlanName
					date := p.Args["date"].(time.Time)

					plans, err := gqlCtx.StripeService.FetchSubscriptionPlans(ctx)
					if err != nil {
						return nil, err
					}

					subscriptionUsage, err := gqlCtx.SubscriptionService.GetSubscriptionUsage(ctx, appID, planName, date, plans)
					if err != nil {
						return nil, err
					}

					return subscriptionUsage, nil
				},
			},
			"subscription": &graphql.Field{
				Type: subscription,
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					appID := p.Source.(*model.App).ID

					subscription, err := gqlCtx.SubscriptionService.GetSubscription(ctx, appID)
					if errors.Is(err, service.ErrSubscriptionNotFound) {
						return nil, nil
					} else if err != nil {
						return nil, err
					}

					return subscription, nil
				},
			},
			"isProcessingSubscription": &graphql.Field{
				Type: graphql.NewNonNull(graphql.Boolean),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					appID := p.Source.(*model.App).ID
					customerID, err := gqlCtx.SubscriptionService.GetLastProcessingCustomerID(ctx, appID)
					if err != nil {
						return nil, err
					}

					return customerID != nil, nil
				},
			},
			"lastStripeError": &graphql.Field{
				Type: StripeError,
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					appID := p.Source.(*model.App).ID
					customerID, err := gqlCtx.SubscriptionService.GetLastProcessingCustomerID(ctx, appID)
					if err != nil {
						return nil, err
					}
					if customerID == nil {
						return nil, err
					}

					stripeError, err := gqlCtx.StripeService.GetLastPaymentError(ctx, *customerID)
					if err != nil {
						return nil, err
					}

					return stripeError, nil
				},
			},
			"domains": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(domain))),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					domains, err := gqlCtx.DomainService.ListDomains(ctx, app.ID)
					if err != nil {
						return nil, err
					}

					ids := make([]any, len(domains))
					for i, domain := range domains {
						id := domain.ID
						ids[i] = id
						gqlCtx.Domains.Prime(id, domain)
					}

					return gqlCtx.Domains.LoadMany(ctx, ids).Value, nil
				},
			},
			"collaborators": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(collaborator))),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					collaborators, err := gqlCtx.CollaboratorService.ListCollaborators(ctx, app.ID)
					if err != nil {
						return nil, err
					}

					ids := make([]any, len(collaborators))
					for i, collaborator := range collaborators {
						id := collaborator.ID
						ids[i] = id
						gqlCtx.Collaborators.Prime(id, collaborator)
					}

					return gqlCtx.Collaborators.LoadMany(ctx, ids).Value, nil
				},
			},
			"viewer": &graphql.Field{
				Type: graphql.NewNonNull(collaborator),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)

					sessionInfo := session.GetValidSessionInfo(ctx)
					if sessionInfo == nil {
						return nil, Unauthenticated.New("only authenticated users can query app viewer")
					}

					app := p.Source.(*model.App)
					collaborator, err := gqlCtx.CollaboratorService.GetCollaboratorByAppAndUser(ctx, app.ID, sessionInfo.UserID)
					if err != nil {
						return nil, err
					}

					return gqlCtx.Collaborators.Load(ctx, collaborator.ID).Value, nil
				},
			},
			"collaboratorInvitations": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(collaboratorInvitation))),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)
					invitations, err := gqlCtx.CollaboratorService.ListInvitations(ctx, app.ID)
					if err != nil {
						return nil, err
					}

					ids := make([]any, len(invitations))
					for i, invitation := range invitations {
						id := invitation.ID
						ids[i] = id
						gqlCtx.CollaboratorInvitations.Prime(id, invitation)
					}

					return gqlCtx.CollaboratorInvitations.LoadMany(ctx, ids).Value, nil
				},
			},
			"tutorialStatus": &graphql.Field{
				Type: graphql.NewNonNull(tutorialStatus),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)

					entry, err := gqlCtx.TutorialService.Get(ctx, app.ID)
					if err != nil {
						return nil, err
					}

					return entry, nil
				},
			},
			"samlIdpEntityID": &graphql.Field{
				Type: graphql.NewNonNull(graphql.String),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					ctx := p.Context
					gqlCtx := GQLContext(ctx)
					app := p.Source.(*model.App)

					samlIdpEntityID := gqlCtx.AppService.RenderSAMLEntityID(app.ID)

					return samlIdpEntityID, nil
				},
			},
		},
	}),
	&model.App{},
	func(ctx context.Context, id string) (any, error) {
		gqlCtx := GQLContext(ctx)
		// return nil without error for both inaccessible / not found apps
		_, err := gqlCtx.AuthzService.CheckAccessOfViewer(ctx, id)
		if err != nil {
			return nil, nil
		}
		return gqlCtx.Apps.Load(ctx, id).Value, nil
	},
)
