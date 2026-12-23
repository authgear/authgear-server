package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupRoleAdded event.Type = "group.role.added"
)

type GroupRoleAddedEventPayload struct {
	Groups []model.Group `json:"groups"`
	Roles  []model.Role  `json:"roles"`
}

func NewGroupRoleAddedEventPayload(groups []*model.Group, roles []*model.Role) *GroupRoleAddedEventPayload {
	return &GroupRoleAddedEventPayload{
		Groups: groupsToValues(groups),
		Roles:  rolesToValues(roles),
	}
}

func (e *GroupRoleAddedEventPayload) NonBlockingEventType() event.Type {
	return GroupRoleAdded
}

func (e *GroupRoleAddedEventPayload) UserID() string {
	return ""
}

func (e *GroupRoleAddedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupRoleAddedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupRoleAddedEventPayload) ForHook() bool {
	return true
}

func (e *GroupRoleAddedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupRoleAddedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupRoleAddedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupRoleAddedEventPayload{}
