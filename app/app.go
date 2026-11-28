package app

import (
	"fmt"
	"os"

	"thirteen-admin/app/handlers"
	"thirteen-admin/app/middlewares"
	"thirteen-admin/app/router"
	"thirteen-admin/app/runtime"
	"thirteen-admin/app/seeds"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/config"
	"thirteen-admin/internal/storage"

	"github.com/gin-gonic/gin"
)

// Bootstrap 初始化应用并注册路由。
func Bootstrap(engine *gin.Engine) error {
	appConfig := config.GetApplication()

	db, err := storage.RequireDB()
	if err != nil {
		return fmt.Errorf("auth 依赖 database: %w", err)
	}
	cache, err := storage.RequireCache()
	if err != nil {
		return fmt.Errorf("auth 依赖 cache: %w", err)
	}

	if appConfig.Database.AutoMigrate == nil || *appConfig.Database.AutoMigrate {
		if err := seeds.AutoMigrate(db); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
		seeded, err := seeds.SeedIfEmpty(db)
		if err != nil {
			return fmt.Errorf("seed: %w", err)
		}
		if err := seeds.AutoMigrate(db); err != nil {
			return fmt.Errorf("migrate after seed: %w", err)
		}
		if seeded {
			initialPassword, err := services.RotateInitialAdminPassword(db)
			if err != nil {
				return fmt.Errorf("rotate initial admin password: %w", err)
			}
			secretPath, err := services.PublishInitialPassword(initialPassword)
			if err != nil {
				return err
			}
			fmt.Printf("[bootstrap] initial admin password written to %s (change it on first login)\n", secretPath)
		} else {
			rotated, initialPassword, err := services.RotateDefaultAdminPasswordIfNeeded(db)
			if err != nil {
				return fmt.Errorf("rotate default admin password: %w", err)
			}
			if rotated {
				secretPath, err := services.PublishInitialPassword(initialPassword)
				if err != nil {
					return err
				}
				fmt.Printf("[bootstrap] default admin password rotated, written to %s (change it on first login)\n", secretPath)
			}
		}
		if err := seeds.CleanupObsolete(db); err != nil {
			return fmt.Errorf("cleanup: %w", err)
		}
	}

	runtime.SetDB(db)
	runtime.SetCache(cache)
	jwtManager := services.NewJWTManager(appConfig.JWT)
	runtime.SetJWT(jwtManager)
	runtime.SetOnline(services.NewOnlineService(cache, jwtManager.RefreshTTL()))
	runtime.SetCaptcha(services.NewCaptchaService(cache, services.CaptchaEnabledFromDB(db)))
	runtime.SetFile(services.NewFileService())

	jobScheduler := services.NewJobScheduler(db, cache)
	if err := jobScheduler.Start(); err != nil {
		return fmt.Errorf("job scheduler: %w", err)
	}
	runtime.SetScheduler(jobScheduler)

	if err := engine.SetTrustedProxies(appConfig.HTTP.TrustedProxies); err != nil {
		return fmt.Errorf("trusted proxies: %w", err)
	}
	middlewares.SetTrustedProxyNets(appConfig.HTTP.TrustedProxies)

	engine.Use(
		middlewares.RequestID(),
		middlewares.SecurityHeaders(),
		middlewares.BodyLimit(32<<20),
		middlewares.CORS(os.Getenv("CORS_ALLOWED_ORIGINS")),
		middlewares.WithDB(),
		middlewares.OperLog(),
	)
	engine.GET("/profile/*filepath", middlewares.SessionPresent(), handlers.ServeProfile)

	router.InitRouter(engine)
	return nil
}
