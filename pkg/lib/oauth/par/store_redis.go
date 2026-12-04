package par

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis/appredis"
)

type StoreRedis struct {
	Redis *appredis.Handle
	AppID config.AppID
}

func (s *StoreRedis) Save(ctx context.Context, entry *Entry) error {
	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	key := parEntryKey(s.AppID, entry.ID)
	return s.Redis.WithConnContext(ctx, func(ctx context.Context, conn redis.Redis_6_0_Cmdable) error {
		_, err := conn.Set(ctx, key, jsonBytes, Lifetime).Result()
		return err
	})
}

func parEntryKey(appID config.AppID, id string) string {
	return fmt.Sprintf("app:%s:oauth-par:%s", appID, id)
}
