package journal

import (
	"errors"
	"testing"

	"github.com/azizu06/rehearse/internal/evidence"
	"github.com/azizu06/rehearse/internal/probe"
)

func TestValidateProbeEvidenceRejectsStatusExhaustionMismatches(t *testing.T) {
	t.Parallel()

	spec := probe.Spec{
		Ordinal:  1,
		ID:       "probe-1",
		Kind:     probe.KindHTTP,
		Required: true,
		Retry:    probe.RetryPolicy{MaxAttempts: 3},
	}
	config := probe.Config{SchemaVersion: probe.SchemaVersion, Probes: []probe.Spec{spec}}
	base := probe.Evidence{Ordinal: spec.Ordinal, ID: spec.ID, Kind: spec.Kind, Required: spec.Required}

	tests := []struct {
		name string
		item probe.Evidence
	}{
		{
			name: "passed probe with spurious exhaustion reason",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusPassed
				item.Attempts = 1
				item.ExhaustedBy = probe.ExhaustedAttempts
			}),
		},
		{
			name: "not attempted probe with nonzero attempts",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusNotAttempted
				item.Attempts = 1
			}),
		},
		{
			name: "not attempted probe with spurious exhaustion reason",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusNotAttempted
				item.ExhaustedBy = probe.ExhaustedDeadline
			}),
		},
		{
			name: "failed probe exhausted by deadline instead of attempts",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusFailed
				item.Attempts = spec.Retry.MaxAttempts
				item.ExhaustedBy = probe.ExhaustedDeadline
			}),
		},
		{
			name: "failed probe below the declared attempt ceiling",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusFailed
				item.Attempts = spec.Retry.MaxAttempts - 1
				item.ExhaustedBy = probe.ExhaustedAttempts
			}),
		},
		{
			name: "timed out probe exhausted by attempts instead of deadline",
			item: withEvidence(base, func(item *probe.Evidence) {
				item.Status = probe.StatusTimedOut
				item.Attempts = 1
				item.ExhaustedBy = probe.ExhaustedAttempts
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateProbeEvidence(config, []probe.Evidence{tt.item})
			if !errors.Is(err, evidence.ErrInvalidReport) {
				t.Fatalf("validateProbeEvidence() error = %v, want %v", err, evidence.ErrInvalidReport)
			}
		})
	}
}

func withEvidence(base probe.Evidence, mutate func(*probe.Evidence)) probe.Evidence {
	item := base
	mutate(&item)
	return item
}
