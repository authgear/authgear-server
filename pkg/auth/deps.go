package auth

import (
	"context"
	"net/http"

	"github.com/google/wire"

	"github.com/authgear/authgear-server/pkg/auth/api"
	handlerapi "github.com/authgear/authgear-server/pkg/auth/handler/api"
	handleroauth "github.com/authgear/authgear-server/pkg/auth/handler/oauth"
	handlersaml "github.com/authgear/authgear-server/pkg/auth/handler/saml"
	handlerwebapp "github.com/authgear/authgear-server/pkg/auth/handler/webapp"
	handlerwebappauthflowv2 "github.com/authgear/authgear-server/pkg/auth/handler/webapp/authflowv2"
	viewmodelswebapp "github.com/authgear/authgear-server/pkg/auth/handler/webapp/viewmodels"
	handlerwellknown "github.com/authgear/authgear-server/pkg/auth/handler/wellknown"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	"github.com/authgear/authgear-server/pkg/lib/accountmanagement"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticator/password"
	authenticatorservice "github.com/authgear/authgear-server/pkg/lib/authn/authenticator/service"
	"github.com/authgear/authgear-server/pkg/lib/authn/challenge"
	identityanonymous "github.com/authgear/authgear-server/pkg/lib/authn/identity/anonymous"
	identityservice "github.com/authgear/authgear-server/pkg/lib/authn/identity/service"
	"github.com/authgear/authgear-server/pkg/lib/authn/mfa"
	"github.com/authgear/authgear-server/pkg/lib/authn/user"
	"github.com/authgear/authgear-server/pkg/lib/cimd"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/lib/deps"
	"github.com/authgear/authgear-server/pkg/lib/endpoints"
	"github.com/authgear/authgear-server/pkg/lib/event"
	"github.com/authgear/authgear-server/pkg/lib/facade"
	featurecustomattrs "github.com/authgear/authgear-server/pkg/lib/feature/customattrs"
	"github.com/authgear/authgear-server/pkg/lib/feature/loginlink"
	featurepasskey "github.com/authgear/authgear-server/pkg/lib/feature/passkey"
	featurestdattrs "github.com/authgear/authgear-server/pkg/lib/feature/stdattrs"
	"github.com/authgear/authgear-server/pkg/lib/feature/verification"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/appdb"
	"github.com/authgear/authgear-server/pkg/lib/infra/middleware"
	"github.com/authgear/authgear-server/pkg/lib/interaction"
	"github.com/authgear/authgear-server/pkg/lib/meter"
	"github.com/authgear/authgear-server/pkg/lib/nonce"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	oauthhandler "github.com/authgear/authgear-server/pkg/lib/oauth/handler"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	oidchandler "github.com/authgear/authgear-server/pkg/lib/oauth/oidc/handler"
	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
	"github.com/authgear/authgear-server/pkg/lib/oauthclient"
	"github.com/authgear/authgear-server/pkg/lib/presign"
	"github.com/authgear/authgear-server/pkg/lib/ratelimit"
	"github.com/authgear/authgear-server/pkg/lib/resourcescope"
	"github.com/authgear/authgear-server/pkg/lib/saml/samlsession"
	"github.com/authgear/authgear-server/pkg/lib/session"
	"github.com/authgear/authgear-server/pkg/lib/sessionlisting"
	"github.com/authgear/authgear-server/pkg/lib/tester"
	"github.com/authgear/authgear-server/pkg/lib/translation"
	"github.com/authgear/authgear-server/pkg/lib/usage"
	"github.com/authgear/authgear-server/pkg/lib/web"
	"github.com/authgear/authgear-server/pkg/lib/webappoauth"
	"github.com/authgear/authgear-server/pkg/lib/workflow"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/intl"
	"github.com/authgear/authgear-server/pkg/util/resource"
	"github.com/authgear/authgear-server/pkg/util/template"
)

func ProvideOAuthMetadataProviders(oauth *oauth.MetadataProvider, oidc *oidc.MetadataProvider) []handleroauth.MetadataProvider {
	return []handleroauth.MetadataProvider{oauth, oidc}
}

