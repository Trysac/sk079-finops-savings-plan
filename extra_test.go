package finopssavingsplan_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCostsSameDayLineItems(t *testing.T) {
	costs := "service,resource_id,daily_cost,date\nec2,r-1,6,2024-01-01\nec2,r-1,4,2024-01-01\nec2,r-1,6,2024-01-02\nec2,r-1,4,2024-01-02\n"
	inv := invHeader + "r-1,vm,m5,prod,1,0,,none,team,,,\n"
	p := build(t, costs, inv)
	if len(p.Actions) == 0 || p.Actions[0].MonthlyCost != 300 {
		t.Fatalf("monthly cost = %+v", p.Actions)
	}
}

func TestStorageTypeAlias(t *testing.T) {
	inv := invHeader + "d-1,disk,100gb,prod,5,0,,none,team,100,10,9999\n"
	p := build(t, costsHeader+"ebs,d-1,3\n", inv)
	if ids(p) != "SK079-R05" {
		t.Fatalf("rules = %s", ids(p))
	}
}

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func runScript(t *testing.T, args ...string) (int, string) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("awk not available")
	}
	script, _ := filepath.Abs("skill/finops-savings-plan/scripts/check.sh")
	out, err := exec.Command("sh", append([]string{script}, args...)...).CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, string(out)
}

func TestLiteScripts(t *testing.T) {
	dir := t.TempDir()
	hdr := "resource_id,type,size,environment,cpu_avg_pct,network_mbps,owner\n"
	bad := writeFile(t, dir, "bad.csv", hdr+"i-1,vm,m5,prod,1,0,\n")
	code, out := runScript(t, bad)
	if code != 1 || !strings.Contains(out, "bad.csv:2: SK079-R04") || !strings.Contains(out, "bad.csv:2: SK079-R06") {
		t.Fatalf("positive: %d %q", code, out)
	}
	good := writeFile(t, dir, "good.csv", hdr+"i-2,vm,m5,prod,50,5,team\n")
	if code, out := runScript(t, good); code != 0 || out != "" {
		t.Fatalf("negative: %d %q", code, out)
	}
	if code, _ := runScript(t); code != 2 {
		t.Fatalf("usage exit = %d", code)
	}
}

func TestLiteScriptsNoUppercaseVars(t *testing.T) {
	files, _ := filepath.Glob("skill/finops-savings-plan/scripts/*")
	if len(files) == 0 {
		t.Fatal("no scripts found")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(b), "\n") {
			for _, bad := range []string{"${", "printenv", "ENVIRON"} {
				if strings.Contains(l, bad) {
					t.Fatalf("%s:%d contains %s", f, i+1, bad)
				}
			}
			for j := 0; j+1 < len(l); j++ {
				if l[j] == '$' && l[j+1] >= 'A' && l[j+1] <= 'Z' {
					t.Fatalf("%s:%d uppercase variable", f, i+1)
				}
			}
		}
	}
}
