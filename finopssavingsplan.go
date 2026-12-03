package finopssavingsplan

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// MaxInputBytes is the maximum size accepted for each input file.
const MaxInputBytes = 10 << 20

// MaxRows is the maximum number of data rows accepted per input file.
const MaxRows = 100000

// DaysPerMonth converts an average daily cost into a monthly cost.
const DaysPerMonth = 30.0

// CodeInvalidInput is the Error code for malformed or invalid input.
const CodeInvalidInput = "invalid_input"

// CodeTooLarge is the Error code for input over a size limit.
const CodeTooLarge = "input_too_large"

// CodeUsage is the Error code for invalid usage.
const CodeUsage = "usage"

const disclaimer = "Estimates only, computed from the supplied files and the assumptions above. Savings are not guaranteed."

// Error is the single error type of the library. Code is stable and machine readable.
type Error struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

func clip(s string) string {
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return s
}

func newError(code, format string, args ...any) *Error {
	m := fmt.Sprintf(format, args...)
	if len(m) > 200 {
		m = m[:200]
	}
	return &Error{Code: code, Message: m}
}

// Assumptions are the editable pricing and threshold assumptions used by the estimates.
type Assumptions struct {
	LowCPU              float64
	IdleCPU             float64
	IdleNetworkMbps     float64
	RightsizeSaving     float64
	ReservationDiscount float64
	BusinessHours       float64
	StableHours         float64
	UnusedStorageDays   float64
	ColdTierSaving      float64
	OversizedRatio      float64
}

// DefaultAssumptions returns the documented default assumptions.
func DefaultAssumptions() Assumptions {
	return Assumptions{LowCPU: 20, IdleCPU: 2, IdleNetworkMbps: 0.1, RightsizeSaving: 0.5, ReservationDiscount: 0.3, BusinessHours: 60, StableHours: 160, UnusedStorageDays: 90, ColdTierSaving: 0.8, OversizedRatio: 0.5}
}

func inRange(name string, v, lo, hi float64) error {
	if math.IsNaN(v) || v < lo || v > hi {
		return newError(CodeInvalidInput, "assumption %s must be between %g and %g", name, lo, hi)
	}
	return nil
}

// Validate checks that every assumption is inside its allowed range.
func (a Assumptions) Validate() error {
	checks := []error{
		inRange("low_cpu", a.LowCPU, 0, 100),
		inRange("idle_cpu", a.IdleCPU, 0, 100),
		inRange("idle_network_mbps", a.IdleNetworkMbps, 0, 1e9),
		inRange("rightsize_saving", a.RightsizeSaving, 0, 1),
		inRange("reservation_discount", a.ReservationDiscount, 0, 1),
		inRange("business_hours", a.BusinessHours, 0, 168),
		inRange("stable_hours", a.StableHours, 0, 168),
		inRange("unused_storage_days", a.UnusedStorageDays, 0, 36500),
		inRange("cold_tier_saving", a.ColdTierSaving, 0, 1),
		inRange("oversized_ratio", a.OversizedRatio, 0, 1),
	}
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	return nil
}

// Rule describes one detection rule.
type Rule struct {
	ID      string
	Title   string
	Risk    string
	Effort  string
	Phase   string
	Formula string
}

var catalog = []Rule{
	{"SK079-R01", "Low sustained utilisation: rightsizing candidate", "medium", "medium", "medium", "monthly_cost * rightsize_saving"},
	{"SK079-R02", "Steady 24x7 resource without commitment: reservation candidate", "low", "low", "commitment", "monthly_cost * reservation_discount"},
	{"SK079-R03", "Non-production environment running outside business hours", "low", "low", "quick", "remaining_cost * (running_hours - business_hours) / running_hours"},
	{"SK079-R04", "Idle resource without traffic or usage", "medium", "low", "quick", "monthly_cost"},
	{"SK079-R05", "Storage unused or oversized", "medium", "medium", "medium", "monthly_cost * cold_tier_saving if unused, else monthly_cost * (1 - used / provisioned)"},
	{"SK079-R06", "Missing owner tag: cost without owner", "low", "low", "quick", "0 (governance finding; monthly_cost is unowned spend)"},
}

// Rules returns a copy of the rule catalog.
func Rules() []Rule {
	out := make([]Rule, len(catalog))
	copy(out, catalog)
	return out
}

func findRule(id string) Rule {
	for _, r := range catalog {
		if r.ID == id {
			return r
		}
	}
	return Rule{ID: id}
}

