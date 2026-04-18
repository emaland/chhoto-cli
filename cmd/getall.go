package cmd

import "github.com/spf13/cobra"

var getallCmd = &cobra.Command{
	Use:   "getall",
	Short: "Print info about all shorturls on the server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiRequest("GET", "/api/all", nil, "")
		if err != nil {
			return err
		}
		printJSON(raw)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getallCmd)
}