var DependencySet = wire.NewSet(
	deps.RequestDependencySet,
	deps.CommonDependencySet,

	nonce.DependencySet,

	wire.Bind(new(oauthhandler.TokenHandlerAppDatabase), new(*appdb.Handle)),
	wire.Bind(new(oauthhandler.AuthorizationHandlerDatabase), new(*appdb.Handle)),

	// cimd.DependencySet lives here, not in deps.CommonDependencySet: it
	// needs *appdb.Handle (via ServiceDatabase), and *appdb.Handle is only
	// provided in request-scoped sets like this one, not the shared common
	// set every binary pulls in. See deps_common.go's comment at the same
	// spot dcr.DependencySet's sibling block lives.
	cimd.DependencySet,
	wire.Bind(new(oauthhandler.AuthorizationHandlerCIMDService), new(*cimd.Service)),
	wire.Bind(new(cimd.ServiceOAuthClientCommands), new(*oauthclient.Commands)),
	wire.Bind(new(cimd.ServiceOAuthClientQueries), new(*oauthclient.Queries)),
	wire.Bind(new(cimd.ServiceDatabase), new(*appdb.Handle)),
	wire.Bind(new(cimd.ServiceRateLimiter), new(*cimd.RateLimiter)),
	wire.Bind(new(cimd.Limiter), new(*ratelimit.Limiter)),
	wire.Bind(new(cimd.ServiceUsageLimiter), new(*usage.Limiter)),
	wire.Bind(new(cimd.LogoLimiter), new(*ratelimit.Limiter)),
	wire.Bind(new(cimd.ServiceEventService), new(*event.Service)),
	wire.Bind(new(handlerwebapp.ClientLogoClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(handlerwebapp.ClientLogoLogoService), new(*cimd.LogoService)),

	wire.Bind(new(interaction.NonceService), new(*nonce.Service)),

	wire.Bind(new(webapp.SessionMiddlewareOAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(webapp.SessionMiddlewareOAuthUIInfoResolver), new(*oidc.UIInfoResolver)),
	wire.Bind(new(webapp.GraphService), new(*interaction.Service)),
	wire.Bind(new(webapp.CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(webapp.OAuthClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(webapp.TutorialMiddlewareTutorialCookie), new(*httputil.TutorialCookie)),
	wire.Bind(new(handlerwebappauthflowv2.AuthflowV2NavigatorOAuthStateStore), new(*webappoauth.Store)),
	wire.Bind(new(handlerwebapp.CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerwebapp.AuthflowControllerCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerwebapp.AuthflowControllerOAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerwebapp.AuthflowControllerUIInfoResolver), new(*oidc.UIInfoResolver)),
	wire.Bind(new(oauthhandler.CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(oauth.AppSessionTokenServiceCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.WorkflowNewCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.WorkflowInputCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.WorkflowGetCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.WorkflowNewOAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerapi.WorkflowNewUIInfoResolver), new(*oidc.UIInfoResolver)),
	wire.Bind(new(handlerapi.WorkflowV2CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.WorkflowV2OAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerapi.WorkflowV2UIInfoResolver), new(*oidc.UIInfoResolver)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1OAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1UIInfoResolver), new(*oidc.UIInfoResolver)),

	wire.Bind(new(webapp.SessionMiddlewareSAMLSessionService), new(*samlsession.StoreRedis)),
	wire.Bind(new(handlerwebapp.AuthflowControllerSAMLSessionService), new(*samlsession.StoreRedis)),
	wire.Bind(new(webapp.SessionMiddlewareSAMLUIInfoResolver), new(*samlsession.UIService)),

	wire.Bind(new(webapp.UIInfoResolver), new(*authenticationinfo.UIService)),
	wire.Bind(new(handlerwebapp.ControllerUIInfoResolver), new(*authenticationinfo.UIService)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountSuccessUIInfoResolver), new(*authenticationinfo.UIService)),

	wire.Bind(new(handlerwebapp.ControllerAuthenticationInfoService), new(*authenticationinfo.StoreRedis)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountSuccessAuthenticationInfoService), new(*authenticationinfo.StoreRedis)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountAuthenticationInfoService), new(*authenticationinfo.StoreRedis)),

	wire.Bind(new(handlerwebapp.OAuthEntrypointEndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebapp.PanicMiddlewareEndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(webapp.SuccessPageMiddlewareEndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebappauthflowv2.AuthflowV2NavigatorEndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(oidchandler.WebAppURLsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebapp.AuthflowEndpoints), new(*endpoints.Endpoints)),
	wire.Bind(new(handleroauth.ConsentClientLogoEndpoint), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsAuthorizedAppsClientLogoEndpoint), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsAuthorizedAppsScopeStore), new(*resourcescope.Store)),

	wire.Bind(new(handlerwebappauthflowv2.ResetPasswordHandlerDatabase), new(*appdb.Handle)),

	webapp.DependencySet,

	wire.Bind(new(webapp.AnonymousIdentityProvider), new(*identityanonymous.Provider)),

	middleware.DependencySet,
	wire.Bind(new(webapp.SettingsSubRoutesMiddlewareIdentityService), new(*facade.IdentityFacade)),

	handleroauth.DependencySet,
	handlerwellknown.DependencySet,
	wire.Bind(new(handleroauth.ProtocolAuthorizeHandler), new(*oauthhandler.AuthorizationHandler)),
	wire.Bind(new(handleroauth.ProtocolConsentHandler), new(*oauthhandler.AuthorizationHandler)),
	wire.Bind(new(handleroauth.ProtocolTokenHandler), new(*oauthhandler.TokenHandler)),
	wire.Bind(new(handleroauth.ProtocolRevokeHandler), new(*oauthhandler.RevokeHandler)),
	wire.Bind(new(handleroauth.ProtocolRegistrationHandler), new(*oauthhandler.RegistrationHandler)),
	wire.Bind(new(authenticationflow.OAuthCodeIssuer), new(*oauthhandler.AuthenticationFlowCodeService)),
	wire.Bind(new(handleroauth.ProtocolPushedAuthorizationRequestHandler), new(*oauthhandler.PushedAuthorizationRequestHandler)),
	wire.Bind(new(oauthhandler.PushedAuthorizationRequestStore), new(*par.StoreRedis)),
	wire.Bind(new(handleroauth.ProtocolEndSessionHandler), new(*oidchandler.EndSessionHandler)),
	wire.Bind(new(handleroauth.ProtocolUserInfoProvider), new(*oidc.IDTokenIssuer)),
	wire.Bind(new(handleroauth.JWSSource), new(*oidc.IDTokenIssuer)),
	wire.Bind(new(handleroauth.ChallengeProvider), new(*challenge.Provider)),
	wire.Bind(new(handleroauth.AppSessionTokenIssuer), new(*oauthhandler.TokenHandler)),
	wire.Bind(new(handleroauth.Renderer), new(*handlerwebapp.ResponseRenderer)),
	wire.Bind(new(handleroauth.ProtocolIdentityService), new(*identityservice.Service)),
	wire.Bind(new(handleroauth.ProtocolProxyRedirectHandler), new(*oauthhandler.ProxyRedirectHandler)),
	wire.Bind(new(handleroauth.OAuthClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(handleroauth.ConsentUserService), new(*user.Queries)),
	ProvideOAuthMetadataProviders,

	handlersaml.DependencySet,

	handlerapi.DependencySet,
	wire.Bind(new(handlerapi.TurboResponseWriter), new(*handlerwebapp.ResponseWriter)),
	wire.Bind(new(handlerapi.AnonymousUserHandler), new(*oauthhandler.AnonymousUserHandler)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1PushedAuthorizationRequestStore), new(*par.StoreRedis)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1OAuthClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(handlerapi.AnonymousUserSignupAPIHandlerAccessTokenEncoding), new(*oauth.AccessTokenEncoding)),
	wire.Bind(new(handlerapi.PromotionCodeIssuer), new(*oauthhandler.AnonymousUserHandler)),
	wire.Bind(new(handlerapi.RateLimiter), new(*ratelimit.Limiter)),
	wire.Bind(new(handlerapi.PresignProvider), new(*presign.Provider)),
	wire.Bind(new(handlerapi.WorkflowNewWorkflowService), new(*workflow.Service)),
	wire.Bind(new(handlerapi.WorkflowGetWorkflowService), new(*workflow.Service)),
	wire.Bind(new(handlerapi.WorkflowInputWorkflowService), new(*workflow.Service)),
	wire.Bind(new(handlerapi.WorkflowV2WorkflowService), new(*workflow.Service)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1WorkflowService), new(*authenticationflow.Service)),
	wire.Bind(new(handlerapi.WorkflowWebsocketEventStore), new(*workflow.EventStoreImpl)),
	wire.Bind(new(handlerapi.WorkflowWebsocketOriginMatcher), new(*middleware.CORSMatcher)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1WebsocketEventStore), new(*authenticationflow.WebsocketEventStore)),
	wire.Bind(new(handlerapi.AuthenticationFlowV1WebsocketOriginMatcher), new(*middleware.CORSMatcher)),
	wire.Bind(new(handlerapi.AccountManagementV1IdentificationHandlerService), new(*accountmanagement.Service)),
	wire.Bind(new(handlerapi.AccountManagementV1IdentificationOAuthHandlerService), new(*accountmanagement.Service)),

	viewmodelswebapp.DependencySet,
	wire.Bind(new(viewmodelswebapp.StaticAssetResolver), new(*web.StaticAssetResolver)),
	wire.Bind(new(viewmodelswebapp.ErrorService), new(*webapp.ErrorService)),
	wire.Bind(new(viewmodelswebapp.TranslationService), new(*translation.Service)),
	wire.Bind(new(viewmodelswebapp.FlashMessage), new(*httputil.FlashMessage)),
	wire.Bind(new(viewmodelswebapp.SettingsIdentityService), new(*identityservice.Service)),
	wire.Bind(new(viewmodelswebapp.SettingsAuthenticatorService), new(*authenticatorservice.Service)),
	wire.Bind(new(viewmodelswebapp.SettingsMFAService), new(*mfa.Service)),
	wire.Bind(new(viewmodelswebapp.SettingsUserService), new(*user.Queries)),
	wire.Bind(new(viewmodelswebapp.SettingsProfileUserService), new(*user.Queries)),
	wire.Bind(new(viewmodelswebapp.SettingsProfileIdentityService), new(*facade.IdentityFacade)),
	wire.Bind(new(viewmodelswebapp.WebappOAuthClientResolver), new(*oauthclient.Resolver)),

	handlerwebapp.DependencySet,
	wire.Bind(new(handlerwebapp.AuthflowControllerOAuthClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(handlerwebapp.AuthflowControllerSessionStore), new(*webapp.SessionStoreRedis)),
	wire.Bind(new(handlerwebapp.ControllerSessionStore), new(*webapp.SessionStoreRedis)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountSessionStore), new(*webapp.SessionStoreRedis)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsProfileEditUserService), new(*facade.UserFacade)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsProfileEditStdAttrsService), new(*featurestdattrs.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsProfileEditCustomAttrsService), new(*featurecustomattrs.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountUserService), new(*facade.UserFacade)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsDeleteAccountOAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerwebapp.ControllerOAuthSessionService), new(*oauthsession.StoreRedis)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsEndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsOAuthStateStore), new(*webappoauth.Store)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsAuthenticatorService), new(*authenticatorservice.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsVerificationService), new(*verification.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsSessionManager), new(*session.Manager)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsAuthorizationService), new(*oauth.AuthorizationService)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsSessionsClientResolver), new(*oauthclient.Resolver)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsSessionListingService), new(*sessionlisting.SessionListingService)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsMFAService), new(*mfa.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsIdentityService), new(*identityservice.Service)),
	wire.Bind(new(handlerwebappauthflowv2.ResetPasswordHandlerPasswordPolicy), new(*password.Checker)),
	wire.Bind(new(handlerwebappauthflowv2.LoginHandlerMeterService), new(*meter.Service)),
	wire.Bind(new(handlerwebappauthflowv2.LoginHandlerTutorialCookie), new(*httputil.TutorialCookie)),
	wire.Bind(new(handlerwebappauthflowv2.LoginHandlerErrorService), new(*webapp.ErrorService)),
	wire.Bind(new(handlerwebappauthflowv2.SignupLoginHandlerMeterService), new(*meter.Service)),
	wire.Bind(new(handlerwebappauthflowv2.SignupLoginHandlerTutorialCookie), new(*httputil.TutorialCookie)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsChangePasswordHandlerPasswordPolicy), new(*password.Checker)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsMFAChangePasswordHandlerPasswordPolicy), new(*password.Checker)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsMFACreatePasswordHandlerPasswordPolicy), new(*password.Checker)),
	wire.Bind(new(handlerwebappauthflowv2.SettingsMFAEnterOOBOTPHandlerFlashMessage), new(*httputil.FlashMessage)),
	wire.Bind(new(handlerwebappauthflowv2.EnterOOBOTPHandlerFlashMessage), new(*httputil.FlashMessage)),
	wire.Bind(new(handlerwebappauthflowv2.ForgotPasswordOTPHandlerFlashMessage), new(*httputil.FlashMessage)),
	wire.Bind(new(handlerwebapp.LogoutSessionManager), new(*session.Manager)),
	wire.Bind(new(handlerwebapp.PageService), new(*webapp.Service2)),
	wire.Bind(new(handlerwebapp.ResourceManager), new(*resource.Manager)),
	wire.Bind(new(handlerwebapp.GlobalEmbeddedResourceManager), new(*web.GlobalEmbeddedResourceManager)),
	wire.Bind(new(handlerwebappauthflowv2.SelectAccountUserService), new(*user.Queries)),
	wire.Bind(new(handlerwebappauthflowv2.SelectAccountUserFacade), new(*facade.UserFacade)),
	wire.Bind(new(handlerwebapp.PasskeyCreationOptionsService), new(*featurepasskey.CreationOptionsService)),
	wire.Bind(new(handlerwebappauthflowv2.PasskeyCreationOptionsService), new(*featurepasskey.CreationOptionsService)),
	wire.Bind(new(handlerwebapp.PasskeyRequestOptionsService), new(*featurepasskey.RequestOptionsService)),
	wire.Bind(new(handlerwebapp.TesterAuthTokensIssuer), new(*oauthhandler.TokenHandler)),
	wire.Bind(new(handlerwebapp.TesterCookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(handlerwebapp.TesterAppSessionTokenService), new(*oauth.AppSessionTokenService)),
	wire.Bind(new(handlerwebapp.TesterUserInfoProvider), new(*oidc.IDTokenIssuer)),
	wire.Bind(new(handlerwebapp.TesterOfflineGrantService), new(*oauth.OfflineGrantService)),
	wire.Bind(new(handlerwebapp.AuthflowControllerAuthflowService), new(*authenticationflow.Service)),
	wire.Bind(new(handlerwebapp.WechatCallbackHandlerOAuthStateStore), new(*webappoauth.Store)),
	wire.Bind(new(handlerwebapp.SSOCallbackHandlerOAuthStateStore), new(*webappoauth.Store)),
	wire.Bind(new(handlerwebappauthflowv2.AuthflowV2WechatHandlerOAuthStateStore), new(*webappoauth.Store)),

	handlerwebappauthflowv2.DependencySet,
	wire.Bind(new(handlerwebapp.ErrorRendererAuthflowV2Navigator), new(*handlerwebappauthflowv2.AuthflowV2Navigator)),

	api.DependencySet,
	wire.Bind(new(api.APIControllerLoginLinkService), new(*loginlink.Service)),
	wire.Bind(new(accountmanagement.UIInfoResolver), new(*authenticationinfo.UIService)),

	wire.Bind(new(handlerwebapp.PanicMiddlewareUIImplementationService), new(*web.UIImplementationService)),
	wire.Bind(new(handlerwebapp.CSRFMiddlewareUIImplementationService), new(*web.UIImplementationService)),
	wire.Bind(new(handlerwebapp.ImplementationSwitcherMiddlewareUIImplementationService), new(*web.UIImplementationService)),
	wire.Bind(new(handlerwebapp.SettingsImplementationSwitcherMiddlewareUIImplementationService), new(*web.UIImplementationService)),
	wire.Bind(new(handlerwebapp.ErrorRendererUIImplementationService), new(*web.UIImplementationService)),
)

