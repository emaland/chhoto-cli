package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <longurl> [<shorturl>] [<expiry-delay>]",
	Short: "Create a new shortlink",
	Long: `Creates a new shorturl.
If shorturl is not provided, it will be generated automatically.
Expiry delay should be in seconds. Default value is 0, which means no expiry.`,
	Args: cobra.RangeArgs(1, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		payload := map[string]any{
			"longlink":     args[0],
			"shortlink":    "",
			"expiry_delay": 0,
		}
		if len(args) >= 2 {
			payload["shortlink"] = args[1]
		}
		if len(args) >= 3 {
			n, err := strconv.Atoi(args[2])
			if err != nil {
				return fmt.Errorf("expiry-delay must be an integer number of seconds: %w", err)
			}
			payload["expiry_delay"] = n
		}
		raw, err := apiJSON("POST", "/api/new", payload)
		if err != nil {
			return err
		}
		var resp struct {
			Success  bool   `json:"success"`
			ShortURL string `json:"shorturl"`
			Reason   string `json:"reason"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}
		if !resp.Success {
			return fmt.Errorf("%s", resp.Reason)
		}
		fmt.Println(resp.ShortURL)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}
