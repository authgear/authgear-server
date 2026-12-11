package config

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	mathrand "math/rand"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"

	corerand "github.com/authgear/authgear-server/pkg/util/rand"
	"github.com/authgear/authgear-server/pkg/util/secrets"
)

type GenerateAppConfigOptions struct {
	AppID                       string
	PublicOrigin                string
	CookieDomain                string
	PhoneNumberValidationMethod LibphonenumberValidationMethod
}

func GenerateAppConfigFromOptions(opts *GenerateAppConfigOptions) *AppConfig {
	cfg := &AppConfig{
		ID:   AppID(opts.AppID),
		HTTP: &HTTPConfig{PublicOrigin: opts.PublicOrigin},
		UI: &UIConfig{
			SignupLoginFlowEnabled: true,
		},
	}
	if opts.CookieDomain != "" {
		cfg.HTTP.CookieDomain = &opts.CookieDomain
	}
	if opts.PhoneNumberValidationMethod != "" {
		cfg.UI.PhoneInput = &PhoneInputConfig{
			Validation: &PhoneInputValidationConfig{
				Implementation: PhoneInputValidationImplementationLibphonenumber,
				Libphonenumber: &PhoneInputValidationLibphonenumber{
					ValidationMethod: opts.PhoneNumberValidationMethod,
				},
			},
		}
	}
	return cfg
}

type GenerateOAuthClientConfigOptions struct {
	Name                  string
	ClientID              string
	ApplicationType       OAuthClientApplicationType
	RedirectURI           string
	PostLogoutRedirectURI string
}

func GenerateOAuthConfigFromOptions(opts *GenerateOAuthClientConfigOptions) (*OAuthClientConfig, error) {
	if opts.ApplicationType.IsConfidential() {
		return nil, errors.New("generating confidential clients is not supported")
	}

	clientID := opts.ClientID
	if clientID == "" {
		randomBytes := make([]byte, 8)
		corerand.SecureRand.Read(randomBytes)
		clientID = hex.EncodeToString(randomBytes)
	}

	cfg := &OAuthClientConfig{
		ClientID:            clientID,
		Name:                opts.Name,
		ApplicationType:     opts.ApplicationType,
		RedirectURIs:        []string{opts.RedirectURI},
		IssueJWTAccessToken: true,
		// Same defaults as the portal uses when creating a client.
		GrantTypes_do_not_use_directly: []string{"authorization_code", "refresh_token"},
		ResponseTypes:                  []string{"code", "none"},
	}

	if opts.PostLogoutRedirectURI != "" {
		cfg.PostLogoutRedirectURIs = []string{opts.PostLogoutRedirectURI}
	}

	return cfg, nil
}

type GenerateSecretConfigOptions struct {
	DatabaseURL           string
	DatabaseSchema        string
	ElasticsearchURL      string
	RedisURL              string
	AuditDatabaseURL      string
	AuditDatabaseSchema   string
	SearchDatabaseURL     string
	SearchDatabaseSchema  string
	AnalyticRedisURL      string
	SMTPServerCredentials *SMTPServerCredentials
}

func GenerateSecretConfigFromOptions(opts *GenerateSecretConfigOptions, createdAt time.Time, rng *mathrand.Rand) *SecretConfig {
	var items []SecretItem

	if opts.DatabaseURL != "" {
		items = append(items, SecretItem{
			Key: DatabaseCredentialsKey,
			Data: &DatabaseCredentials{
				DatabaseURL:    opts.DatabaseURL,
				DatabaseSchema: opts.DatabaseSchema,
			},
		})
	}
	if opts.AuditDatabaseURL != "" {
		items = append(items, SecretItem{
			Key: AuditDatabaseCredentialsKey,
			Data: &AuditDatabaseCredentials{
				DatabaseURL:    opts.AuditDatabaseURL,
				DatabaseSchema: opts.AuditDatabaseSchema,
			},
		})
	}
	if opts.SearchDatabaseURL != "" {
		items = append(items, SecretItem{
			Key: SearchDatabaseCredentialsKey,
			Data: &SearchDatabaseCredentials{
				DatabaseURL:    opts.SearchDatabaseURL,
				DatabaseSchema: opts.SearchDatabaseSchema,
			},
		})
	}
	if opts.ElasticsearchURL != "" {
		items = append(items, SecretItem{
			Key: ElasticsearchCredentialsKey,
			Data: &ElasticsearchCredentials{
				ElasticsearchURL: opts.ElasticsearchURL,
			},
		})
	}
	if opts.RedisURL != "" {
		items = append(items, SecretItem{
			Key: RedisCredentialsKey,
			Data: &RedisCredentials{
				RedisURL: opts.RedisURL,
			},
		})
	}
	if opts.AnalyticRedisURL != "" {
		items = append(items, SecretItem{
			Key: AnalyticRedisCredentialsKey,
			Data: &AnalyticRedisCredentials{
				RedisURL: opts.AnalyticRedisURL,
			},
		})
	}
	if opts.SMTPServerCredentials != nil {
		items = append(items, SecretItem{
			Key:  SMTPServerCredentialsKey,
			Data: opts.SMTPServerCredentials,
		})
	}

	items = append(items, SecretItem{
		Key:  OAuthKeyMaterialsKey,
		Data: &OAuthKeyMaterials{Set: wrapInSet(secrets.GenerateRSAKey(createdAt, rng))},
	})

	items = append(items, SecretItem{
		Key:  CSRFKeyMaterialsKey,
		Data: &CSRFKeyMaterials{Set: wrapInSet(secrets.GenerateOctetKeyForSig(createdAt, rng))},
	})

	items = append(items, SecretItem{
		Key:  WebhookKeyMaterialsKey,
		Data: &WebhookKeyMaterials{Set: wrapInSet(secrets.GenerateOctetKeyForSig(createdAt, rng))},
	})

	items = append(items, SecretItem{
		Key:  AdminAPIAuthKeyKey,
		Data: &AdminAPIAuthKey{Set: wrapInSet(secrets.GenerateRSAKey(createdAt, rng))},
	})

	items = append(items, SecretItem{
		Key:  ImagesKeyMaterialsKey,
		Data: &ImagesKeyMaterials{Set: wrapInSet(secrets.GenerateOctetKeyForSig(createdAt, rng))},
	})

	marshalSecretData(items)
	return &SecretConfig{Secrets: items}
}

func marshalSecretData(items []SecretItem) {
	for i, item := range items {
		data, err := json.Marshal(item.Data)
		if err != nil {
			panic(err)
		}

		item.RawData = data
		items[i] = item
	}
}

func wrapInSet(jwkKey jwk.Key) jwk.Set {
	keySet := jwk.NewSet()
	_ = keySet.AddKey(jwkKey)
	return keySet
}
