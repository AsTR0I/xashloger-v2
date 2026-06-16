package bootstrap

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	appinfodomain "github.com/AsTR0I/xashloger-v2/internal/domain/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/domain/port"
	"github.com/AsTR0I/xashloger-v2/internal/infra/config"
	"github.com/AsTR0I/xashloger-v2/internal/infra/store/memory"
	"github.com/AsTR0I/xashloger-v2/internal/infra/store/sqlite"
	"github.com/AsTR0I/xashloger-v2/internal/logger"
	appinfo "github.com/AsTR0I/xashloger-v2/internal/service/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/service/hldslog"
	"github.com/AsTR0I/xashloger-v2/internal/service/hldsparser"
	"github.com/AsTR0I/xashloger-v2/internal/service/metrics"
	"github.com/AsTR0I/xashloger-v2/internal/service/processor"
	"github.com/AsTR0I/xashloger-v2/internal/service/query"
	sharedappinfo "github.com/AsTR0I/xashloger-v2/internal/shared/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/state"
	pub "github.com/AsTR0I/xashloger-v2/internal/transport/http/handlers/public"
)

type App struct {
	Config   *config.Config
	Logger   *slog.Logger
	State    *state.AppState
	Services *Services
	Handlers *Handlers
}

type Services struct {
	HLDSProcessor port.Processor
	Query         *query.Service
}

type Handlers struct {
	PubHandler *pub.Handler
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

	// DB
	dbPath := cfg.Database.Path
	if dbPath == "" {
		return nil, errors.New("database path is empty in config")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, errors.New(fmt.Sprintf("failed to create db dir: %v", err))
	}

	db, err := sqlite.Open(cfg.Database.Path)
	if err != nil {
		return nil, err
	}

	appInfoStore := memory.NewAppInfoStore()
	counterStore := memory.NewCounterStore()
	logStore := sqlite.NewLogStore(db)
	repoQueryStore := sqlite.NewQueryRepository(db)

	parser := hldsparser.New()

	appInfoSvc := appinfo.New(appInfoStore, logger)
	counterSvc := metrics.New(counterStore, logger)

	appInfoSvc.Set(appinfodomain.AppName, sharedappinfo.GetServiceName())
	appInfoSvc.Set(appinfodomain.Version, sharedappinfo.GetVersion())
	appInfoSvc.Set(appinfodomain.StartTime, time.Now().Format(time.RFC3339))

	state := &state.AppState{
		AppInfo:  appInfoSvc,
		Counters: counterSvc,
	}

	hldsService := hldslog.New(
		logger,
		logStore,
		repoQueryStore,
	)

	hldsProcessorSvc := processor.New(
		logger,
		state,
		parser,
		hldsService,
	)

	querySvc := query.New(repoQueryStore)

	publicHandler := pub.New(
		querySvc,
	)

	return &App{
		Config: cfg,
		Logger: logger,
		State:  state,
		Services: &Services{
			HLDSProcessor: hldsProcessorSvc,
			Query:         querySvc,
		},
		Handlers: &Handlers{
			PubHandler: publicHandler,
		},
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
