// Package devlog contains basic crud functions related to the terminal operations
package devlog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	standard = 0644
	//private       = 0600
	correctExtStr = ".md"
)

const perm = standard

var ErrInvalidExtension = errors.New("invalid file extension")
var ErrFileExists = errors.New("file already exists")

func New(dirName, fileName string) error {
	dirEntry, err := os.ReadDir(dirName)
	if err != nil {
		return err
	}
	for _, entry := range dirEntry {
		if entry.Name() == fileName {
			return fmt.Errorf("%w: %s", ErrFileExists, fileName)
		}
	}

	extension := filepath.Ext(fileName)
	fName, err := checkExt(fileName, extension)
	if err != nil {
		return err
	}
	path := filepath.Join(dirName, fName)
	template := bytes.Buffer{}
	err = os.WriteFile(path, template.Bytes(), perm)
	return err
}

func checkExt(fileName, ext string) (string, error) {
	normalizedExt := strings.ToLower(ext)
	switch normalizedExt {
	case correctExtStr, "":
		fileName = correctExt(fileName, ext)
	default:
		return "", fmt.Errorf("%w: got %s, want %s", ErrInvalidExtension, ext, correctExtStr)
	}
	return fileName, nil
}

func correctExt(fileName, ext string) string {
	return strings.TrimSuffix(fileName, ext) + correctExtStr
}
