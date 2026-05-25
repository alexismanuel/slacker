package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagJSON bool
)

var rootCmd = &cobra.Command{
	Use:   "slacker",
	Short: "slacker — Slack CLI using desktop session tokens",
	Long: `Zero-config Slack CLI using your local Slack Desktop session.

Automatically extracts xoxc- token and d= cookie from the Slack Desktop
app cache on macOS. No Slack App creation needed.

Quick start:
  slacker auth           # verify your desktop session works
  slacker channels       # list channels
  slacker history C123   # fetch messages from a channel
  slacker search query   # search messages
  slacker dms            # list DM conversations`,
	SilenceErrors: true,
	SilenceUsage:  true,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "output as JSON")
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}