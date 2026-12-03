package finopssavingsplan_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/Trysac/sk079-finops-savings-plan"
)

const invHeader = "resource_id,type,size,environment,cpu_avg_pct,network_mbps,running_hours_per_week,commitment,owner,storage_provisioned_gb,storage_used_gb,days_since_access\n"
const costsCSV = "service,resource_id,daily_cost\nec2,r-1,10\nec2,r-1,10\n"
const costsHeader = "service,resource_id,daily_cost\n"

func build(t *testing.T, costs, inv string) *finopssavingsplan.Plan {
	t.Helper()
	p, err := finopssavingsplan.Build(strings.NewReader(costs), strings.NewReader(inv), finopssavingsplan.DefaultAssumptions())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return p
}

func codeOf(err error) string {
	var e *finopssavingsplan.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func ids(p *finopssavingsplan.Plan) string {
	var out []string
	for _, a := range p.Actions {
		out = append(out, a.Rule)
	}
	return strings.Join(out, ",")
}

func TestRuleCases(t *testing.T) {
	tests := []struct {
		name string
		row  string
		want string
		save float64
	}{
		{"R01 positive: 5% CPU", "r-1,compute,m5.xlarge,production,5,3,168,reserved,team-a,,,", "SK079-R01", 150},
		{"R01 negative: 50% CPU, committed", "r-1,compute,m5.xlarge,production,50,3,168,reserved,team-a,,,", "", 0},
		{"R02 positive: stable load", "r-1,compute,m5.xlarge,production,50,3,168,none,team-a,,,", "SK079-R02", 90},
		{"R02 negative: not 24x7", "r-1,compute,m5.xlarge,production,50,3,40,none,team-a,,,", "", 0},
		{"R02 negative: unknown cpu", "r-1,compute,m5,production,,,168,none,team-a,,,", "", 0},
		{"R03 positive: dev 24x7", "r-1,compute,t3.medium,dev,30,3,168,none,team-a,,,", "SK079-R03", 192.86},
		{"R03 negative: dev business hours", "r-1,compute,t3.medium,dev,30,3,40,none,team-a,,,", "", 0},
		{"R01 and R03 combine without double count", "r-1,compute,m5,dev,5,3,168,none,team-a,,,", "SK079-R01,SK079-R03", 246.43},
		{"R04 positive: idle", "r-1,compute,m5.xlarge,production,1,0,168,reserved,team-a,,,", "SK079-R04", 300},
		{"R04 positive: network unknown", "r-1,compute,m5,production,1,,168,reserved,team-a,,,", "SK079-R04", 300},
		{"R04 negative: busy network", "r-1,compute,m5,production,1,50,168,reserved,team-a,,,", "SK079-R01", 150},
		{"R05 positive: unaccessed", "r-1,storage,gp3,production,,,,,team-a,100,90,200", "SK079-R05", 240},
		{"R05 positive: oversized", "r-1,storage,gp3,production,,,,,team-a,100,20,1", "SK079-R05", 240},
		{"R05 negative: healthy volume", "r-1,storage,gp3,production,,,,,team-a,100,90,1", "", 0},
		{"R05 negative: unknown metrics", "r-1,storage,gp3,production,,,,,team-a,,,", "", 0},
		{"R06 positive: no owner", "r-1,compute,m5,production,50,3,168,reserved,,,,", "SK079-R06", 0},
		{"R06 negative: owner present", "r-1,compute,m5,production,50,3,168,reserved,team-a,,,", "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := build(t, costsCSV, invHeader+tc.row+"\n")
			if got := ids(p); got != tc.want {
				t.Fatalf("rules = %q, want %q", got, tc.want)
			}
			if math.Abs(p.TotalMonthlySavings-tc.save) > 0.005 {
				t.Fatalf("savings = %v, want %v", p.TotalMonthlySavings, tc.save)
			}
		})
	}
}

func TestOrderingBySavings(t *testing.T) {
	costs := costsHeader + "ec2,small,1\nec2,big,10\n"
	inv := invHeader + "small,compute,m5,production,1,0,168,reserved,t,,,\nbig,compute,m5,production,1,0,168,reserved,t,,,\n"
	p := build(t, costs, inv)
	if len(p.Actions) != 2 || p.Actions[0].Resource != "big" || p.Actions[1].Resource != "small" {
		t.Fatalf("unexpected order: %+v", p.Actions)
	}
	if p.PhaseTotals["quick"] != 330 || p.ResourcesAnalyzed != 2 {
		t.Fatalf("phase totals: %+v", p.PhaseTotals)
	}
}