func ProvideOAuthConfig() *config.OAuthConfig {
	return &config.OAuthConfig{}
}

func ProvideUIConfig() *config.UIConfig {
	return &config.UIConfig{
		PhoneInput: &config.PhoneInputConfig{},
	}
}

func ProvideUIFeatureConfig() *config.UIFeatureConfig {
	return &config.UIFeatureConfig{
		WhiteLabeling: &config.WhiteLabelingFeatureConfig{},
	}
}

func ProvideForgotPasswordConfig() *config.ForgotPasswordConfig {
	c := &config.ForgotPasswordConfig{}
	config.SetFieldDefaults(c)
	return c
}

func ProvideAuthenticationConfig() *config.AuthenticationConfig {
	c := &config.AuthenticationConfig{}
	c.SetDefaults()
	return c
}

func ProvideGoogleTagManagerConfig() *config.GoogleTagManagerConfig {
	return &config.GoogleTagManagerConfig{}
}

func ProvideBotProtectionConfig() *config.BotProtectionConfig {
	return &config.BotProtectionConfig{}
}

func ProvideNilSMTPServerCredentialsSecretItem() *config.SMTPServerCredentialsSecretItem {
	return nil
}

func ProvideLocalizationConfig(defaultLang template.DefaultLanguageTag, supported template.SupportedLanguageTags) *config.LocalizationConfig {
	defaultLangStr := string(defaultLang)
	return &config.LocalizationConfig{
		FallbackLanguage:   &defaultLangStr,
		SupportedLanguages: []string(supported),
	}
}

