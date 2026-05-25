package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/alexismanuel/slacker/internal/auth"
	"github.com/alexismanuel/slacker/internal/slackclient"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Verify Slack desktop session credentials",
	Long: `Extract xoxc- token and d= cookie from the local Slack Desktop
cache and verify them against the Slack API.

Shows your user ID, team name, and team ID if successful.`,
	Args: cobra.NoArgs,
	RunE: runAuth,
}

func init() {
	rootCmd.AddCommand(authCmd)
}

func runAuth(cmd *cobra.Command, args []string) error {
 creds, err := auth.ReadCredentials()
 if err != nil {
  return fmt.Errorf("read credentials: %w", err)
 }

 client := slackclient.New(creds.XoxcToken, auth.FormatDCookie(creds.DCookie))
 resp, err := client.AuthTest()
 if err != nil {
  return fmt.Errorf("auth test: %w", err)
 }

 if flagJSON {
  out, _ := json.MarshalIndent(resp, "", "  ")
  fmt.Println(string(out))
  return nil
 }

 w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
 fmt.Fprintln(w, "TEAM\tTEAM_ID\tUSER\tUSER_ID\tURL")
 fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", resp.Team, resp.TeamID, resp.User, resp.UserID, resp.URL)
 w.Flush()
 return nil
}