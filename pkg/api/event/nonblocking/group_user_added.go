package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/model"
)

const (
	GroupUserAdded event.Type = "group.user.added"
)

type GroupUserAddedEventPayload struct {
	Groups  []model.Group `json:"groups"`
	UserIDs []string      `json:"user_ids"`
}

func NewGroupUserAddedEventPayload(groups []*model.Group, userIDs []string) *GroupUserAddedEventPayload {
	return &GroupUserAddedEventPayload{
		Groups:  groupsToValues(groups),
		UserIDs: uniqueUserIDs(userIDs),
	}
}

func (e *GroupUserAddedEventPayload) NonBlockingEventType() event.Type {
	return GroupUserAdded
}

func (e *GroupUserAddedEventPayload) UserID() string {
	return ""
}

func (e *GroupUserAddedEventPayload) GetTriggeredBy() event.TriggeredByType {
	return event.TriggeredByTypeAdminAPI
}

func (e *GroupUserAddedEventPayload) FillContext(ctx *event.Context) {
}

func (e *GroupUserAddedEventPayload) ForHook() bool {
	return true
}

func (e *GroupUserAddedEventPayload) ForAudit() bool {
	return false
}

func (e *GroupUserAddedEventPayload) RequireReindexUserIDs() []string {
	return nil
}

func (e *GroupUserAddedEventPayload) DeletedUserIDs() []string {
	return nil
}

var _ event.NonBlockingPayload = &GroupUserAddedEventPayload{}
