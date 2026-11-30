package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"pmc/internal/executor"
)

func printResult(result executor.ResultType, verbose bool) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if verbose {
		fmt.Fprintf(w, "Method:\t%s\n", result.Responsemethod)
		fmt.Fprintf(w, "Content-Length:\t%d\n", result.ContentLength)
		fmt.Fprintf(w, "Headers:\t%v\n", result.HeaderDetails)
	}
	fmt.Fprintln(w, "HTTP RESPONSE")
	fmt.Fprintf(w, "Status Code:\t%d (%s)\n", result.StatusCode, result.Status)
	fmt.Fprintf(w, "Time Taken:\t%s\n", result.TimeTaken)
	fmt.Fprintf(w, "Body:\t%s\n", result.Body)
	w.Flush()
}
