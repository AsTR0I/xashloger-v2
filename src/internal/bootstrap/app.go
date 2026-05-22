package bootstrap

import (
	"log/slog"
	"os"
	"path/filepath"
	"time"

	appinfodomain "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/store/memory"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/logger"
	appinfo "github.com/lazutotchkin/CocobriMVNOProxy/internal/service/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/service/metrics"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/service/policies"
	sharedappinfo "github.com/lazutotchkin/CocobriMVNOProxy/internal/shared/appinfo"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/state"
)

type App struct {
	Config *config.Config
	Logger *slog.Logger
	State  *state.AppState
}

func New() (*App, error) {
	configDir, dirSource := findConfigDir()
	if configDir == "" {
		return nil, config.ErrConfigNotFound
	}
	cfg, info, err := config.LoadFromDir(configDir)
	if err != nil {
		return nil, err
	}

	_ = info
	_ = dirSource

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	logger, err := logger.New(cfg)
	if err != nil {
		return nil, err
	}

	appInfoStore := memory.NewAppInfoStore()
	counterStore := memory.NewCounterStore()
	policyStore := memory.NewPolicyStore()

	appInfoSvc := appinfo.New(appInfoStore, logger)
	counterSvc := metrics.New(counterStore, logger)
	policySvc := policies.New(policyStore, logger)

	appInfoSvc.Set(appinfodomain.AppName, sharedappinfo.GetServiceName())
	appInfoSvc.Set(appinfodomain.Version, sharedappinfo.GetVersion())
	appInfoSvc.Set(appinfodomain.StartTime, time.Now().Format(time.RFC3339))

	state := &state.AppState{
		AppInfo:  appInfoSvc,
		Counters: counterSvc,
		Policies: policySvc,
	}

	return &App{
		Config: cfg,
		Logger: logger,
		State:  state,
	}, nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func findConfigDir() (string, string) {
	cwd, _ := os.Getwd()
	cwdDir := filepath.Join(cwd, "resources", "config")
	if dirExists(cwdDir) {
		return cwdDir, "cwd"
	}

	exeDir := execDir()
	if exeDir != "" {
		exeCfg := filepath.Join(exeDir, "resources", "config")
		if dirExists(exeCfg) {
			return exeCfg, "exe"
		}
	}

	return "", "none"
}

func execDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}
