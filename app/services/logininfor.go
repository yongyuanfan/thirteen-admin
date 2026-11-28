package services

import (
	"context"
	"errors"
	"strings"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/base/service"

	"thirteen-admin/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const loginLockKeyPref = "login:lock:"

// LogininforService 登录日志业务。
type LogininforService struct {
	service.Service
	cache storage.Cache
}

// NewLogininforService 创建登录日志服务。
func NewLogininforService(db *gorm.DB, cache storage.Cache) *LogininforService {
	return &LogininforService{Service: service.New(db), cache: cache}
}

func (s *LogininforService) buildQuery(ctx *gin.Context) *gorm.DB {
	q := s.DB.Model(&models.Logininfor{})
	if userName := ctx.Query("userName"); userName != "" {
		q = q.Where("user_name LIKE ?", "%"+userName+"%")
	}
	if ip := ctx.Query("ipaddr"); ip != "" {
		q = q.Where("ipaddr LIKE ?", "%"+ip+"%")
	}
	if st := ctx.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	return ApplyTimeRange(q, ctx, "login_time")
}

func (s *LogininforService) scoped(ctx *gin.Context) (*gorm.DB, error) {
	return ApplyUserNameScope(s.DB, s.buildQuery(ctx), ContextUserID(ctx), "user_name")
}

// List 分页查询登录日志。
func (s *LogininforService) List(ctx *gin.Context) (int64, []map[string]any, error) {
	page := ParsePage(ctx)
	q, err := s.scoped(ctx)
	if err != nil {
		return 0, nil, err
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	q = ApplyOrder(q, ctx, "login_time desc", "id", "login_time", "status", "user_name")
	var logs []models.Logininfor
	if err := ApplyPage(q, page).Find(&logs).Error; err != nil {
		return 0, nil, err
	}
	rows := make([]map[string]any, 0, len(logs))
	for i := range logs {
		rows = append(rows, LogininforToMap(&logs[i]))
	}
	return total, rows, nil
}

// Delete 删除登录日志。
func (s *LogininforService) Delete(ctx *gin.Context, ids []uint) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的数据")
	}
	q, err := s.scoped(ctx)
	if err != nil {
		return err
	}
	return q.Where("id IN ?", ids).Delete(&models.Logininfor{}).Error
}

// Unlock 解锁登录失败锁定的账号。
func (s *LogininforService) Unlock(ctx context.Context, userName string) error {
	if userName == "" {
		return errors.New("用户名不能为空")
	}
	if s.cache == nil {
		return nil
	}
	if err := storage.DelMatch(ctx, s.cache, loginLockKeyPref+userName+"|*"); err != nil {
		return err
	}
	if err := storage.DelMatch(ctx, s.cache, loginFailKeyPref+userName+"|*"); err != nil {
		return err
	}
	return s.cache.Del(ctx, loginLockKeyPref+userName, loginFailKeyPref+userName)
}

// Clean 清空登录日志。
func (s *LogininforService) Clean(ctx *gin.Context) error {
	q, err := s.scoped(ctx)
	if err != nil {
		return err
	}
	return q.Delete(&models.Logininfor{}).Error
}

// Export 导出登录日志 CSV 行。
func (s *LogininforService) Export(ctx *gin.Context) ([][]string, error) {
	ctx.Set("exportAll", true)
	_, rows, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, []string{
			toString(row["infoId"]),
			toString(row["userName"]),
			toString(row["ipaddr"]),
			toString(row["status"]),
			toString(row["msg"]),
			toString(row["loginTime"]),
		})
	}
	return out, nil
}

func loginLockKey(userName, ip string) string {
	return loginLockKeyPref + userName + "|" + loginIPKey(ip)
}

func loginFailKey(userName, ip string) string {
	return loginFailKeyPref + userName + "|" + loginIPKey(ip)
}

func loginIPKey(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return "unknown"
	}
	return ip
}
