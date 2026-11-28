package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/utils/pathx"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ErrWeakPassword 密码不满足服务端强度策略。
var ErrWeakPassword = errors.New("密码强度不足：长度需 8-32 位，且至少包含大写字母、小写字母、数字、特殊字符中的三类")

var weakPasswords = map[string]struct{}{
	"123456":    {},
	"12345678":  {},
	"123456789": {},
	"111111":    {},
	"000000":    {},
	"password":  {},
	"passw0rd":  {},
	"admin":     {},
	"admin123":  {},
	"qwerty":    {},
	"abc123":    {},
	"888888":    {},
	"666666":    {},
}

// ValidatePassword 校验密码强度；所有新增、重置、改密、注册入口都必须调用。
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < 8 || utf8.RuneCountInString(password) > 32 || len(password) > 72 {
		return ErrWeakPassword
	}
	lower := strings.ToLower(password)
	if _, weak := weakPasswords[lower]; weak {
		return ErrWeakPassword
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	classes := 0
	for _, ok := range []bool{hasUpper, hasLower, hasDigit, hasSpecial} {
		if ok {
			classes++
		}
	}
	if classes < 3 {
		return ErrWeakPassword
	}
	return nil
}

const passwordCharset = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%^&*()-_=+"

// RandomPassword 生成满足强度策略的随机初始密码。
func RandomPassword(length int) (string, error) {
	if length < 12 {
		length = 12
	}
	for attempt := 0; attempt < 20; attempt++ {
		var b strings.Builder
		b.Grow(length)
		for i := 0; i < length; i++ {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordCharset))))
			if err != nil {
				return "", err
			}
			b.WriteByte(passwordCharset[n.Int64()])
		}
		candidate := b.String()
		if ValidatePassword(candidate) == nil {
			return candidate, nil
		}
	}
	return "", errors.New("生成随机密码失败")
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{1,29}$`)

// ValidateUsername 校验登录账号格式。
func ValidateUsername(username string) error {
	if !usernamePattern.MatchString(strings.TrimSpace(username)) {
		return errors.New("账号格式不正确：需以字母开头，长度 2-30，仅允许字母、数字、下划线、点和短横线")
	}
	return nil
}

// RotateInitialAdminPassword 首次初始化后为 admin 生成随机密码，并要求首次登录修改。
func RotateInitialAdminPassword(db *gorm.DB) (string, error) {
	password, err := RandomPassword(16)
	if err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash initial admin password: %w", err)
	}
	result := db.Model(&models.User{}).Where("id = ?", 1).Updates(map[string]any{
		"password":        string(hash),
		"pwd_update_date": nil,
	})
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		return "", errors.New("初始化管理员账号不存在")
	}
	return password, nil
}

// RotateDefaultAdminPasswordIfNeeded 检测历史数据中的默认 admin123 并轮换。
func RotateDefaultAdminPasswordIfNeeded(db *gorm.DB) (bool, string, error) {
	var user models.User
	if err := db.Select("id, password").Where("id = ?", 1).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("admin123")) != nil {
		return false, "", nil
	}
	password, err := RotateInitialAdminPassword(db)
	if err != nil {
		return false, "", err
	}
	return true, password, nil
}

// PublishInitialPassword 把一次性管理员密码写到 0600 文件，避免进入通用日志。
func PublishInitialPassword(password string) (string, error) {
	dir := filepath.Join(pathx.ResolveProjectRoot(), "runtime", "secrets")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create secret dir: %w", err)
	}
	path := filepath.Join(dir, "initial-admin-password.txt")
	if err := os.WriteFile(path, []byte(password+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write initial password: %w", err)
	}
	return path, nil
}
