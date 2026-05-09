---
title: 'bldd — backward ldd'
subtitle: 'Source: [GitHub](https://github.com/mashfeii/bldd)'
author: 'Timofei Mashenkov (t.mashenkov@innopolis.university)'
date: 2026-04-30
geometry: margin=2cm
fontsize: 11pt
linkcolor: '#0b5ea8'
---

```{=typst}
#show heading: it => {
  it
  v(0.8em, weak: true)
}
```

# Summary

`bldd` (backward ldd) scans a directory tree for ELF executables and reports which executables depend on each shared library, grouped by CPU architecture and sorted by usage count (highest first)

It is **architecture-aware**: detection comes from the ELF `e_machine` header rather than the host system, so a single scan correctly classifies binaries across `i386`, `x86-64`, `armv7`, and `aarch64`

# Approach

- **ELF parsing** uses Go's standard `debug/elf` package — `f.Machine` for architecture and `f.ImportedLibraries()` for `DT_NEEDED` entries — this avoids executing a scanned binary
- **Directory walk** uses `filepath.WalkDir`, with non-ELF and unreadable files skipped
- **Concurrency** dispatches per-file ELF parsing onto a worker pool via `golang.org/x/sync/errgroup` with `SetLimit(NumCPU)`. `g.Go` blocks when workers are filled, so the memory stays bounded
- **Reporting** groups results by arch in a fixed display order, sorts libraries by exec count desc (ties by name), and writes either plain text or PDF (with `github.com/go-pdf/fpdf`)

```{=typst}
#pagebreak()
```

# Build & Usage

```sh
go mod tidy
go build -o bldd .
```

The CLI accepts directories as positional arguments. Filtering, output path and format are flags:

```sh
bldd [flags] [DIRS...]
```

## Help output

![bldd -h output](images/help.png)

```{=typst}
#pagebreak()
```

# Sample reports

The tool was run on two separate Ubuntu VMs hosted in OrbStack: an aarch64 VM (native on Apple Silicon) and an x86-64 VM (emulated)

Each instance scanned its own `/usr/bin`, producing a per-architecture report. Detection is driven by the ELF `e_machine` header, so the same binary works correctly whether the host CPU runs the target arch natively or through user-mode emulation

## aarch64 (native VM)

![aarch64 report from arm64 Ubuntu VM](images/report-aarch64.png)

```{=typst}
#pagebreak()
```

## x86-64 (emulated VM)

![x86-64 report from emulated x86_64 Ubuntu VM](images/report-x86_64.png)

```{=typst}
#pagebreak()
```

# Filter example

`-libs` restricts the report to specific shared library names. Multiple values can be passed space-separated (in one quoted argument) or by repeating the flag

```sh
bldd -libs "libc.so.6 libm.so.6" /usr/bin /sbin
```

![filtered output](images/filter.png)

# PDF report

The `-format pdf` flag renders the same text into a PDF using the built-in Courier monospace font, so the layout matches the txt output exactly.

```sh
bldd -format pdf -report ./r.pdf /usr/bin
```

![PDF output (first page)](images/pdf-output.png)
