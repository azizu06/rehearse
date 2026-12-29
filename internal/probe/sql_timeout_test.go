package probe

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSQLAttemptClassifiesPostgreSQLCancellation(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		status    Status
		exhausted ExhaustedBy
	}{
		{"statement timeout", "canceling statement due to statement timeout", StatusTimedOut, ExhaustedDeadline},
		{"user request", "canceling statement due to user request", StatusFailed, ExhaustedAttempts},
	}
	runner := NewRunner(Options{})
	spec := Spec{Kind: KindSQL, Retry: RetryPolicy{Deadline: time.Second, MaxAttempts: 1}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			evidence := runner.runAttempts(context.Background(), spec, func(context.Context) (string, error) {
				return "", &pgconn.PgError{Code: "57014", Message: test.message}
			})
			if evidence.Status != test.status || evidence.ExhaustedBy != test.exhausted {
				t.Fatalf("status = %q, exhausted by = %q; want %q, %q", evidence.Status, evidence.ExhaustedBy, test.status, test.exhausted)
			}
		})
	}
}
