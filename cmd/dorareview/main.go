// Command dorareview computes DORA delivery metrics from a CSV export.
package main

import (
	"os"

	dora "github.com/Trysac/sk063-dora-delivery-metrics-review"
)

func main() {
	os.Exit(dora.Run(os.Args[1:], os.Stdout, os.Stderr))
}
