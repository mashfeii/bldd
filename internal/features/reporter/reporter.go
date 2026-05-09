package reporter

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/mashfeii/bldd/internal/config"
)

type Result map[string]map[string][]string

var archOrder = []string{"x86", "x86_64", "armv7", "aarch64"}

 var archDisplay = map[string]string{
	"x86":     "i386 (x86)",
	"x86_64":  "x86-64",
	"armv7":   "armv7",
	"aarch64": "aarch64",
}

type Reporter struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Reporter { return &Reporter{cfg: cfg} }

func (r *Reporter) Render(res Result, w io.Writer) error {
	if len(r.cfg.LibrariesFilter) != 0 {
		res = r.applyFilter(res)
	} 

	fmt.Fprintf(w, "Report on dynamic used libraries by ELF executables on %s\n", strings.Join(r.cfg.Directories, ", "))

	for _, arch := range r.archesInOrder(res) {
		libs := res[arch]
		if len(libs) == 0 {
			continue
		}

		fmt.Fprintln(w, header(archDisplay[arch], 32))

		names := make([]string, 0, len(libs))
		for n := range libs {
			names = append(names, n)
		}

		sort.Slice(names, func(i, j int) bool {
			if a, b := len(libs[names[i]]), len(libs[names[j]]); a != b {
				return a > b
			}

			return names[i] < names[j]
		})

		for _, n := range names {
			paths := libs[n]
			sort.Strings(paths)
			fmt.Fprintf(w, "%s (%d execs)\n", n, len(paths))

			for _, p := range paths {
				fmt.Fprintf(w, "-> %s\n", p)
			}
		}
	}

	return nil
}

func (r *Reporter) applyFilter(res Result) Result {
	for archName, archValue := range res {
		for libName := range archValue {
			if !slices.Contains(r.cfg.LibrariesFilter, libName) {
				delete(res[archName], libName)
			}
		}
	}

	return res
}

func (r *Reporter) archesInOrder(res Result) []string {
	seen := make(map[string]bool, len(res))
	out := make([]string, 0, len(res))

	for _, archName := range archOrder {
		if _, ok := res[archName]; ok {
			out = append(out, archName)
			seen[archName] = true
		}
	}

	extras := make([]string, 0)
	for archName := range res {
		if !seen[archName] {
			extras = append(extras, archName)
			seen[archName] = true
		}
	}

	sort.Strings(extras)

	return append(out, extras...)
}

func header(label string, total int) string {
	pad := total - len(label) - 2
	if pad < 2 {
		return label
	}

	left := pad / 2
	right := pad - left

	return strings.Repeat("-", left) + " " + label + " " + strings.Repeat("-", right)
}


func WriteTextAsPDF(text, path string) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Courier", "", 9)

	for line := range strings.SplitSeq(text, "\n") {
		pdf.CellFormat(0, 4, line, "", 1, "", false, 0, "")
	}

	return pdf.OutputFileAndClose(path)
}
