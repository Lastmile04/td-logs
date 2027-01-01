// Package devlog contains basic crud functions related to the terminal operations
package devlog

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"
)

const (
	standard = 0644
	//private       = 0600
	correctExtStr = ".md"
)

const perm = standard

var (
	ErrInvalidExtension = errors.New("invalid file extension")
	ErrFileExists       = errors.New("file already exists")
	nonAlphanumeric     = regexp.MustCompile(`[^a-z0-9]+`)

	//go:embed all:template
	defaultTemplate embed.FS
)

type TemplateData struct {
	Date string
	Time string
}

func injectTemplate(w io.Writer, data TemplateData) error {
	templ, err := template.ParseFS(defaultTemplate, "template/base_template.md")
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	if err := templ.Execute(w, data); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	return nil
}

func New(dirName, fileName string) error {
	return NewAt(dirName, fileName, time.Now)
}

func NewAt(dirName, fileName string, nowFn func() time.Time) error {
	if nowFn == nil {
		nowFn = time.Now
	}

	now := nowFn()
	extension := filepath.Ext(fileName)
	fName, err := createFilename(fileName, extension, now)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	data := TemplateData{
		Date: now.Format("2006-01-02"),
		Time: now.Format("15:04"),
	}
	if err := injectTemplate(&buf, data); err != nil {
		return err
	}

	path := filepath.Join(dirName, fName)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrFileExists, fName)
		}
		return err
	}
	defer file.Close()

	_, err = file.Write(buf.Bytes())
	return err
}

func createFilename(fileName, ext string, now time.Time) (string, error) {
	normalizedExt := strings.ToLower(ext)
	switch normalizedExt {
	case correctExtStr, "":
		return formatDatedSlug(fileName, ext, now), nil
	default:
		return "", fmt.Errorf("%w: got %s, want %s", ErrInvalidExtension, ext, correctExtStr)
	}
}

func formatDatedSlug(filename, ext string, now time.Time) string {
	base := filename
	if ext != "" {
		base = base[:len(base)-len(ext)]
	}

	date := now.Format("2006-01-02")
	slug := strings.ToLower(strings.TrimSpace(base))
	slug = nonAlphanumeric.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	if slug == "" {
		return date + correctExtStr
	}
	return date + "-" + slug + correctExtStr
}
