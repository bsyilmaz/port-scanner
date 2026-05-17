package report

import (
	"fmt"
	"io"

	"github.com/bsyilmaz/port-scanner/internal/scanner"
)

func PrintSummary(w io.Writer, host string, results []scanner.Result, showClosed bool) {
	fmt.Fprintf(w, "host: %s\n", host)
	fmt.Fprintf(w, "taranan port sayisi: %d\n\n", len(results))

	var openCount int
	for _, r := range results {
		if r.State == scanner.StateOpen {
			openCount++
			fmt.Fprintf(w, "  %5d/tcp  open    %-20s  (%s)\n",
				r.Port, displayService(r.Service), r.Latency.Truncate(1e6))
			continue
		}
		if showClosed {
			fmt.Fprintf(w, "  %5d/tcp  closed\n", r.Port)
		}
	}

	fmt.Fprintln(w)
	fmt.Fprintf(w, "ozet: %d acik, %d kapali (toplam %d)\n",
		openCount, len(results)-openCount, len(results))
}

func displayService(service string) string {
	if service == "" {
		return "-"
	}
	return service
}
