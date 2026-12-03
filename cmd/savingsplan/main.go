// Command savingsplan builds a prioritized cloud savings plan from CSV exports.
package main

import (
	"os"

	finopssavingsplan "github.com/Trysac/sk079-finops-savings-plan"
)

func main() {
	os.Exit(finopssavingsplan.Run(os.Args[1:], os.Stdout, os.Stderr))
}
