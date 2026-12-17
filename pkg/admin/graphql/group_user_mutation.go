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

var addGroupToUsersInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "AddGroupToUsersInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"groupKey": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "The key of the group.",
		},
		"userIDs": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.ID)),
			Description: "The list of user ids.",
		},
	},
})

var addGroupToUsersPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "AddGroupToUsersPayload",
	Fields: graphql.Fields{
		"group": &graphql.Field{
			Type: graphql.NewNonNull(nodeGroup),
		},
	},
})

var _ = registerMutationField(
	"addGroupToUsers",
	&graphql.Field{
		Description: "Add the group to the users.",
		Type:        graphql.NewNonNull(addGroupToUsersPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(addGroupToUsersInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			groupKey := input["groupKey"].(string)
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

			options := &rolesgroups.AddGroupToUsersOptions{
				GroupKey: groupKey,
				UserIDs:  userIDs,
			}
			groupID, err := gqlCtx.RolesGroupsFacade.AddGroupToUsers(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationAddGroupToUsersExecutedEventPayload{
				UserIDs: userIDs,
				GroupID: groupID,
			})
			if err != nil {
				return nil, err
			}

			group, err := gqlCtx.RolesGroupsFacade.GetGroup(ctx, groupID)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewGroupUserAddedEventPayload([]*model.Group{group}, userIDs))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"group": gqlCtx.Groups.Load(ctx, groupID),
			}).Value, nil

		},
	},
)

var removeGroupFromUsersInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "RemoveGroupFromUsersInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"groupKey": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "The key of the group.",
		},
		"userIDs": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.ID)),
			Description: "The list of user ids.",
		},
	},
})

var removeGroupFromUsersPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "RemoveGroupToUsersPayload",
	Fields: graphql.Fields{
		"group": &graphql.Field{
			Type: graphql.NewNonNull(nodeGroup),
		},
	},
})

var _ = registerMutationField(
	"removeGroupFromUsers",
	&graphql.Field{
		Description: "Remove the group to the users.",
		Type:        graphql.NewNonNull(removeGroupFromUsersPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(removeGroupFromUsersInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			input := p.Args["input"].(map[string]any)

			groupKey := input["groupKey"].(string)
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

			options := &rolesgroups.RemoveGroupFromUsersOptions{
				GroupKey: groupKey,
				UserIDs:  userIDs,
			}
			groupID, err := gqlCtx.RolesGroupsFacade.RemoveGroupFromUsers(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationRemoveGroupFromUsersExecutedEventPayload{
				UserIDs: userIDs,
				GroupID: groupID,
			})
			if err != nil {
				return nil, err
			}

			group, err := gqlCtx.RolesGroupsFacade.GetGroup(ctx, groupID)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewGroupUserRemovedEventPayload([]*model.Group{group}, userIDs))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"group": gqlCtx.Groups.Load(ctx, groupID),
			}).Value, nil

		},
	},
)

var addUserToGroupsInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "AddUserToGroupsInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"userID": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.ID),
			Description: "The ID of the user.",
		},
		"groupKeys": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.String)),
			Description: "The list of group keys.",
		},
	},
})

var addUserToGroupsPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "AddUserToGroupsPayload",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: graphql.NewNonNull(nodeUser),
		},
	},
})

var _ = registerMutationField(
	"addUserToGroups",
	&graphql.Field{
		Description: "Add the user to the groups.",
		Type:        graphql.NewNonNull(addUserToGroupsPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(addUserToGroupsInput),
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
			groupKeyIfaces := input["groupKeys"].([]any)
			groupKeys := make([]string, len(groupKeyIfaces))
			for i, v := range groupKeyIfaces {
				groupKeys[i] = v.(string)
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			groups, err := gqlCtx.RolesGroupsFacade.ListAllGroupsByKeys(ctx, groupKeys)
			if err != nil {
				return nil, err
			}

			options := &rolesgroups.AddUserToGroupsOptions{
				UserID:    userID,
				GroupKeys: groupKeys,
			}
			err = gqlCtx.RolesGroupsFacade.AddUserToGroups(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationAddUserToGroupsExecutedEventPayload{
				UserID_:  userID,
				GroupIDs: slice.Map(groups, func(g *model.Group) string { return g.ID }),
			})
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewGroupUserAddedEventPayload(groups, []string{userID}))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"user": gqlCtx.Users.Load(ctx, userID),
			}).Value, nil

		},
	},
)

var removeUserFromGroupsInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "RemoveUserFromGroupsInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"userID": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.ID),
			Description: "The ID of the user.",
		},
		"groupKeys": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewList(graphql.NewNonNull(graphql.String)),
			Description: "The list of group keys.",
		},
	},
})

var removeUserFromGroupsPayload = graphql.NewObject(graphql.ObjectConfig{
	Name: "RemoveUserFromGroupsPayload",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: graphql.NewNonNull(nodeUser),
		},
	},
})

var _ = registerMutationField(
	"removeUserFromGroups",
	&graphql.Field{
		Description: "Remove the user from the groups.",
		Type:        graphql.NewNonNull(removeUserFromGroupsPayload),
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(removeUserFromGroupsInput),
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
			groupKeyIfaces := input["groupKeys"].([]any)
			groupKeys := make([]string, len(groupKeyIfaces))
			for i, v := range groupKeyIfaces {
				groupKeys[i] = v.(string)
			}
			ctx := p.Context
			gqlCtx := GQLContext(ctx)

			groups, err := gqlCtx.RolesGroupsFacade.ListAllGroupsByKeys(ctx, groupKeys)
			if err != nil {
				return nil, err
			}

			options := &rolesgroups.RemoveUserFromGroupsOptions{
				UserID:    userID,
				GroupKeys: groupKeys,
			}
			err = gqlCtx.RolesGroupsFacade.RemoveUserFromGroups(ctx, options)
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, &nonblocking.AdminAPIMutationRemoveUserFromGroupsExecutedEventPayload{
				UserID_:  userID,
				GroupIDs: slice.Map(groups, func(g *model.Group) string { return g.ID }),
			})
			if err != nil {
				return nil, err
			}

			err = gqlCtx.Events.DispatchEventOnCommit(ctx, nonblocking.NewGroupUserRemovedEventPayload(groups, []string{userID}))
			if err != nil {
				return nil, err
			}

			return graphqlutil.NewLazyValue(map[string]any{
				"user": gqlCtx.Users.Load(ctx, userID),
			}).Value, nil

		},
	},
)
