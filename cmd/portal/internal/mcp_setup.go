package internal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"

	"go.yaml.in/yaml/v3"

	runtimeresource "github.com/authgear/authgear-server"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/globaldb"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
	"github.com/authgear/authgear-server/pkg/portal/service"
	"github.com/authgear/authgear-server/pkg/util/checksum"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/resource"
)

type SetupMCPOptions struct {
	DatabaseURL                string
	DatabaseSchema             string
	AppCustomResourceDirectory string
	ConfigSourceType           string
	ConfigSourceDirectory      string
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
	controller, err := newConfigSourceController(opts, pool)
	if err != nil {
		return nil, err
	}
	if err := controller.Open(ctx); err != nil {
		return nil, err
	}
	defer func() { _ = controller.Close() }()

	configService := &service.ConfigService{
		Controller:   controller,
		ConfigSource: controller.GetConfigSource(),
	}

	result := &SetupMCPResult{ResourceURI: resourceURI}
	err = configService.ResolveContext(ctx, opts.AppID, func(ctx context.Context, appCtx *config.AppContext) error {
		// local_fs ignores the requested app ID and serves its only project.
		if string(appCtx.Config.AppConfig.ID) != opts.AppID {
			return fmt.Errorf("config source serves project %s, not %s", appCtx.Config.AppConfig.ID, opts.AppID)
		}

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

		result.CIMDEnabled, err = enableCIMD(ctx, configService, opts.AppID, appCtx)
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

// newConfigSourceController builds the config source the portal server builds
// for the same CONFIG_SOURCE_TYPE and CONFIG_SOURCE_DIRECTORY.
func newConfigSourceController(opts SetupMCPOptions, pool *db.Pool) (*configsource.Controller, error) {
	cfg := &configsource.Config{
		Type:      configsource.Type(opts.ConfigSourceType),
		Directory: opts.ConfigSourceDirectory,
	}
	if !slices.Contains(configsource.Types, cfg.Type) {
		return nil, fmt.Errorf("invalid config source type: %q", opts.ConfigSourceType)
	}
	if cfg.Type == configsource.TypeLocalFS && cfg.Directory == "" {
		return nil, fmt.Errorf("config-source-directory is required for the %s config source", configsource.TypeLocalFS)
	}

	baseResources := resource.NewManagerWithDir(resource.NewManagerWithDirOptions{
		Registry:              resource.DefaultRegistry,
		BuiltinResourceFS:     runtimeresource.EmbedFS_resources_authgear,
		BuiltinResourceFSRoot: runtimeresource.RelativePath_resources_authgear,
		CustomResourceDir:     opts.AppCustomResourceDirectory,
	})
	localFS := &configsource.LocalFS{
		BaseResources: baseResources,
		Config:        cfg,
	}

	creds := &config.GlobalDatabaseCredentialsEnvironmentConfig{
		DatabaseURL:    opts.DatabaseURL,
		DatabaseSchema: opts.DatabaseSchema,
	}
	dbEnv := config.NewDefaultDatabaseEnvironmentConfig()
	sqlBuilder := globaldb.NewSQLBuilder(creds)
	database := &configsource.Database{
		BaseResources:            baseResources,
		Config:                   cfg,
		Clock:                    clock.NewSystemClock(),
		ConfigSourceStoreFactory: configsource.NewConfigSourceStoreStoreFactory(sqlBuilder),
		PlanStoreFactory:         configsource.NewPlanStoreStoreFactory(sqlBuilder),
		DatabaseHandleFactory:    configsource.NewDatabaseHandleFactory(pool, creds, dbEnv),
		DatabaseCredentials:      creds,
		DatabaseConfig:           dbEnv,
		ResolveAppIDType:         configsource.ResolveAppIDTypePath,
	}

	return configsource.NewController(cfg, localFS, database), nil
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

// upsertMCPResource sets the scopes' descriptions, which the consent screen
// shows. It never sets the Resource's name or description; the spec's target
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
		description := portalmcp.ScopeDescriptions[scope]
		s, err := cmds.Store.GetResourceScope(ctx, r.ID, scope)
		switch {
		case errors.Is(err, resourcescope.ErrScopeNotFound):
			_, err = cmds.CreateScope(ctx, resourceURI, &resourcescope.NewScopeOptions{
				Scope:        resourcescope.NewScope(ctx, scope),
				Description:  &description,
				AccessPolicy: allowAllClientCategories(),
			})
			if err != nil {
				return "", nil, err
			}
			scopeResults = append(scopeResults, UpsertResultCreated)
		case err != nil:
			return "", nil, err
		case allowsAllClientCategories(s.AccessPolicy) && s.Description != nil && *s.Description == description:
			scopeResults = append(scopeResults, UpsertResultNoop)
		default:
			_, err = cmds.UpdateScope(ctx, &resourcescope.UpdateScopeOptions{
				ResourceURI:  resourceURI,
				Scope:        scope,
				NewDesc:      &description,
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

func enableCIMD(ctx context.Context, configService *service.ConfigService, appID string, appCtx *config.AppContext) (UpsertResult, error) {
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

	err = configService.UpdateResources(ctx, appID, []*resource.ResourceFile{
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
// It edits the YAML node tree, so that comments and key order survive; with
// the local_fs config source the file is hand-edited.
func setCIMDEnabled(authgearYAML []byte) (out []byte, changed bool, err error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(authgearYAML, &doc); err != nil {
		return nil, false, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false, fmt.Errorf("authgear.yaml is not an object")
	}

	oauth, err := mappingChild(doc.Content[0], "oauth")
	if err != nil {
		return nil, false, err
	}
	cimd, err := mappingChild(oauth, "client_id_metadata_document")
	if err != nil {
		return nil, false, err
	}

	if enabled := mappingValue(cimd, "enabled"); enabled == nil {
		cimd.Content = append(cimd.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "enabled"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"},
		)
	} else {
		var b bool
		if enabled.Decode(&b) == nil && b {
			return authgearYAML, false, nil
		}
		// Set fields in place, so that comments on the node survive.
		enabled.Kind, enabled.Tag, enabled.Value, enabled.Style, enabled.Content = yaml.ScalarNode, "!!bool", "true", 0, nil
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	enc.CompactSeqIndent()
	if err := enc.Encode(&doc); err != nil {
		return nil, false, err
	}
	if err := enc.Close(); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

func mappingValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// mappingChild returns the object at key, creating it when absent or null.
func mappingChild(parent *yaml.Node, key string) (*yaml.Node, error) {
	v := mappingValue(parent, key)
	switch {
	case v == nil:
		v = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		parent.Content = append(parent.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
		return v, nil
	case v.Kind == yaml.ScalarNode && v.Tag == "!!null":
		v.Kind, v.Tag, v.Value, v.Style = yaml.MappingNode, "!!map", "", 0
		return v, nil
	case v.Kind == yaml.MappingNode:
		return v, nil
	default:
		return nil, fmt.Errorf("authgear.yaml: %s is not an object", key)
	}
}
