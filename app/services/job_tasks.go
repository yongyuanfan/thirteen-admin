package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/logging"

	"gorm.io/gorm"
)

// JobTask 受控任务函数：只允许执行注册表中的任务，避免通过反射执行任意代码。
type JobTask func(context.Context, *gorm.DB) error

var jobTaskRegistry = map[string]JobTask{
	"heartbeat": func(ctx context.Context, db *gorm.DB) error {
		logging.Info("scheduled job heartbeat")
		return nil
	},
	"cleanOperLog": func(ctx context.Context, db *gorm.DB) error {
		cutoff := time.Now().AddDate(0, 0, -90)
		return db.Where("oper_time < ?", cutoff).Delete(&models.OperLog{}).Error
	},
	"cleanLogininfor": func(ctx context.Context, db *gorm.DB) error {
		cutoff := time.Now().AddDate(0, 0, -90)
		return db.Where("login_time < ?", cutoff).Delete(&models.Logininfor{}).Error
	},
	"cleanJobLog": func(ctx context.Context, db *gorm.DB) error {
		cutoff := time.Now().AddDate(0, 0, -90)
		return db.Where("start_time < ?", cutoff).Delete(&models.JobLog{}).Error
	},
}

// IsValidJobTarget 判断调用目标是否在受控任务注册表中。
func IsValidJobTarget(target string) bool {
	_, ok := jobTaskRegistry[target]
	return ok
}

// JobTaskNames 返回允许配置的任务名称，供前端/错误提示使用。
func JobTaskNames() []string {
	names := make([]string, 0, len(jobTaskRegistry))
	for name := range jobTaskRegistry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RunJobTask 执行受控任务。
func RunJobTask(ctx context.Context, db *gorm.DB, target string) error {
	task, ok := jobTaskRegistry[target]
	if !ok {
		return fmt.Errorf("不支持的调用目标: %s（可用: %v）", target, JobTaskNames())
	}
	return task(ctx, db)
}

// ValidateCronExpression 校验 cron 表达式，支持 5/6 字段与 Quartz 风格的 ?。
func ValidateCronExpression(expression string) error {
	_, err := cronParser.Parse(normalizeCron(expression))
	return err
}
