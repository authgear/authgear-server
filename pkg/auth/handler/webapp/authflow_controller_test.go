package webapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/auth/webapp"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/authn/otp"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oidc"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/util/clock"
)

type NoopNavigator struct {
}

func (*NoopNavigator) Navigate(ctx context.Context, screen *webapp.AuthflowScreenWithFlowResponse, r *http.Request, webSessionID string, result *webapp.Result) {
	// Re-implement a minimal version of V2 navigation to avoid import cycle in tests
	switch config.AuthenticationFlowStepType(screen.StateTokenFlowResponse.Action.Type) {
	case config.AuthenticationFlowStepTypeAuthenticate:
		switch data := screen.StateTokenFlowResponse.Action.Data.(type) {
		case declarative.StepAuthenticateData:
			index := 0
			if screen.Screen.TakenBranchIndex != nil {
				index = *screen.Screen.TakenBranchIndex
			}
			option := data.Options[index]
			switch option.Authentication {
			case model.AuthenticationFlowAuthenticationPrimaryPassword:
				screen.Advance("/authflow/v2/enter_password", result)
			case model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail:
				screen.Advance("/authflow/v2/enter_oob_otp", result)
			case model.AuthenticationFlowAuthenticationPrimaryPasskey:
				screen.Advance("/authflow/v2/use_passkey", result)
			}
		case declarative.VerifyOOBOTPData:
			switch data.OTPForm {
			case otp.FormCode:
				screen.Advance("/authflow/v2/enter_oob_otp", result)
			}
		}
	}
}

func (*NoopNavigator) NavigateResetPasswordSuccessPage() string {
	return ""
}

func (*NoopNavigator) NavigateNonRecoverableError(r *http.Request, u *url.URL, e error) {
}

func (*NoopNavigator) NavigateSelectAccount(result *webapp.Result) {
}

func (*NoopNavigator) NavigateChangePasswordSuccessPage(s *webapp.AuthflowScreen, r *http.Request, webSessionID string) (result *webapp.Result) {
	return &webapp.Result{}
}

func (*NoopNavigator) NavigateVerifyBotProtection(result *webapp.Result) {
}

func (*NoopNavigator) NavigateOAuthProviderDemoCredentialPage(s *webapp.AuthflowScreen, r *http.Request) *webapp.Result {
	return &webapp.Result{}
}

func NewNoopAuthflowNavigator() *NoopNavigator {
	return &NoopNavigator{}
}

