package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var (
	searchCount int
	searchPage  int
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search Slack messages",
	Long: `Search messages across all channels and DMs.

Uses the Slack search API (equivalent to the search box in the Slack UI).`,
	Args: cobra.ExactArgs(1),
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().IntVar(&searchCount, "count", 20, "number of results per page")
	searchCmd.Flags().IntVar(&searchPage, "page", 1, "page number")
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	resp, err := client.SearchMessages(args[0], searchCount, searchPage)
	if err != nil {
		return err
	}

	if flagJSON {
		out, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintf(os.Stderr, "%d result(s) for %q (page %d)\n\n", resp.Total, args[0], searchPage)
	fmt.Fprintln(w, "CHANNEL\tTIMESTAMP\tUSER\tTEXT")
	for _, msg := range resp.Messages {
		text := msg.Text
		if len(text) > 60 {
			text = text[:57] + "..."
		}
		chName := msg.Channel.Name
		if chName == "" {
			chName = msg.Channel.ID
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", chName, msg.TS, msg.User, text)
	}
	w.Flush()
	return nil
}