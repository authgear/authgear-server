package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupRoleRemoved event.Type = "group.role.removed"
)

type GroupRoleRemovedEventPayload struct {
	Groups []model.Group `json:"groups"`
	Roles  []model.Role  `json:"roles"`
}

func NewGroupRoleRemovedEventPayload(groups []*model.Group, roles []*model.Role) *GroupRoleRemovedEventPayload {
	return &GroupRoleRemovedEventPayload{
		Groups: groupsToValues(groups),
		Roles:  rolesToValues(roles),
	}
}

func (e *GroupRoleRemovedEventPayload) NonBlockingEventType() event.Type {
	return GroupRoleRemoved
}

func (e *GroupRoleRemovedEventPayload) UserID() string {
	return ""
}

func (e *GroupRoleRemovedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupRoleRemovedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupRoleRemovedEventPayload) ForHook() bool {
	return true
}

func (e *GroupRoleRemovedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupRoleRemovedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupRoleRemovedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupRoleRemovedEventPayload{}
