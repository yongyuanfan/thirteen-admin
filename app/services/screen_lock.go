package services

import (
	"context"
	"time"

	"thirteen-admin/internal/storage"
)

const screenLockKeyPref = "screen:lock:"

func screenLockKey(sid string) string {
	return screenLockKeyPref + sid
}

// SetScreenLock 将会话标记为已锁屏。清除浏览器本地标记不能绕过该状态。
func SetScreenLock(ctx context.Context, cache storage.Cache, sid string, ttl time.Duration) error {
	if cache == nil || sid == "" {
		return nil
	}
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return cache.Set(ctx, screenLockKey(sid), "1", ttl)
}

// ClearScreenLock 解除会话锁屏。
func ClearScreenLock(ctx context.Context, cache storage.Cache, sid string) error {
	if cache == nil || sid == "" {
		return nil
	}
	return cache.Del(ctx, screenLockKey(sid))
}

// ScreenLocked 判断会话是否处于锁屏。
func ScreenLocked(ctx context.Context, cache storage.Cache, sid string) (bool, error) {
	if cache == nil || sid == "" {
		return false, nil
	}
	return cache.Exists(ctx, screenLockKey(sid))
}