func TestAuthflowControllerGetOrCreateWebSession(t *testing.T) {
	Convey("AuthflowController.getOrCreateWebSession", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSessionStore := NewMockAuthflowControllerSessionStore(ctrl)
		mockCookieManager := NewMockAuthflowControllerCookieManager(ctrl)
		mockNavigator := NewNoopAuthflowNavigator()
		mockUIInfoResolver := NewMockAuthflowControllerUIInfoResolver(ctrl)

		c := &AuthflowController{
			Clock:          clock.NewMockClockAt("2006-01-02T03:04:05Z"),
			Cookies:        mockCookieManager,
			Sessions:       mockSessionStore,
			SessionCookie:  webapp.NewSessionCookieDef(),
			Navigator:      mockNavigator,
			UIInfoResolver: mockUIInfoResolver,
		}

		Convey("Create new if not in context", func() {
			ctx := context.Background()
			r, _ := http.NewRequestWithContext(ctx, "GET", "", nil)

			w := httptest.NewRecorder()

			opts := webapp.SessionOptions{}

			mockSessionStore.EXPECT().Create(gomock.Any(), gomock.Any()).Times(1).Return(nil)
			mockCookieManager.EXPECT().ValueCookie(c.SessionCookie.Def, gomock.Any()).Times(1).Return(&http.Cookie{})
			mockUIInfoResolver.EXPECT().LooksLikeOriginallyTriggeredByOIDCOrSaml(gomock.Any()).AnyTimes().Return(false)

			s, err := c.getOrCreateWebSession(ctx, w, r, opts)
			So(err, ShouldBeNil)
			So(s, ShouldNotBeNil)
		})

		Convey("return session in context", func() {
			ctx := context.Background()
			s := &webapp.Session{
				ID: "test",
			}
			ctx = webapp.WithSession(ctx, s)

			r, _ := http.NewRequestWithContext(ctx, "GET", "", nil)

			w := httptest.NewRecorder()

			opts := webapp.SessionOptions{}
			ss, err := c.getOrCreateWebSession(ctx, w, r, opts)
			So(err, ShouldBeNil)
			So(ss, ShouldEqual, s)
		})

		Convey("create new session if existing session is a settings action session", func() {
			// A settings action session has OAuthProviderAlias set. If reused
			// by the authflow login handler, it would auto-redirect to the OAuth
			// provider even when the user just wants to log in normally.
			ctx := context.Background()
			settingsActionSession := &webapp.Session{
				ID:                 "settings-action-session",
				SettingsActionID:   "settings-action-id-123",
				OAuthProviderAlias: "google",
			}
			ctx = webapp.WithSession(ctx, settingsActionSession)

			r, _ := http.NewRequestWithContext(ctx, "GET", "", nil)
			w := httptest.NewRecorder()

			opts := webapp.SessionOptions{}

			mockSessionStore.EXPECT().Create(gomock.Any(), gomock.Any()).Times(1).Return(nil)
			mockCookieManager.EXPECT().ValueCookie(c.SessionCookie.Def, gomock.Any()).Times(1).Return(&http.Cookie{})
			mockUIInfoResolver.EXPECT().LooksLikeOriginallyTriggeredByOIDCOrSaml(gomock.Any()).AnyTimes().Return(false)

			newSession, err := c.getOrCreateWebSession(ctx, w, r, opts)
			So(err, ShouldBeNil)
			So(newSession, ShouldNotBeNil)
			So(newSession.ID, ShouldNotEqual, settingsActionSession.ID)
			So(newSession.SettingsActionID, ShouldBeEmpty)
		})
	})
}

func TestAuthflowControllerGetScreen(t *testing.T) {
	Convey("AuthflowController.getScreen", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuthflows := NewMockAuthflowControllerAuthflowService(ctrl)
		mockNavigator := NewNoopAuthflowNavigator()

		c := &AuthflowController{
			Authflows: mockAuthflows,
			Navigator: mockNavigator,
		}

		Convey("return ErrFlowNotFound if session has no authflow", func() {
			ctx := context.Background()
			s := &webapp.Session{}

			_, err := c.GetScreen(ctx, s, "")
			So(err, ShouldBeError, authflow.ErrFlowNotFound)
		})

		Convey("return ErrFlowNotFound if x_step is absent", func() {
			serviceOutput := &authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_0",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
			}
			flowResponse := serviceOutput.ToFlowResponse()
			state := &webapp.AuthflowStateToken{
				XStep:      "step_0",
				StateToken: flowResponse.StateToken,
			}
			screen := &webapp.AuthflowScreen{
				StateToken: state,
			}
			s := &webapp.Session{
				Authflow: &webapp.Authflow{
					AllScreens: map[string]*webapp.AuthflowScreen{
						state.XStep: screen,
					},
				},
			}

			ctx := context.Background()
			_, err := c.GetScreen(ctx, s, "")
			So(errors.Is(err, authflow.ErrFlowNotFound), ShouldBeTrue)
		})

		Convey("return screen as specified by x_step", func() {
			screen0 := &webapp.AuthflowScreen{
				StateToken: &webapp.AuthflowStateToken{
					XStep:      "step_0",
					StateToken: "authflowstate_0",
				},
			}
			screen1 := &webapp.AuthflowScreen{
				StateToken: &webapp.AuthflowStateToken{
					XStep:      "step_1",
					StateToken: "authflowstate_1",
				},
			}

			s := &webapp.Session{
				Authflow: &webapp.Authflow{
					AllScreens: map[string]*webapp.AuthflowScreen{
						"step_0": screen0,
						"step_1": screen1,
					},
				},
			}

			mockAuthflows.EXPECT().Get(gomock.Any(), "authflowstate_1").Times(1).Return(&authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_1",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
			}, nil)

			ctx := context.Background()
			actual, err := c.GetScreen(ctx, s, "step_1")
			So(err, ShouldBeNil)
			So(actual, ShouldResemble, &webapp.AuthflowScreenWithFlowResponse{
				Screen: screen1,
				StateTokenFlowResponse: &authflow.FlowResponse{
					StateToken: "authflowstate_1",
					Type:       authflow.FlowTypeLogin,
					Name:       "default",
				},
			})
		})
	})
}

