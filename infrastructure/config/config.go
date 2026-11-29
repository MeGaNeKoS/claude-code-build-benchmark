package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

const (
	envAddr     = "ROOMBOOKING_ADDR"
	envDBPath   = "ROOMBOOKING_DB_PATH"
	envTimezone = "ROOMBOOKING_TIMEZONE"

	defaultAddr = "127.0.0.1:8080"
	localZone   = "Local"
	maxPort     = 65535
)

const (
	AdminEmailVariable    = "ROOMBOOKING_ADMIN_EMAIL"
	AdminPasswordVariable = "ROOMBOOKING_ADMIN_PASSWORD"
)

type Config struct {
	Addr          string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
}

type LookupFunc func(name string) (string, bool)

type VariableError struct {
	Name   string
	Reason string
}

func (e *VariableError) Error() string {
	return e.Name + ": " + e.Reason
}

func Load(lookup LookupFunc) (Config, error) {
	addr, addrErr := loadAddr(lookup)
	dbPath, dbPathErr := requiredValue(lookup, envDBPath)
	location, timezoneErr := loadLocation(lookup)
	adminEmail, adminEmailErr := requiredValue(lookup, AdminEmailVariable)
	adminPassword, adminPasswordErr := requiredValue(lookup, AdminPasswordVariable)

	if err := errors.Join(addrErr, dbPathErr, timezoneErr, adminEmailErr, adminPasswordErr); err != nil {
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

func requiredValue(lookup LookupFunc, name string) (string, error) {
	value, ok := lookup(name)
	if !ok || value == "" {
		return "", &VariableError{Name: name, Reason: "required, set it to a non empty value"}
	}
	return value, nil
}

func loadAddr(lookup LookupFunc) (string, error) {
	addr, ok := lookup(envAddr)
	if !ok {
		return defaultAddr, nil
	}
	if err := checkHostPort(addr); err != nil {
		return "", &VariableError{Name: envAddr, Reason: err.Error()}
	}
	return addr, nil
}

func checkHostPort(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("%q is not a host:port address", addr)
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("port %q is not a number from 0 to %d", port, maxPort)
	}
	return nil
}

func loadLocation(lookup LookupFunc) (*time.Location, error) {
	name, err := requiredValue(lookup, envTimezone)
	if err != nil {
		return nil, err
	}
	if name == localZone {
		return nil, &VariableError{Name: envTimezone, Reason: "Local is refused, name an IANA zone such as Europe/Berlin or UTC"}
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, &VariableError{Name: envTimezone, Reason: "not a known IANA time zone"}
	}
	return location, nil
}
