package devlog_test

import (
	"errors"
	"os"
	"testing"

	"github.com/Lastmile04/td-logs/internal"
)

func TestFileCreation(t *testing.T) {

	t.Run("is the New function creating an .md file", func(t *testing.T) {
		dir := t.TempDir() // Automatically cleaned up after test
		fileName := "architecture.md"

		err := devlog.New(dir, fileName)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := os.ReadDir(dir)
		if err != nil {
			t.Error("Error while reading the directory", err)
		}

		if len(got) < 1 {
			t.Fatalf("There should be at least one file inside the directory, but there is none")
		}

		if got[0].Name() != fileName {
			t.Errorf("got %s, want %s", got[0].Name(), fileName)
		}
	})

	t.Run("if a file already exists", func(t *testing.T) {
		dir := t.TempDir() // Automatically cleaned up after test
		fileName := "architecture.md"
		err := devlog.New(dir, fileName)
		if err != nil {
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
		name        string
		filename    string
		expectedErr error
	}{
		{name: "uppercase .md", filename: "architecture.MD", expectedErr: nil},
		{name: "wrong extension", filename: "architecture.txt", expectedErr: devlog.ErrInvalidExtension},
		{name: "no extension", filename: "architecture", expectedErr: nil},
		{name: "correct extension", filename: "architecture.md", expectedErr: nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			got := devlog.New(dir, c.filename)
			if !errors.Is(got, c.expectedErr) {
				t.Errorf("got error: %v, expected error: %v", got, c.expectedErr)
			}
		})
	}
}
