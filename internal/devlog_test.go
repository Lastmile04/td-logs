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

	t.Run("is the New function checking extention before creating a new file", func(t *testing.T) {
		dir := t.TempDir() // Automatically cleaned up after test
		cases := []struct {
			Filename string
			expected error
		}{
			{Filename: "architecture.MD", expected: nil},
			{Filename: "architecture.txt", expected: errors.New("used .txt extention instead of .md")},
		}
		for _, c := range cases {
			err := devlog.New(dir, c.Filename)
			if errors.Is(err, c.expected) {
				t.Fatalf("was expecting %v, got %v", c.expected, err)
			}
		}
	})

	// todo make a test that checks if the files have the defualt template or not
}
