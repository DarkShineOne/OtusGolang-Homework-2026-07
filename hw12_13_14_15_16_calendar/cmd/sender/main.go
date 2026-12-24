package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/logger"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/rabbit"
	"github.com/darkshineone/otusgolang-homework-2026-07/hw12_13_14_15_16_calendar/internal/sender"
)

var configFile string

func init() {
	flag.StringVar(&configFile, "config", "configs/sender_config.yaml", "Path to configuration file")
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

	consumer, err := rabbit.New(rabbit.Config{
		URL:        cfg.Rabbit.URL,
		Exchange:   cfg.Rabbit.Exchange,
		Queue:      cfg.Rabbit.Queue,
		RoutingKey: cfg.Rabbit.RoutingKey,
		Prefetch:   cfg.Rabbit.Prefetch,
	})
	if err != nil {
		return err
	}
	defer func() { _ = consumer.Close() }()

	statusProducer, err := rabbit.New(rabbit.Config{
		URL:        cfg.Rabbit.URL,
		Exchange:   cfg.Status.Exchange,
		Queue:      cfg.Status.Queue,
		RoutingKey: cfg.Status.RoutingKey,
	})
	if err != nil {
		return err
	}
	defer func() { _ = statusProducer.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	proc := sender.New(consumer, statusProducer, logg)

	logg.Info("calendar_sender is running")
	return proc.Run(ctx)
}