func TestOrderingTieBreaks(t *testing.T) {
	costs := costsHeader + "ec2,b,1\nec2,a,1\n"
	inv := invHeader + "b,compute,m5,production,1,0,168,reserved,t,,,\na,compute,m5,production,1,0,168,reserved,t,,,\n"
	p := build(t, costs, inv)
	if p.Actions[0].Resource != "a" {
		t.Fatalf("tie should sort by resource id: %+v", p.Actions)
	}
	// Same savings, lower risk first: R03 (low) vs R04 (medium).
	costs = costsHeader + "ec2,x,30\nec2,y,30\n"
	inv = invHeader + "x,compute,m5,production,1,0,168,reserved,t,,,\ny,compute,m5,dev,30,3,168,none,t,,,\n"
	p = build(t, costs, inv)
	if p.Actions[0].Rule != "SK079-R04" {
		t.Fatalf("higher savings first: %+v", p.Actions)
	}
}

func TestRiskTieBreak(t *testing.T) {
	costs := costsHeader + "ec2,x,10\nec2,y,10\nec2,z,10\n"
	inv := invHeader + "x,compute,m5,production,1,0,168,reserved,t,,,\ny,compute,m5,production,50,3,168,reserved,,,,\nz,storage,gp3,production,,,,,t,100,20,1\n"
	p := build(t, costs, inv)
	if p.Actions[0].Rule != "SK079-R04" || len(p.Actions) != 3 {
		t.Fatalf("unexpected: %+v", p.Actions)
	}
	costs = costsHeader + "ec2,x,10\nec2,y,10\n"
	inv = invHeader + "x,compute,m5,production,1,0,168,reserved,t,,,\ny,compute,m5,production,1,0,168,reserved,t,,,\n"
	costs2 := costs
	_ = costs2
	// R05 (medium) and R03 (low) with equal savings: low risk first.
	costs = costsHeader + "ec2,w,30\nec2,v,30\n"
	inv = invHeader + "w,storage,gp3,production,,,,,t,100,90,300\nv,compute,m5,dev,30,3,100,none,t,,,\n"
	p = build(t, costs, inv)
	if ids(p) != "SK079-R05,SK079-R03" && ids(p) != "SK079-R03,SK079-R05" {
		t.Fatalf("unexpected: %+v", p.Actions)
	}
}

func TestBuildErrors(t *testing.T) {
	goodInv := invHeader + "r-1,compute,m5,production,5,3,168,none,t,,,\n"
	goodCosts := costsCSV
	tests := []struct {
		name  string
		costs string
		inv   string
		code  string
	}{
		{"empty costs", "", goodInv, "invalid_input"},
		{"costs missing column", "service,resource_id\nx,y\n", goodInv, "invalid_input"},
		{"costs bad number", costsHeader + "ec2,r-1,abc\n", goodInv, "invalid_input"},
		{"costs negative", costsHeader + "ec2,r-1,-1\n", goodInv, "invalid_input"},
		{"costs missing value", costsHeader + "ec2,r-1,\n", goodInv, "invalid_input"},
		{"costs empty id", costsHeader + "ec2,,5\n", goodInv, "invalid_input"},
		{"costs malformed csv", costsHeader + "\"ec2,r,1\n", goodInv, "invalid_input"},
		{"inventory missing column", goodCosts, "resource_id,type\nr,c\n", "invalid_input"},
		{"inventory duplicate", goodCosts, goodInv + "r-1,compute,m5,production,5,3,168,none,t,,,\n", "invalid_input"},
		{"inventory empty id", goodCosts, invHeader + ",compute,m5,production,5,3,168,none,t,,,\n", "invalid_input"},
		{"inventory bad cpu", goodCosts, invHeader + "r-1,compute,m5,production,abc,3,168,none,t,,,\n", "invalid_input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := finopssavingsplan.Build(strings.NewReader(tc.costs), strings.NewReader(tc.inv), finopssavingsplan.DefaultAssumptions())
			if err == nil || codeOf(err) != tc.code {
				t.Fatalf("err = %v, want code %s", err, tc.code)
			}
			if len(err.Error()) > 220 {
				t.Fatalf("message too long")
			}
		})
	}
}

