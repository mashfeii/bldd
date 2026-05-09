package reporter

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/mashfeii/bldd/internal/config"
)

func makeReporter(dirs, filter []string) *Reporter {
	return New(&config.Config{Directories: dirs, LibrariesFilter: filter})
}

func TestHeader(t *testing.T) {
	cases := []struct {
		label string
		total int
		want  string
	}{
		{"x86-64", 32, "------------ x86-64 ------------"},
		{"i386 (x86)", 32, "---------- i386 (x86) ----------"},
		{"aarch64", 32, "----------- aarch64 ------------"},
	}
	for _, tc := range cases {
		got := header(tc.label, tc.total)
		if got != tc.want {
			t.Errorf("header(%q, %d):\n  got  %q\n  want %q", tc.label, tc.total, got, tc.want)
		}
		if len(got) != tc.total {
			t.Errorf("header(%q, %d) length = %d, want %d", tc.label, tc.total, len(got), tc.total)
		}
	}
}

func TestArchesInOrder(t *testing.T) {
	r := makeReporter(nil, nil)
	cases := []struct {
		name string
		in   Result
		want []string
	}{
		{
			name: "all known in canonical order",
			in: Result{
				"aarch64": {},
				"x86_64":  {},
				"x86":     {},
				"armv7":   {},
			},
			want: []string{"x86", "x86_64", "armv7", "aarch64"},
		},
		{
			name: "unknown arches appended alphabetically",
			in: Result{
				"x86_64":  {},
				"riscv64": {},
				"mips":    {},
			},
			want: []string{"x86_64", "mips", "riscv64"},
		},
		{
			name: "missing canonical entries skipped",
			in: Result{
				"aarch64": {},
			},
			want: []string{"aarch64"},
		},
		{
			name: "empty input",
			in:   Result{},
			want: []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := r.archesInOrder(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestApplyFilter_KeepsOnlyMatching(t *testing.T) {
	r := makeReporter(nil, []string{"libc.so.6"})
	in := Result{
		"x86_64": {
			"libc.so.6": {"/bin/a"},
			"libfoo.so": {"/bin/b"},
		},
	}
	got := r.applyFilter(in)
	if _, ok := got["x86_64"]["libc.so.6"]; !ok {
		t.Error("libc.so.6 should be kept (it's in the filter list)")
	}
	if _, ok := got["x86_64"]["libfoo.so"]; ok {
		t.Error("libfoo.so should be removed (it's not in the filter list)")
	}
}

func TestRender_Basic(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"x86_64": {
			"libc.so.6": {"/bin/a", "/bin/b"},
			"libfoo.so": {"/bin/c"},
		},
	}
	var buf bytes.Buffer
	if err := r.Render(res, &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	checks := []string{
		"Report on dynamic used libraries",
		"/test",
		"x86-64",                 // display name, not raw "x86_64"
		"libc.so.6 (2 execs)",    // count rendered
		"libfoo.so (1 execs)",
		"-> /bin/a",
		"-> /bin/c",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, out)
		}
	}
}

func TestRender_LibSortOrder(t *testing.T) {
	// libs sort by exec count desc, ties broken by name asc.
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"x86_64": {
			"less":   {"/x"},                    // 1 exec
			"more":   {"/x", "/y", "/z"},        // 3 execs (most)
			"tie_a":  {"/x", "/y"},              // 2 execs, name "tie_a"
			"tie_b":  {"/x", "/y"},              // 2 execs, name "tie_b"
		},
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	out := buf.String()

	iMore := strings.Index(out, "more (")
	iA := strings.Index(out, "tie_a (")
	iB := strings.Index(out, "tie_b (")
	iLess := strings.Index(out, "less (")

	if !(iMore >= 0 && iA > iMore && iB > iA && iLess > iB) {
		t.Errorf("sort order wrong: more=%d tie_a=%d tie_b=%d less=%d\n%s",
			iMore, iA, iB, iLess, out)
	}
}

func TestRender_ArchOrder(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"aarch64": {"libc.so.6": {"/a"}},
		"x86_64":  {"libc.so.6": {"/b"}},
		"x86":     {"libc.so.6": {"/c"}},
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	out := buf.String()

	iX86 := strings.Index(out, "i386 (x86)")
	iX64 := strings.Index(out, " x86-64 ")
	iA64 := strings.Index(out, " aarch64 ")

	if !(iX86 >= 0 && iX64 > iX86 && iA64 > iX64) {
		t.Errorf("arch order wrong: i386=%d x86-64=%d aarch64=%d\n%s",
			iX86, iX64, iA64, out)
	}
}

func TestRender_PathsSorted(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"x86_64": {"libc.so.6": {"/zzz", "/aaa", "/mmm"}},
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	out := buf.String()

	iA := strings.Index(out, "-> /aaa")
	iM := strings.Index(out, "-> /mmm")
	iZ := strings.Index(out, "-> /zzz")
	if !(iA >= 0 && iM > iA && iZ > iM) {
		t.Errorf("exec paths not sorted alphabetically:\n%s", out)
	}
}

func TestRender_FilterKeepsOnlyMatching(t *testing.T) {
	r := makeReporter([]string{"/test"}, []string{"libc.so.6"})
	res := Result{
		"x86_64": {
			"libc.so.6": {"/bin/a"},
			"libfoo.so": {"/bin/b"},
		},
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	out := buf.String()

	if !strings.Contains(out, "libc.so.6") {
		t.Errorf("libc.so.6 should be kept by filter; output:\n%s", out)
	}
	if strings.Contains(out, "libfoo.so") {
		t.Errorf("libfoo.so should be filtered out; output:\n%s", out)
	}
}

func TestRender_EmptyFilterKeepsAll(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"x86_64": {
			"libc.so.6": {"/bin/a"},
			"libfoo.so": {"/bin/b"},
		},
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	out := buf.String()

	if !strings.Contains(out, "libc.so.6") || !strings.Contains(out, "libfoo.so") {
		t.Errorf("nil filter should keep all libs; output:\n%s", out)
	}
}

func TestRender_EmptyResult(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	var buf bytes.Buffer
	if err := r.Render(Result{}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Report on dynamic used libraries") {
		t.Error("title should still appear for empty result")
	}
}

func TestRender_SkipsArchWithNoLibs(t *testing.T) {
	r := makeReporter([]string{"/test"}, nil)
	res := Result{
		"x86_64":  {"libc.so.6": {"/a"}},
		"aarch64": {}, // empty arch bucket
	}
	var buf bytes.Buffer
	_ = r.Render(res, &buf)
	if strings.Contains(buf.String(), "aarch64") {
		t.Error("arch with no libs should not appear in report")
	}
}
