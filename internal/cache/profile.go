// Package cache добавляет кэш перед хранилищем профилей.
package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/andreev012789-hash/likes-matches/internal/model"
)

const profileTTL = 5 * time.Minute

type ProfileStore interface {
	CreateProfile(ctx context.Context, name string, age int, city string) (model.Profile, error)
	GetProfile(ctx context.Context, id int64) (model.Profile, error)
}

type KV interface {
	Get(ctx context.Context, key string) (value []byte, found bool, err error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type ProfileCache struct {
	next ProfileStore
	kv   KV
}

func NewProfileCache(next ProfileStore, kv KV) *ProfileCache {
	return &ProfileCache{next: next, kv: kv}
}

func (c *ProfileCache) CreateProfile(ctx context.Context, name string, age int, city string) (model.Profile, error) {
	return c.next.CreateProfile(ctx, name, age, city)
}

func (c *ProfileCache) GetProfile(ctx context.Context, id int64) (model.Profile, error) {
	key := "profile:" + strconv.FormatInt(id, 10)

	if p, ok := c.read(ctx, key); ok {
		return p, nil
	}

	p, err := c.next.GetProfile(ctx, id)
	if err != nil {
		return model.Profile{}, err
	}

	c.write(ctx, key, p)
	return p, nil
}

func (c *ProfileCache) read(ctx context.Context, key string) (model.Profile, bool) {
	data, found, err := c.kv.Get(ctx, key)
	if err != nil {
		slog.Warn("cache get failed", "key", key, "error", err)
		return model.Profile{}, false
	}
	if !found {
		return model.Profile{}, false
	}

	var p model.Profile
	if err := json.Unmarshal(data, &p); err != nil {
		slog.Warn("cache decode failed", "key", key, "error", err)
		return model.Profile{}, false
	}
	return p, true
}

func (c *ProfileCache) write(ctx context.Context, key string, p model.Profile) {
	data, err := json.Marshal(p)
	if err != nil {
		slog.Warn("cache encode failed", "key", key, "error", err)
		return
	}
	if err := c.kv.Set(ctx, key, data, profileTTL); err != nil {
		slog.Warn("cache set failed", "key", key, "error", err)
	}
}
