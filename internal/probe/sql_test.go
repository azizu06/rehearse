package probe_test

import (
	"context"
	"strings"
	"testing"

	"github.com/azizu06/rehearse/internal/probe"
)

func TestSQLProbeFailsWhenConnectionIsUnavailable(t *testing.T) {
	t.Parallel()

	configuration, err := probe.ParseConfig(strings.NewReader(`{
  "schema_version":"rehearse.probes/v1",
  "probes":[{
    "ordinal":1,"id":"missing-connection","kind":"sql","required":true,
    "retry":{"deadline":"1s","backoff":"10ms","max_attempts":1},
    "sql":{"connection_id":"primary","expected_role":"readonly","query":"select 1","expected_value":"1"}
  }]
}`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	result := probe.NewRunner(probe.Options{}).Run(context.Background(), configuration)

	if result.RequiredPassed {
		t.Error("Runner.Run() required passed = true, want false with no SQL connection configured")
	}
	if got := result.Probes[0].Status; got != probe.StatusFailed {
		t.Errorf("Runner.Run() probe status = %q, want %q", got, probe.StatusFailed)
	}
	if got := result.Probes[0].Attempts; got != 1 {
		t.Errorf("Runner.Run() attempts = %d, want 1", got)
	}
	if want := "SQL probe connection is unavailable"; result.Probes[0].Detail != want {
		t.Errorf("Runner.Run() detail = %q, want %q", result.Probes[0].Detail, want)
	}
}