func TestAuthflowControllerFinish(t *testing.T) {
	Convey("AuthflowController.Finish", t, func() {
		c := &AuthflowController{}

		Convey("return invalid session if session has no authflow", func() {
			ctx := context.Background()
			s := &webapp.Session{
				ID: "web_session_id",
			}
			r, _ := http.NewRequestWithContext(ctx, "GET", "/authflow/v2/finish?x_step=step_0", nil)

			result, err := c.Finish(ctx, r, s)
			So(result, ShouldBeNil)
			So(err, ShouldBeError, webapp.ErrInvalidSession)
		})
	})
}

func TestAuthflowControllerCreateScreen(t *testing.T) {
	Convey("AuthflowController.createScreen", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuthflows := NewMockAuthflowControllerAuthflowService(ctrl)
		mockSessionStore := NewMockAuthflowControllerSessionStore(ctrl)
		mockClock := clock.NewMockClockAt("2006-01-02T03:04:05Z")
		mockNavigator := NewNoopAuthflowNavigator()
		mockOAuthSessions := NewMockAuthflowControllerOAuthSessionService(ctrl)
		mockOAuthClientResolver := NewMockAuthflowControllerOAuthClientResolver(ctrl)
		mockUIInfoResolver := NewMockAuthflowControllerUIInfoResolver(ctrl)
		mockCookieManager := NewMockAuthflowControllerCookieManager(ctrl)

		c := &AuthflowController{
			Clock:               mockClock,
			Authflows:           mockAuthflows,
			Sessions:            mockSessionStore,
			Navigator:           mockNavigator,
			OAuthSessions:       mockOAuthSessions,
			OAuthClientResolver: mockOAuthClientResolver,
			UIInfoResolver:      mockUIInfoResolver,
			Cookies:             mockCookieManager,
			UIConfig: &config.UIConfig{
				AuthenticationFlow: &config.UIAuthenticationFlowConfig{},
			},
		}

		newFlowOutput := func() *authflow.ServiceOutput {
			return &authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_0",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
				FlowAction: &authflow.FlowAction{
					Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeIdentify),
				},
			}
		}

		Convey("create screen", func() {
			ctx := context.Background()
			s := &webapp.Session{}

			r, _ := http.NewRequestWithContext(ctx, "GET", "/authflow/login", nil)

			mockCookieManager.EXPECT().GetCookie(gomock.Any(), webapp.UILocalesCookieDef).Times(1).Return(nil, http.ErrNoCookie)
			mockAuthflows.EXPECT().CreateNewFlow(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(newFlowOutput(), nil)
			mockSessionStore.EXPECT().Update(gomock.Any(), gomock.Any()).Times(1).Return(nil)

			screen, err := c.createScreen(ctx, r, s, authflow.FlowTypeLogin, nil)
			So(err, ShouldBeNil)
			So(screen, ShouldNotBeNil)
			So(string(screen.BranchStateTokenFlowResponse.Type), ShouldEqual, "login")
		})

		Convey("ui_locales of the new flow", func() {
			ctx := context.Background()

			createWithUILocales := func(s *webapp.Session, target string) string {
				r, _ := http.NewRequestWithContext(ctx, "GET", target, nil)

				var uiLocales string
				mockAuthflows.EXPECT().CreateNewFlow(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).DoAndReturn(
					func(ctx context.Context, flow authflow.PublicFlow, opts *authflow.SessionOptions) (*authflow.ServiceOutput, error) {
						uiLocales = opts.UILocales
						return newFlowOutput(), nil
					},
				)
				mockSessionStore.EXPECT().Update(gomock.Any(), gomock.Any()).Times(1).Return(nil)

				_, err := c.createScreen(ctx, r, s, authflow.FlowTypeLogin, nil)
				So(err, ShouldBeNil)
				return uiLocales
			}

			expectOAuthSession := func(uiLocales string) *webapp.Session {
				entry := &oauthsession.Entry{
					ID: "oauth_session_id",
					T: oauthsession.T{
						AuthorizationRequest: protocol.AuthorizationRequest{
							"client_id":  "client",
							"ui_locales": uiLocales,
						},
					},
				}
				mockOAuthSessions.EXPECT().Get(gomock.Any(), "oauth_session_id").AnyTimes().Return(entry, nil)
				mockOAuthClientResolver.EXPECT().ResolveClient(gomock.Any(), "client").AnyTimes().Return(&config.OAuthClientConfig{})
				mockUIInfoResolver.EXPECT().ResolveForUI(gomock.Any(), gomock.Any()).AnyTimes().Return(&oidc.UIInfo{}, nil)
				return &webapp.Session{OAuthSessionID: "oauth_session_id"}
			}

			Convey("falls back to the cookie when neither the query nor the OAuth request has it", func() {
				mockCookieManager.EXPECT().GetCookie(gomock.Any(), webapp.UILocalesCookieDef).Times(1).Return(&http.Cookie{Value: "zh-HK"}, nil)

				So(createWithUILocales(&webapp.Session{}, "/authflow/v2/forgot_password?q_login_id_input_type=phone"), ShouldEqual, "zh-HK")
			})

			Convey("is empty when there is no cookie either", func() {
				mockCookieManager.EXPECT().GetCookie(gomock.Any(), webapp.UILocalesCookieDef).Times(1).Return(nil, http.ErrNoCookie)

				So(createWithUILocales(&webapp.Session{}, "/authflow/v2/forgot_password"), ShouldEqual, "")
			})

			Convey("prefers the query to the cookie", func() {
				So(createWithUILocales(&webapp.Session{}, "/authflow/v2/forgot_password?ui_locales=fr"), ShouldEqual, "fr")
			})

			Convey("prefers the OAuth request to the cookie", func() {
				s := expectOAuthSession("ja")

				So(createWithUILocales(s, "/authflow/v2/forgot_password"), ShouldEqual, "ja")
			})

			Convey("falls back to the cookie when the OAuth request has none", func() {
				s := expectOAuthSession("")
				mockCookieManager.EXPECT().GetCookie(gomock.Any(), webapp.UILocalesCookieDef).Times(1).Return(&http.Cookie{Value: "zh-HK"}, nil)

				So(createWithUILocales(s, "/authflow/v2/forgot_password"), ShouldEqual, "zh-HK")
			})
		})
	})
}

