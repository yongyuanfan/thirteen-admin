package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/logging"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

var cronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// JobScheduler 基于 robfig/cron 的受控任务调度器。
type JobScheduler struct {
	db      *gorm.DB
	runner  *cron.Cron
	mu      sync.Mutex
	entries map[uint]cron.EntryID
	running sync.Map
	stopCh  chan struct{}
	stopped sync.Once
}

// NewJobScheduler 创建调度器。
func NewJobScheduler(db *gorm.DB) *JobScheduler {
	return &JobScheduler{
		db:      db,
		entries: make(map[uint]cron.EntryID),
		stopCh:  make(chan struct{}),
		runner: cron.New(
			cron.WithParser(cronParser),
			cron.WithChain(cron.Recover(cron.DefaultLogger)),
		),
	}
}

// Start 启动调度器并加载启用中的任务。
func (s *JobScheduler) Start() error {
	if s.db == nil {
		return fmt.Errorf("job scheduler: db is nil")
	}
	s.runner.Start()
	s.Reload()
	go s.watch()
	return nil
}

// Stop 停止调度器，等待正在执行的任务结束。
func (s *JobScheduler) Stop() {
	s.stopped.Do(func() {
		close(s.stopCh)
		ctx := s.runner.Stop()
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
		}
	})
}

// Reload 重新加载启用中的任务，供启动与配置变更后调用。
func (s *JobScheduler) Reload() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entryID := range s.entries {
		s.runner.Remove(entryID)
	}
	s.entries = make(map[uint]cron.EntryID)

	var jobs []models.Job
	if err := s.db.Where("status = ?", "0").Find(&jobs).Error; err != nil {
		logging.Error("load scheduled jobs failed", "error", err.Error())
		return
	}
	for i := range jobs {
		job := jobs[i]
		if !IsValidJobTarget(job.InvokeTarget) {
			logging.Warn("skip scheduled job with unsupported target", "jobId", job.ID, "target", job.InvokeTarget)
			continue
		}
		entryID, err := s.runner.AddFunc(normalizeCron(job.CronExpression), func() {
			s.executeAsync(job)
		})
		if err != nil {
			logging.Warn("skip scheduled job with invalid cron", "jobId", job.ID, "cron", job.CronExpression, "error", err.Error())
			continue
		}
		s.entries[job.ID] = entryID
	}
	logging.Info("scheduled jobs loaded", "count", len(s.entries))
}

// RunNow 立即执行一次任务并写入日志（不受暂停状态限制）。
func (s *JobScheduler) RunNow(ctx context.Context, jobID uint) error {
	var job models.Job
	if err := s.db.First(&job, jobID).Error; err != nil {
		return err
	}
	return s.execute(ctx, &job)
}

func (s *JobScheduler) watch() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.Reload()
		}
	}
}

func (s *JobScheduler) executeAsync(job models.Job) {
	if job.Concurrent == "1" {
		if _, loaded := s.running.LoadOrStore(job.ID, struct{}{}); loaded {
			logging.Warn("scheduled job skipped because previous run is still active", "jobId", job.ID, "jobName", job.JobName)
			return
		}
		defer s.running.Delete(job.ID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := s.execute(ctx, &job); err != nil {
		logging.Error("scheduled job failed", "jobId", job.ID, "jobName", job.JobName, "error", err.Error())
	}
}

func (s *JobScheduler) execute(ctx context.Context, job *models.Job) error {
	start := time.Now()
	err := RunJobTask(ctx, s.db, job.InvokeTarget)
	end := time.Now()
	status := "0"
	message := "执行成功"
	exception := ""
	if err != nil {
		status = "1"
		message = "执行失败"
		exception = err.Error()
	}
	log := &models.JobLog{
		JobName:       job.JobName,
		JobGroup:      job.JobGroup,
		InvokeTarget:  job.InvokeTarget,
		JobMessage:    message,
		Status:        status,
		ExceptionInfo: exception,
		StartTime:     &start,
		EndTime:       &end,
	}
	if createErr := s.db.WithContext(ctx).Create(log).Error; createErr != nil {
		return fmt.Errorf("%w (write job log: %v)", err, createErr)
	}
	return err
}

func normalizeCron(expression string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(expression), "?", "*")
	fields := strings.Fields(normalized)
	// 兼容前端 7 段 Quartz 表达式（秒 分 时 日 月 周 年），忽略年份段。
	if len(fields) == 7 {
		fields = fields[:6]
	}
	return strings.Join(fields, " ")
}
