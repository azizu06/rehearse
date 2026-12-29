package restic_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azizu06/rehearse/internal/drill"
	"github.com/azizu06/rehearse/internal/source"
	resticadapter "github.com/azizu06/rehearse/internal/source/restic"
)

func TestListRecoveryPointsRejectsInvalidS3CredentialValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field string
		value string
	}{
		{name: "empty access key", field: "ACCESS_KEY", value: ""},
		{name: "newline in secret key", field: "SECRET_KEY", value: "secret-marker\naws_access_key_id = injected"},
		{name: "carriage return in session token", field: "SESSION_TOKEN", value: "token-marker\rinjected"},
		{name: "nul byte in access key", field: "ACCESS_KEY", value: "access-marker\x00injected"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			credentialTempDir := t.TempDir()
			invokedMarker := filepath.Join(t.TempDir(), "invoked")
			binary := writeFakeResticScript(t, `
if test "${1:-}" = "version"; then
  printf '%s\n' '{"message_type":"version","version":"0.19.1"}'
  exit 0
fi
: > `+shellQuote(invokedMarker)+`
printf '%s\n' '[]'
`)
			references := map[string][]byte{
				"PASSWORD":      []byte("fixture-password"),
				"ACCESS_KEY":    []byte("fixture-access-key"),
				"SECRET_KEY":    []byte("fixture-secret-key"),
				"SESSION_TOKEN": []byte("fixture-session-token"),
			}
			references[test.field] = []byte(test.value)

			var invalidBuf []byte
			sessionToken := drill.CredentialReference{Provider: drill.CredentialEnvironment, Locator: "SESSION_TOKEN"}
			adapter, err := resticadapter.New(resticadapter.Config{
				Binary: binary,
				Repository: resticadapter.Repository{
					Kind:     resticadapter.RepositoryS3,
					Location: "s3:http://minio.test/rehearse/repository",
				},
				Password: drill.CredentialReference{Provider: drill.CredentialEnvironment, Locator: "PASSWORD"},
				S3Credentials: &resticadapter.S3Credentials{
					AccessKeyID:     drill.CredentialReference{Provider: drill.CredentialEnvironment, Locator: "ACCESS_KEY"},
					SecretAccessKey: drill.CredentialReference{Provider: drill.CredentialEnvironment, Locator: "SECRET_KEY"},
					SessionToken:    &sessionToken,
				},
				CredentialTempDir: credentialTempDir,
			}, credentialResolver(func(_ context.Context, reference drill.CredentialReference) ([]byte, error) {
				value, ok := references[reference.Locator]
				if !ok {
					return nil, errors.New("unknown reference")
				}
				copied := append([]byte(nil), value...)
				if reference.Locator == test.field {
					invalidBuf = copied
				}
				return copied, nil
			}))
			if err != nil {
				t.Fatalf("new adapter: %v", err)
			}
			if _, err := adapter.Capabilities(context.Background()); err != nil {
				t.Fatalf("preflight adapter: %v", err)
			}

			_, err = adapter.ListRecoveryPoints(context.Background())
			var failure *source.Failure
			if !errors.As(err, &failure) ||
				failure.Kind != source.FailureAuthentication ||
				failure.Operation != "list" ||
				failure.SafeHint != "S3 credential reference resolved to an invalid value" {
				t.Fatalf("error = %v, want FailureAuthentication/list invalid S3 credential hint", err)
			}
			for _, marker := range []string{"secret-marker", "token-marker", "access-marker", "injected"} {
				if strings.Contains(err.Error(), marker) {
					t.Fatalf("credential marker %q leaked in error: %v", marker, err)
				}
			}
			for index, b := range invalidBuf {
				if b != 0 {
					t.Fatalf("invalid credential buffer byte %d was not zeroed", index)
				}
			}
			if _, statErr := os.Stat(invokedMarker); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("expected restic not to run for invalid S3 credential, stat err = %v", statErr)
			}
			assertDirectoryEmpty(t, credentialTempDir)
		})
	}
}