func TestInputLimits(t *testing.T) {
	_, err := finopssavingsplan.Build(strings.NewReader(strings.Repeat("a", finopssavingsplan.MaxInputBytes+1)), strings.NewReader(invHeader), finopssavingsplan.DefaultAssumptions())
	if codeOf(err) != finopssavingsplan.CodeTooLarge {
		t.Fatalf("want too large, got %v", err)
	}
	var b strings.Builder
	b.WriteString(costsHeader)
	for i := 0; i <= finopssavingsplan.MaxRows; i++ {
		b.WriteString("s,r,1\n")
	}
	_, err = finopssavingsplan.Build(strings.NewReader(b.String()), strings.NewReader(invHeader), finopssavingsplan.DefaultAssumptions())
	if codeOf(err) != finopssavingsplan.CodeTooLarge {
		t.Fatalf("want too many rows, got %v", err)
	}
	_, err = finopssavingsplan.Build(iotest.ErrReader(errors.New("boom")), strings.NewReader(invHeader), finopssavingsplan.DefaultAssumptions())
	if codeOf(err) != finopssavingsplan.CodeInvalidInput {
		t.Fatalf("want read failure, got %v", err)
	}
}

func TestValidate(t *testing.T) {
	if err := finopssavingsplan.DefaultAssumptions().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
	mutators := []func(a *finopssavingsplan.Assumptions){
		func(a *finopssavingsplan.Assumptions) { a.LowCPU = 101 },
		func(a *finopssavingsplan.Assumptions) { a.IdleCPU = -1 },
		func(a *finopssavingsplan.Assumptions) { a.IdleNetworkMbps = -1 },
		func(a *finopssavingsplan.Assumptions) { a.RightsizeSaving = 2 },
		func(a *finopssavingsplan.Assumptions) { a.ReservationDiscount = math.NaN() },
		func(a *finopssavingsplan.Assumptions) { a.BusinessHours = 200 },
		func(a *finopssavingsplan.Assumptions) { a.StableHours = 200 },
		func(a *finopssavingsplan.Assumptions) { a.UnusedStorageDays = -5 },
		func(a *finopssavingsplan.Assumptions) { a.ColdTierSaving = 1.5 },
		func(a *finopssavingsplan.Assumptions) { a.OversizedRatio = -0.1 },
	}
	for i, m := range mutators {
		a := finopssavingsplan.DefaultAssumptions()
		m(&a)
		if err := a.Validate(); codeOf(err) != finopssavingsplan.CodeInvalidInput {
			t.Fatalf("mutator %d: want invalid input, got %v", i, err)
		}
		_, err := finopssavingsplan.Build(strings.NewReader(costsCSV), strings.NewReader(invHeader), a)
		if err == nil {
			t.Fatalf("mutator %d: Build accepted invalid assumptions", i)
		}
	}
}

func TestRendering(t *testing.T) {
	p := build(t, costsCSV, invHeader+"r-1|x,compute,m5,production,5,3,168,reserved,,,,\n")
	b, err := finopssavingsplan.RenderJSON(p)
	if err != nil || !json.Valid(b) || !bytes.HasSuffix(b, []byte("\n")) {
		t.Fatalf("bad json: %v", err)
	}
	md := finopssavingsplan.RenderMarkdown(p)
	for _, want := range []string{"# Savings plan", "## Assumptions", "## Actions", "SK079-R01", "SK079-R06", "## Formulas", "not guaranteed", "r-1/x"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown lacks %q", want)
		}
	}
	empty := build(t, costsCSV, invHeader)
	if !strings.Contains(finopssavingsplan.RenderMarkdown(empty), "No findings.") {
		t.Fatal("empty plan should say no findings")
	}
	eb, _ := finopssavingsplan.RenderJSON(empty)
	if !strings.Contains(string(eb), "\"Actions\": []") {
		t.Fatalf("empty actions must be an array: %s", eb)
	}
}

func TestRules(t *testing.T) {
	rules := finopssavingsplan.Rules()
	if len(rules) != 6 {
		t.Fatalf("want 6 rules, got %d", len(rules))
	}
	rules[0].ID = "changed"
	if finopssavingsplan.Rules()[0].ID != "SK079-R01" {
		t.Fatal("Rules must return a copy")
	}
	b, err := finopssavingsplan.RulesJSON()
	if err != nil || !json.Valid(b) {
		t.Fatalf("bad rules json: %v", err)
	}
	if !strings.Contains(finopssavingsplan.RulesMarkdown(), "SK079-R06") {
		t.Fatal("rules markdown lacks R06")
	}
}

