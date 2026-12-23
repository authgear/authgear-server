package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupDeleted event.Type = "group.deleted"
)

type GroupDeletedEventPayload struct {
	Group model.Group  `json:"group"`
	Roles []model.Role `json:"roles"`
}

func NewGroupDeletedEventPayload(group *model.Group, roles []*model.Role) *GroupDeletedEventPayload {
	return &GroupDeletedEventPayload{
		Group: *group,
		Roles: rolesToValues(roles),
	}
}

func (e *GroupDeletedEventPayload) NonBlockingEventType() event.Type {
	return GroupDeleted
}

func (e *GroupDeletedEventPayload) UserID() string {
	return ""
}

func (e *GroupDeletedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupDeletedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupDeletedEventPayload) ForHook() bool {
	return true
}

func (e *GroupDeletedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupDeletedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupDeletedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupDeletedEventPayload{}
