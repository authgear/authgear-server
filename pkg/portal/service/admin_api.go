package service

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/util/httputil"
)

type AuthzAdder interface {
	AddAuthz(
		auth config.AdminAPIAuth,
		appID config.AppID,
		authKey *config.AdminAPIAuthKey,
		auditContext any,
		hdr http.Header) (err error)
}

type AdminAPIDefaultDomainService interface {
	GetLatestAppHost(appID string) (string, error)
}

type AdminAPIService struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	AdminAPIConfig *portalconfig.AdminAPIConfig
	ConfigSource   *configsource.ConfigSource
	AuthzAdder     AuthzAdder
	DefaultDomains AdminAPIDefaultDomainService
}

type Usage string

const (
	UsageProxy    Usage = "proxy"
	UsageInternal Usage = "internal"
)

type PortalAdminAPIAuthContext struct {
	Usage       Usage  `json:"usage"`
	ActorUserID string `json:"actor_user_id,omitempty"`
	// ActorClientID and ActorClientName are the client of the portal's Authgear
	// project that acted for ActorUserID: the portal's own, or an MCP client. The name is
	// chosen by whoever registered the client, so it is a label, not an identity.
	ActorClientID   string `json:"actor_client_id,omitempty"`
	ActorClientName string `json:"actor_client_name,omitempty"`
	HTTPReferer     string `json:"http_referer,omitempty"`
}

func (c *PortalAdminAPIAuthContext) ToAuditContext(requestURL httputil.HTTPRequestURL) event.AuditContext {
	info := map[string]any{
		"usage":         c.Usage,
		"actor_user_id": c.ActorUserID,
		"http_referer":  c.HTTPReferer,
	}
	if c.ActorClientID != "" {
		info["actor_client_id"] = c.ActorClientID
	}
	if c.ActorClientName != "" {
		info["actor_client_name"] = c.ActorClientName
	}

	return event.NewAuditContext(string(requestURL), info)
}

func (s *AdminAPIService) ResolveConfig(ctx context.Context, appID string) (cfg *config.Config, err error) {
	err = s.ConfigSource.ContextResolver.ResolveContext(ctx, appID, func(ctx context.Context, ac *config.AppContext) error {
		cfg = ac.Config
		return nil
	})
	if err != nil {
		return
	}
	return
}

func (s *AdminAPIService) ResolveEndpoint(appID string) (*url.URL, error) {
	switch s.AdminAPIConfig.Type {
	case portalconfig.AdminAPITypeStatic:
		endpoint, err := url.Parse(s.AdminAPIConfig.Endpoint)
		if err != nil {
			return nil, err
		}
		return endpoint, nil
	default:
		panic(fmt.Errorf("portal: unexpected admin API type: %v", s.AdminAPIConfig.Type))
	}
}

func (s *AdminAPIService) Director(ctx context.Context, appID string, p string, actorUserID string, usage Usage) (director func(*http.Request), err error) {
	cfg, err := s.ResolveConfig(ctx, appID)
	if err != nil {
		return
	}

	authKey, ok := cfg.SecretConfig.LookupData(config.AdminAPIAuthKeyKey).(*config.AdminAPIAuthKey)
	if !ok {
		err = fmt.Errorf("failed to look up admin API auth key: %v", appID)
		return
	}

	endpoint, err := s.ResolveEndpoint(appID)
	if err != nil {
		return
	}
	endpoint.Path = p

	publicOrigin, err := url.Parse(cfg.AppConfig.HTTP.PublicOrigin)
	if err != nil {
		return
	}

	director = func(r *http.Request) {
		// It is important to preserve raw query so that GraphiQL ?query=... is not broken.
		rawQuery := r.URL.RawQuery
		r.URL = endpoint
		r.URL.RawQuery = rawQuery
		r.Host = publicOrigin.Host
		r.Header.Set("X-Forwarded-Host", r.Host)
		r.Header.Set("X-Authgear-Portal-Is-Proxied", "true")

		err = s.AuthzAdder.AddAuthz(
			s.AdminAPIConfig.Auth,
			config.AppID(appID),
			authKey,
			PortalAdminAPIAuthContext{
				Usage:       usage,
				ActorUserID: actorUserID,
				HTTPReferer: r.Header.Get("Referer"),
			},
			r.Header,
		)
		if err != nil {
			panic(err)
		}
	}
	return
}

func (s *AdminAPIService) SelfDirector(ctx context.Context, actorUserID string, usage Usage) (director func(*http.Request), err error) {
	return s.Director(ctx, s.AuthgearConfig.AppID, "/graphql", actorUserID, usage)
}
