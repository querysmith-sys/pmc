package cmd

import (
	"pmc/internal/executor"

	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "GET {url}",
	Short: "Send a HTTP GET request.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := executor.Executor("GET", args[0], nil, nil)
		if err != nil {
			return err
		}
		verbose, _ := cmd.Flags().GetBool("verbose")
		printResult(result, verbose)
		return nil
	},
}

func init() {
	getCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	Rootcmd.AddCommand(getCmd)
}
