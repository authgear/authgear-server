package service

import (
	"context"
	"errors"

	"github.com/authgear/authgear-server/pkg/lib/deps"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/oauthclient"
	"github.com/authgear/authgear-server/pkg/portal/model"
)

// resolveActorClientName returns the display name of clientID, a client of
// the portal's Authgear project. It reads the database directly, not
// through oauthclient.Resolver, because the portal has no Redis handle for
// that project's client cache.
func (s *AuditService) resolveActorClientName(ctx context.Context, authgearApp *model.App, clientID string) (string, error) {
	cfg := authgearApp.Context.Config
	if c, ok := cfg.AppConfig.OAuth.GetClient(clientID); ok {
		return c.Name, nil
	}

	if !oauthclient.IsDCRClientID(clientID) && !oauthclient.IsCIMDClientID(clientID, true) {
		return "", nil
	}

	creds := deps.ProvideDatabaseCredentials(cfg.SecretConfig)
	if creds == nil {
		return "", errors.New("portal's Authgear project has no database credentials")
	}
	handle := appdb.NewHandle(s.Database, s.DatabaseEnvironmentConfig, creds)
	store := &oauthclient.Store{
		SQLBuilder:  appdb.NewSQLBuilderApp(creds, cfg.AppConfig.ID),
		SQLExecutor: appdb.NewSQLExecutor(handle),
		Clock:       s.Clock,
		AppID:       cfg.AppConfig.ID,
	}

	var client *oauthclient.Client
	err := handle.ReadOnly(ctx, func(ctx context.Context) (err error) {
		client, err = store.GetClientByClientID(ctx, clientID)
		return err
	})
	switch {
	case errors.Is(err, oauthclient.ErrDynamicClientNotFound):
		return "", nil
	case err != nil:
		return "", err
	}

	if client.ClientName == nil {
		return "", nil
	}
	return *client.ClientName, nil
}
