package main

import (
	"strings"
	"testing"

	"roombooking/infrastructure/config"
)

func TestBinaryRefusesConfiguredAdminThatFailsTheAccountRules(t *testing.T) {
	binary := buildServerBinary(t)
	rows := []struct {
		name     string
		variable string
		value    string
	}{
		{name: "email that is not an address", variable: config.VarAdminEmail, value: "not-an-address"},
		{name: "password of eleven characters", variable: config.VarAdminPassword, value: "eleven char"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			environment := testEnvironment(testDatabasePath(t))
			environment[row.variable] = row.value
			child := startServer(t, binary, environment)

			if code := child.awaitExit(t, processLimit); code == 0 {
				t.Fatalf("exit code 0 with %s refused", row.variable)
			}
			if !strings.Contains(child.stderr.String(), row.variable) {
				t.Fatalf("stderr does not name %s: %q", row.variable, child.stderr.String())
			}
			for raw := range child.lines {
				if messageIs("listening")(decodeJSONLine(t, raw)) {
					t.Fatal("server listened after refusing the configured admin")
				}
			}
		})
	}
}
