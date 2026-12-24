package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port     int
	LogLevel string
}

func LoadConfig(args []string, lookupEnv func(string) (string, bool)) (Config, error) {
	cfg := Config{Port: 8080, LogLevel: "INFO"}
	if value, ok := lookupEnv("TASKD_PORT"); ok {
		port, err := strconv.Atoi(value)
		if err != nil {
			return Config{}, fmt.Errorf("TASKD_PORT must be an integer: %w", err)
		}
		cfg.Port = port
	}
	if value, ok := lookupEnv("TASKD_LOG_LEVEL"); ok {
		cfg.LogLevel = strings.ToUpper(value)
	}

	flags := flag.NewFlagSet("taskd", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.IntVar(&cfg.Port, "port", cfg.Port, "HTTP port")
	verbose := flags.Bool("v", false, "enable debug logging")
	if err := flags.Parse(args); err != nil {
		return Config{}, fmt.Errorf("invalid arguments: %w", err)
	}
	if flags.NArg() != 0 {
		return Config{}, fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *verbose {
		cfg.LogLevel = "DEBUG"
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("port must be between 1 and 65535, got %d", cfg.Port)
	}
	switch cfg.LogLevel {
	case "DEBUG", "INFO", "WARN", "ERROR":
	default:
		return Config{}, fmt.Errorf("log level must be DEBUG, INFO, WARN or ERROR, got %q", cfg.LogLevel)
	}
	return cfg, nil
}

func writeStartupLog(writer io.Writer, cfg Config) {
	level := slog.LevelInfo
	if cfg.LogLevel == "DEBUG" {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: level}))
	logger.Info("configuration loaded", "port", cfg.Port, "log_level", cfg.LogLevel)
	logger.Debug("debug details", "config_source", "defaults < environment < flags")
}

func main() {
	cfg, err := LoadConfig(os.Args[1:], os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeStartupLog(os.Stdout, cfg)
}
