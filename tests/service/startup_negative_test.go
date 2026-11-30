package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"roombooking/app"
	"roombooking/infrastructure/config"
	"roombooking/tests/harness"
)

func requireVariableError(t *testing.T, err error, variable string) {
	t.Helper()
	var variableErr *config.VariableError
	if !errors.As(err, &variableErr) {
		t.Fatalf("error %v, want a *config.VariableError", err)
	}
	if variableErr.Name != variable {
		t.Errorf("variable %q, want %q", variableErr.Name, variable)
	}
}

func TestConfigRefusesMissingOrUnknownVariable(t *testing.T) {
	rows := []struct {
		name     string
		variable string
		change   func(env map[string]string)
	}{
		{name: "database path unset", variable: harness.DBPathVariable, change: func(env map[string]string) { delete(env, harness.DBPathVariable) }},
		{name: "timezone unset", variable: harness.TimezoneVariable, change: func(env map[string]string) { delete(env, harness.TimezoneVariable) }},
		{name: "admin email unset", variable: config.AdminEmailVariable, change: func(env map[string]string) { delete(env, config.AdminEmailVariable) }},
		{name: "admin password unset", variable: config.AdminPasswordVariable, change: func(env map[string]string) { delete(env, config.AdminPasswordVariable) }},
		{name: "unknown time zone", variable: harness.TimezoneVariable, change: func(env map[string]string) { env[harness.TimezoneVariable] = "Mars/Base" }},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			env := harness.Environment(filepath.Join(t.TempDir(), "roombooking.db"))
			row.change(env)
			_, err := config.Load(harness.Lookup(env))
			requireVariableError(t, err, row.variable)
		})
	}
}

func TestBuildRefusesInvalidAdminCredentials(t *testing.T) {
	rows := []struct {
		name     string
		variable string
		change   func(env map[string]string)
	}{
		{name: "admin email is not an email", variable: config.AdminEmailVariable, change: func(env map[string]string) { env[config.AdminEmailVariable] = "not an email" }},
		{name: "admin password has 11 characters", variable: config.AdminPasswordVariable, change: func(env map[string]string) { env[config.AdminPasswordVariable] = "eleven-char" }},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			env := harness.Environment(filepath.Join(t.TempDir(), "roombooking.db"))
			row.change(env)
			cfg, err := config.Load(harness.Lookup(env))
			if err != nil {
				t.Fatalf("config.Load: %v", err)
			}
			clock := harness.NewClock()
			_, err = app.Build(context.Background(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), app.Clock{Now: clock.Now, After: clock.After})
			requireVariableError(t, err, row.variable)
		})
	}
}
