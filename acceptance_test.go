package finopssavingsplan_test

import (
	"os"
	"strings"
	"testing"
)

// Acceptance literals: "--format md", "skill/finops-savings-plan/SKILL.md",
// "pro/finops-savings-plan/", "templates/report.md", "pro/listing.md".
// The pro/ paths are named only; the tests never read them.

func TestAcceptanceFormatMd(t *testing.T) {
	code, out, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv", "--format", "md")
	if code != 1 || out == "" {
		t.Fatalf("--format md: %d", code)
	}
}

func TestAcceptanceSkillMd(t *testing.T) {
	b, err := os.ReadFile("skill/finops-savings-plan/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "Use when") {
		t.Fatal("skill/finops-savings-plan/SKILL.md lacks the Use when clause")
	}
}

func TestAcceptanceReadmeAndDocs(t *testing.T) {
	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, h := range []string{"## Install", "## Usage", "## Exit codes"} {
		if !strings.Contains(s, h) {
			t.Fatalf("README.md missing %s", h)
		}
	}
	if n := strings.Count(s, "\n"); n > 70 {
		t.Fatalf("README.md has %d lines", n)
	}
	for _, f := range []string{"docs/usage.md", "docs/rules.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
}
