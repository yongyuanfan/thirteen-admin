package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/logging"
	"thirteen-admin/internal/storage"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

var cronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// JobScheduler 基于 robfig/cron 的受控任务调度器。多副本时只有持有租约的实例执行定时任务。
type JobScheduler struct {
	db         *gorm.DB
	cache      storage.Cache
	instanceID string
	runner     *cron.Cron
	mu         sync.Mutex
	entries    map[uint]cron.EntryID
	running    sync.Map
	signature  string
	active     bool
	stopCh     chan struct{}
	stopped    sync.Once
}

const jobLeaderKey = "job:leader"

// NewJobScheduler 创建调度器。
func NewJobScheduler(db *gorm.DB, cache storage.Cache) *JobScheduler {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return &JobScheduler{
		db:         db,
		cache:      cache,
		instanceID: hex.EncodeToString(buf),
		entries:    make(map[uint]cron.EntryID),
		stopCh:     make(chan struct{}),
	}
}

func newCronRunner() *cron.Cron {
	return cron.New(
		cron.WithParser(cronParser),
		cron.WithChain(cron.Recover(cron.DefaultLogger)),
	)
}

// Start 启动调度器。没有缓存时当前进程直接成为调度者。
func (s *JobScheduler) Start() error {
	if s.db == nil {
		return fmt.Errorf("job scheduler: db is nil")
	}
	go s.watch()
	s.reconcile()
	return nil
}

// Stop 停止调度器，并在自己仍是租约持有者时释放租约。
func (s *JobScheduler) Stop() {
	s.stopped.Do(func() {
		close(s.stopCh)
		s.deactivate()
		s.releaseLeader()
	})
}

func (s *JobScheduler) watch() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.reconcile()
		}
	}
}

func (s *JobScheduler) reconcile() {
	if !s.holdLeader() {
		s.deactivate()
		return
	}
	s.activate()
	s.reloadIfChanged()
}

func (s *JobScheduler) holdLeader() bool {
	if s.cache == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ok, err := s.cache.SetNX(ctx, jobLeaderKey, s.instanceID, 25*time.Second)
	if err != nil {
		logging.Error("acquire job leader failed", "error", err.Error())
		return false
	}
	if ok {
		return true
	}
	val, err := s.cache.Get(ctx, jobLeaderKey)
	if err != nil || val != s.instanceID {
		return false
	}
	if err := s.cache.Set(ctx, jobLeaderKey, s.instanceID, 25*time.Second); err != nil {
		logging.Error("renew job leader failed", "error", err.Error())
		return false
	}
	return true
}

func (s *JobScheduler) releaseLeader() {
	if s.cache == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	val, err := s.cache.Get(ctx, jobLeaderKey)
	if err != nil || val != s.instanceID {
		return
	}
	_ = s.cache.Del(ctx, jobLeaderKey)
}

func (s *JobScheduler) activate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return
	}
	s.runner = newCronRunner()
	s.runner.Start()
	s.active = true
}

func (s *JobScheduler) deactivate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return
	}
	ctx := s.runner.Stop()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
	}
	s.entries = make(map[uint]cron.EntryID)
	s.signature = ""
	s.active = false
	s.runner = nil
}

// Reload 在当前实例持有租约时立即重载任务。其他实例等到租约轮询发现变更后再加载。
func (s *JobScheduler) Reload() {
	if !s.holdLeader() {
		return
	}
	s.activate()
	s.reloadEntries()
}

func (s *JobScheduler) reloadIfChanged() {
	var jobs []models.Job
	if err := s.db.Where("status = ?", "0").Order("id asc").Find(&jobs).Error; err != nil {
		logging.Error("load scheduled jobs failed", "error", err.Error())
		return
	}
	signature := jobSignature(jobs)
	s.mu.Lock()
	same := s.active && signature == s.signature
	s.mu.Unlock()
	if same {
		return
	}
	s.reloadEntries()
}

func (s *JobScheduler) reloadEntries() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.runner == nil {
		return
	}
	for _, entryID := range s.entries {
		s.runner.Remove(entryID)
	}
	s.entries = make(map[uint]cron.EntryID)

	var jobs []models.Job
	if err := s.db.Where("status = ?", "0").Order("id asc").Find(&jobs).Error; err != nil {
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
	s.signature = jobSignature(jobs)
	logging.Info("scheduled jobs loaded", "count", len(s.entries))
}

func jobSignature(jobs []models.Job) string {
	var b strings.Builder
	for _, job := range jobs {
		fmt.Fprintf(&b, "%d|%s|%s|%s;", job.ID, job.CronExpression, job.InvokeTarget, job.Status)
	}
	return b.String()
}

// RunNow 立即执行一次任务并写入日志（不受暂停状态限制）。
func (s *JobScheduler) RunNow(ctx context.Context, jobID uint) error {
	var job models.Job
	if err := s.db.First(&job, jobID).Error; err != nil {
		return err
	}
	return s.execute(ctx, &job)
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
