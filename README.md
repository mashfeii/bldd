# bldd — backward ldd

Scans one or more directories for ELF executables and reports which executables depend on each shared library, grouped by CPU architecture and sorted by usage count (highest first)

## Build

Requires Go 1.25+.

```sh
go mod tidy
go build -o bldd .
```

## Usage

```
bldd [flags] [DIRS...]
```

`DIRS` are positional — one or more directories to scan, defaults to the current directory if omitted

### Flags

| Flag      | Description                                          | Default                           |
| --------- | ---------------------------------------------------- | --------------------------------- |
| `-libs`   | Libraries to filter by (space-separated, may repeat) | _(no filter)_                     |
| `-report` | Output file path                                     | `report_<timestamp>.<ext>` in CWD |
| `-format` | Report format: `txt` or `pdf`                        | `txt`                             |
| `-h`      | Show help with examples                              |                                   |

### Examples

Scan `/usr/bin` and write a txt report in the current directory:

```sh
bldd /usr/bin
```

Scan two trees, only show usages of libc and libm:

```sh
bldd -libs "libc.so.6 libm.so.6" /usr/bin /opt/bin
```

Write a PDF report to a specific file:

```sh
bldd -format pdf -report /tmp/r.pdf /usr/bin
```

`-libs` can also be repeated:

```sh
bldd -libs libc.so.6 -libs libm.so.6 /usr/bin
```

## Supported architectures

Architecture is read from the ELF `e_machine` header, so detection is independent of the host

Display labels match the homework reference output:

| ELF machine   | Label in report |
| ------------- | --------------- |
| `EM_386`      | `i386 (x86)`    |
| `EM_X86_64`   | `x86-64`        |
| `EM_ARM`      | `armv7`         |
| `EM_AARCH64`  | `aarch64`       |
| anything else | `unknown`       |

## How it works

- `filepath.WalkDir` traverses each input directory
- For every regular file, `debug/elf` opens it; non-ELF files fail to parse and are silently skipped
- For each ELF, the architecture is read from `f.Machine` and its `DT_NEEDED` entries from `f.ImportedLibraries()`
- Per-file work is dispatched to a worker pool (`golang.org/x/sync/errgroup` with `SetLimit(NumCPU)`); the walk back-pressures naturally when workers are saturated
- The reporter applies the `-libs` filter, sorts libraries by exec count desc (ties broken by name), and renders text matching the reference layout

  PDF output is the same text typeset with `github.com/go-pdf/fpdf` in monospace

## Tests

```sh
go test ./...
```

Reporter tests are pure-data and run anywhere. Walker integration tests look for ELF binaries under `internal/features/walker/testdata/elf/` and skip if the directory is empty
