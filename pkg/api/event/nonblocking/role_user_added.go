package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	RoleUserAdded event.Type = "role.user.added"
)

type RoleUserAddedEventPayload struct {
	Roles   []model.Role `json:"roles"`
	UserIDs []string     `json:"user_ids"`
}

func NewRoleUserAddedEventPayload(roles []*model.Role, userIDs []string) *RoleUserAddedEventPayload {
	return &RoleUserAddedEventPayload{
		Roles:   rolesToValues(roles),
		UserIDs: uniqueUserIDs(userIDs),
	}
}

func (e *RoleUserAddedEventPayload) NonBlockingEventType() event.Type {
	return RoleUserAdded
}

func (e *RoleUserAddedEventPayload) UserID() string {
	return ""
}

func (e *RoleUserAddedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *RoleUserAddedEventPayload) FillContext(ctx *event.Context) {
}

func (e *RoleUserAddedEventPayload) ForHook() bool {
	return true
}

func (e *RoleUserAddedEventPayload) ForAudit() bool {
	return false
}

func (e *RoleUserAddedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *RoleUserAddedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &RoleUserAddedEventPayload{}