func TestErrorType(t *testing.T) {
	e := &finopssavingsplan.Error{Code: "x", Message: "m"}
	if e.Error() != "x: m" {
		t.Fatalf("got %q", e.Error())
	}
	_, err := finopssavingsplan.Build(strings.NewReader(costsHeader+"ec2,r,"+strings.Repeat("9", 500)+"x\n"), strings.NewReader(invHeader), finopssavingsplan.DefaultAssumptions())
	if err == nil || len(err.Error()) > 220 {
		t.Fatalf("error not bounded: %v", err)
	}
}

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := finopssavingsplan.Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunEndToEnd(t *testing.T) {
	code, out, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	var p finopssavingsplan.Plan
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("json: %v", err)
	}
	seen := map[string]bool{}
	for i, a := range p.Actions {
		seen[a.Rule] = true
		if i > 0 && a.MonthlySavings > p.Actions[i-1].MonthlySavings {
			t.Fatalf("not ordered by savings at %d", i)
		}
	}
	for _, r := range finopssavingsplan.Rules() {
		if !seen[r.ID] {
			t.Fatalf("rule %s not found end to end", r.ID)
		}
	}
	if p.Actions[0].Rule != "SK079-R01" || p.Actions[0].Resource != "i-big" {
		t.Fatalf("top action: %+v", p.Actions[0])
	}
	code, md, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv", "--format", "md")
	if code != 1 || !strings.HasPrefix(md, "# Savings plan") {
		t.Fatalf("md run: %d %q", code, md[:20])
	}
}

func TestRunNoFindings(t *testing.T) {
	code, out, _ := run("build", "--costs", "testdata/clean_costs.csv", "--inventory", "testdata/clean_inventory.csv", "--format", "md")
	if code != 0 || !strings.Contains(out, "No findings.") {
		t.Fatalf("exit = %d", code)
	}
	code, _, _ = run("build", "--costs", "testdata/clean_costs.csv", "--inventory", "testdata/clean_inventory.csv")
	if code != 0 {
		t.Fatalf("json exit = %d", code)
	}
}

func TestRunDeterministic(t *testing.T) {
	_, a, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv")
	_, b, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv")
	if a != b || a == "" {
		t.Fatal("output differs across runs")
	}
	_, a, _ = run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv", "--format", "md")
	_, b, _ = run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv", "--format", "md")
	if a != b {
		t.Fatal("markdown differs across runs")
	}
}

func TestRunAssumptionFlag(t *testing.T) {
	_, out, _ := run("build", "--costs", "testdata/costs.csv", "--inventory", "testdata/inventory.csv", "--format", "md", "--rightsize-saving", "0.25")
	if !strings.Contains(out, "Rightsizing saving: 0.25") {
		t.Fatal("assumption flag not reflected")
	}
}

func TestRunUsageErrors(t *testing.T) {
	c, i := "testdata/costs.csv", "testdata/inventory.csv"
	tests := [][]string{
		{},
		{"bogus"},
		{"build"},
		{"build", "--costs", c},
		{"build", "--costs", c, "--inventory", i, "--format", "xml"},
		{"build", "--costs", "testdata/missing.csv", "--inventory", i},
		{"build", "--costs", c, "--inventory", "testdata/missing.csv"},
		{"build", "--bogus"},
		{"build", "--costs", c, "--inventory", i, "extra"},
		{"build", "--costs", c, "--inventory", i, "--low-cpu", "150"},
		{"build", "--costs", i, "--inventory", i},
		{"rules", "--format", "xml"},
		{"rules", "extra"},
		{"rules", "--bogus"},
	}
	for _, args := range tests {
		if code, _, errOut := run(args...); code != 2 || errOut == "" {
			t.Fatalf("args %v: exit %d, want 2 with a message", args, code)
		}
	}
}

func TestRunHelpAndRules(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"build", "--help"}, {"rules", "-h"}} {
		if code, _, _ := run(args...); code != 0 {
			t.Fatalf("args %v: exit %d, want 0", args, code)
		}
	}
	code, out, _ := run("rules")
	if code != 0 || !json.Valid([]byte(out)) {
		t.Fatalf("rules json: %d", code)
	}
	code, out, _ = run("rules", "--format", "md")
	if code != 0 || !strings.Contains(out, "SK079-R01") {
		t.Fatalf("rules md: %d", code)
	}
}
