package internal

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"sigs.k8s.io/yaml"

	runtimeresource "github.com/authgear/authgear-server"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/globaldb"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
	"github.com/authgear/authgear-server/pkg/util/checksum"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/resource"
)

type SetupMCPOptions struct {
	DatabaseURL                string
	DatabaseSchema             string
	AppCustomResourceDirectory string
	AppID                      string
	PortalOrigin               string
}

type UpsertResult string

const (
	UpsertResultCreated UpsertResult = "created"
	UpsertResultUpdated UpsertResult = "updated"
	UpsertResultNoop    UpsertResult = "noop"
)

type SetupMCPResult struct {
	ResourceURI string
	Resource    UpsertResult
	// Scopes is in the order of portalmcp.AllScopes.
	Scopes      []UpsertResult
	CIMDEnabled UpsertResult
}

// SetupMCP makes the portal's Authgear project match the state
// docs/specs/portal-mcp.md § Registering the MCP resource describes.
// It is safe to re-run.
func SetupMCP(ctx context.Context, opts SetupMCPOptions) (*SetupMCPResult, error) {
	resourceURI, err := mcpResourceURI(opts.PortalOrigin)
	if err != nil {
		return nil, err
	}

	pool := db.NewPool()
	src := newDatabaseConfigSource(opts, pool)
	if err := src.Open(ctx); err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()

	result := &SetupMCPResult{ResourceURI: resourceURI}
	err = src.ResolveContext(ctx, opts.AppID, func(ctx context.Context, appCtx *config.AppContext) error {
		creds, ok := appCtx.Config.SecretConfig.LookupData(config.DatabaseCredentialsKey).(*config.DatabaseCredentials)
		if !ok {
			return fmt.Errorf("project %s has no database credentials", opts.AppID)
		}

		handle := appdb.NewHandle(pool, config.NewDefaultDatabaseEnvironmentConfig(), creds)
		cmds := &resourcescope.Commands{
			Store: &resourcescope.Store{
				SQLBuilder:  appdb.NewSQLBuilderApp(creds, config.AppID(opts.AppID)),
				SQLExecutor: appdb.NewSQLExecutor(handle),
				Clock:       clock.NewSystemClock(),
			},
		}
		err := handle.WithTx(ctx, func(ctx context.Context) error {
			var err error
			result.Resource, result.Scopes, err = upsertMCPResource(ctx, cmds, resourceURI)
			return err
		})
		if err != nil {
			return err
		}

		result.CIMDEnabled, err = enableCIMD(ctx, src, opts.AppID, appCtx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func mcpResourceURI(portalOrigin string) (string, error) {
	u, err := url.Parse(portalOrigin)
	if err != nil {
		return "", fmt.Errorf("invalid portal origin: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid portal origin: scheme must be http or https: %q", portalOrigin)
	}
	if u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid portal origin: must be scheme://host[:port]: %q", portalOrigin)
	}
	origin := (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
	return portalmcp.ResourceURI(origin), nil
}

func newDatabaseConfigSource(opts SetupMCPOptions, pool *db.Pool) *configsource.Database {
	creds := &config.GlobalDatabaseCredentialsEnvironmentConfig{
		DatabaseURL:    opts.DatabaseURL,
		DatabaseSchema: opts.DatabaseSchema,
	}
	dbEnv := config.NewDefaultDatabaseEnvironmentConfig()
	sqlBuilder := globaldb.NewSQLBuilder(creds)
	return &configsource.Database{
		BaseResources: resource.NewManagerWithDir(resource.NewManagerWithDirOptions{
			Registry:              resource.DefaultRegistry,
			BuiltinResourceFS:     runtimeresource.EmbedFS_resources_authgear,
			BuiltinResourceFSRoot: runtimeresource.RelativePath_resources_authgear,
			CustomResourceDir:     opts.AppCustomResourceDirectory,
		}),
		Config:                   &configsource.Config{Type: configsource.TypeDatabase},
		Clock:                    clock.NewSystemClock(),
		ConfigSourceStoreFactory: configsource.NewConfigSourceStoreStoreFactory(sqlBuilder),
		PlanStoreFactory:         configsource.NewPlanStoreStoreFactory(sqlBuilder),
		DatabaseHandleFactory:    configsource.NewDatabaseHandleFactory(pool, creds, dbEnv),
		DatabaseCredentials:      creds,
		DatabaseConfig:           dbEnv,
		ResolveAppIDType:         configsource.ResolveAppIDTypePath,
	}
}

func allowAllClientCategories() *model.AccessPolicyPatch {
	t := true
	return &model.AccessPolicyPatch{
		AllowStaticFirstPartyClientAccess:  &t,
		AllowStaticThirdPartyClientAccess:  &t,
		AllowDynamicFirstPartyClientAccess: &t,
		AllowDynamicThirdPartyClientAccess: &t,
	}
}

func allowsAllClientCategories(p model.AccessPolicy) bool {
	return p.AllowStaticFirstPartyClientAccess &&
		p.AllowStaticThirdPartyClientAccess &&
		p.AllowDynamicFirstPartyClientAccess &&
		p.AllowDynamicThirdPartyClientAccess
}

// upsertMCPResource never sets a name or a description; the spec's target
// state does not include them.
func upsertMCPResource(ctx context.Context, cmds *resourcescope.Commands, resourceURI string) (UpsertResult, []UpsertResult, error) {
	var resourceResult UpsertResult
	r, err := cmds.GetResourceByURI(ctx, resourceURI)
	switch {
	case errors.Is(err, resourcescope.ErrResourceNotFound):
		r, err = cmds.CreateResource(ctx, &resourcescope.NewResourceOptions{
			URI:          resourcescope.NewResourceURIWithoutValidation(resourceURI),
			AccessPolicy: allowAllClientCategories(),
		})
		if err != nil {
			return "", nil, err
		}
		resourceResult = UpsertResultCreated
	case err != nil:
		return "", nil, err
	case allowsAllClientCategories(r.AccessPolicy):
		resourceResult = UpsertResultNoop
	default:
		_, err = cmds.UpdateResource(ctx, &resourcescope.UpdateResourceOptions{
			ResourceURI:  resourceURI,
			AccessPolicy: allowAllClientCategories(),
		})
		if err != nil {
			return "", nil, err
		}
		resourceResult = UpsertResultUpdated
	}

	scopeResults := make([]UpsertResult, 0, len(portalmcp.AllScopes))
	for _, scope := range portalmcp.AllScopes {
		s, err := cmds.Store.GetResourceScope(ctx, r.ID, scope)
		switch {
		case errors.Is(err, resourcescope.ErrScopeNotFound):
			_, err = cmds.CreateScope(ctx, resourceURI, &resourcescope.NewScopeOptions{
				Scope:        resourcescope.NewScope(ctx, scope),
				AccessPolicy: allowAllClientCategories(),
			})
			if err != nil {
				return "", nil, err
			}
			scopeResults = append(scopeResults, UpsertResultCreated)
		case err != nil:
			return "", nil, err
		case allowsAllClientCategories(s.AccessPolicy):
			scopeResults = append(scopeResults, UpsertResultNoop)
		default:
			_, err = cmds.UpdateScope(ctx, &resourcescope.UpdateScopeOptions{
				ResourceURI:  resourceURI,
				Scope:        scope,
				AccessPolicy: allowAllClientCategories(),
			})
			if err != nil {
				return "", nil, err
			}
			scopeResults = append(scopeResults, UpsertResultUpdated)
		}
	}

	return resourceResult, scopeResults, nil
}

func enableCIMD(ctx context.Context, src *configsource.Database, appID string, appCtx *config.AppContext) (UpsertResult, error) {
	result, err := appCtx.Resources.Read(ctx, configsource.AppConfig, resource.AppFile{Path: configsource.AuthgearYAML})
	if err != nil {
		return "", err
	}

	original := result.([]byte)
	out, changed, err := setCIMDEnabled(original)
	if err != nil {
		return "", err
	}
	if !changed {
		return UpsertResultNoop, nil
	}

	if _, err := config.Parse(ctx, out); err != nil {
		return "", fmt.Errorf("authgear.yaml with CIMD enabled is invalid: %w", err)
	}

	err = src.UpdateDatabaseSource(ctx, appID, []*resource.ResourceFile{
		{
			Location: resource.Location{Path: configsource.AuthgearYAML},
			Data:     out,
		},
	}, map[string]string{
		configsource.AuthgearYAML: checksum.CRC32IEEEInHex(original),
	})
	if err != nil {
		return "", err
	}
	return UpsertResultUpdated, nil
}

// setCIMDEnabled sets oauth.client_id_metadata_document.enabled to true.
func setCIMDEnabled(authgearYAML []byte) (out []byte, changed bool, err error) {
	var m map[string]any
	if err := yaml.Unmarshal(authgearYAML, &m); err != nil {
		return nil, false, err
	}

	child := func(parent map[string]any, key string) (map[string]any, error) {
		v, ok := parent[key]
		if !ok || v == nil {
			c := map[string]any{}
			parent[key] = c
			return c, nil
		}
		c, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("authgear.yaml: %s is not an object", key)
		}
		return c, nil
	}

	oauth, err := child(m, "oauth")
	if err != nil {
		return nil, false, err
	}
	cimd, err := child(oauth, "client_id_metadata_document")
	if err != nil {
		return nil, false, err
	}
	if enabled, _ := cimd["enabled"].(bool); enabled {
		return authgearYAML, false, nil
	}
	cimd["enabled"] = true

	out, err = yaml.Marshal(m)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}
