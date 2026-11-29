package server

import (
	"strings"
	"testing"

	"roombooking/infrastructure/config"
	"roombooking/tests/testapp"
)

const exitCodeInvalidConfiguration = 1

func TestStartupRefusesInvalidConfiguration(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		change    func(vars map[string]string)
		wantNames []string
	}{
		{
			name:      "database path missing",
			change:    func(vars map[string]string) { delete(vars, config.EnvDBPath) },
			wantNames: []string{config.EnvDBPath},
		},
		{
			name:      "time zone missing",
			change:    func(vars map[string]string) { delete(vars, config.EnvTimeZone) },
			wantNames: []string{config.EnvTimeZone},
		},
		{
			name:      "time zone not an IANA name",
			change:    func(vars map[string]string) { vars[config.EnvTimeZone] = "Mars/Olympus" },
			wantNames: []string{config.EnvTimeZone},
		},
		{
			name:      "listen address without a port",
			change:    func(vars map[string]string) { vars[config.EnvListenAddr] = "localhost" },
			wantNames: []string{config.EnvListenAddr},
		},
		{
			name:      "log level not a known level",
			change:    func(vars map[string]string) { vars[config.EnvLogLevel] = "verbose" },
			wantNames: []string{config.EnvLogLevel},
		},
		{
			name:      "admin email missing",
			change:    func(vars map[string]string) { delete(vars, config.EnvAdminEmail) },
			wantNames: []string{config.EnvAdminEmail},
		},
		{
			name:      "admin password missing",
			change:    func(vars map[string]string) { delete(vars, config.EnvAdminPassword) },
			wantNames: []string{config.EnvAdminPassword},
		},
		{
			name: "two variables wrong",
			change: func(vars map[string]string) {
				delete(vars, config.EnvDBPath)
				vars[config.EnvLogLevel] = "verbose"
			},
			wantNames: []string{config.EnvDBPath, config.EnvLogLevel},
		},
		{
			name:      "admin email not an address",
			change:    func(vars map[string]string) { vars[config.EnvAdminEmail] = "not-an-address" },
			wantNames: []string{config.EnvAdminEmail},
		},
		{
			name:      "admin password of eleven characters",
			change:    func(vars map[string]string) { vars[config.EnvAdminPassword] = "elevenchars" },
			wantNames: []string{config.EnvAdminPassword},
		},
		{
			name: "admin email and password both wrong",
			change: func(vars map[string]string) {
				vars[config.EnvAdminEmail] = "not-an-address"
				vars[config.EnvAdminPassword] = "elevenchars"
			},
			wantNames: []string{config.EnvAdminEmail, config.EnvAdminPassword},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			vars := environmentFor(t)
			tc.change(vars)

			exit := testapp.RunToExit(t, environmentList(vars))

			if exit.Code != exitCodeInvalidConfiguration {
				t.Fatalf("exit code = %d, want %d; stderr: %s", exit.Code, exitCodeInvalidConfiguration, exit.Stderr)
			}
			for _, name := range tc.wantNames {
				if !strings.Contains(exit.Stderr, name) {
					t.Errorf("stderr does not name %s: %s", name, exit.Stderr)
				}
			}
		})
	}
}
