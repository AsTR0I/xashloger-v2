package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	appinfodomain "github.com/AsTR0I/xashloger-v2/internal/domain/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
	"github.com/AsTR0I/xashloger-v2/internal/infra/config"
	rconinfra "github.com/AsTR0I/xashloger-v2/internal/infra/rcon"
	"github.com/AsTR0I/xashloger-v2/internal/infra/store/memory"
	"github.com/AsTR0I/xashloger-v2/internal/infra/store/sqlite"
	"github.com/AsTR0I/xashloger-v2/internal/pkg/http/handlers/private"
	pub "github.com/AsTR0I/xashloger-v2/internal/pkg/http/handlers/public"
	"github.com/AsTR0I/xashloger-v2/internal/pkg/logger"
	"github.com/AsTR0I/xashloger-v2/internal/port"
	appinfo "github.com/AsTR0I/xashloger-v2/internal/service/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/service/cpuusage"
	"github.com/AsTR0I/xashloger-v2/internal/service/eventcleanup"
	"github.com/AsTR0I/xashloger-v2/internal/service/hldslog"
	"github.com/AsTR0I/xashloger-v2/internal/service/hldsparser"
	"github.com/AsTR0I/xashloger-v2/internal/service/metrics"
	"github.com/AsTR0I/xashloger-v2/internal/service/processor"
	"github.com/AsTR0I/xashloger-v2/internal/service/query"
	"github.com/AsTR0I/xashloger-v2/internal/service/rcon"
	"github.com/AsTR0I/xashloger-v2/internal/service/trackingservers"
	sharedappinfo "github.com/AsTR0I/xashloger-v2/internal/shared/appinfo"
	"github.com/AsTR0I/xashloger-v2/internal/state"
)

type App struct {
	Config   *config.Config
	Logger   *slog.Logger
	State    *state.AppState
	Services *Services
	Handlers *Handlers
}

type Services struct {
	HLDSProcessor   port.Processor
	Query           *query.Service
	TrackingServers port.TrackingServersStore
	EventCleanup    *eventcleanup.Service
	RCON            *rcon.Service
	CpuUsage        *cpuusage.Service
}

type Handlers struct {
	PubHandler     *pub.Handler
	PrivateHandler *private.Handler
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
	cpuUsageStore := memory.NewCpuUsageStore()

	logStore := sqlite.NewLogStore(db, cfg.Database.EventTTL)
	trackingServerStore := memory.NewTrackingServersStore()

	for _, s := range cfg.TrackingServers {
		trackingServerStore.Upsert(context.Background(), trackingserver.TrackingServer{
			ID:       s.Name + ":" + s.Addr,
			Name:     s.Name,
			Addr:     s.Addr,
			Port:     s.Port,
			Password: s.RconPassword,
			Enabled:  s.Enabled,
		})
	}

	repoQueryStore := sqlite.NewQueryRepository(db)
	parser := hldsparser.New()

	appInfoSvc := appinfo.New(appInfoStore, logger)
	counterSvc := metrics.New(counterStore, logger)

	appInfoSvc.Set(appinfodomain.AppName, sharedappinfo.GetServiceName())
	appInfoSvc.Set(appinfodomain.Version, sharedappinfo.GetVersion())
	appInfoSvc.Set(appinfodomain.StartTime, time.Now().Format(time.RFC3339))

	trackingServerService := trackingservers.New(trackingServerStore, logger)

	cleanupSvc := eventcleanup.New(
		logger,
		repoQueryStore,
		cfg.Database.EventTTL,
	)

	rconClient := rconinfra.NewUDPClient(2 * time.Second)
	rconSvc := rcon.New(
		rconClient,
		logger,
	)

	cpuUsageSvc := cpuusage.New(
		cpuUsageStore,
		logger,
	)

	state := &state.AppState{
		AppInfo:  appInfoSvc,
		Counters: counterSvc,
	}

	hldsService := hldslog.New(
		logger,
		logStore,
		repoQueryStore,
		rconSvc,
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

	privateHandler := private.New(
		logger,
		querySvc,
		trackingServerService,
		rconSvc,
		cpuUsageSvc,
	)

	return &App{
		Config: cfg,
		Logger: logger,
		State:  state,
		Services: &Services{
			HLDSProcessor:   hldsProcessorSvc,
			Query:           querySvc,
			TrackingServers: trackingServerService,
			EventCleanup:    cleanupSvc,
			RCON:            rconSvc,
			CpuUsage:        cpuUsageSvc,
		},
		Handlers: &Handlers{
			PubHandler:     publicHandler,
			PrivateHandler: privateHandler,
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
