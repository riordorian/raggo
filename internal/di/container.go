package di

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/sarulabs/di"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	appexecutor "boilerplate/internal/application/executor/execute"
	"boilerplate/internal/config"
	"boilerplate/internal/domain/executor"
	"boilerplate/internal/infrastructure/logger"
	"boilerplate/internal/infrastructure/repository"
	httptransport "boilerplate/internal/transport/http"
)

func NewContainer(cfg *config.Config) (di.Container, error) {
	builder, err := di.NewBuilder()
	if err != nil {
		return nil, fmt.Errorf("failed to create builder: %w", err)
	}

	// Config
	err = builder.Add(di.Def{
		Name: "config",
		Build: func(ctn di.Container) (interface{}, error) {
			return cfg, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add config: %w", err)
	}

	// Logger
	err = builder.Add(di.Def{
		Name: "logger",
		Build: func(ctn di.Container) (interface{}, error) {
			return logger.New()
		},
		Close: func(obj interface{}) error {
			if logger, ok := obj.(*zap.Logger); ok {
				_ = logger.Sync()
			}
			return nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add logger: %w", err)
	}

	// Database
	err = builder.Add(di.Def{
		Name: "db",
		Build: func(ctn di.Container) (interface{}, error) {
			cfg := ctn.Get("config").(*config.Config)
			log := ctn.Get("logger").(*zap.Logger)

			db, err := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
			if err != nil {
				log.Error("failed to connect database", zap.Error(err))
				return nil, fmt.Errorf("connect db: %w", err)
			}
			return db, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add db: %w", err)
	}

	// SQL Repository
	err = builder.Add(di.Def{
		Name: "sql-repo",
		Build: func(ctn di.Container) (interface{}, error) {
			db := ctn.Get("db").(*gorm.DB)
			return repository.NewSQLGormRepository(db), nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add sql-repo: %w", err)
	}

	// Executor UseCase
	err = builder.Add(di.Def{
		Name: "executor-usecase",
		Build: func(ctn di.Container) (interface{}, error) {
			repo := ctn.Get("sql-repo").(executor.ExecutorRepositoryInterface)
			cfg := ctn.Get("config").(*config.Config)
			return appexecutor.New(repo, cfg.HMACSecret), nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add executor-usecase: %w", err)
	}

	// Router
	err = builder.Add(di.Def{
		Name: "router",
		Build: func(ctn di.Container) (interface{}, error) {
			uc := ctn.Get("executor-usecase").(appexecutor.UseCaseInterface)
			log := ctn.Get("logger").(*zap.Logger)

			r := chi.NewRouter()
			return httptransport.New(r, uc, log), nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add router: %w", err)
	}

	return builder.Build(), nil
}

func RunMigrations(db *gorm.DB, models []any) error {
	return db.AutoMigrate(models...)
}
