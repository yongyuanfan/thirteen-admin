package services

import (
	"context"
	"errors"
	"strconv"
	"time"

	"thirteen-admin/internal/storage"
)

const (
	uploadHourlyLimit = 60
	uploadDailyBytes  = 100 << 20
)

// ReserveUpload 限制单个用户的上传次数和当日体积，避免任意登录用户写满磁盘。
func ReserveUpload(ctx context.Context, cache storage.Cache, userID uint, size int64) error {
	if userID == 0 {
		return errors.New("无法确认上传用户")
	}
	if size <= 0 {
		return errors.New("文件为空")
	}
	if cache == nil {
		return errors.New("上传配额不可用")
	}
	hourKey := "upload:count:" + strconv.FormatUint(uint64(userID), 10)
	count, err := cache.Add(ctx, hourKey, 1, time.Hour)
	if err != nil {
		return err
	}
	if count > uploadHourlyLimit {
		return errors.New("上传过于频繁，请稍后再试")
	}
	dayKey := "upload:bytes:" + strconv.FormatUint(uint64(userID), 10) + ":" + time.Now().Format("20060102")
	used, err := cache.Add(ctx, dayKey, size, 24*time.Hour)
	if err != nil {
		return err
	}
	if used > uploadDailyBytes {
		return errors.New("今日上传体积已达上限")
	}
	return nil
}
