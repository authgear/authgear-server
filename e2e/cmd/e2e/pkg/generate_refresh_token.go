package e2e

import (
	"context"
	"errors"
	"time"

	"github.com/lib/pq"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/lib/deps"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	oauthpq "github.com/authgear/authgear-server/pkg/lib/oauth/pq"
	oauthredis "github.com/authgear/authgear-server/pkg/lib/oauth/redis"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	"github.com/authgear/authgear-server/pkg/lib/session"
	"github.com/authgear/authgear-server/pkg/lib/session/access"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/uuid"
)

// isUniqueViolation reports whether err is a Postgres unique_violation (23505).
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

const refreshTokenLifetime = 30 * 24 * time.Hour

// GenerateRefreshToken creates an offline grant for userID and clientID.
// scopes defaults to openid, offline_access and full-access. When resourceURI
// is given, the grant is bound to that Resource, as if it was authorized with
// the resource parameter.
func (c *End2End) GenerateRefreshToken(ctx context.Context, appID, userID, clientID, resourceURI string, scopes []string) (string, error) {
	cfg, err := LoadConfigFromEnv()
	if err != nil {
		return "", err
	}
	cfg.ConfigSource = &configsource.Config{
		Type:  configsource.TypeDatabase,
		Watch: false,
	}

	ctx, p, err := deps.NewRootProvider(
		ctx,
		cfg.EnvironmentConfig,
		cfg.ConfigSource,
		cfg.CustomResourceDirectory,
	)
	if err != nil {
		return "", err
	}

	configSrcController := newConfigSourceController(p)
	err = configSrcController.Open(ctx)
	if err != nil {
		return "", err
	}
	defer configSrcController.Close()

	var encodedToken string

	err = configSrcController.ResolveContext(ctx, appID, func(ctx context.Context, appCtx *config.AppContext) error {
		_, appProvider := p.NewAppProvider(ctx, appCtx)

		appCfg := appCtx.Config.AppConfig
		secretConfig := appCtx.Config.SecretConfig
		appIDCfg := appCfg.ID
		clk := clock.NewSystemClock()
		now := clk.NowUTC()

		dbCredentials := deps.ProvideDatabaseCredentials(secretConfig)
		sqlBuilderApp := appdb.NewSQLBuilderApp(dbCredentials, appIDCfg)
		sqlExecutor := appdb.NewSQLExecutor(appProvider.AppDatabase)
		authzStore := &oauthpq.AuthorizationStore{
			SQLBuilder:  sqlBuilderApp,
			SQLExecutor: sqlExecutor,
		}

		if len(scopes) == 0 {
			scopes = []string{oauth.ScopeOpenID, oauth.OfflineAccess, oauth.FullAccessScope}
		}
		resourceStore := &resourcescope.Store{
			SQLBuilder:  sqlBuilderApp,
			SQLExecutor: sqlExecutor,
			Clock:       clk,
		}

		var authz *oauth.Authorization
		getOrCreate := func() error {
			return appProvider.AppDatabase.WithTx(ctx, func(ctx context.Context) error {
				var resourceID string
				if resourceURI != "" {
					resource, err := resourceStore.GetResourceByURI(ctx, resourceURI)
					if err != nil {
						return err
					}
					resourceID = resource.ID
				}

				existing, err := authzStore.Get(ctx, userID, clientID)
				if err != nil && !errors.Is(err, oauth.ErrAuthorizationNotFound) {
					return err
				}
				if existing != nil {
					authz = existing
					if !authz.IsAuthorized(resourceID, scopes) {
						authz = authz.WithScopesAdded(resourceID, scopes)
						authz.UpdatedAt = now
						return authzStore.UpdateScopes(ctx, authz)
					}
					return nil
				}
				authz = (&oauth.Authorization{
					ID:        uuid.New(),
					AppID:     string(appIDCfg),
					ClientID:  clientID,
					UserID:    userID,
					CreatedAt: now,
					UpdatedAt: now,
				}).WithScopesAdded(resourceID, scopes)
				return authzStore.Create(ctx, authz)
			})
		}
		err := getOrCreate()
		if err != nil && isUniqueViolation(err) {
			// Lost a Get-then-Create race to a concurrent call for the same
			// (app, user, client) e.g. when e2e tests share an actor across
			// parallel test cases. By the time Postgres reports the unique
			// violation, the winning transaction has already committed, so a
			// retry will find the row via Get.
			authz = nil
			err = getOrCreate()
		}
		if err != nil {
			return err
		}

		rawToken := oauth.GenerateToken()
		tokenHash := oauth.HashToken(rawToken)

		refreshToken := oauth.OfflineGrantRefreshToken{
			InitialTokenHash: tokenHash,
			ClientID:         clientID,
			CreatedAt:        now,
			Scopes:           scopes,
			AuthorizationID:  authz.ID,
			AccessInfo:       &access.Info{},
			ResourceURI:      resourceURI,
		}

		accessEvent := access.NewEvent(now, httputil.RemoteIP(""), httputil.UserAgentString(""))
		grantID := uuid.New()
		offlineGrant := &oauth.OfflineGrant{
			AppID:           string(appIDCfg),
			ID:              grantID,
			InitialClientID: clientID,
			CreatedAt:       now,
			AuthenticatedAt: now,
			Attrs: session.Attrs{
				UserID: userID,
				Claims: map[model.ClaimName]any{},
			},
			AccessInfo: access.Info{
				InitialAccess: accessEvent,
				LastAccess:    accessEvent,
			},
			RefreshTokens: []oauth.OfflineGrantRefreshToken{refreshToken},

			ExpireAtForResolvedSession: now.Add(refreshTokenLifetime),
		}
		// Deprecated fields kept for backward compatibility with MatchCurrentHash.
		// They describe a grant without a resource, and ToSession matches them
		// before RefreshTokens, so a resource-bound grant must leave them unset.
		if resourceURI == "" {
			offlineGrant.Deprecated_AuthorizationID = authz.ID
			offlineGrant.Deprecated_Scopes = scopes
			offlineGrant.Deprecated_TokenHash = tokenHash
		}

		redisStore := &oauthredis.Store{
			Redis: appProvider.Redis,
			AppID: appIDCfg,
			Clock: clk,
		}

		if err := redisStore.CreateOfflineGrant(ctx, offlineGrant); err != nil {
			return err
		}

		encodedToken = oauth.EncodeRefreshToken(rawToken, grantID)
		return nil
	})
	if err != nil {
		return "", err
	}

	return encodedToken, nil
}
