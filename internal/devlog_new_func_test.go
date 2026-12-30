package devlog_test

import (
	"errors"
	"os"
	"testing"
	"time"

	devlog "github.com/Lastmile04/td-logs/internal"
)

func expectedDatedSlugFilename(slug string, now time.Time) string {
	return now.Format("2006-01-02") + "-" + slug + ".md"
}

func TestFileCreation(t *testing.T) {
	t.Run("is the New function creating a date-slugified .md file", func(t *testing.T) {
		dir := t.TempDir()
		fileName := "architecture.md"
		want := expectedDatedSlugFilename("architecture", time.Now())

		err := devlog.New(dir, fileName)
		if err != nil {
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

			want := expectedDatedSlugFilename(c.expectedSlug, time.Now())
			if got := entries[0].Name(); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

// func TestFileTemplate(t *testing.T) {
// 	cases := []struct {
// 		name, filename, template string
// 		expectedErr              error
// 	}{
// 		name:
// 	}
// }