func TestAuthflowControllerFeedInput(t *testing.T) {
	Convey("AuthflowController.FeedInput", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuthflows := NewMockAuthflowControllerAuthflowService(ctrl)
		mockSessionStore := NewMockAuthflowControllerSessionStore(ctrl)
		mockClock := clock.NewMockClockAt("2006-01-02T03:04:05Z")
		mockNavigator := NewNoopAuthflowNavigator()

		c := AuthflowController{
			Clock:     mockClock,
			Authflows: mockAuthflows,
			Sessions:  mockSessionStore,
			Navigator: mockNavigator,
		}

		Convey("the branch does not require input to take", func() {
			r, _ := http.NewRequest("POST", "", nil)
			s := &webapp.Session{
				Authflow: &webapp.Authflow{
					AllScreens: map[string]*webapp.AuthflowScreen{},
				},
			}

			screen := &webapp.AuthflowScreenWithFlowResponse{
				Screen: &webapp.AuthflowScreen{
					StateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
					BranchStateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
				},
				StateTokenFlowResponse: &authflow.FlowResponse{
					StateToken: "authflowstate_0",
					Type:       authflow.FlowTypeLogin,
					Name:       "default",
					Action: &authflow.FlowAction{

						Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeIdentify),
					},
				},
			}

			input := map[string]any{
				"identification": "email",
				"login_id":       "johndoe@example.com",
			}

			mockAuthflows.EXPECT().FeedInput(gomock.Any(), "authflowstate_0", gomock.Any()).Times(1).Return(&authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_1",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
				FlowAction: &authflow.FlowAction{
					Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeAuthenticate),
					Data: declarative.StepAuthenticateData{
						Options: []declarative.AuthenticateOptionForOutput{
							{
								Authentication: model.AuthenticationFlowAuthenticationPrimaryPassword,
							},
						},
					},
				},
			}, nil)
			mockSessionStore.EXPECT().Update(gomock.Any(), s).Times(1).Return(nil)

			ctx := context.Background()
			result, err := c.AdvanceWithInput(ctx, r, s, screen, input, nil)
			So(err, ShouldBeNil)
			So(strings.HasPrefix(result.RedirectURI, "/authflow/v2/enter_password?x_step="), ShouldBeTrue)
		})

		Convey("the branch requires input to take", func() {
			r, _ := http.NewRequest("POST", "", nil)
			s := &webapp.Session{
				Authflow: &webapp.Authflow{
					AllScreens: map[string]*webapp.AuthflowScreen{},
				},
			}

			screen := &webapp.AuthflowScreenWithFlowResponse{
				Screen: &webapp.AuthflowScreen{
					StateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
					BranchStateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
				},
				StateTokenFlowResponse: &authflow.FlowResponse{
					StateToken: "authflowstate_0",
					Type:       authflow.FlowTypeLogin,
					Name:       "default",
					Action: &authflow.FlowAction{

						Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeIdentify),
					},
				},
			}

			input := map[string]any{
				"identification": "email",
				"login_id":       "johndoe@example.com",
			}

			mockAuthflows.EXPECT().FeedInput(gomock.Any(), "authflowstate_0", gomock.Any()).Times(1).Return(&authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_1",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
				FlowAction: &authflow.FlowAction{
					Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeAuthenticate),
					Data: declarative.StepAuthenticateData{
						Options: []declarative.AuthenticateOptionForOutput{
							{
								Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
								Channels: []model.AuthenticatorOOBChannel{
									model.AuthenticatorOOBChannelEmail,
								},
							},
						},
					},
				},
			}, nil)
			mockSessionStore.EXPECT().Update(gomock.Any(), s).Times(1).Return(nil)
			mockAuthflows.EXPECT().FeedInput(gomock.Any(), "authflowstate_1", json.RawMessage(`{"authentication":"primary_oob_otp_email","channel":"email","index":0}`)).Times(1).Return(&authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_2",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
				FlowAction: &authflow.FlowAction{
					Type:           authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeAuthenticate),
					Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
					Data: declarative.VerifyOOBOTPData{
						OTPForm:        otp.FormCode,
						DeliveryStatus: model.OTPDeliveryStatusSent,
					},
				},
			}, nil)

			ctx := context.Background()
			result, err := c.AdvanceWithInput(ctx, r, s, screen, input, nil)
			So(err, ShouldBeNil)
			So(strings.HasPrefix(result.RedirectURI, "/authflow/v2/enter_oob_otp?x_step="), ShouldBeTrue)
		})

		Convey("the passkey branch is taken by default if the user has a passkey", func() {
			r, _ := http.NewRequest("POST", "", nil)
			s := &webapp.Session{
				Authflow: &webapp.Authflow{
					AllScreens: map[string]*webapp.AuthflowScreen{},
				},
			}

			screen := &webapp.AuthflowScreenWithFlowResponse{
				Screen: &webapp.AuthflowScreen{
					StateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
					BranchStateToken: &webapp.AuthflowStateToken{
						XStep:      "step_0",
						StateToken: "authflowstate_0",
					},
				},
				StateTokenFlowResponse: &authflow.FlowResponse{
					StateToken: "authflowstate_0",
					Type:       authflow.FlowTypeLogin,
					Name:       "default",
					Action: &authflow.FlowAction{

						Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeIdentify),
					},
				},
			}

			input := map[string]any{
				"identification": "email",
				"login_id":       "johndoe@example.com",
			}

			// The OOB OTP branch comes first, but it must not be taken,
			// so no OTP is sent.
			mockAuthflows.EXPECT().FeedInput(gomock.Any(), "authflowstate_0", gomock.Any()).Times(1).Return(&authflow.ServiceOutput{
				Flow: &authflow.Flow{
					FlowID:     "authflow_id",
					StateToken: "authflowstate_1",
				},
				FlowReference: &authflow.FlowReference{
					Type: authflow.FlowTypeLogin,
					Name: "default",
				},
				FlowAction: &authflow.FlowAction{
					Type: authflow.FlowActionTypeFromStepType(config.AuthenticationFlowStepTypeAuthenticate),
					Data: declarative.StepAuthenticateData{
						Options: []declarative.AuthenticateOptionForOutput{
							{
								Authentication: model.AuthenticationFlowAuthenticationPrimaryOOBOTPEmail,
								Channels: []model.AuthenticatorOOBChannel{
									model.AuthenticatorOOBChannelEmail,
								},
							},
							{
								Authentication: model.AuthenticationFlowAuthenticationPrimaryPassword,
							},
							{
								Authentication: model.AuthenticationFlowAuthenticationPrimaryPasskey,
							},
						},
					},
				},
			}, nil)
			mockSessionStore.EXPECT().Update(gomock.Any(), s).Times(1).Return(nil)

			ctx := context.Background()
			result, err := c.AdvanceWithInput(ctx, r, s, screen, input, nil)
			So(err, ShouldBeNil)
			So(strings.HasPrefix(result.RedirectURI, "/authflow/v2/use_passkey?x_step="), ShouldBeTrue)
		})
	})
}

