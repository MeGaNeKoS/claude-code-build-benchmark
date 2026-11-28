package config

import (
	"log/slog"
	"net"
	"strconv"
	"time"
	_ "time/tzdata"
)

type LookupFunc func(name string) (string, bool)

type Config struct {
	ListenAddr    string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
	LogLevel      slog.Level
}

const (
	varListenAddr    = "ROOMBOOKING_LISTEN_ADDR"
	varDBPath        = "ROOMBOOKING_DB_PATH"
	varTimezone      = "ROOMBOOKING_TIMEZONE"
	VarAdminEmail    = "ROOMBOOKING_ADMIN_EMAIL"
	VarAdminPassword = "ROOMBOOKING_ADMIN_PASSWORD"
	varLogLevel      = "ROOMBOOKING_LOG_LEVEL"
)

const (
	defaultListenAddr = "127.0.0.1:8080"
	defaultLogLevel   = slog.LevelInfo
)

const (
	logLevelNameDebug = "debug"
	logLevelNameInfo  = "info"
	logLevelNameWarn  = "warn"
	logLevelNameError = "error"
)

const (
	localZoneName         = "Local"
	decimalBase           = 10
	tcpPortBitSize        = 16
	reasonMissing         = "missing"
	reasonInvalidValue    = "invalid value"
	reasonUnknownTimeZone = "unknown time zone"
)

func Load(lookup LookupFunc) (Config, error) {
	listenAddr, listenProblem := readListenAddr(lookup)
	dbPath, dbProblem := readRequired(lookup, varDBPath)
	location, zoneProblem := readLocation(lookup)
	adminEmail, emailProblem := readRequired(lookup, VarAdminEmail)
	adminPassword, passwordProblem := readRequired(lookup, VarAdminPassword)
	logLevel, levelProblem := readLogLevel(lookup)
	if err := collectProblems(listenProblem, dbProblem, zoneProblem, emailProblem, passwordProblem, levelProblem); err != nil {
		return Config{}, err
	}
	return Config{ListenAddr: listenAddr, DBPath: dbPath, Location: location, AdminEmail: adminEmail, AdminPassword: adminPassword, LogLevel: logLevel}, nil
}

func readRequired(lookup LookupFunc, name string) (string, *VariableProblem) {
	value, _ := lookup(name)
	if value == "" {
		return "", &VariableProblem{Variable: name, Reason: reasonMissing}
	}
	return value, nil
}

func readListenAddr(lookup LookupFunc) (string, *VariableProblem) {
	value, set := lookup(varListenAddr)
	if !set {
		return defaultListenAddr, nil
	}
	if !isValidListenAddr(value) {
		return "", &VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue}
	}
	return value, nil
}

func isValidListenAddr(value string) bool {
	_, port, err := net.SplitHostPort(value)
	if err != nil {
		return false
	}
	_, err = strconv.ParseUint(port, decimalBase, tcpPortBitSize)
	return err == nil
}

func readLocation(lookup LookupFunc) (*time.Location, *VariableProblem) {
	name, _ := lookup(varTimezone)
	if name == "" {
		return nil, &VariableProblem{Variable: varTimezone, Reason: reasonMissing}
	}
	location, err := time.LoadLocation(name)
	if err != nil || name == localZoneName {
		return nil, &VariableProblem{Variable: varTimezone, Reason: reasonUnknownTimeZone}
	}
	return location, nil
}

func readLogLevel(lookup LookupFunc) (slog.Level, *VariableProblem) {
	name, set := lookup(varLogLevel)
	if !set {
		return defaultLogLevel, nil
	}
	level, known := parseLogLevel(name)
	if !known {
		return 0, &VariableProblem{Variable: varLogLevel, Reason: reasonInvalidValue}
	}
	return level, nil
}

func parseLogLevel(name string) (slog.Level, bool) {
	switch name {
	case logLevelNameDebug:
		return slog.LevelDebug, true
	case logLevelNameInfo:
		return slog.LevelInfo, true
	case logLevelNameWarn:
		return slog.LevelWarn, true
	case logLevelNameError:
		return slog.LevelError, true
	default:
		return 0, false
	}
}
