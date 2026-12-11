package journal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalJournalPathRejectsHardLinkedJournal(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "rehearse.db")
	if err := os.WriteFile(original, []byte("journal"), 0o600); err != nil {
		t.Fatalf("seed journal file: %v", err)
	}
	linked := filepath.Join(dir, "rehearse-alias.db")
	if err := os.Link(original, linked); err != nil {
		t.Fatalf("create hard link: %v", err)
	}

	if _, err := canonicalJournalPath(linked); err == nil || err.Error() != "journal hard links are not supported" {
		t.Fatalf("canonicalJournalPath(%q) error = %v, want hard link rejection", linked, err)
	}
}

func TestCanonicalJournalPathAcceptsSingleLinkedJournal(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "rehearse.db")
	if err := os.WriteFile(existing, []byte("journal"), 0o600); err != nil {
		t.Fatalf("seed journal file: %v", err)
	}

	testCases := []struct {
		name string
		path string
	}{
		{name: "existing file", path: existing},
		{name: "not yet created", path: filepath.Join(dir, "new.db")},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			resolved, err := canonicalJournalPath(testCase.path)
			if err != nil {
				t.Fatalf("canonicalJournalPath(%q) error = %v, want nil", testCase.path, err)
			}
			if filepath.Base(resolved) != filepath.Base(testCase.path) {
				t.Fatalf("canonicalJournalPath(%q) = %q, want same base name", testCase.path, resolved)
			}
		})
	}
}

func TestCanonicalJournalPathRejectsMissingParentDirectory(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "no-such-dir", "rehearse.db")

	if _, err := canonicalJournalPath(missing); err == nil {
		t.Fatalf("canonicalJournalPath(%q) error = nil, want parent resolution failure", missing)
	}
}

func TestCanonicalJournalPathRejectsSymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	looped := filepath.Join(dir, "rehearse.db")
	if err := os.Symlink("rehearse.db", looped); err != nil {
		t.Fatalf("create self-referential symlink: %v", err)
	}

	if _, err := canonicalJournalPath(looped); err == nil {
		t.Fatalf("canonicalJournalPath(%q) error = nil, want symlink resolution failure", looped)
	}
}

func TestRejectHardLinkedJournalRequiresExistingPath(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.db")

	if err := rejectHardLinkedJournal(missing); err == nil {
		t.Fatalf("rejectHardLinkedJournal(%q) error = nil, want stat failure", missing)
	}
}

func TestAcquireJournalOwnershipFailsWhenLockFileCannotBeOpened(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "no-such-dir", "rehearse.db")

	ownership, err := acquireJournalOwnership(missing)
	if err == nil {
		t.Fatalf("acquireJournalOwnership(%q) error = nil, want lock-file open failure", missing)
	}
	if ownership != nil {
		t.Fatalf("acquireJournalOwnership(%q) ownership = %+v, want nil", missing, ownership)
	}
}

func TestJournalOwnershipReleaseIsNilSafe(t *testing.T) {
	tests := []struct {
		name      string
		ownership *journalOwnership
	}{
		{name: "nil ownership", ownership: nil},
		{name: "nil file", ownership: &journalOwnership{file: nil}},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.ownership.release(); err != nil {
				t.Fatalf("release() error = %v, want nil", err)
			}
		})
	}
}
