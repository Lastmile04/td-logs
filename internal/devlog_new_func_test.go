package devlog_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	devlog "github.com/Lastmile04/td-logs/internal"
	approvals "github.com/approvals/go-approval-tests"
)

var dateLineRE = regexp.MustCompile(`(?m)^(\*\*Date:\*\*\s*)\d{4}-\d{2}-\d{2}$`)

func expectedDatedSlugFilename(slug string, now time.Time) string {
	return now.Format("2006-01-02") + "-" + slug + ".md"
}

func TestFileCreation(t *testing.T) {
	t.Run("is the New function creating a date-slugified .md file", func(t *testing.T) {
		dir := t.TempDir()
		fileName := "architecture.md"
		now := time.Now()
		want := expectedDatedSlugFilename("architecture", now)

		if err := devlog.New(dir, fileName); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("error while reading the directory: %v", err)
		}

		if len(entries) != 1 {
			t.Fatalf("expected 1 file inside the directory, got %d", len(entries))
		}

		if got := entries[0].Name(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("if a file already exists", func(t *testing.T) {
		dir := t.TempDir()
		fileName := "architecture.md"
		if err := devlog.New(dir, fileName); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got := devlog.New(dir, fileName)
		want := devlog.ErrFileExists
		if !errors.Is(got, want) {
			t.Errorf("got error: %v, expected error: %v", got, want)
		}
	})
}

func TestFileExtension(t *testing.T) {
	cases := []struct {
		name         string
		inputName    string
		expectedSlug string
		expectedErr  error
	}{
		{name: "uppercase .md", inputName: "architecture.MD", expectedSlug: "architecture", expectedErr: nil},
		{name: "wrong extension", inputName: "architecture.txt", expectedErr: devlog.ErrInvalidExtension},
		{name: "no extension", inputName: "architecture", expectedSlug: "architecture", expectedErr: nil},
		{name: "correct extension", inputName: "architecture.md", expectedSlug: "architecture", expectedErr: nil},
		{name: "spaces and mixed case", inputName: "Auth Refactor.md", expectedSlug: "auth-refactor", expectedErr: nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			now := time.Now()
			err := devlog.New(dir, c.inputName)
			if !errors.Is(err, c.expectedErr) {
				t.Fatalf("got error: %v, expected error: %v", err, c.expectedErr)
			}

			if c.expectedErr != nil {
				return
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("error while reading the directory: %v", err)
			}
			if len(entries) != 1 {
				t.Fatalf("expected 1 file, got %d", len(entries))
			}

			want := expectedDatedSlugFilename(c.expectedSlug, now)
			if got := entries[0].Name(); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestFileTemplate(t *testing.T) {
	fixedNow := time.Date(2027, 1, 1, 19, 48, 0, 0, time.UTC)

	dir := t.TempDir()
	if err := devlog.NewAt(dir, "defaultTemp", func() time.Time { return fixedNow }); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("error while reading the directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}

	content, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("error reading generated file: %v", err)
	}

	approvals.VerifyString(t, string(content))
}
