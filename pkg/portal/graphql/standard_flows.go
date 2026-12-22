package graphql

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/graphql-go/graphql"

	"github.com/authgear/authgear-server/pkg/lib/authenticationflow/declarative"
	"github.com/authgear/authgear-server/pkg/lib/config"
)

var standardFlowSignupLoginIDs = graphql.NewEnum(graphql.EnumConfig{
	Name:        "StandardFlowSignupLoginIDs",
	Description: "Whether the standard sign-up flow asks for one of the login IDs or all of them",
	Values: graphql.EnumValueConfigMap{
		"ONE_OF": &graphql.EnumValueConfig{Value: declarative.SignupLoginIDsOneOf},
		"ALL_OF": &graphql.EnumValueConfig{Value: declarative.SignupLoginIDsAllOf},
	},
})

var standardFlowFormFieldInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name:        "StandardFlowFormFieldInput",
	Description: "A user profile field that the standard sign-up flow asks for",
	Fields: graphql.InputObjectConfigFieldMap{
		"pointer":  &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"required": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Boolean)},
	},
})

// Source is *config.AuthenticationFlowConfig holding one flow of each type.
var standardAuthenticationFlows = graphql.NewObject(graphql.ObjectConfig{
	Name:        "StandardAuthenticationFlows",
	Description: "The standard authentication flow of each type that Authgear generates",
	Fields: graphql.Fields{
		"signupFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowSignupFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return p.Source.(*config.AuthenticationFlowConfig).SignupFlows[0], nil
			},
		},
		"promoteFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowSignupFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return p.Source.(*config.AuthenticationFlowConfig).PromoteFlows[0], nil
			},
		},
		"loginFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowLoginFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return p.Source.(*config.AuthenticationFlowConfig).LoginFlows[0], nil
			},
		},
		"signupLoginFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowSignupLoginFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return p.Source.(*config.AuthenticationFlowConfig).SignupLoginFlows[0], nil
			},
		},
		"reauthFlow": &graphql.Field{
			Type: graphql.NewNonNull(AuthenticationFlowReauthFlow),
			Resolve: func(p graphql.ResolveParams) (any, error) {
				return p.Source.(*config.AuthenticationFlowConfig).ReauthFlows[0], nil
			},
		},
		"accountRecoveryFlow": &graphql.Field{
			Description: "Null when the app's settings give no way to recover an account.",
			Type:        AuthenticationFlowAccountRecoveryFlow,
			Resolve: func(p graphql.ResolveParams) (any, error) {
				flows := p.Source.(*config.AuthenticationFlowConfig).AccountRecoveryFlows
				// Return an untyped nil so that no flow resolves to null.
				if len(flows) == 0 {
					return nil, nil
				}
				return flows[0], nil
			},
		},
	},
})

var standardAuthenticationFlowsArgs = graphql.FieldConfigArgument{
	"appConfig": &graphql.ArgumentConfig{
		Type: graphql.NewNonNull(AppConfig),
	},
	"signupLoginIDs": &graphql.ArgumentConfig{
		Type: graphql.NewNonNull(standardFlowSignupLoginIDs),
	},
	"signupFormFields": &graphql.ArgumentConfig{
		Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(standardFlowFormFieldInput))),
	},
}

func resolveStandardAuthenticationFlows(ctx context.Context, args map[string]any) (*config.AuthenticationFlowConfig, error) {
	appConfigJSON, err := json.Marshal(args["appConfig"])
	if err != nil {
		return nil, err
	}
	appConfig, err := config.Parse(ctx, appConfigJSON)
	if err != nil {
		return nil, err
	}

	mode, ok := args["signupLoginIDs"].(declarative.SignupLoginIDsMode)
	if !ok {
		return nil, fmt.Errorf("invalid signupLoginIDs: %v", args["signupLoginIDs"])
	}

	rawFields, ok := args["signupFormFields"].([]any)
	if !ok {
		return nil, fmt.Errorf("invalid signupFormFields: %v", args["signupFormFields"])
	}
	fields := make([]*config.AuthenticationFlowFormField, 0, len(rawFields))
	for _, raw := range rawFields {
		m, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid signupFormFields item: %v", raw)
		}
		pointer, ok := m["pointer"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid signupFormFields pointer: %v", m["pointer"])
		}
		required, ok := m["required"].(bool)
		if !ok {
			return nil, fmt.Errorf("invalid signupFormFields required: %v", m["required"])
		}
		fields = append(fields, &config.AuthenticationFlowFormField{
			UserProfile: &config.AuthenticationFlowFormFieldUserProfile{
				Pointer:  pointer,
				Required: required,
			},
		})
	}

	return declarative.GenerateStandardFlows(appConfig, declarative.GenerateOptions{
		SignupLoginIDs:   mode,
		SignupFormFields: fields,
	}), nil
}
