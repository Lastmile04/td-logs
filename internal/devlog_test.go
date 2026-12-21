package devlog_test

import (
	"os"
	"testing"
)

func TestFileCreation(t *testing.T) {
	dir := t.TempDir() // Automatically cleaned up after test

	dirName := "architecture"

	devlog.New(dir, dirName)

	got, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal("This was not supposed to happen", err)
	}

	if got[0].Name() != dirName {
		t.Errorf("got %s want %s", got[0], dirName)
	}
}
