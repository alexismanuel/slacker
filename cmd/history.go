package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/alexismanuel/slacker/internal/slackclient"
	"github.com/spf13/cobra"
)

var (
	historyLimit  int
	historyChannel string
)

var historyCmd = &cobra.Command{
	Use:   "history <channel-id-or-name | @username>",
	Short: "Fetch messages from a channel or DM",
	Long: `Fetch recent messages from a Slack channel or DM conversation.

Accepts a channel ID (C/G/D...), a channel name, or a @username
to read DM history. Use --limit to control how many messages to fetch (default 10).`,
	Args: cobra.ExactArgs(1),
	RunE: runHistory,
}

func init() {
	historyCmd.Flags().IntVar(&historyLimit, "limit", 10, "number of messages to fetch")
	rootCmd.AddCommand(historyCmd)
}

func runHistory(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	channelID, err := resolveChannelOrDMID(client, args[0])
	if err != nil {
		return err
	}

	var allMsgs []slackclient.Message
	cursor := ""
	fetched := 0

	for fetched < historyLimit {
		remaining := historyLimit - fetched
		if remaining > 200 {
			remaining = 200
		}

		msgs, next, err := client.ChannelHistory(channelID, remaining, cursor)
		if err != nil {
			return err
		}

		allMsgs = append(allMsgs, msgs...)
		fetched += len(msgs)

		if next == "" || fetched >= historyLimit {
			break
		}
		cursor = next
	}

	if len(allMsgs) > historyLimit {
		allMsgs = allMsgs[:historyLimit]
	}

	if flagJSON {
		out, _ := json.MarshalIndent(allMsgs, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	// Resolve user IDs to names for table output.
	names, err := client.ListUsers()
	if err != nil {
		names = make(map[string]string)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "TIMESTAMP\tUSER\tTEXT")
	for _, msg := range allMsgs {
		text := msg.Text
		if len(text) > 80 {
			text = text[:77] + "..."
		}
		user := msg.User
		if n, ok := names[user]; ok {
			user = n
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", msg.TS, user, text)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d message(s)\n", len(allMsgs))
	return nil
}