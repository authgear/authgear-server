package nonblocking

import (
	"github.com/authgear/authgear-server/pkg/api/model"
)

// The helpers below return non-nil slices, so that an empty list is
// serialized as [] instead of null.

func rolesToValues(roles []*model.Role) []model.Role {
	values := make([]model.Role, 0, len(roles))
	for _, r := range roles {
		values = append(values, *r)
	}
	return values
}

func groupsToValues(groups []*model.Group) []model.Group {
	values := make([]model.Group, 0, len(groups))
	for _, g := range groups {
		values = append(values, *g)
	}
	return values
}

// uniqueUserIDs keeps the first occurrence of each ID, in order.
func uniqueUserIDs(userIDs []string) []string {
	seen := make(map[string]struct{}, len(userIDs))
	unique := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
