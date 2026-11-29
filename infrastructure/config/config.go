package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"
)

const (
	EnvListenAddr    = "ROOMBOOKING_LISTEN_ADDR"
	EnvDBPath        = "ROOMBOOKING_DB_PATH"
	EnvTimeZone      = "ROOMBOOKING_TIME_ZONE"
	EnvAdminEmail    = "ROOMBOOKING_ADMIN_EMAIL"
	EnvAdminPassword = "ROOMBOOKING_ADMIN_PASSWORD"
	EnvLogLevel      = "ROOMBOOKING_LOG_LEVEL"

	defaultListenAddr = "127.0.0.1:8080"
	defaultLogLevel   = "info"
	localZoneName     = "Local"
)

var logLevelsByName = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

type Config struct {
	ListenAddr    string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
	LogLevel      slog.Level
}

type VariableError struct {
	Name   string
	Reason string
}

func (e *VariableError) Error() string {
	return e.Name + ": " + e.Reason
}

func Load(lookupEnv func(string) (string, bool)) (Config, error) {
	var cfg Config
	var errs []error
	var err error

	cfg.ListenAddr, err = listenAddress(lookupEnv)
	errs = append(errs, err)
	cfg.DBPath, err = requiredText(lookupEnv, EnvDBPath)
	errs = append(errs, err)
	cfg.Location, err = timeZone(lookupEnv)
	errs = append(errs, err)
	cfg.AdminEmail, err = requiredText(lookupEnv, EnvAdminEmail)
	errs = append(errs, err)
	cfg.AdminPassword, err = requiredText(lookupEnv, EnvAdminPassword)
	errs = append(errs, err)
	cfg.LogLevel, err = logLevel(lookupEnv)
	errs = append(errs, err)

	if joined := errors.Join(errs...); joined != nil {
		return Config{}, joined
	}
	return cfg, nil
}

func requiredText(lookupEnv func(string) (string, bool), name string) (string, error) {
	value, _ := lookupEnv(name)
	if value == "" {
		return "", &VariableError{Name: name, Reason: "required, but not set"}
	}
	return value, nil
}

func listenAddress(lookupEnv func(string) (string, bool)) (string, error) {
	value := valueOrDefault(lookupEnv, EnvListenAddr, defaultListenAddr)
	_, port, err := net.SplitHostPort(value)
	if err != nil || port == "" {
		return "", &VariableError{Name: EnvListenAddr, Reason: fmt.Sprintf("%q is not a host and port, such as 127.0.0.1:8080", value)}
	}
	return value, nil
}

func timeZone(lookupEnv func(string) (string, bool)) (*time.Location, error) {
	name, err := requiredText(lookupEnv, EnvTimeZone)
	if err != nil {
		return nil, err
	}
	location, loadErr := time.LoadLocation(name)
	if loadErr != nil || name == localZoneName {
		return nil, &VariableError{Name: EnvTimeZone, Reason: fmt.Sprintf("%q is not a known IANA time zone name", name)}
	}
	return location, nil
}

func logLevel(lookupEnv func(string) (string, bool)) (slog.Level, error) {
	name := valueOrDefault(lookupEnv, EnvLogLevel, defaultLogLevel)
	level, known := logLevelsByName[name]
	if !known {
		return 0, &VariableError{Name: EnvLogLevel, Reason: fmt.Sprintf("%q is not one of debug, info, warn, error", name)}
	}
	return level, nil
}

func valueOrDefault(lookupEnv func(string) (string, bool), name, fallback string) string {
	value, _ := lookupEnv(name)
	if value == "" {
		return fallback
	}
	return value
}
