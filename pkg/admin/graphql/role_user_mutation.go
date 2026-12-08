package graphql

import (
	"github.com/graphql-go/graphql"

	relay "github.com/authgear/authgear-server/pkg/graphqlgo/relay"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/event/nonblocking"
	"github.com/authgear/authgear-server/pkg/api/model"
	"github.com/authgear/authgear-server/pkg/lib/rolesgroups"
	"github.com/authgear/authgear-server/pkg/util/graphqlutil"
	"github.com/authgear/authgear-server/pkg/util/slice"
)

var addRoleToUsersInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "AddRoleToUsersInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"roleKey": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "The key of the role.",
		},
		"userIDs": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.ID)),
			Description: "The list of user ids.",
		},
	},
})

var addRoleToUsersPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "AddRoleToUsersPayload",
	Fields: graphql.Fields{
		"role": &graphql.Field{
			Type: graphql.NewNonNull(nodeRole),
		},
	},
})

var _ = registerMutationField(
	"addRoleToUsers",
	&graphql.Field{
		Description: "Add the role to the users.",
		Type:        graphql.NewNonNull(addRoleToUsersPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(addRoleToUsersInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			roleKey := input["roleKey"].(string)
			userIDIfaces := input["userIDs"].([]any)
			userNodeIDs := make([]string, len(userIDIfaces))
			for i, v := range userIDIfaces {
				userNodeIDs[i] = v.(string)
			}
			userIDs := make([]string, len(userIDIfaces))
			for i, v := range userNodeIDs {
				resolvedNodeID := relay.FromGlobalID(v)
				if resolvedNodeID == nil || resolvedNodeID.Type != typeUser {
					return nil, apierrors.NewInvalid("invalid user ID")
				}
				userIDs[i] = resolvedNodeID.ID
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			options := &rolesgroups.AddRoleToUsersOptions{
				RoleKey: roleKey,
				UserIDs: userIDs,
			}
			roleID, err := gqlCtx.RolesGroupsFacade.AddRoleToUsers(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationAddRoleToUsersExecutedEventPayload{
				UserIDs: userIDs,
				RoleKey: roleKey,
			})
			if err != nil {
				return nil, err
			}

			role, err := gqlCtx.RolesGroupsFacade.GetRole(ctx, roleID)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewRoleUserAddedEventPayload([]*model.Role{role}, userIDs))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"role": gqlCtx.Roles.Load(ctx, roleID),
			}).Value, nil

		},
	},
)

var removeRoleFromUsersInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "RemoveRoleFromUsersInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"roleKey": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "The key of the role.",
		},
		"userIDs": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.ID)),
			Description: "The list of user ids.",
		},
	},
})

var removeRoleFromUsersPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "RemoveRoleFromUsersPayload",
	Fields: graphql.Fields{
		"role": &graphql.Field{
			Type: graphql.NewNonNull(nodeRole),
		},
	},
})

var _ = registerMutationField(
	"removeRoleFromUsers",
	&graphql.Field{
		Description: "Remove the role to the users.",
		Type:        graphql.NewNonNull(removeRoleFromUsersPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(removeRoleFromUsersInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			roleKey := input["roleKey"].(string)
			userIDIfaces := input["userIDs"].([]any)
			userNodeIDs := make([]string, len(userIDIfaces))
			for i, v := range userIDIfaces {
				userNodeIDs[i] = v.(string)
			}
			userIDs := make([]string, len(userIDIfaces))
			for i, v := range userNodeIDs {
				resolvedNodeID := relay.FromGlobalID(v)
				if resolvedNodeID == nil || resolvedNodeID.Type != typeUser {
					return nil, apierrors.NewInvalid("invalid user ID")
				}
				userIDs[i] = resolvedNodeID.ID
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			options := &rolesgroups.RemoveRoleFromUsersOptions{
				RoleKey: roleKey,
				UserIDs: userIDs,
			}
			roleID, err := gqlCtx.RolesGroupsFacade.RemoveRoleFromUsers(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationRemoveRoleFromUsersExecutedEventPayload{
				UserIDs: userIDs,
				RoleKey: roleKey,
			})
			if err != nil {
				return nil, err
			}

			role, err := gqlCtx.RolesGroupsFacade.GetRole(ctx, roleID)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewRoleUserRemovedEventPayload([]*model.Role{role}, userIDs))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"role": gqlCtx.Roles.Load(ctx, roleID),
			}).Value, nil

		},
	},
)

var addUserToRolesInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "AddUserToRolesInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"userID": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.ID),
			Description: "The id of the user.",
		},
		"roleKeys": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.String)),
			Description: "The list of role keys.",
		},
	},
})

var addUserToRolesPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "AddUserToRolesPayload",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: graphql.NewNonNull(nodeUser),
		},
	},
})

var _ = registerMutationField(
	"addUserToRoles",
	&graphql.Field{
		Description: "Add the user to the roles.",
		Type:        graphql.NewNonNull(addUserToRolesPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(addUserToRolesInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			userNodeID := input["userID"].(string)
			resolvedNodeID := relay.FromGlobalID(userNodeID)
			if resolvedNodeID == nil || resolvedNodeID.Type != typeUser {
				return nil, apierrors.NewInvalid("invalid user ID")
			}
			userID := resolvedNodeID.ID
			roleKeyIfaces := input["roleKeys"].([]any)
			roleKeys := make([]string, len(roleKeyIfaces))
			for i, v := range roleKeyIfaces {
				roleKeys[i] = v.(string)
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			roles, err := gqlCtx.RolesGroupsFacade.ListAllRolesByKeys(ctx, roleKeys)
			if err != nil {
				return nil, err
			}

			options := &rolesgroups.AddUserToRolesOptions{
				UserID:   userID,
				RoleKeys: roleKeys,
			}
			err = gqlCtx.RolesGroupsFacade.AddUserToRoles(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationAddUserToRolesExecutedEventPayload{
				UserID_: userID,
				RoleIDs: slice.Map(roles, func(r *model.Role) string { return r.ID }),
			})
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewRoleUserAddedEventPayload(roles, []string{userID}))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"user": gqlCtx.Users.Load(ctx, userID),
			}).Value, nil

		},
	},
)

var removeUserFromRolesInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "RemoveUserFromRolesInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"userID": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.ID),
			Description: "The id of the user.",
		},
		"roleKeys": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.String)),
			Description: "The list of role keys.",
		},
	},
})

var removeUserFromRolesPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "RemoveUserFromRolesPayload",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: graphql.NewNonNull(nodeUser),
		},
	},
})

var _ = registerMutationField(
	"removeUserFromRoles",
	&graphql.Field{
		Description: "Remove the user from the roles.",
		Type:        graphql.NewNonNull(removeUserFromRolesPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(removeUserFromRolesInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			userNodeID := input["userID"].(string)
			resolvedNodeID := relay.FromGlobalID(userNodeID)
			if resolvedNodeID == nil || resolvedNodeID.Type != typeUser {
				return nil, apierrors.NewInvalid("invalid user ID")
			}
			userID := resolvedNodeID.ID
			roleKeyIfaces := input["roleKeys"].([]any)
			roleKeys := make([]string, len(roleKeyIfaces))
			for i, v := range roleKeyIfaces {
				roleKeys[i] = v.(string)
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			roles, err := gqlCtx.RolesGroupsFacade.ListAllRolesByKeys(ctx, roleKeys)
			if err != nil {
				return nil, err
			}

			options := &rolesgroups.RemoveUserFromRolesOptions{
				UserID:   userID,
				RoleKeys: roleKeys,
			}
			err = gqlCtx.RolesGroupsFacade.RemoveUserFromRoles(ctx, options)
			if err != nil {
				return nil, err
			}
			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationRemoveUserFromRolesExecutedEventPayload{
				UserID_: userID,
				RoleIDs: slice.Map(roles, func(r *model.Role) string { return r.ID }),
			})
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewRoleUserRemovedEventPayload(roles, []string{userID}))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"user": gqlCtx.Users.Load(ctx, userID),
			}).Value, nil

		},
	},
)
