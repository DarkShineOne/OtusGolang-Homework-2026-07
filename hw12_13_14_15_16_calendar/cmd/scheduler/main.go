package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/config"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/logger"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/rabbit"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/scheduler"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage"
	memorystorage "github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage/memory"
	sqlstorage "github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/storage/sql"
)

var configFile string

func init() {
	flag.StringVar(&configFile, "config", "configs/scheduler_config.yaml", "Path to configuration file")
}

func main() {
	flag.Parse()

	if err := run(configFile); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(configPath string) error {
	cfg, err := NewConfig(configPath)
	if err != nil {
		return err
	}

	writer, closeLog, err := logger.Output(cfg.Logger.File)
	if err != nil {
		return err
	}
	defer func() { _ = closeLog() }()

	logg, err := logger.New(cfg.Logger.Level, writer)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	eventStore, closeStore, err := openStorage(ctx, cfg.Storage)
	if err != nil {
		return err
	}
	defer func() { _ = closeStore() }()

	broker, err := rabbit.New(rabbit.Config{
		URL:        cfg.Rabbit.URL,
		Exchange:   cfg.Rabbit.Exchange,
		Queue:      cfg.Rabbit.Queue,
		RoutingKey: cfg.Rabbit.RoutingKey,
		Prefetch:   cfg.Rabbit.Prefetch,
	})
	if err != nil {
		return err
	}
	defer func() { _ = broker.Close() }()

	proc := scheduler.New(eventStore, broker, logg, cfg.Interval.Duration, cfg.Retention())

	logg.Info("calendar_scheduler is running")
	return proc.Run(ctx)
}

func openStorage(ctx context.Context, conf config.StorageConf) (storage.Storage, func() error, error) {
	switch conf.Type {
	case config.StorageTypeMemory:
		return memorystorage.New(), func() error { return nil }, nil
	case config.StorageTypeSQL:
		store, err := sqlstorage.New(conf.DSN)
		if err != nil {
			return nil, nil, err
		}
		connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := store.Connect(connectCtx); err != nil {
			_ = store.Close(context.Background())
			return nil, nil, err
		}
		return store, func() error { return store.Close(context.Background()) }, nil
	default:
		return nil, nil, fmt.Errorf("unsupported storage type %q", conf.Type)
	}
}
