package siteadmin

import (
	"github.com/google/wire"

	adminauthz "github.com/authgear/authgear-server/pkg/lib/admin/authz"
	"github.com/authgear/authgear-server/pkg/lib/analytic"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/lib/config/plan"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/auditdb"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/globaldb"
	"github.com/authgear/authgear-server/pkg/lib/infra/middleware"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis/globalredis"
	usagepkg "github.com/authgear/authgear-server/pkg/lib/usage"
	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/portal/deps"
	portalservice "github.com/authgear/authgear-server/pkg/portal/service"
	"github.com/authgear/authgear-server/pkg/portal/session"
	siteadminservice "github.com/authgear/authgear-server/pkg/siteadmin/service"
	"github.com/authgear/authgear-server/pkg/siteadmin/transport"
	"github.com/authgear/authgear-server/pkg/util/clock"
)

// provideSiteAdminSessionInfoMiddleware constructs SessionInfoMiddleware with
// WebSDKSessionType hard-wired to "refresh_token". The site admin web client
// authenticates via Bearer JWT in the Authorization header. Cookie mode (the
// portal default) is not part of the site admin authentication flow and must
// never be used here.
func provideSiteAdminSessionInfoMiddleware(
	c *portalconfig.AuthgearConfig,
	httpClient session.HTTPClient,
	clk clock.Clock,
) *session.SessionInfoMiddleware {
	cfg := *c // shallow copy — safe for string fields
	cfg.WebSDKSessionType = "refresh_token"
	return &session.SessionInfoMiddleware{
		AuthgearConfig: &cfg,
		JWKS: &session.JWKSProvider{
			AuthgearConfig: &cfg,
			HTTPClient:     httpClient,
		},
		Clock: clk,
	}
}

