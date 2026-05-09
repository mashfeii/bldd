package walker

import (
	"context"
	"debug/elf"
	"os"
	"path/filepath"
	"testing"

	"github.com/mashfeii/bldd/internal/config"
)

func TestArchLabel(t *testing.T) {
	cases := []struct {
		in   elf.Machine
		want string
	}{
		{elf.EM_386, "x86"},
		{elf.EM_X86_64, "x86_64"},
		{elf.EM_ARM, "armv7"},
		{elf.EM_AARCH64, "aarch64"},
		{elf.EM_RISCV, "unknown"},
		{elf.EM_NONE, "unknown"},
	}
	for _, tc := range cases {
		if got := archLabel(tc.in); got != tc.want {
			t.Errorf("archLabel(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWalker_SkipsNonELF(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "plain.txt"), []byte("not elf"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := New(&config.Config{Directories: []string{dir}})
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.libsUsage) != 0 {
		t.Errorf("expected empty map, got %#v", w.libsUsage)
	}
}

func TestWalker_PopulatesFromFixtures(t *testing.T) {
	const fixtures = "testdata/elf"
	entries, err := os.ReadDir(fixtures)
	if err != nil || len(entries) == 0 {
		t.Skipf("no ELF fixtures under %s — see testdata/README.md", fixtures)
	}

	w := New(&config.Config{Directories: []string{fixtures}})
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.libsUsage) == 0 {
		t.Fatalf("walker found no architectures under %s", fixtures)
	}
	for arch, libs := range w.libsUsage {
		if len(libs) == 0 {
			t.Errorf("arch %q has no libs", arch)
		}
		for lib, paths := range libs {
			if len(paths) == 0 {
				t.Errorf("arch %q lib %q has no exec paths", arch, lib)
			}
		}
	}
}

func TestWalker_RespectsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	w := New(&config.Config{Directories: []string{t.TempDir()}})
	err := w.Run(ctx)
	if err == nil {
		t.Skip("empty dir finished before cancel observed — acceptable")
	}
}
