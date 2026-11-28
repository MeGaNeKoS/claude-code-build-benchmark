package config

import (
	"log/slog"
	"testing"
)

const (
	testDBPath        = "/var/lib/roombooking/app.db"
	testAdminEmail    = "admin@example.com"
	testAdminPassword = "correct horse battery staple"
)

func lookupFrom(values map[string]string) LookupFunc {
	return func(name string) (string, bool) {
		value, set := values[name]
		return value, set
	}
}

func requiredValues() map[string]string {
	return map[string]string{
		varDBPath:        testDBPath,
		varTimezone:      "Europe/Berlin",
		VarAdminEmail:    testAdminEmail,
		VarAdminPassword: testAdminPassword,
	}
}

func environmentWith(overrides map[string]string) map[string]string {
	values := requiredValues()
	for name, value := range overrides {
		values[name] = value
	}
	return values
}

func TestLoadReturnsConfiguredValues(t *testing.T) {
	rows := []struct {
		name           string
		overrides      map[string]string
		wantListenAddr string
		wantZone       string
		wantLogLevel   slog.Level
	}{
		{
			name:           "required variables only use the defaults",
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelInfo,
		},
		{
			name:           "listen address all interfaces on port 9000",
			overrides:      map[string]string{varListenAddr: "0.0.0.0:9000"},
			wantListenAddr: "0.0.0.0:9000",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelInfo,
		},
		{
			name:           "listen address with an empty host",
			overrides:      map[string]string{varListenAddr: ":8080"},
			wantListenAddr: ":8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelInfo,
		},
		{
			name:           "log level debug",
			overrides:      map[string]string{varLogLevel: logLevelNameDebug},
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelDebug,
		},
		{
			name:           "log level info",
			overrides:      map[string]string{varLogLevel: logLevelNameInfo},
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelInfo,
		},
		{
			name:           "log level warn",
			overrides:      map[string]string{varLogLevel: logLevelNameWarn},
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelWarn,
		},
		{
			name:           "log level error",
			overrides:      map[string]string{varLogLevel: logLevelNameError},
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "Europe/Berlin",
			wantLogLevel:   slog.LevelError,
		},
		{
			name:           "time zone UTC",
			overrides:      map[string]string{varTimezone: "UTC"},
			wantListenAddr: "127.0.0.1:8080",
			wantZone:       "UTC",
			wantLogLevel:   slog.LevelInfo,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			loaded, err := Load(lookupFrom(environmentWith(row.overrides)))
			if err != nil {
				t.Fatalf("Load error = %v, want nil", err)
			}
			if loaded.ListenAddr != row.wantListenAddr {
				t.Errorf("ListenAddr = %q, want %q", loaded.ListenAddr, row.wantListenAddr)
			}
			if loaded.DBPath != testDBPath {
				t.Errorf("DBPath = %q, want %q", loaded.DBPath, testDBPath)
			}
			if loaded.Location.String() != row.wantZone {
				t.Errorf("Location = %q, want %q", loaded.Location.String(), row.wantZone)
			}
			if loaded.AdminEmail != testAdminEmail {
				t.Errorf("AdminEmail = %q, want %q", loaded.AdminEmail, testAdminEmail)
			}
			if loaded.AdminPassword != testAdminPassword {
				t.Errorf("AdminPassword = %q, want %q", loaded.AdminPassword, testAdminPassword)
			}
			if loaded.LogLevel != row.wantLogLevel {
				t.Errorf("LogLevel = %v, want %v", loaded.LogLevel, row.wantLogLevel)
			}
		})
	}
}