// Action is one recommended saving action.
type Action struct {
	Rule           string
	Resource       string
	Service        string
	Type           string
	Environment    string
	Change         string
	Phase          string
	MonthlyCost    float64
	MonthlySavings float64
	Risk           string
	Effort         string
	Formula        string
	Message        string
}

// Plan is the prioritized savings plan.
type Plan struct {
	Assumptions         Assumptions
	Actions             []Action
	TotalMonthlySavings float64
	ResourcesAnalyzed   int
	PhaseTotals         map[string]float64
	Disclaimer          string
}

type row struct {
	line int
	f    map[string]string
}

type resource struct {
	id         string
	typ        string
	env        string
	commitment string
	owner      string
	cpu        float64
	net        float64
	hours      float64
	days       float64
	prov       float64
	used       float64
}

type costAgg struct {
	service string
	sum     float64
	n       int // distinct days (rows when there is no date column)
	days    map[string]float64
}

func readTable(r io.Reader, name string, required []string) ([]row, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return nil, newError(CodeInvalidInput, "%s: read failed", name)
	}
	if len(data) > MaxInputBytes {
		return nil, newError(CodeTooLarge, "%s exceeds %d bytes", name, MaxInputBytes)
	}
	cr := csv.NewReader(bytes.NewReader(data))
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err != nil {
		return nil, newError(CodeInvalidInput, "%s: missing or malformed header", name)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, c := range required {
		if _, ok := idx[c]; !ok {
			return nil, newError(CodeInvalidInput, "%s: missing column %s", name, c)
		}
	}
	var rows []row
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, newError(CodeInvalidInput, "%s: malformed CSV row", name)
		}
		if len(rows) >= MaxRows {
			return nil, newError(CodeTooLarge, "%s exceeds %d rows", name, MaxRows)
		}
		line, _ := cr.FieldPos(0)
		f := map[string]string{}
		for k, i := range idx {
			f[k] = strings.TrimSpace(rec[i])
		}
		rows = append(rows, row{line: line, f: f})
	}
	return rows, nil
}

func num(r row, key string, def float64, name string) (float64, error) {
	s := r.f[key]
	if s == "" {
		return def, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, newError(CodeInvalidInput, "%s line %d: invalid %s %q", name, r.line, key, clip(s))
	}
	return v, nil
}

func loadCosts(r io.Reader) (map[string]*costAgg, error) {
	rows, err := readTable(r, "costs", []string{"service", "resource_id", "daily_cost"})
	if err != nil {
		return nil, err
	}
	out := map[string]*costAgg{}
	for _, rw := range rows {
		id := rw.f["resource_id"]
		if id == "" {
			return nil, newError(CodeInvalidInput, "costs line %d: empty resource_id", rw.line)
		}
		v, err := num(rw, "daily_cost", -1, "costs")
		if err != nil {
			return nil, err
		}
		if v < 0 {
			return nil, newError(CodeInvalidInput, "costs line %d: missing daily_cost", rw.line)
		}
		ag, ok := out[id]
		if !ok {
			ag = &costAgg{service: rw.f["service"]}
			out[id] = ag
		}
		day := rw.f["date"]
		if day == "" {
			day = fmt.Sprintf("row#%d", ag.n)
		}
		if ag.days == nil {
			ag.days = map[string]float64{}
		}
		ag.days[day] += v
		ag.sum += v
		ag.n = len(ag.days)
	}
	return out, nil
}

