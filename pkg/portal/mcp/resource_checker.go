package mcp

import (
	"context"
	"errors"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/deps"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

// ResourceChecker tells whether `mcp setup` has registered the MCP resource
// for this portal's origin. Until it has, no client can get a token for it.
type ResourceChecker struct {
	AuthgearConfig            *portalconfig.AuthgearConfig
	HTTPOrigin                httputil.HTTPOrigin
	Apps                      AppService
	Database                  *db.Pool
	DatabaseEnvironmentConfig *config.DatabaseEnvironmentConfig
	Clock                     clock.Clock
}

func (c *ResourceChecker) IsResourceRegistered(ctx context.Context) (bool, error) {
	authgearApp, err := c.Apps.Get(ctx, c.AuthgearConfig.AppID)
	if err != nil {
		return false, err
	}

	cfg := authgearApp.Context.Config
	creds := deps.ProvideDatabaseCredentials(cfg.SecretConfig)
	if creds == nil {
		return false, errors.New("portal's Authgear project has no database credentials")
	}
	handle := appdb.NewHandle(c.Database, c.DatabaseEnvironmentConfig, creds)
	store := &resourcescope.Store{
		SQLBuilder:  appdb.NewSQLBuilderApp(creds, cfg.AppConfig.ID),
		SQLExecutor: appdb.NewSQLExecutor(handle),
		Clock:       c.Clock,
	}

	err = handle.ReadOnly(ctx, func(ctx context.Context) error {
		_, err := store.GetResourceByURI(ctx, ResourceURI(string(c.HTTPOrigin)))
		return err
	})
	switch {
	case errors.Is(err, resourcescope.ErrResourceNotFound):
		return false, nil
	case err != nil:
		return false, err
	}
	return true, nil
}
