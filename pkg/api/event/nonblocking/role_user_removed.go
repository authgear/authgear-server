package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	RoleUserRemoved event.Type = "role.user.removed"
)

type RoleUserRemovedEventPayload struct {
	Roles   []model.Role `json:"roles"`
	UserIDs []string     `json:"user_ids"`
}

func NewRoleUserRemovedEventPayload(roles []*model.Role, userIDs []string) *RoleUserRemovedEventPayload {
	return &RoleUserRemovedEventPayload{
		Roles:   rolesToValues(roles),
		UserIDs: uniqueUserIDs(userIDs),
	}
}

func (e *RoleUserRemovedEventPayload) NonBlockingEventType() event.Type {
	return RoleUserRemoved
}

func (e *RoleUserRemovedEventPayload) UserID() string {
	return ""
}

func (e *RoleUserRemovedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *RoleUserRemovedEventPayload) FillContext(ctx *event.Context) {
}

func (e *RoleUserRemovedEventPayload) ForHook() bool {
	return true
}

func (e *RoleUserRemovedEventPayload) ForAudit() bool {
	return false
}

func (e *RoleUserRemovedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *RoleUserRemovedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &RoleUserRemovedEventPayload{}
