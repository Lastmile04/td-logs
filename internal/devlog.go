// Package devlog contains basic crud functions related to the terminal operations
package devlog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

const (
	standard   = 0644
	private    = 0600
	fileSuffix = ".md"
)

const perm = standard

func New(dirName, fileName string) error {
	if !strings.HasSuffix(fileName, fileSuffix) {
		fileName = fileName + fileSuffix
	}

	path := filepath.Join(dirName, fileName)
	template := bytes.Buffer{}
	err := os.WriteFile(path, template.Bytes(), perm)
	return err
}
