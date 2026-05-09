package config

import (
	"fmt"
	"path/filepath"
	"time"
)

type Config struct {
	Directories     []string
	LibrariesFilter []string
	Report          string
}

func New(dirs, libs []string, report, format string) *Config {
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	if report == "" {
		report = filepath.Join(".", fmt.Sprintf("report_%s.%s", time.Now().Format("20060102150405"), format))
	}

	return &Config{
		Directories:     dirs,
		LibrariesFilter: libs,
		Report:          report,
	}
}
