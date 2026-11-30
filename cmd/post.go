package cmd

import (
	bodybuilder "pmc/internal/body-builder"
	"pmc/internal/executor"

	"github.com/spf13/cobra"
)

var postCmd = &cobra.Command{
	Use:   "POST [url]",
	Short: "Send a HTTP POST request.",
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

		result, err := executor.Executor("POST", url, bodyReader, headerData)
		if err != nil {
			return err
		}

		verbose, _ := cmd.Flags().GetBool("verbose")
		printResult(result, verbose)
		return nil
	},
}

func init() {
	// create a flag for body
	postCmd.Flags().StringP("body", "b", "", "Provide Data to be send in the body of the post request")
	// defineing a  flag for custom header in the format of key and value and mulyiple header can be added by seperating them with comma and key and value should be seperated by colon
	postCmd.Flags().StringP("header", "H", "", "Provide custom headers in the format key:value,key:value")
	// defining a flag for  multipart/formData file upload
	postCmd.Flags().StringP("file", "F", "", "Flag for uploading File")
	// this flag is vervose to see extra info like the headers
	postCmd.Flags().BoolP("verbose", "v", false, "Enable verbose output")
	Rootcmd.AddCommand(postCmd)
}
