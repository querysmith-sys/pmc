package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var Rootcmd = &cobra.Command{
	Use:           "httpreq",
	Short:         "A simple and easy to understand http client cli. Alternate to postman in http cli version.",
	SilenceUsage:  true,
	SilenceErrors: false,
}

func ExecuteCLI() {
	if err := Rootcmd.Execute(); err != nil {
		os.Exit(1)
	}
}