func ProvideCookieManager(r *http.Request, trustProxy config.TrustProxy) *httputil.CookieManager {
	m := &httputil.CookieManager{
		Request:    r,
		TrustProxy: bool(trustProxy),
	}
	return m
}

type NoopErrorService struct{}

func (*NoopErrorService) PopError(ctx context.Context, w http.ResponseWriter, r *http.Request) (*webapp.ErrorState, bool) {
	return nil, false
}

func ProvideNoopErrorService() *NoopErrorService {
	return &NoopErrorService{}
}

// noopOAuthClientResolver backs RequestMiddlewareDependencySet's and
// NoProjectDependencySet's OAuthClientResolver-shaped dependencies. Both
// sets build things that run *before* any app is resolved (in
// RequestMiddlewareDependencySet's case, it is what resolves the app), so
// there is no legitimate app-scoped DB/Redis connection — nor any real
// client to resolve — wherever this dependency is used (e.g. rendering the
// generic "app not found" page via BaseViewModeler). A DB-backed
// *oauthclient.Resolver cannot be constructed in either scope at all; do not
// reuse this stub anywhere an app has already been resolved.
type noopOAuthClientResolver struct{}

func (noopOAuthClientResolver) ResolveClient(ctx context.Context, clientID string) *config.OAuthClientConfig {
	return nil
}

