package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const appName = "chhoto-cli"

var rootCmd = &cobra.Command{
	Use:           appName,
	Short:         "CLI for managing chhoto-url shortlinks",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
