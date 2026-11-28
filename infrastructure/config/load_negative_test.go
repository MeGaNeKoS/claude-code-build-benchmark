package config

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

var requiredVariables = []string{varDBPath, varTimezone, VarAdminEmail, VarAdminPassword}

func problemsFor(t *testing.T, values map[string]string) []VariableProblem {
	t.Helper()
	_, err := Load(lookupFrom(values))
	var configErr *Error
	if !errors.As(err, &configErr) {
		t.Fatalf("Load error = %v, want *Error", err)
	}
	return configErr.Problems
}

func TestLoadReportsMissingRequiredVariable(t *testing.T) {
	for _, variable := range requiredVariables {
		t.Run(variable+" unset", func(t *testing.T) {
			values := requiredValues()
			delete(values, variable)
			want := []VariableProblem{{Variable: variable, Reason: reasonMissing}}
			if got := problemsFor(t, values); !slices.Equal(got, want) {
				t.Errorf("Problems = %v, want %v", got, want)
			}
		})
		t.Run(variable+" empty", func(t *testing.T) {
			values := requiredValues()
			values[variable] = ""
			want := []VariableProblem{{Variable: variable, Reason: reasonMissing}}
			if got := problemsFor(t, values); !slices.Equal(got, want) {
				t.Errorf("Problems = %v, want %v", got, want)
			}
		})
	}
}

func TestLoadReportsEveryMissingVariableInTableOrder(t *testing.T) {
	_, err := Load(lookupFrom(map[string]string{}))
	var configErr *Error
	if !errors.As(err, &configErr) {
		t.Fatalf("Load error = %v, want *Error", err)
	}
	want := []VariableProblem{
		{Variable: varDBPath, Reason: reasonMissing},
		{Variable: varTimezone, Reason: reasonMissing},
		{Variable: VarAdminEmail, Reason: reasonMissing},
		{Variable: VarAdminPassword, Reason: reasonMissing},
	}
	if !slices.Equal(configErr.Problems, want) {
		t.Errorf("Problems = %v, want %v", configErr.Problems, want)
	}
	for _, problem := range want {
		if !strings.Contains(err.Error(), problem.Variable) {
			t.Errorf("Error() = %q, does not name %s", err.Error(), problem.Variable)
		}
	}
}

func TestLoadReportsInvalidOptionalValue(t *testing.T) {
	rows := []struct {
		name      string
		overrides map[string]string
		want      VariableProblem
	}{
		{
			name:      "time zone unknown name",
			overrides: map[string]string{varTimezone: "Mars/Olympus"},
			want:      VariableProblem{Variable: varTimezone, Reason: reasonUnknownTimeZone},
		},
		{
			name:      "time zone Local",
			overrides: map[string]string{varTimezone: localZoneName},
			want:      VariableProblem{Variable: varTimezone, Reason: reasonUnknownTimeZone},
		},
		{
			name:      "log level upper case",
			overrides: map[string]string{varLogLevel: "INFO"},
			want:      VariableProblem{Variable: varLogLevel, Reason: reasonInvalidValue},
		},
		{
			name:      "log level unknown word",
			overrides: map[string]string{varLogLevel: "verbose"},
			want:      VariableProblem{Variable: varLogLevel, Reason: reasonInvalidValue},
		},
		{
			name:      "log level with an offset",
			overrides: map[string]string{varLogLevel: "info+2"},
			want:      VariableProblem{Variable: varLogLevel, Reason: reasonInvalidValue},
		},
		{
			name:      "log level set but empty",
			overrides: map[string]string{varLogLevel: ""},
			want:      VariableProblem{Variable: varLogLevel, Reason: reasonInvalidValue},
		},
		{
			name:      "listen address without a port",
			overrides: map[string]string{varListenAddr: "8080"},
			want:      VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue},
		},
		{
			name:      "listen address with an empty port",
			overrides: map[string]string{varListenAddr: "localhost:"},
			want:      VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue},
		},
		{
			name:      "listen address with a non-numeric port",
			overrides: map[string]string{varListenAddr: "localhost:abc"},
			want:      VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue},
		},
		{
			name:      "listen address with a port above 65535",
			overrides: map[string]string{varListenAddr: "localhost:99999"},
			want:      VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue},
		},
		{
			name:      "listen address set but empty",
			overrides: map[string]string{varListenAddr: ""},
			want:      VariableProblem{Variable: varListenAddr, Reason: reasonInvalidValue},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			want := []VariableProblem{row.want}
			if got := problemsFor(t, environmentWith(row.overrides)); !slices.Equal(got, want) {
				t.Errorf("Problems = %v, want %v", got, want)
			}
		})
	}
}