func ProvideNoopOAuthClientResolver() viewmodelswebapp.WebappOAuthClientResolver {
	return noopOAuthClientResolver{}
}

func ProvideNoopTranslationOAuthClientResolver() translation.OAuthClientResolver {
	return noopOAuthClientResolver{}
}

var RequestMiddlewareDependencySet = wire.NewSet(
	template.DependencySet,
	web.DependencySet,
	translation.DependencySet,
	deps.RootDependencySet,
	httputil.DependencySet,

	ProvideOAuthConfig,
	ProvideUIConfig,
	ProvideUIFeatureConfig,
	ProvideForgotPasswordConfig,
	ProvideAuthenticationConfig,
	ProvideGoogleTagManagerConfig,
	ProvideLocalizationConfig,
	ProvideBotProtectionConfig,
	ProvideNilSMTPServerCredentialsSecretItem,

	ProvideCookieManager,

	deps.ProvideRemoteIP,
	deps.ProvideUserAgentString,
	deps.ProvideHTTPHost,
	deps.ProvideHTTPProto,

	wire.Value(template.DefaultLanguageTag(intl.BuiltinBaseLanguage)),
	wire.Value(template.SupportedLanguageTags([]string{intl.BuiltinBaseLanguage})),

	wire.Struct(new(viewmodelswebapp.BaseViewModeler), "*"),

	wire.Bind(new(template.ResourceManager), new(*resource.Manager)),
	wire.Bind(new(web.ResourceManager), new(*resource.Manager)),

	wire.Bind(new(viewmodelswebapp.StaticAssetResolver), new(*web.StaticAssetResolver)),
	wire.Bind(new(translation.StaticAssetResolver), new(*web.StaticAssetResolver)),
	wire.Bind(new(web.EmbeddedResourceManager), new(*web.GlobalEmbeddedResourceManager)),

	wire.Bind(new(viewmodelswebapp.TranslationService), new(*translation.Service)),

	ProvideNoopErrorService,
	wire.Bind(new(viewmodelswebapp.ErrorService), new(*NoopErrorService)),

	wire.Bind(new(webapp.CookieManager), new(*httputil.CookieManager)),
	wire.Bind(new(viewmodelswebapp.FlashMessage), new(*httputil.FlashMessage)),
	wire.Bind(new(httputil.FlashMessageCookieManager), new(*httputil.CookieManager)),

	endpoints.DependencySet,
	wire.Bind(new(tester.EndpointsProvider), new(*endpoints.Endpoints)),
	wire.Bind(new(endpoints.EndpointsUIImplementationService), new(*web.UIImplementationService)),

	ProvideNoopOAuthClientResolver,
	ProvideNoopTranslationOAuthClientResolver,

	wire.Struct(new(WebAppRequestMiddleware), "*"),
)

