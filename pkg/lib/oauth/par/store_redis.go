package par

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis"
	"github.com/authgear/authgear-server/pkg/lib/infra/redis/appredis"
)

var ErrNotFound = errors.New("pushed authorization request not found")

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

// Get returns the entry without removing it.
func (s *StoreRedis) Get(ctx context.Context, id string) (*Entry, error) {
	key := parEntryKey(s.AppID, id)
	var entry *Entry
	err := s.Redis.WithConnContext(ctx, func(ctx context.Context, conn redis.Redis_6_0_Cmdable) error {
		data, err := conn.Get(ctx, key).Bytes()
		if errors.Is(err, goredis.Nil) {
			return ErrNotFound
		} else if err != nil {
			return err
		}

		var out Entry
		if err := json.Unmarshal(data, &out); err != nil {
			return err
		}
		entry = &out
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// Consume returns the entry and removes it. Only the caller whose DEL removed
// the key gets the entry, so an entry is consumed once.
func (s *StoreRedis) Consume(ctx context.Context, id string) (*Entry, error) {
	key := parEntryKey(s.AppID, id)
	var entry *Entry
	err := s.Redis.WithConnContext(ctx, func(ctx context.Context, conn redis.Redis_6_0_Cmdable) error {
		data, err := conn.Get(ctx, key).Bytes()
		if errors.Is(err, goredis.Nil) {
			return ErrNotFound
		} else if err != nil {
			return err
		}

		deleted, err := conn.Del(ctx, key).Result()
		if err != nil {
			return err
		}
		if deleted == 0 {
			return ErrNotFound
		}

		var out Entry
		if err := json.Unmarshal(data, &out); err != nil {
			return err
		}
		entry = &out
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

func parEntryKey(appID config.AppID, id string) string {
	return fmt.Sprintf("app:%s:oauth-par:%s", appID, id)
}
