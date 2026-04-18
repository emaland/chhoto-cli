package cmd

import "github.com/spf13/cobra"

var getconfigCmd = &cobra.Command{
	Use:   "getconfig",
	Short: "Print the backend config",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiRequest("GET", "/api/getconfig", nil, "")
		if err != nil {
			return err
		}
		printJSON(raw)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getconfigCmd)
}
