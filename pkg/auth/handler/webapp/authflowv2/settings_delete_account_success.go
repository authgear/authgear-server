package authflowv2

import (
	"context"
	"net/http"

	handlerwebapp "github.com/authgear/authgear-server/pkg/auth/handler/webapp"
	"github.com/authgear/authgear-server/pkg/auth/handler/webapp/viewmodels"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/httproute"
	"github.com/authgear/authgear-server/pkg/util/template"
)

var TemplateWebSettingsV2DeleteAccountSuccessHTML = template.RegisterHTML(
	"web/authflowv2/settings_delete_account_success.html",
	handlerwebapp.SettingsComponents...,
)

func ConfigureAuthflowV2SettingsDeleteAccountSuccessRoute(route httproute.Route) httproute.Route {
	return route.
		WithMethods("OPTIONS", "POST", "GET").
		WithPathPattern("/settings/delete_account/success")
}

type AuthflowV2SettingsDeleteAccountSuccessViewModel struct {
	ShowDoneButton bool
}

type AuthflowV2SettingsDeleteAccountSuccessHandler struct {
	ControllerFactory         handlerwebapp.ControllerFactory
	BaseViewModel             *viewmodels.BaseViewModeler
	Renderer                  handlerwebapp.Renderer
	AccountDeletion           *config.AccountDeletionConfig
	UIConfig                  *config.UIConfig
	AppHostSuffixes           config.AppHostSuffixes
	TrustProxy                config.TrustProxy
	Clock                     clock.Clock
	UIInfoResolver            SettingsDeleteAccountSuccessUIInfoResolver
	AuthenticationInfoService SettingsDeleteAccountSuccessAuthenticationInfoService
}

type SettingsDeleteAccountSuccessUIInfoResolver interface {
	SetAuthenticationInfoInQuery(redirectURI string, e *authenticationinfo.Entry) string
}

type SettingsDeleteAccountSuccessAuthenticationInfoService interface {
	Get(ctx context.Context, entryID string) (entry *authenticationinfo.Entry, err error)
}

// doneRedirectURI is where Done leads outside a settings action.
// The account's sessions are gone by now, so /login is only usable when direct access is allowed.
func (h *AuthflowV2SettingsDeleteAccountSuccessHandler) doneRedirectURI(r *http.Request) (string, bool) {
	if h.UIConfig.DefaultPostLogoutRedirectURI != "" {
		return h.UIConfig.DefaultPostLogoutRedirectURI, true
	}
	if !handlerwebapp.IsDirectAccessDisabled(r, h.AppHostSuffixes, h.TrustProxy, h.UIConfig) {
		return AuthflowV2RouteLogin, true
	}
	return "", false
}

func (h *AuthflowV2SettingsDeleteAccountSuccessHandler) GetData(r *http.Request, rw http.ResponseWriter, webSession *webapp.Session) (map[string]any, error) {
	data := map[string]any{}

	// BaseViewModel
	baseViewModel := h.BaseViewModel.ViewModel(r, rw)
	viewmodels.Embed(data, baseViewModel)

	// DeleteAccountViewModel
	now := h.Clock.NowUTC()
	deletionTime := now.Add(h.AccountDeletion.GracePeriod.Duration())
	deleteAccountViewModel := AuthflowV2SettingsDeleteAccountViewModel{
		ExpectedAccountDeletionTime: deletionTime,
	}
	viewmodels.Embed(data, deleteAccountViewModel)

	// A settings action always has a destination: the SDK's redirect URI.
	_, hasDoneRedirectURI := h.doneRedirectURI(r)
	viewmodels.Embed(data, AuthflowV2SettingsDeleteAccountSuccessViewModel{
		ShowDoneButton: webSession != nil || hasDoneRedirectURI,
	})

	return data, nil
}

func (h *AuthflowV2SettingsDeleteAccountSuccessHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctrl, err := h.ControllerFactory.New(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer ctrl.ServeWithoutDBTx(r.Context())

	ctrl.GetWithSettingsActionWebSession(r, func(ctx context.Context, webSession *webapp.Session) error {
		data, err := h.GetData(r, w, webSession)
		if err != nil {
			return err
		}
		h.Renderer.RenderHTML(w, r, TemplateWebSettingsV2DeleteAccountSuccessHTML, data)
		return nil
	})

	ctrl.PostActionWithSettingsActionWebSession("", r, func(ctx context.Context, webSession *webapp.Session) error {
		settingsActionResult, ok, err := ctrl.CreateSettingsActionResult(ctx, webSession)
		if err != nil {
			return err
		}
		if ok {
			// delete account triggered by sdk via settings action
			// redirect to oauth callback
			settingsActionResult.WriteResponse(w, r)
			return nil
		}

		redirectURI, ok := h.doneRedirectURI(r)
		if !ok {
			// The page renders no Done button in this case.
			return webapp.ErrInvalidSession
		}

		result := &webapp.SettingsCompletedResult{Result: &webapp.Result{
			RedirectURI:      redirectURI,
			NavigationAction: webapp.NavigationActionRedirect,
		}}
		result.WriteResponse(w, r)
		return nil
	})
}
