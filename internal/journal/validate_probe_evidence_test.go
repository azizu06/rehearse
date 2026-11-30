package journal

import (
	"errors"
	"testing"

	"github.com/azizu06/rehearse/internal/evidence"
	"github.com/azizu06/rehearse/internal/probe"
)

func TestValidateProbeEvidenceAgainstPlan(t *testing.T) {
	t.Parallel()

	config := probe.Config{
		SchemaVersion: probe.SchemaVersion,
		Probes: []probe.Spec{
			{Ordinal: 1, ID: "alpha", Kind: probe.KindHTTP, Required: true, Retry: probe.RetryPolicy{MaxAttempts: 3}},
			{Ordinal: 2, ID: "beta", Kind: probe.KindHTTP, Required: false, Retry: probe.RetryPolicy{MaxAttempts: 1}},
		},
	}
	fixture := func() []probe.Evidence {
		return []probe.Evidence{
			{Ordinal: 1, ID: "alpha", Kind: probe.KindHTTP, Required: true, Status: probe.StatusPassed, Attempts: 1},
			{Ordinal: 2, ID: "beta", Kind: probe.KindHTTP, Required: false, Status: probe.StatusNotAttempted},
		}
	}

	tests := []struct {
		name   string
		mutate func(items []probe.Evidence) []probe.Evidence
		wantOK bool
	}{
		{name: "matches plan", mutate: func(items []probe.Evidence) []probe.Evidence { return items }, wantOK: true},
		{name: "cancelled without exhaustion", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Status = probe.StatusCancelled
			return items
		}, wantOK: true},
		{name: "failed after exhausting attempts", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Status, items[0].Attempts, items[0].ExhaustedBy = probe.StatusFailed, 3, probe.ExhaustedAttempts
			return items
		}, wantOK: true},
		{name: "timed out at the deadline", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Status, items[0].ExhaustedBy = probe.StatusTimedOut, probe.ExhaustedDeadline
			return items
		}, wantOK: true},
		{name: "fewer items than declared probes", mutate: func(items []probe.Evidence) []probe.Evidence { return items[:1] }},
		{name: "ordinal disagrees with plan", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Ordinal = 2
			return items
		}},
		{name: "attempts exceed retry policy", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Attempts = 4
			return items
		}},
		{name: "passed status carries exhaustion", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].ExhaustedBy = probe.ExhaustedAttempts
			return items
		}},
		{name: "not attempted status carries attempts", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[1].Attempts = 1
			return items
		}},
		{name: "not attempted status carries exhaustion", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[1].ExhaustedBy = probe.ExhaustedAttempts
			return items
		}},
		{name: "failed status omits max-attempts exhaustion", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Status, items[0].Attempts, items[0].ExhaustedBy = probe.StatusFailed, 3, probe.ExhaustedDeadline
			return items
		}},
		{name: "timed out status omits deadline exhaustion", mutate: func(items []probe.Evidence) []probe.Evidence {
			items[0].Status, items[0].ExhaustedBy = probe.StatusTimedOut, probe.ExhaustedAttempts
			return items
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := validateProbeEvidence(config, test.mutate(fixture()))
			if test.wantOK {
				if err != nil {
					t.Fatalf("validateProbeEvidence() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, evidence.ErrInvalidReport) {
				t.Fatalf("validateProbeEvidence() error = %v, want ErrInvalidReport", err)
			}
		})
	}

	if err := validateProbeEvidence(probe.Config{}, nil); !errors.Is(err, evidence.ErrInvalidReport) {
		t.Fatalf("validateProbeEvidence(zero config) error = %v, want ErrInvalidReport", err)
	}
}
