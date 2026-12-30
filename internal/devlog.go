// Package devlog contains basic crud functions related to the terminal operations
package devlog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	standard = 0644
	//private       = 0600
	correctExtStr = ".md"
)

const perm = standard

var ErrInvalidExtension = errors.New("invalid file extension")
var ErrFileExists = errors.New("file already exists")
var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func New(dirName, fileName string) error {
	extension := filepath.Ext(fileName)
	fName, err := createFilename(fileName, extension)
	if err != nil {
		return err
	}

	path := filepath.Join(dirName, fName)
	var template bytes.Buffer

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm) // for race condition
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrFileExists, fName)
		}
		return err
	}
	defer file.Close()

	_, err = file.Write(template.Bytes())
	return err
}

func createFilename(fileName, ext string) (string, error) {
	normalizedExt := strings.ToLower(ext)
	switch normalizedExt {
	case correctExtStr, "":
		return formatDatedSlug(fileName, ext), nil
	default:
		return "", fmt.Errorf("%w: got %s, want %s", ErrInvalidExtension, ext, correctExtStr)
	}
}

func formatDatedSlug(filename, ext string) string {
	base := filename
	if ext != "" {
		base = base[:len(base)-len(ext)]
	}

	date := time.Now().Format("2006-01-02")
	slug := strings.ToLower(strings.TrimSpace(base))
	slug = nonAlphanumeric.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	if slug == "" {
		return date + correctExtStr
	}
	return date + "-" + slug + correctExtStr
}
