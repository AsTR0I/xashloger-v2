package bootstrap

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/config"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/memory"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/infra/metrics"
	"github.com/lazutotchkin/CocobriMVNOProxy/internal/logger"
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

	counterStore := memory.NewCounterStore()
	appInfoStore := memory.NewAppInfoStore()

	counterMetrics := metrics.NewCounter(counterStore, logger)

	state := &state.AppState{
		Counters: counterMetrics,
		AppInfo:  appInfoStore,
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
