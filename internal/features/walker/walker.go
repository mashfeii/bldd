package walker

import (
	"context"
	"debug/elf"
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/mashfeii/bldd/internal/config"
	"golang.org/x/sync/errgroup"
)

func archLabel(m elf.Machine) string {
	switch m {
	case elf.EM_386:
		return "x86"
	case elf.EM_X86_64:
		return "x86_64"
	case elf.EM_ARM:
		return "armv7"
	case elf.EM_AARCH64:
		return "aarch64"
	default:
		return "unknown"
	}
}

type Walker struct {
	mu sync.Mutex

	libsUsage map[string]map[string][]string
	cfg       *config.Config
}

func New(cfg *config.Config) *Walker {
	return &Walker{
		cfg:       cfg,
		libsUsage: make(map[string]map[string][]string),
	}
}

func (w *Walker) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.NumCPU())

	for _, root := range w.cfg.Directories {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			if err != nil {
				return nil
			}

			if !d.Type().IsRegular() {
				return nil
			}

			g.Go(func() error { w.processFile(path); return nil })
			return nil
		})

		if err != nil && !errors.Is(err, ctx.Err()) {
			return err
		}
	}

	return g.Wait()
}

func (w *Walker) processFile(path string) {
	currentFile, err := elf.Open(path)
	if err != nil {
		return
	}
	defer currentFile.Close()

	libs, err := currentFile.ImportedLibraries()
	if err != nil || len(libs) == 0 {
		return
	}

	architecture := archLabel(currentFile.Machine)

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.libsUsage[architecture] == nil {
		w.libsUsage[architecture] = make(map[string][]string)
	}

	for _, lib := range libs {
		w.libsUsage[architecture][lib] = append(w.libsUsage[architecture][lib], path)
	}
}

func (w *Walker) Result() map[string]map[string][]string {
	return w.libsUsage
}
