package journal

import (
	"errors"
	"testing"
	"time"

	"github.com/azizu06/rehearse/internal/evidence"
	"github.com/azizu06/rehearse/internal/probe"
)

func TestValidateProbeEvidenceRejectsDisagreementsWithTheDeclaredProbeContract(t *testing.T) {
	t.Parallel()

	config := probe.Config{
		SchemaVersion: probe.SchemaVersion,
		Probes: []probe.Spec{{
			Ordinal:  1,
			ID:       "readiness",
			Kind:     probe.KindHTTP,
			Required: true,
			Retry:    probe.RetryPolicy{MaxAttempts: 3},
		}},
	}
	base := probe.Evidence{
		Ordinal:    1,
		ID:         "readiness",
		Kind:       probe.KindHTTP,
		Required:   true,
		StartedAt:  time.Unix(0, 0).UTC(),
		FinishedAt: time.Unix(1, 0).UTC(),
	}

	tests := []struct {
		name  string
		items []probe.Evidence
	}{
		{
			name:  "declared probe count disagrees with reported evidence",
			items: nil,
		},
		{
			name: "passed status reports an exhaustion reason",
			items: []probe.Evidence{func() probe.Evidence {
				item := base
				item.Status = probe.StatusPassed
				item.Attempts = 1
				item.ExhaustedBy = probe.ExhaustedDeadline
				return item
			}()},
		},
		{
			name: "not-attempted status reports attempts",
			items: []probe.Evidence{func() probe.Evidence {
				item := base
				item.Status = probe.StatusNotAttempted
				item.Attempts = 1
				return item
			}()},
		},
		{
			name: "failed status reports fewer attempts than the retry policy allows",
			items: []probe.Evidence{func() probe.Evidence {
				item := base
				item.Status = probe.StatusFailed
				item.Attempts = 3
				item.ExhaustedBy = probe.ExhaustedDeadline
				return item
			}()},
		},
		{
			name: "timed-out status reports max-attempts exhaustion instead of a deadline",
			items: []probe.Evidence{func() probe.Evidence {
				item := base
				item.Status = probe.StatusTimedOut
				item.Attempts = 1
				item.ExhaustedBy = probe.ExhaustedAttempts
				return item
			}()},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := validateProbeEvidence(config, test.items)
			if !errors.Is(err, evidence.ErrInvalidReport) {
				t.Fatalf("validateProbeEvidence() error = %v, want %v", err, evidence.ErrInvalidReport)
			}
		})
	}
}

func TestValidateProbeEvidenceAcceptsAFailedProbeThatExhaustedItsRetryPolicy(t *testing.T) {
	t.Parallel()

	config := probe.Config{
		SchemaVersion: probe.SchemaVersion,
		Probes: []probe.Spec{{
			Ordinal:  1,
			ID:       "readiness",
			Kind:     probe.KindHTTP,
			Required: true,
			Retry:    probe.RetryPolicy{MaxAttempts: 3},
		}},
	}
	items := []probe.Evidence{{
		Ordinal:     1,
		ID:          "readiness",
		Kind:        probe.KindHTTP,
		Required:    true,
		Status:      probe.StatusFailed,
		Attempts:    3,
		ExhaustedBy: probe.ExhaustedAttempts,
		StartedAt:   time.Unix(0, 0).UTC(),
		FinishedAt:  time.Unix(1, 0).UTC(),
	}}

	if err := validateProbeEvidence(config, items); err != nil {
		t.Fatalf("validateProbeEvidence() error = %v, want nil", err)
	}
}
