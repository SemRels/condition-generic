// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The semrel Authors

package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	plugin "github.com/SemRels/condition-generic/internal/plugin"
)

const pluginSchemaVersion = 1

func run(getenv func(string) string, stderr io.Writer) int {
	return runWithStdout(getenv, io.Discard, stderr)
}

func runWithStdout(getenv func(string) string, stdout, stderr io.Writer) int {
	_, _ = fmt.Fprintf(stderr, "plugin_schema_version=%d\n", pluginSchemaVersion)
	c := plugin.NewWithEnv(getenv)
	err := c.Check()
	if getenv("SEMREL_DRY_RUN") == "true" {
		if err != nil {
			const reason = "environment variable does not match expected value"
			_, _ = fmt.Fprintf(stderr, "[dry-run] condition-generic: decision=block (%s)\n", reason)
			_, _ = fmt.Fprintf(stdout, "decision: block\nreason: %s\n", reason)
			return 0
		}
		reason := "generic condition passed"
		decision := "allow"
		if strings.TrimSpace(getenv("SEMREL_PLUGIN_COMMAND")) != "" {
			decision = "unknown"
			reason = "command not evaluated in dry-run"
		}
		_, _ = fmt.Fprintf(stderr, "[dry-run] condition-generic: decision=%s (%s)\n", decision, reason)
		_, _ = fmt.Fprintf(stdout, "decision: %s\nreason: %s\n", decision, reason)
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "condition-generic:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(runWithStdout(os.Getenv, os.Stdout, os.Stderr))
}
