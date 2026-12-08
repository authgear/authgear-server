package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupUserRemoved event.Type = "group.user.removed"
)

type GroupUserRemovedEventPayload struct {
	Groups  []model.Group `json:"groups"`
	UserIDs []string      `json:"user_ids"`
}

func NewGroupUserRemovedEventPayload(groups []*model.Group, userIDs []string) *GroupUserRemovedEventPayload {
	return &GroupUserRemovedEventPayload{
		Groups:  groupsToValues(groups),
		UserIDs: uniqueUserIDs(userIDs),
	}
}

func (e *GroupUserRemovedEventPayload) NonBlockingEventType() event.Type {
	return GroupUserRemoved
}

func (e *GroupUserRemovedEventPayload) UserID() string {
	return ""
}

func (e *GroupUserRemovedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupUserRemovedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupUserRemovedEventPayload) ForHook() bool {
	return true
}

func (e *GroupUserRemovedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupUserRemovedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupUserRemovedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupUserRemovedEventPayload{}
