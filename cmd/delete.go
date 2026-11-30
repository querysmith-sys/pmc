package cmd

import (
	bodybuilder "pmc/internal/body-builder"
	"pmc/internal/executor"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "DELETE {url}",
	Short: "Send a HTTP DELETE request.",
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

		result, err := executor.Executor("DELETE", url, bodyReader, headerData)
		if err != nil {
			return err
		}

		verbose, _ := cmd.Flags().GetBool("verbose")
		printResult(result, verbose)
		return nil
	},
}

func init() {
	deleteCmd.Flags().StringP("body", "b", "", "Provide Data to be send in the body of the delete request")
	deleteCmd.Flags().StringP("header", "H", "", "Provide custom headers in the format key:value,key:value")
	deleteCmd.Flags().StringP("file", "F", "", "Flag for uploading File")
	deleteCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	Rootcmd.AddCommand(deleteCmd)
}