func MakeWebAppRequestMiddleware(p *deps.RootProvider, configSource *configsource.ConfigSource, factory func(http.ResponseWriter, *http.Request, *deps.RootProvider, *configsource.ConfigSource) httproute.Middleware) httproute.Middleware {
	return httproute.MiddlewareFunc(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m := factory(w, r, p, configSource)
			h := m.Handle(next)
			h.ServeHTTP(w, r)
		})
	})
}

var AuthflowV2UIHandlerDependencySet = wire.NewSet(
	DependencySet,
	wire.Bind(new(handlerwebapp.AuthflowNavigator), new(*handlerwebappauthflowv2.AuthflowV2Navigator)),
	wire.Bind(new(handlerwebappauthflowv2.AuthflowV2ChangePasswordNavigator), new(*handlerwebappauthflowv2.AuthflowV2Navigator)),
)

var NoProjectDependencySet = wire.NewSet(
	deps.RootDependencySet,
	wire.Bind(new(template.ResourceManager), new(*resource.Manager)),
	wire.Bind(new(web.ResourceManager), new(*resource.Manager)),
	wire.Bind(new(web.EmbeddedResourceManager), new(*web.GlobalEmbeddedResourceManager)),

	ProvideNilSMTPServerCredentialsSecretItem,
	ProvideLocalizationConfig,
	ProvideOAuthConfig,
	template.DependencySet,
	httputil.DependencySet,

	deps.ProvideRemoteIP,
	deps.ProvideUserAgentString,
	deps.ProvideHTTPHost,
	deps.ProvideHTTPProto,

	webappoauth.DependencySet,
	wire.Bind(new(handlerwebapp.NoProjectSSOCallbackHandlerOAuthStateStore), new(*webappoauth.Store)),

	wire.Struct(new(web.StaticAssetResolver), "*"),
	wire.Bind(new(viewmodelswebapp.StaticAssetResolver), new(*web.StaticAssetResolver)),
	wire.Bind(new(translation.StaticAssetResolver), new(*web.StaticAssetResolver)),

	wire.Value(template.DefaultLanguageTag(intl.BuiltinBaseLanguage)),
	wire.Value(template.SupportedLanguageTags([]string{intl.BuiltinBaseLanguage})),

	wire.Struct(new(handlerwebapp.ResponseRenderer), "*"),
	wire.Bind(new(handlerwebapp.Renderer), new(*handlerwebapp.ResponseRenderer)),

	wire.Struct(new(viewmodelswebapp.NoProjectBaseViewModeler), "*"),

	translation.DependencySet,
	wire.Bind(new(viewmodelswebapp.TranslationService), new(*translation.Service)),
	ProvideNoopTranslationOAuthClientResolver,
)
