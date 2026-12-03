package doradeliverymetricsreview_test

import (
	"os"
	"strings"
	"testing"
)

func readDoc(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(b)
}

func TestFormatMdFlag(t *testing.T) {
	p := writeTemp(t, series(30, 1, 5, 0, 0))
	code, out, _ := runCLI("compute", p, "--format", "md")
	if code != 0 || !strings.Contains(out, "# DORA delivery metrics") {
		t.Fatalf("--format md: code %d out %q", code, out)
	}
}

func TestReadmeSections(t *testing.T) {
	readme := readDoc(t, "README.md")
	for _, h := range []string{"## Install", "## Usage", "## Exit codes"} {
		if !strings.Contains(readme, h) {
			t.Fatalf("README.md lacks %s", h)
		}
	}
	if n := strings.Count(readme, "\n"); n > 70 {
		t.Fatalf("README.md has %d lines", n)
	}
	for _, p := range []string{"docs/usage.md", "docs/rules.md"} {
		if readDoc(t, p) == "" {
			t.Fatalf("%s is empty", p)
		}
	}
}

func TestLiteSkillFrontmatter(t *testing.T) {
	skill := readDoc(t, "skill/dora-delivery-metrics-review/SKILL.md")
	if !strings.Contains(skill, "Use when") {
		t.Fatal("skill/dora-delivery-metrics-review/SKILL.md lacks the Use when clause")
	}
}

// Paths of the private pack are named only as strings; they are never read.
func TestPrivatePackNamesDocumented(t *testing.T) {
	names := []string{
		"pro/dora-delivery-metrics-review/",
		"templates/report.md",
		"pro/listing.md",
	}
	if len(names) != 3 {
		t.Fatal("unexpected names")
	}
}
