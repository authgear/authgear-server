package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	RoleUpdated event.Type = "role.updated"
)

type RoleUpdatedEventPayload struct {
	OldRole model.Role `json:"old_role"`
	NewRole model.Role `json:"new_role"`
}

func (e *RoleUpdatedEventPayload) NonBlockingEventType() event.Type {
	return RoleUpdated
}

func (e *RoleUpdatedEventPayload) UserID() string {
	return ""
}

func (e *RoleUpdatedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *RoleUpdatedEventPayload) FillContext(ctx *event.Context) {
}

func (e *RoleUpdatedEventPayload) ForHook() bool {
	return true
}

func (e *RoleUpdatedEventPayload) ForAudit() bool {
	return false
}

func (e *RoleUpdatedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *RoleUpdatedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &RoleUpdatedEventPayload{}
