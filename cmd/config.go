package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	configServer string
	configAPIKey string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage CLI configuration",
}

var configSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set server URL and/or API key",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, _ := loadConfig()
		if c == nil {
			c = &Config{}
		}
		if configServer != "" {
			c.Server = configServer
		}
		if configAPIKey != "" {
			c.APIKey = configAPIKey
		}
		if configServer == "" && configAPIKey == "" {
			return fmt.Errorf("provide at least one of --server or --api-key")
		}
		if err := saveConfig(c); err != nil {
			return err
		}
		path, _ := configPath()
		fmt.Printf("saved config to %s\n", path)
		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration (API key masked)",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadConfig()
		if err != nil {
			return err
		}
		masked := *c
		switch {
		case len(masked.APIKey) > 8:
			masked.APIKey = masked.APIKey[:4] + "…" + masked.APIKey[len(masked.APIKey)-4:]
		case masked.APIKey != "":
			masked.APIKey = "…"
		}
		out, _ := json.MarshalIndent(masked, "", "  ")
		fmt.Println(string(out))
		return nil
	},
}

func init() {
	configSetCmd.Flags().StringVar(&configServer, "server", "", "server URL (e.g. https://frob.link)")
	configSetCmd.Flags().StringVar(&configAPIKey, "api-key", "", "API key")
	configCmd.AddCommand(configSetCmd, configShowCmd)
	rootCmd.AddCommand(configCmd)
}