var DependencySet = wire.NewSet(
	deps.DependencySet,
	clock.DependencySet,
	// Use a dedicated connection pool for siteadmin (ConnectionPurposeSiteadminGlobal)
	// so siteadmin traffic cannot exhaust the global DB connections of other components
	// (portal, APIs, etc.).
	newSiteadminGlobalHandle,
	globaldb.NewSQLExecutor,
	globaldb.NewSQLBuilder,
	globalredis.DependencySet,
	// Session: always refresh_token for site admin (web client uses Bearer JWT).
	// Cookie mode is for the portal UI only and must never be used here.
	session.NewHTTPClient,
	provideSiteAdminSessionInfoMiddleware,
	transport.DependencySet,
	wire.FieldsOf(new(*config.EnvironmentConfig), "CORSAllowedOrigins"),
	wire.Struct(new(CORSMatcher), "*"),
	wire.Bind(new(middleware.CORSOriginMatcher), new(*CORSMatcher)),
	wire.Struct(new(portalservice.CollaboratorService), "SQLBuilder", "SQLExecutor", "GlobalDatabase"),
	wire.Bind(new(transport.AuthzCollaboratorService), new(*portalservice.CollaboratorService)),

	// siteadmin service layer
	siteadminservice.DependencySet,
	wire.Bind(new(siteadminservice.AppServiceDatabase), new(*globaldb.Handle)),

	// adminauthz.Adder satisfies portalservice.AuthzAdder
	wire.Struct(new(adminauthz.Adder), "Clock"),
	wire.Bind(new(portalservice.AuthzAdder), new(*adminauthz.Adder)),

	// DefaultDomainService (partial — only fields needed for GetLatestAppHost)
	wire.Struct(new(portalservice.DefaultDomainService), "AppHostSuffixes", "AppConfig"),
	wire.Bind(new(portalservice.AdminAPIDefaultDomainService), new(*portalservice.DefaultDomainService)),

	// AdminAPIService wires up SelfDirector used by AppService
	wire.Struct(new(portalservice.AdminAPIService), "AuthgearConfig", "AdminAPIConfig", "ConfigSource", "AuthzAdder", "DefaultDomains"),
	wire.Bind(new(siteadminservice.SiteAdminAdminAPI), new(*portalservice.AdminAPIService)),

	// configsource.Store satisfies AppServiceConfigSourceStore
	wire.Struct(new(configsource.Store), "*"),
	wire.Bind(new(siteadminservice.AppServiceConfigSourceStore), new(*configsource.Store)),

	// Audit DB (optional — nil when not configured)
	auditdb.DependencySet,
	auditdb.NewReadHandle,
	auditdb.NewWriteHandle,
	wire.Struct(new(analytic.AuditDBReadStore), "*"),
	wire.Bind(new(siteadminservice.SiteAdminAuditReadDatabase), new(*auditdb.ReadHandle)),

	// usage.GlobalDBStore satisfies UsageServiceGlobalDBStore
	wire.Struct(new(usagepkg.GlobalDBStore), "SQLBuilder", "SQLExecutor"),
	wire.Bind(new(siteadminservice.UsageServiceGlobalDBStore), new(*usagepkg.GlobalDBStore)),

	// plan.Store satisfies PlanServicePlanStore
	wire.Struct(new(plan.Store), "SQLBuilder", "SQLExecutor", "Clock"),
	wire.Bind(new(siteadminservice.PlanServicePlanStore), new(*plan.Store)),

	// PlanService additional bindings
	wire.Bind(new(siteadminservice.PlanServiceGlobalDatabase), new(*globaldb.Handle)),
	wire.Bind(new(siteadminservice.PlanServiceConfigSourceStore), new(*configsource.Store)),
	wire.Bind(new(siteadminservice.PlanServiceOwnerStore), new(*siteadminservice.AppOwnerStore)),
	wire.Bind(new(siteadminservice.PlanServiceAuditService), new(*siteadminservice.SiteAdminAuditService)),
	wire.Bind(new(siteadminservice.CollaboratorServiceAuditService), new(*siteadminservice.SiteAdminAuditService)),

	// FeatureConfigService bindings
	wire.Bind(new(siteadminservice.FeatureConfigServiceGlobalDatabase), new(*globaldb.Handle)),
	wire.Bind(new(siteadminservice.FeatureConfigServicePlanStore), new(*plan.Store)),
	wire.Bind(new(siteadminservice.FeatureConfigServiceConfigSourceStore), new(*configsource.Store)),
	wire.Bind(new(siteadminservice.FeatureConfigServiceAuditService), new(*siteadminservice.SiteAdminAuditService)),

	// transport bindings
	wire.Bind(new(transport.AppsListService), new(*siteadminservice.AppService)),
	wire.Bind(new(transport.AppGetService), new(*siteadminservice.AppService)),
	wire.Bind(new(transport.CollaboratorsListService), new(*siteadminservice.CollaboratorService)),
	wire.Bind(new(transport.CollaboratorAddService), new(*siteadminservice.CollaboratorService)),
	wire.Bind(new(transport.CollaboratorRemoveService), new(*siteadminservice.CollaboratorService)),
	wire.Bind(new(transport.MessagingUsageService), new(*siteadminservice.UsageService)),
	wire.Bind(new(transport.MonthlyActiveUsersUsageService), new(*siteadminservice.UsageService)),
	wire.Bind(new(transport.PlansListService), new(*siteadminservice.PlanService)),
	wire.Bind(new(transport.AppPlanChangeService), new(*siteadminservice.PlanService)),
	wire.Bind(new(transport.CollaboratorPromoteService), new(*siteadminservice.CollaboratorService)),
	wire.Bind(new(transport.AppFeatureConfigGetService), new(*siteadminservice.FeatureConfigService)),
	wire.Bind(new(transport.AppFeatureConfigUpdateService), new(*siteadminservice.FeatureConfigService)),
	wire.Bind(new(transport.AppFeatureConfigPreviewService), new(*siteadminservice.FeatureConfigService)),

	// audit log read service transport bindings
	wire.Bind(new(transport.AuditLogsListService), new(*siteadminservice.SiteAdminAuditReadService)),
	wire.Bind(new(transport.AuditLogGetService), new(*siteadminservice.SiteAdminAuditReadService)),
)
