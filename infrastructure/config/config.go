package config

import (
	"fmt"
	"net"
	"strconv"
	"time"
	_ "time/tzdata"
)

const (
	addrVariable          = "ROOMBOOKING_ADDR"
	dbPathVariable        = "ROOMBOOKING_DB_PATH"
	timezoneVariable      = "ROOMBOOKING_TIMEZONE"
	adminEmailVariable    = "ROOMBOOKING_ADMIN_EMAIL"
	adminPasswordVariable = "ROOMBOOKING_ADMIN_PASSWORD"

	defaultAddr = "127.0.0.1:8080"
	maxPort     = 65535
	localZone   = "Local"
)

type Config struct {
	Addr          string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
}

type VariableError struct {
	Name   string
	Reason string
}

func (e VariableError) Error() string {
	return fmt.Sprintf("%s: %s", e.Name, e.Reason)
}

func Load(lookup func(string) (string, bool)) (Config, error) {
	dbPath, err := readRequired(lookup, dbPathVariable)
	if err != nil {
		return Config{}, err
	}
	rawTimezone, err := readRequired(lookup, timezoneVariable)
	if err != nil {
		return Config{}, err
	}
	location, err := parseLocation(rawTimezone)
	if err != nil {
		return Config{}, err
	}
	adminEmail, err := readRequired(lookup, adminEmailVariable)
	if err != nil {
		return Config{}, err
	}
	adminPassword, err := readRequired(lookup, adminPasswordVariable)
	if err != nil {
		return Config{}, err
	}
	addr, err := readAddr(lookup)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:          addr,
		DBPath:        dbPath,
		Location:      location,
		AdminEmail:    adminEmail,
		AdminPassword: adminPassword,
	}, nil
}

func readRequired(lookup func(string) (string, bool), name string) (string, error) {
	value, ok := lookup(name)
	if !ok || value == "" {
		return "", VariableError{Name: name, Reason: "is required"}
	}
	return value, nil
}

func readAddr(lookup func(string) (string, bool)) (string, error) {
	raw, ok := lookup(addrVariable)
	if !ok {
		return defaultAddr, nil
	}
	return parseAddr(raw)
}

func parseAddr(raw string) (string, error) {
	_, port, err := net.SplitHostPort(raw)
	if err != nil {
		return "", VariableError{Name: addrVariable, Reason: "must be host:port"}
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", VariableError{Name: addrVariable, Reason: fmt.Sprintf("port must be a number from 0 to %d", maxPort)}
	}
	return raw, nil
}

func parseLocation(raw string) (*time.Location, error) {
	if raw == "" || raw == localZone {
		return nil, VariableError{Name: timezoneVariable, Reason: "must be an IANA time zone name, not Local or empty"}
	}
	location, err := time.LoadLocation(raw)
	if err != nil {
		return nil, VariableError{Name: timezoneVariable, Reason: "is not a known IANA time zone name"}
	}
	return location, nil
}
