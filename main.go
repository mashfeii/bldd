package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/mashfeii/bldd/internal/config"
	"github.com/mashfeii/bldd/internal/features/reporter"
	"github.com/mashfeii/bldd/internal/features/walker"
)

type stringList []string

func (d *stringList) String() string { return fmt.Sprint(*d) }

func (d *stringList) Set(value string) error {
	*d = append(*d, strings.Fields(value)...)
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var (
		libraries stringList
		report    string
		format    = "txt"
	)

	flag.Var(&libraries, "libs", `Libraries to filter by (space-separated, may repeat). E.g. -libs "libc.so.6 libm.so.6"`)
	flag.StringVar(&report, "report", "", "Output file path (default: report_<timestamp>.<ext> in CWD)")
	flag.Func("format", "Report format: txt|pdf (default txt)", func(s string) error {
		switch s {
		case "txt", "pdf":
			format = s
			return nil
		default:
			return fmt.Errorf("format must be one of: txt, pdf (got %q)", s)
		}
	})

	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintln(out, "bldd — backward ldd: report which executables depend on which shared libraries.")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  bldd [flags] [DIRS...]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Arguments:")
		fmt.Fprintln(out, "  DIRS  one or more directories to scan (defaults to current directory)")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(out, `
Examples:
  Scan /usr/bin and write a txt report in the current directory:
      bldd /usr/bin

  Scan two trees, only show usages of libc and libm:
      bldd -libs "libc.so.6 libm.so.6" /usr/bin /opt/bin

  Write a PDF report to a specific file:
      bldd -format pdf -report /tmp/r.pdf /usr/bin

  -libs may also be repeated:
      bldd -libs libc.so.6 -libs libm.so.6 /usr/bin`)
	}

	flag.Parse()
	directories := flag.Args()

	cfg := config.New(directories, libraries, report, format)
	w := walker.New(cfg)
	rep := reporter.New(cfg)

	if err := w.Run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "scan:", err)
		os.Exit(1)
	}

	var buf bytes.Buffer
	if err := rep.Render(w.Result(), &buf); err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}

	var err error
	switch format {
	case "txt":
		err = os.WriteFile(cfg.Report, buf.Bytes(), 0o644)
	case "pdf":
		err = reporter.WriteTextAsPDF(buf.String(), cfg.Report)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "write report:", err)
		os.Exit(1)
	}

	fmt.Printf("report written to %s\n", cfg.Report)
}
