package finopssavingsplan

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = "usage: savingsplan <command> [flags]\n\ncommands:\n  build  --costs FILE --inventory FILE [--format json|md] [assumption flags]\n  rules  [--format json|md]\n\nexit codes: 0 no findings, 1 findings, 2 usage error\n"

func fail(w io.Writer, msg string) int {
	fmt.Fprintf(w, "savingsplan: %s\n", msg)
	return 2
}

// Run executes the savingsplan command line and returns the process exit code:
// 0 without findings, 1 with findings, 2 on a usage or input error.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "rules":
		return runRules(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	}
	fmt.Fprintf(stderr, "savingsplan: unknown command %q\n", clip(args[0]))
	fmt.Fprint(stderr, usageText)
	return 2
}

func parseFlags(fs *flag.FlagSet, args []string) (int, bool) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, true
		}
		return 2, true
	}
	if fs.NArg() > 0 {
		return fail(fs.Output(), fmt.Sprintf("unexpected argument %q", clip(fs.Arg(0)))), true
	}
	return 0, false
}

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	a := DefaultAssumptions()
	costs := fs.String("costs", "", "billing CSV with columns service,resource_id,daily_cost")
	inventory := fs.String("inventory", "", "inventory CSV")
	format := fs.String("format", "json", "output format: json or md")
	fs.Float64Var(&a.LowCPU, "low-cpu", a.LowCPU, "average CPU percent at or below which a resource is a rightsizing candidate")
	fs.Float64Var(&a.IdleCPU, "idle-cpu", a.IdleCPU, "average CPU percent below which a resource is idle")
	fs.Float64Var(&a.IdleNetworkMbps, "idle-network", a.IdleNetworkMbps, "network Mbps below which a resource is idle")
	fs.Float64Var(&a.RightsizeSaving, "rightsize-saving", a.RightsizeSaving, "fraction of cost saved by rightsizing")
	fs.Float64Var(&a.ReservationDiscount, "reservation-discount", a.ReservationDiscount, "fraction of cost saved by a reservation")
	fs.Float64Var(&a.BusinessHours, "business-hours", a.BusinessHours, "business hours per week for non-production")
	fs.Float64Var(&a.StableHours, "stable-hours", a.StableHours, "running hours per week that count as stable 24x7")
	fs.Float64Var(&a.UnusedStorageDays, "unused-days", a.UnusedStorageDays, "days without access after which storage is unused")
	fs.Float64Var(&a.ColdTierSaving, "cold-tier-saving", a.ColdTierSaving, "fraction of cost saved by a cold tier")
	fs.Float64Var(&a.OversizedRatio, "oversized-ratio", a.OversizedRatio, "used/provisioned ratio below which storage is oversized")
	if code, stop := parseFlags(fs, args); stop {
		return code
	}
	if *format != "json" && *format != "md" {
		return fail(stderr, "--format must be json or md")
	}
	if *costs == "" || *inventory == "" {
		return fail(stderr, "--costs and --inventory are required")
	}
	cf, err := os.Open(*costs)
	if err != nil {
		return fail(stderr, "cannot open the costs file")
	}
	defer cf.Close()
	inf, err := os.Open(*inventory)
	if err != nil {
		return fail(stderr, "cannot open the inventory file")
	}
	defer inf.Close()
	plan, err := Build(cf, inf, a)
	if err != nil {
		return fail(stderr, err.Error())
	}
	var out []byte
	if *format == "md" {
		out = []byte(RenderMarkdown(plan))
	} else if out, err = RenderJSON(plan); err != nil {
		return fail(stderr, "cannot render JSON")
	}
	_, _ = stdout.Write(out)
	if len(plan.Actions) > 0 {
		return 1
	}
	return 0
}

func runRules(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rules", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "json", "output format: json or md")
	if code, stop := parseFlags(fs, args); stop {
		return code
	}
	switch *format {
	case "md":
		_, _ = io.WriteString(stdout, RulesMarkdown())
	case "json":
		b, err := RulesJSON()
		if err != nil {
			return fail(stderr, "cannot render JSON")
		}
		_, _ = stdout.Write(b)
	default:
		return fail(stderr, "--format must be json or md")
	}
	return 0
}