func TestIsChannelSwitch(t *testing.T) {
	Convey("isChannelSwitch", t, func() {
		makePage := func(data authflow.Data, takenIndex *int) *webapp.AuthflowScreenWithFlowResponse {
			return &webapp.AuthflowScreenWithFlowResponse{
				Screen: &webapp.AuthflowScreen{TakenBranchIndex: takenIndex},
				BranchStateTokenFlowResponse: &authflow.FlowResponse{
					Action: &authflow.FlowAction{Data: data},
				},
			}
		}
		idx := func(i int) *int { return &i }

		Convey("is not a switch from the password page to a phone code", func() {
			page := makePage(declarative.StepAuthenticateData{}, idx(0))
			So(isChannelSwitch(page, &webapp.TakeBranchInput{Index: 1}), ShouldBeFalse)
		})
		Convey("is a switch from one channel of a phone to another", func() {
			page := makePage(declarative.StepAuthenticateData{}, idx(1))
			So(isChannelSwitch(page, &webapp.TakeBranchInput{Index: 1, Channel: model.AuthenticatorOOBChannelWhatsapp}), ShouldBeTrue)
		})
		Convey("is not a switch to another phone", func() {
			page := makePage(declarative.StepAuthenticateData{}, idx(1))
			So(isChannelSwitch(page, &webapp.TakeBranchInput{Index: 2}), ShouldBeFalse)
		})
		Convey("applies to the create authenticator step", func() {
			So(isChannelSwitch(makePage(declarative.CreateAuthenticatorData{}, idx(1)), &webapp.TakeBranchInput{Index: 1}), ShouldBeTrue)
			So(isChannelSwitch(makePage(declarative.CreateAuthenticatorData{}, idx(0)), &webapp.TakeBranchInput{Index: 1}), ShouldBeFalse)
		})
		Convey("is always a switch in the verify step, which has a single target", func() {
			page := makePage(declarative.SelectOOBOTPChannelsData{}, idx(0))
			So(isChannelSwitch(page, &webapp.TakeBranchInput{Index: 1}), ShouldBeTrue)
		})
		Convey("is not a switch without a taken branch or a branch response", func() {
			So(isChannelSwitch(makePage(declarative.StepAuthenticateData{}, nil), &webapp.TakeBranchInput{Index: 0}), ShouldBeFalse)
			So(isChannelSwitch(&webapp.AuthflowScreenWithFlowResponse{}, &webapp.TakeBranchInput{Index: 0}), ShouldBeFalse)
		})
	})
}
