package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata"
)

type Settings struct {
	Zone                                  *time.Location
	Path, Addr, AdminEmail, AdminPassword string
}

func Load() (Settings, error) {
	zoneName := os.Getenv("TIME_ZONE")
	if zoneName == "" || zoneName == "Local" {
		return Settings{}, errors.New("TIME_ZONE must be an IANA name")
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return Settings{}, fmt.Errorf("TIME_ZONE: %w", err)
	}
	path, err := filepath.Abs(setting("DB_PATH", filepath.Join("data", "booking.sqlite")))
	if err != nil {
		return Settings{}, fmt.Errorf("DB_PATH: %w", err)
	}
	s := Settings{Zone: zone, Path: path, Addr: setting("LISTEN_ADDR", "127.0.0.1:8080"), AdminEmail: os.Getenv("ADMIN_EMAIL"), AdminPassword: os.Getenv("ADMIN_PASSWORD")}
	if s.AdminEmail == "" || s.AdminPassword == "" {
		return Settings{}, errors.New("ADMIN_EMAIL and ADMIN_PASSWORD are required")
	}
	if _, err = net.ResolveTCPAddr("tcp", s.Addr); err != nil {
		return Settings{}, fmt.Errorf("LISTEN_ADDR: %w", err)
	}
	return s, nil
}

func setting(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
