package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	RoleDeleted event.Type = "role.deleted"
)

type RoleDeletedEventPayload struct {
	Role   model.Role    `json:"role"`
	Groups []model.Group `json:"groups"`
}

func NewRoleDeletedEventPayload(role *model.Role, groups []*model.Group) *RoleDeletedEventPayload {
	return &RoleDeletedEventPayload{
		Role:   *role,
		Groups: groupsToValues(groups),
	}
}

func (e *RoleDeletedEventPayload) NonBlockingEventType() event.Type {
	return RoleDeleted
}

func (e *RoleDeletedEventPayload) UserID() string {
	return ""
}

func (e *RoleDeletedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *RoleDeletedEventPayload) FillContext(ctx *event.Context) {
}

func (e *RoleDeletedEventPayload) ForHook() bool {
	return true
}

func (e *RoleDeletedEventPayload) ForAudit() bool {
	return false
}

func (e *RoleDeletedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *RoleDeletedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &RoleDeletedEventPayload{}
