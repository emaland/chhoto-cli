package cmd

import (
	"bytes"

	"github.com/spf13/cobra"
)

var expandCmd = &cobra.Command{
	Use:   "expand <shorturl>",
	Short: "Print info about a particular shorturl",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiRequest("POST", "/api/expand", bytes.NewBufferString(args[0]), "text/plain")
		if err != nil {
			return err
		}
		printJSON(raw)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(expandCmd)
}