func loadInventory(r io.Reader) ([]resource, error) {
	rows, err := readTable(r, "inventory", []string{"resource_id", "type", "size", "environment"})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []resource
	for _, rw := range rows {
		id := rw.f["resource_id"]
		if id == "" {
			return nil, newError(CodeInvalidInput, "inventory line %d: empty resource_id", rw.line)
		}
		if seen[id] {
			return nil, newError(CodeInvalidInput, "inventory line %d: duplicate resource_id %q", rw.line, clip(id))
		}
		seen[id] = true
		res := resource{id: id, typ: strings.ToLower(rw.f["type"]), env: strings.ToLower(rw.f["environment"]), commitment: strings.ToLower(rw.f["commitment"]), owner: rw.f["owner"]}
		var perr error
		get := func(key string, def float64) float64 {
			v, e := num(rw, key, def, "inventory")
			if e != nil && perr == nil {
				perr = e
			}
			return v
		}
		res.cpu = get("cpu_avg_pct", -1)
		res.net = get("network_mbps", -1)
		res.hours = get("running_hours_per_week", -1)
		res.days = get("days_since_access", -1)
		res.prov = get("storage_provisioned_gb", 0)
		res.used = get("storage_used_gb", -1)
		if perr != nil {
			return nil, perr
		}
		out = append(out, res)
	}
	return out, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func newAction(id string, r resource, service string, cost, savings float64, msg string) Action {
	rule := findRule(id)
	return Action{Rule: id, Resource: r.id, Service: service, Type: r.typ, Environment: r.env, Change: rule.Title, Phase: rule.Phase, MonthlyCost: round2(cost), MonthlySavings: round2(savings), Risk: rule.Risk, Effort: rule.Effort, Formula: rule.Formula, Message: msg}
}

func isNonProd(env string) bool {
	switch env {
	case "dev", "development", "test", "qa", "staging", "stage", "sandbox":
		return true
	}
	return false
}

func isUncommitted(c string) bool {
	switch c {
	case "", "none", "on-demand", "ondemand":
		return true
	}
	return false
}

// isStorageType accepts "storage" and common aliases for storage resources.
func isStorageType(t string) bool {
	switch t {
	case "storage", "disk", "volume", "ebs", "s3", "bucket", "blob":
		return true
	}
	return false
}

func evaluate(r resource, service string, cost float64, a Assumptions) []Action {
	var out []Action
	add := func(id string, savings float64, msg string) {
		out = append(out, newAction(id, r, service, cost, savings, msg))
	}
	compute := !isStorageType(r.typ)
	nonprod := isNonProd(r.env)
	idle := compute && r.cpu >= 0 && r.cpu < a.IdleCPU && (r.net < 0 || r.net < a.IdleNetworkMbps)
	low := compute && !idle && r.cpu >= 0 && r.cpu <= a.LowCPU
	remaining := cost
	if idle {
		add("SK079-R04", cost, fmt.Sprintf("average CPU %.1f%% and no meaningful traffic: candidate to delete or stop", r.cpu))
	}
	if low {
		add("SK079-R01", cost*a.RightsizeSaving, fmt.Sprintf("average CPU %.1f%% is at or below %g%%: candidate to rightsize", r.cpu, a.LowCPU))
		remaining = cost * (1 - a.RightsizeSaving)
	}
	if compute && !idle && !nonprod && r.cpu > a.LowCPU && r.hours >= a.StableHours && isUncommitted(r.commitment) {
		add("SK079-R02", cost*a.ReservationDiscount, fmt.Sprintf("stable load running %.0f h/week without commitment: candidate for a reservation", r.hours))
	}
	if compute && !idle && nonprod && r.hours > a.BusinessHours {
		add("SK079-R03", remaining*(r.hours-a.BusinessHours)/r.hours, fmt.Sprintf("non-production resource runs %.0f h/week, business hours are %g", r.hours, a.BusinessHours))
	}
	if !compute {
		unused := r.days >= 0 && r.days >= a.UnusedStorageDays
		over := r.prov > 0 && r.used >= 0 && r.used/r.prov < a.OversizedRatio
		if unused {
			add("SK079-R05", cost*a.ColdTierSaving, fmt.Sprintf("not accessed for %.0f days: move to a cold tier or delete", r.days))
		} else if over {
			add("SK079-R05", cost*(1-r.used/r.prov), fmt.Sprintf("only %.0f of %.0f GB used: shrink the volume", r.used, r.prov))
		}
	}
	if r.owner == "" {
		add("SK079-R06", 0, fmt.Sprintf("no owner tag: %.2f per month has no owner", cost))
	}
	return out
}

func riskRank(r string) int {
	switch r {
	case "low":
		return 0
	case "medium":
		return 1
	}
	return 2
}

// Build reads the costs and inventory CSV files and returns the prioritized plan.
func Build(costs, inventory io.Reader, a Assumptions) (*Plan, error) {
	if err := a.Validate(); err != nil {
		return nil, err
	}
	c, err := loadCosts(costs)
	if err != nil {
		return nil, err
	}
	inv, err := loadInventory(inventory)
	if err != nil {
		return nil, err
	}
	actions := []Action{}
	for _, res := range inv {
		monthly := 0.0
		service := ""
		if ag, ok := c[res.id]; ok {
			monthly = ag.sum / float64(ag.n) * DaysPerMonth
			service = ag.service
		}
		actions = append(actions, evaluate(res, service, monthly, a)...)
	}
	sort.SliceStable(actions, func(i, j int) bool {
		x, y := actions[i], actions[j]
		if x.MonthlySavings != y.MonthlySavings {
			return x.MonthlySavings > y.MonthlySavings
		}
		if riskRank(x.Risk) != riskRank(y.Risk) {
			return riskRank(x.Risk) < riskRank(y.Risk)
		}
		if x.Resource != y.Resource {
			return x.Resource < y.Resource
		}
		return x.Rule < y.Rule
	})
	total := 0.0
	phases := map[string]float64{"quick": 0, "medium": 0, "commitment": 0}
	for _, ac := range actions {
		total += ac.MonthlySavings
		phases[ac.Phase] += ac.MonthlySavings
	}
	for k, v := range phases {
		phases[k] = round2(v)
	}
	return &Plan{Assumptions: a, Actions: actions, TotalMonthlySavings: round2(total), ResourcesAnalyzed: len(inv), PhaseTotals: phases, Disclaimer: disclaimer}, nil
}

// RenderJSON renders the plan as indented JSON with a trailing newline.
func RenderJSON(p *Plan) ([]byte, error) {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

var phaseOrder = []string{"quick", "medium", "commitment"}

func cell(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	return strings.ReplaceAll(s, "\n", " ")
}

// RenderMarkdown renders the plan as a Markdown report.
func RenderMarkdown(p *Plan) string {
	var b strings.Builder
	a := p.Assumptions
	b.WriteString("# Savings plan\n\n")
	fmt.Fprintf(&b, "Total estimated monthly savings: $%.2f\n", p.TotalMonthlySavings)
	fmt.Fprintf(&b, "Resources analyzed: %d\n", p.ResourcesAnalyzed)
	fmt.Fprintf(&b, "Actions: %d\n\n", len(p.Actions))
	b.WriteString("## Assumptions\n\n")
	fmt.Fprintf(&b, "- Monthly cost: average daily cost x %g days\n", DaysPerMonth)
	fmt.Fprintf(&b, "- Low CPU threshold: %g%%\n", a.LowCPU)
	fmt.Fprintf(&b, "- Idle CPU threshold: %g%%\n", a.IdleCPU)
	fmt.Fprintf(&b, "- Idle network threshold: %g Mbps\n", a.IdleNetworkMbps)
	fmt.Fprintf(&b, "- Rightsizing saving: %g of cost\n", a.RightsizeSaving)
	fmt.Fprintf(&b, "- Reservation discount: %g of cost\n", a.ReservationDiscount)
	fmt.Fprintf(&b, "- Business hours: %g h/week\n", a.BusinessHours)
	fmt.Fprintf(&b, "- Stable load: at least %g h/week\n", a.StableHours)
	fmt.Fprintf(&b, "- Unused storage after %g days, cold tier saving %g\n", a.UnusedStorageDays, a.ColdTierSaving)
	fmt.Fprintf(&b, "- Oversized storage: used ratio below %g\n", a.OversizedRatio)
	b.WriteString("\n## Phases\n\n")
	for _, ph := range phaseOrder {
		fmt.Fprintf(&b, "- %s: $%.2f\n", ph, p.PhaseTotals[ph])
	}
	b.WriteString("\n## Actions\n\n")
	if len(p.Actions) == 0 {
		b.WriteString("No findings.\n")
	} else {
		b.WriteString("| # | Rule | Resource | Monthly cost | Est. monthly savings | Risk | Effort | Phase | Detail |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
		for i, ac := range p.Actions {
			fmt.Fprintf(&b, "| %d | %s | %s | %.2f | %.2f | %s | %s | %s | %s |\n", i+1, ac.Rule, cell(ac.Resource), ac.MonthlyCost, ac.MonthlySavings, ac.Risk, ac.Effort, ac.Phase, cell(ac.Message))
		}
	}
	b.WriteString("\n## Formulas\n\n")
	for _, r := range catalog {
		fmt.Fprintf(&b, "- %s: %s\n", r.ID, r.Formula)
	}
	b.WriteString("\n" + p.Disclaimer + "\n")
	return b.String()
}

// RulesJSON renders the rule catalog as JSON.
func RulesJSON() ([]byte, error) {
	b, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// RulesMarkdown renders the rule catalog as a Markdown table.
func RulesMarkdown() string {
	var b strings.Builder
	b.WriteString("# Rules\n\n| ID | Title | Risk | Effort | Phase | Formula |\n|---|---|---|---|---|---|\n")
	for _, r := range catalog {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", r.ID, r.Title, r.Risk, r.Effort, r.Phase, r.Formula)
	}
	return b.String()
}
