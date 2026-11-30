package cmd

import (
	bodybuilder "pmc/internal/body-builder"
	"pmc/internal/executor"

	"github.com/spf13/cobra"
)

var putCmd = &cobra.Command{
	Use:   "PUT {url}",
	Short: "Send a HTTP PUT request.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		body, _ := cmd.Flags().GetString("body")
		header, _ := cmd.Flags().GetString("header")
		filePath, _ := cmd.Flags().GetString("file")

		bodyReader, headerData, err := bodybuilder.Bodybuilder(filePath, header, body)
		if err != nil {
			return err
		}

		result, err := executor.Executor("PUT", url, bodyReader, headerData)
		if err != nil {
			return err
		}

		verbose, _ := cmd.Flags().GetBool("verbose")
		printResult(result, verbose)
		return nil
	},
}

func init() {
	putCmd.Flags().StringP("body", "b", "", "Provide Data to be send in the body of the put request")
	putCmd.Flags().StringP("header", "H", "", "Provide any header info")
	putCmd.Flags().StringP("file", "F", "", "Flag for uploading File")
	putCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	Rootcmd.AddCommand(putCmd)
}
