package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupUpdated event.Type = "group.updated"
)

type GroupUpdatedEventPayload struct {
	OldGroup model.Group `json:"old_group"`
	NewGroup model.Group `json:"new_group"`
}

func (e *GroupUpdatedEventPayload) NonBlockingEventType() event.Type {
	return GroupUpdated
}

func (e *GroupUpdatedEventPayload) UserID() string {
	return ""
}

func (e *GroupUpdatedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupUpdatedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupUpdatedEventPayload) ForHook() bool {
	return true
}

func (e *GroupUpdatedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupUpdatedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupUpdatedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupUpdatedEventPayload{}
