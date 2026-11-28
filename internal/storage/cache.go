package storage

import (
	"context"
	"errors"
	"time"
)

// ErrCacheMiss 表示缓存键不存在或已过期。
var ErrCacheMiss = errors.New("cache miss")

var ErrCacheNotInitialized = errors.New("cache 未初始化")

// CacheStats 缓存监控统计。
type CacheStats struct {
	Info         map[string]string
	DBSize       int64
	CommandStats []map[string]string
}

// Cache 统一缓存接口。
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
	Add(ctx context.Context, key string, delta int64, ttl time.Duration) (int64, error)
	Del(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, key string) (bool, error)
	Scan(ctx context.Context, cursor uint64, match string, count int64) (keys []string, next uint64, err error)
	Stats(ctx context.Context) (CacheStats, error)
	Ping(ctx context.Context) error
}

// DelMatch 删除匹配 SCAN 模式的键。
func DelMatch(ctx context.Context, c Cache, match string) error {
	if c == nil || match == "" {
		return nil
	}
	var cursor uint64
	for {
		keys, next, err := c.Scan(ctx, cursor, match, 200)
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.Del(ctx, keys...); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}

var cacheClient Cache

// GetCache 返回全局缓存实例。
func GetCache() Cache {
	return cacheClient
}

// RequireCache 返回全局缓存实例，未初始化时返回错误。
func RequireCache() (Cache, error) {
	if cacheClient == nil {
		return nil, ErrCacheNotInitialized
	}
	return cacheClient, nil
}

// IsCacheMiss 判断是否为缓存未命中。
func IsCacheMiss(err error) bool {
	return errors.Is(err, ErrCacheMiss)
}
