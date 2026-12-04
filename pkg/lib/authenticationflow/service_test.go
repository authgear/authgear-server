package authenticationflow

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/iawaknahc/jsonschema/pkg/jsonpointer"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/uiparam"
	"github.com/authgear/authgear-server/pkg/util/validation"
)

func init() {
	RegisterIntent(&intentWithAuthenticationInfo{})
	RegisterIntent(&intentServiceContext{})
	RegisterIntent(&intentNilInput{})
	RegisterNode(&nodeServiceContext{})
	RegisterNode(&nodeNilInput{})
}

func TestService(t *testing.T) {
	Convey("Service", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		httpReq, _ := http.NewRequest("POST", "", nil)
		ctx := context.Background()
		deps := &Dependencies{
			HTTPRequest: httpReq,
		}
		database := &db.MockHandle{}
		store := NewMockStore(ctrl)
		uiInfoResolver := NewMockServiceUIInfoResolver(ctrl)

		service := &Service{
			Deps:           deps,
			Store:          store,
			Database:       database,
			UIInfoResolver: uiInfoResolver,
		}

		Convey("CreateNewFlow with intent expecting non-nil input at the beginning", func() {
			rng = rand.New(rand.NewSource(0))

			intent := &intentAuthenticate{
				PretendLoginIDExists: false,
			}

			gomock.InOrder(
				store.EXPECT().CreateSession(gomock.Any(), gomock.Any()).Return(nil),
				store.EXPECT().CreateFlow(gomock.Any(), gomock.Any()).Return(nil),
			)

			output, err := service.CreateNewFlow(ctx, intent, &SessionOptions{})
			So(err, ShouldBeNil)

			So(output, ShouldResemble, &ServiceOutput{
				Flow: &Flow{
					FlowID:     "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					StateToken: "authflowstate_1WPH8EXJFWMAZ7M8Y9EGAG34SPW86VXT",
					Intent:     intent,
				},
				FlowReference: &FlowReference{},
				Session: &Session{
					FlowID: "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
				},
				SessionOutput: &SessionOutput{
					FlowID: "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
				},
			})
		})

		SkipConvey("CreateNewFlow with intent expecting nil input at the beginning", func() {
			rng = rand.New(rand.NewSource(0))

			intent := &intentNilInput{}

			gomock.InOrder(
				store.EXPECT().CreateSession(gomock.Any(), gomock.Any()).Return(nil),
				store.EXPECT().CreateFlow(gomock.Any(), gomock.Any()).Return(nil),

				uiInfoResolver.EXPECT().SetAuthenticationInfoInQuery(gomock.Any(), gomock.Any()).Return(""),

				store.EXPECT().DeleteSession(gomock.Any(), gomock.Any()).Return(nil),
				store.EXPECT().DeleteFlow(gomock.Any(), gomock.Any()).Return(nil),
			)

			output, err := service.CreateNewFlow(ctx, intent, &SessionOptions{})
			So(errors.Is(err, ErrEOF), ShouldBeTrue)
			So(output, ShouldResemble, &ServiceOutput{
				Flow: &Flow{
					FlowID:     "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					StateToken: "authflowstate_Y37GSHFPM7259WFBY64B4HTJ4PM8G482",
					Intent:     intent,
					Nodes: []Node{
						{
							Type:   NodeTypeSimple,
							Simple: &nodeNilInput{},
						},
					},
				},
				FlowAction: &FlowAction{
					Type: FlowActionTypeFinished,
					Data: &DataFinishRedirectURI{},
				},
				Session: &Session{
					FlowID: "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
				},
				SessionOutput: &SessionOutput{
					FlowID: "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
				},
			})
		})

		SkipConvey("FeedInput", func() {
			rng = rand.New(rand.NewSource(0))

			intent := &intentAuthenticate{
				PretendLoginIDExists: false,
			}
			flow := &Flow{
				FlowID:     "flow-id",
				StateToken: "state-id",
				Intent:     intent,
			}
			session := &Session{
				FlowID: "flow-id",
			}

			gomock.InOrder(
				store.EXPECT().GetFlowByStateToken(gomock.Any(), flow.StateToken).Times(1).Return(flow, nil),
				store.EXPECT().GetSession(gomock.Any(), flow.FlowID).Return(session, nil),
				store.EXPECT().GetFlowByStateToken(gomock.Any(), flow.StateToken).Times(1).Return(flow, nil),
				store.EXPECT().CreateFlow(gomock.Any(), gomock.Any()).Return(nil),
			)

			output, err := service.FeedInput(ctx, flow.StateToken, json.RawMessage(`{
				"login_id": "user@example.com"
			}`))
			So(err, ShouldBeNil)
			So(output, ShouldResemble, &ServiceOutput{
				Flow: &Flow{
					FlowID:     "flow-id",
					StateToken: "authflowstate_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					Intent:     intent,
					Nodes: []Node{
						{
							Type: NodeTypeSubFlow,
							SubFlow: &Flow{
								Intent: &intentSignup{
									LoginID: "user@example.com",
								},
								Nodes: []Node{
									{
										Type: NodeTypeSubFlow,

										SubFlow: &Flow{
											Intent: &intentAddLoginID{
												LoginID: "user@example.com",
											},
											Nodes: []Node{
												{
													Type: NodeTypeSimple,
													Simple: &nodeVerifyLoginID{
														LoginID: "user@example.com",
														OTP:     "123456",
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
				FlowReference: &FlowReference{},
				Session: &Session{
					FlowID: "flow-id",
				},
				SessionOutput: &SessionOutput{
					FlowID: "flow-id",
				},
			})
		})
	})
}

func TestServiceFinish(t *testing.T) {
	Convey("Service.finish", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()
		store := NewMockStore(ctrl)
		issuer := NewMockOAuthCodeIssuer(ctrl)
		service := &Service{
			Deps:            &Dependencies{},
			Store:           store,
			Database:        &db.MockHandle{},
			OAuthCodeIssuer: issuer,
		}

		entry := &authenticationinfo.Entry{ID: "auth-info-id"}
		newFlow := func() *Flow {
			return &Flow{FlowID: "flow-id", Intent: &intentWithAuthenticationInfo{Entry: entry}}
		}
		newFlowAction := func() *FlowAction {
			return &FlowAction{Type: FlowActionTypeFinished, Data: &DataFinishRedirectURI{FinishRedirectURI: "https://example.com"}}
		}

		Convey("with FinishWithOAuthCode", func() {
			session := &Session{FlowID: "flow-id", OAuthSessionID: "oauth-session-id", FinishWithOAuthCode: true}
			flow := newFlow()
			flowAction := newFlowAction()

			Convey("replaces the finish data with the code", func() {
				gomock.InOrder(
					issuer.EXPECT().IssueCodeForAuthenticationFlow(gomock.Any(), "oauth-session-id", entry).Return("the-code", nil),
					issuer.EXPECT().DeleteConsumedState(gomock.Any(), "oauth-session-id", entry).Return(nil),
					store.EXPECT().DeleteSession(gomock.Any(), session).Return(nil),
					store.EXPECT().DeleteFlow(gomock.Any(), flow).Return(nil),
				)

				_, err := service.finish(ctx, session, flow, flowAction)
				So(err, ShouldBeNil)
				So(flowAction.Data, ShouldResemble, &DataFinishCode{Code: "the-code"})
			})

			Convey("a failed cleanup does not fail the flow", func() {
				gomock.InOrder(
					issuer.EXPECT().IssueCodeForAuthenticationFlow(gomock.Any(), gomock.Any(), gomock.Any()).Return("the-code", nil),
					issuer.EXPECT().DeleteConsumedState(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("redis down")),
					store.EXPECT().DeleteSession(gomock.Any(), session).Return(nil),
					store.EXPECT().DeleteFlow(gomock.Any(), flow).Return(nil),
				)

				_, err := service.finish(ctx, session, flow, flowAction)
				So(err, ShouldBeNil)
				So(flowAction.Data, ShouldResemble, &DataFinishCode{Code: "the-code"})
			})

			Convey("keeps the flow and its state when the issuer fails", func() {
				issuer.EXPECT().IssueCodeForAuthenticationFlow(gomock.Any(), gomock.Any(), gomock.Any()).Return("", errors.New("failed"))

				_, err := service.finish(ctx, session, flow, flowAction)
				So(err, ShouldBeError, "failed")
				So(flowAction.Data, ShouldResemble, &DataFinishRedirectURI{FinishRedirectURI: "https://example.com"})
			})

			Convey("fails without authentication info", func() {
				flow.Intent = &intentWithAuthenticationInfo{}

				_, err := service.finish(ctx, session, flow, flowAction)
				So(err, ShouldEqual, ErrNoAuthenticationInfo)
			})
		})

		Convey("without FinishWithOAuthCode", func() {
			session := &Session{FlowID: "flow-id"}
			flow := newFlow()
			flowAction := newFlowAction()

			gomock.InOrder(
				store.EXPECT().DeleteSession(gomock.Any(), session).Return(nil),
				store.EXPECT().DeleteFlow(gomock.Any(), flow).Return(nil),
			)

			_, err := service.finish(ctx, session, flow, flowAction)
			So(err, ShouldBeNil)
			So(flowAction.Data, ShouldResemble, &DataFinishRedirectURI{FinishRedirectURI: "https://example.com"})
		})
	})
}

// intentWithAuthenticationInfo ends the flow with an authentication info entry.
type intentWithAuthenticationInfo struct {
	intentNilInput
	Entry *authenticationinfo.Entry `json:"-"`
}

var _ AuthenticationInfoEntryGetter = &intentWithAuthenticationInfo{}

func (*intentWithAuthenticationInfo) Kind() string {
	return "intentWithAuthenticationInfo"
}

func (i *intentWithAuthenticationInfo) GetAuthenticationInfoEntry(ctx context.Context, deps *Dependencies, flows Flows) *authenticationinfo.Entry {
	return i.Entry
}

type intentNilInput struct{}

var _ PublicFlow = &intentNilInput{}

func (*intentNilInput) Kind() string {
	return "intentNilInput"
}

func (*intentNilInput) FlowType() FlowType {
	return ""
}

func (*intentNilInput) FlowInit(r FlowReference, startFrom jsonpointer.T) {}

func (*intentNilInput) FlowFlowReference() FlowReference {
	return FlowReference{}
}

func (*intentNilInput) FlowRootObject(deps *Dependencies) (config.AuthenticationFlowObject, error) {
	return nil, nil
}

func (*intentNilInput) CanReactTo(ctx context.Context, deps *Dependencies, flows Flows) (InputSchema, error) {
	if len(flows.Nearest.Nodes) == 0 {
		return nil, nil
	}
	return nil, ErrEOF
}

func (*intentNilInput) ReactTo(ctx context.Context, deps *Dependencies, flows Flows, input Input) (ReactToResult, error) {
	return NewNodeSimple(&nodeNilInput{}), nil
}

type nodeNilInput struct {
	ClientID string
}

func (*nodeNilInput) Kind() string {
	return "nodeNilInput"
}

type intentServiceContextData struct {
	*DataFinishRedirectURI
	Foobar string
}

func (*intentServiceContextData) Data() {}

type intentServiceContext struct{}

var _ PublicFlow = &intentServiceContext{}
var _ CookieGetter = &intentServiceContext{}
var _ EndOfFlowDataOutputer = &intentServiceContext{}

func (*intentServiceContext) Kind() string {
	return "intentServiceContext"
}

func (*intentServiceContext) FlowType() FlowType {
	return ""
}

func (*intentServiceContext) FlowInit(r FlowReference, startFrom jsonpointer.T) {}

func (*intentServiceContext) FlowFlowReference() FlowReference {
	return FlowReference{}
}

func (*intentServiceContext) FlowRootObject(deps *Dependencies) (config.AuthenticationFlowObject, error) {
	return nil, nil
}

func (*intentServiceContext) CanReactTo(ctx context.Context, deps *Dependencies, flows Flows) (InputSchema, error) {
	if len(flows.Nearest.Nodes) == 0 {
		return &inputServiceContext{}, nil
	}
	return nil, ErrEOF
}

func (*intentServiceContext) ReactTo(ctx context.Context, deps *Dependencies, flows Flows, input Input) (ReactToResult, error) {
	var inputServiceContext InputServiceContext

	switch {
	case AsInput(input, &inputServiceContext):
		return NewNodeSimple(&nodeServiceContext{
			ClientID: uiparam.GetUIParam(ctx).ClientID,
		}), nil
	default:
		return nil, ErrIncompatibleInput
	}

}

func (*intentServiceContext) OutputEndOfFlowData(ctx context.Context, deps *Dependencies, flows Flows, baseData *DataFinishRedirectURI) (Data, error) {
	return &intentServiceContextData{
		DataFinishRedirectURI: baseData,
		Foobar:                "42",
	}, nil
}

func (*intentServiceContext) GetCookies(ctx context.Context, deps *Dependencies, flows Flows) ([]*http.Cookie, error) {
	return []*http.Cookie{
		{
			Name:  "intentServiceContext",
			Value: "intentServiceContext",
		},
	}, nil
}

type inputServiceContext struct{}

var _ InputSchema = &inputServiceContext{}
var _ Input = &inputServiceContext{}
var _ InputServiceContext = &inputServiceContext{}

func (*inputServiceContext) GetJSONPointer() jsonpointer.T {
	return nil
}

func (i *inputServiceContext) GetFlowRootObject() config.AuthenticationFlowObject {
	return nil
}

func (*inputServiceContext) SchemaBuilder() validation.SchemaBuilder {
	return validation.SchemaBuilder{}
}

func (*inputServiceContext) MakeInput(ctx context.Context, rawMessage json.RawMessage) (Input, error) {
	var input inputServiceContext
	err := json.Unmarshal(rawMessage, &input)
	if err != nil {
		return nil, err
	}
	return &input, nil
}

func (*inputServiceContext) Input() {}

func (*inputServiceContext) Marker() {}

type InputServiceContext interface {
	Marker()
}

type nodeServiceContext struct {
	ClientID string
}

var _ NodeSimple = &nodeServiceContext{}
var _ CookieGetter = &nodeServiceContext{}

func (*nodeServiceContext) Kind() string {
	return "nodeServiceContext"
}

func (*nodeServiceContext) GetCookies(ctx context.Context, deps *Dependencies, flows Flows) ([]*http.Cookie, error) {
	return []*http.Cookie{
		{
			Name:  "nodeServiceContext",
			Value: "nodeServiceContext",
		},
	}, nil
}

func TestServiceContext(t *testing.T) {
	Convey("Service Context", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()
		httpReq, _ := http.NewRequest("POST", "", nil)
		deps := &Dependencies{
			HTTPRequest: httpReq,
		}
		database := &db.MockHandle{}
		uiConfig := &config.UIConfig{AuthenticationFlow: &config.UIAuthenticationFlowConfig{}}
		store := NewMockStore(ctrl)
		uiInfoResolver := NewMockServiceUIInfoResolver(ctrl)
		oauthClientResolver := NewMockOAuthClientResolver(ctrl)

		service := &Service{
			Deps:                deps,
			Store:               store,
			Database:            database,
			UIConfig:            uiConfig,
			UIInfoResolver:      uiInfoResolver,
			OAuthClientResolver: oauthClientResolver,
		}

		Convey("Populate context", func() {
			rng = rand.New(rand.NewSource(0))

			intent := &intentServiceContext{}

			store.EXPECT().CreateSession(gomock.Any(), gomock.Any()).Return(nil)
			store.EXPECT().CreateFlow(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
			store.EXPECT().DeleteSession(gomock.Any(), gomock.Any()).Return(nil)
			store.EXPECT().DeleteFlow(gomock.Any(), gomock.Any()).Return(nil)

			oauthClientResolver.EXPECT().ResolveClient(gomock.Any(), "client-id").Return(&config.OAuthClientConfig{})

			output, err := service.CreateNewFlow(ctx, intent, &SessionOptions{
				ClientID: "client-id",
			})
			So(err, ShouldBeNil)

			store.EXPECT().GetSession(gomock.Any(), output.Flow.FlowID).Return(output.Session, nil)
			store.EXPECT().GetFlowByStateToken(gomock.Any(), output.Flow.StateToken).Times(2).Return(output.Flow, nil)

			output, err = service.FeedInput(
				ctx,
				output.Flow.StateToken,
				json.RawMessage(`{}`),
			)
			So(errors.Is(err, ErrEOF), ShouldBeTrue)
			So(output, ShouldResemble, &ServiceOutput{
				Flow: &Flow{
					FlowID:     "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					StateToken: "authflowstate_Y37GSHFPM7259WFBY64B4HTJ4PM8G482",
					Intent:     intent,
					Nodes: []Node{
						{
							Type: NodeTypeSimple,
							Simple: &nodeServiceContext{
								ClientID: "client-id",
							},
						},
					},
				},
				FlowAction: &FlowAction{
					Type: FlowActionTypeFinished,
					Data: &intentServiceContextData{
						DataFinishRedirectURI: &DataFinishRedirectURI{},
						Foobar:                "42",
					},
				},
				FlowReference: &FlowReference{},
				Session: &Session{
					FlowID:   "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					ClientID: "client-id",
				},
				SessionOutput: &SessionOutput{
					FlowID:   "authflow_TJSAV0F58G8VBWREZ22YBMAW1A0GFCD4",
					ClientID: "client-id",
				},
				Cookies: []*http.Cookie{
					{
						Name:  "nodeServiceContext",
						Value: "nodeServiceContext",
					},
					{
						Name:  "intentServiceContext",
						Value: "intentServiceContext",
					},
				},
			})
		})
	})
}

type schemaWithFlowActionType struct {
	root config.AuthenticationFlowObject
}

func (s *schemaWithFlowActionType) GetJSONPointer() jsonpointer.T {
	return jsonpointer.T{"steps", "0", "one_of", "0"}
}
func (s *schemaWithFlowActionType) GetFlowRootObject() config.AuthenticationFlowObject {
	return s.root
}
func (s *schemaWithFlowActionType) SchemaBuilder() validation.SchemaBuilder {
	return validation.SchemaBuilder{}
}
func (s *schemaWithFlowActionType) MakeInput(ctx context.Context, rawMessage json.RawMessage) (Input, error) {
	return nil, nil
}
func (s *schemaWithFlowActionType) FlowActionType() FlowActionType {
	return FlowActionType(config.AuthenticationFlowStepTypeFillForm)
}

type intentWithFlowActionTypeSchema struct {
	schema InputSchema
}

func (*intentWithFlowActionTypeSchema) Kind() string { return "intentWithFlowActionTypeSchema" }
func (i *intentWithFlowActionTypeSchema) CanReactTo(ctx context.Context, deps *Dependencies, flows Flows) (InputSchema, error) {
	return i.schema, nil
}
func (i *intentWithFlowActionTypeSchema) ReactTo(ctx context.Context, deps *Dependencies, flows Flows, input Input) (ReactToResult, error) {
	return nil, ErrIncompatibleInput
}

func TestServiceGetFlowAction(t *testing.T) {
	Convey("Service.getFlowAction", t, func() {
		ctx := context.Background()
		service := &Service{Deps: &Dependencies{}}
		session := &Session{}

		root := &config.AuthenticationFlowSignupFlow{
			Steps: []*config.AuthenticationFlowSignupFlowStep{
				{
					Type: config.AuthenticationFlowSignupFlowStepTypeIdentify,
					OneOf: []*config.AuthenticationFlowSignupFlowOneOf{
						{Identification: "email"},
					},
				},
			},
		}

		Convey("uses the action type of the schema, not the one of the JSON pointer", func() {
			flow := NewFlow("flow-id", &intentWithFlowActionTypeSchema{schema: &schemaWithFlowActionType{root: root}})
			action, err := service.getFlowAction(ctx, session, flow)
			So(err, ShouldBeNil)
			So(action.Type, ShouldEqual, FlowActionType("fill_form"))
		})

		Convey("a schema without it uses the JSON pointer", func() {
			flow := NewFlow("flow-id", &intentWithFlowActionTypeSchema{schema: &schemaWithoutFlowActionType{
				schemaWithFlowActionType: schemaWithFlowActionType{root: root},
			}})
			action, err := service.getFlowAction(ctx, session, flow)
			So(err, ShouldBeNil)
			So(action.Type, ShouldEqual, FlowActionType("identify"))
			So(string(action.Identification), ShouldEqual, "email")
		})
	})
}

// schemaWithoutFlowActionType hides FlowActionType of the embedded schema.
type schemaWithoutFlowActionType struct {
	schemaWithFlowActionType
}

func (s *schemaWithoutFlowActionType) FlowActionType() {}
