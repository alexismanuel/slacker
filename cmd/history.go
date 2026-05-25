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
	Use:   "history <channel-id-or-name>",
	Short: "Fetch messages from a channel",
	Long: `Fetch recent messages from a Slack channel.

Accepts a channel ID (starting with C/G/D) or a channel name.
Use --limit to control how many messages to fetch (default 10).`,
	Args: cobra.ExactArgs(1),
	RunE: runHistory,
}

func init() {
	historyCmd.Flags().IntVar(&historyLimit, "limit", 10, "number of messages to fetch")
	rootCmd.AddCommand(historyCmd)
}

func resolveChannelID(client *slackclient.Client, input string) (string, error) {
	// If it looks like a channel ID, return as-is.
	if len(input) > 0 && (input[0] == 'C' || input[0] == 'G' || input[0] == 'D') {
		return input, nil
	}

	// Otherwise, search by name.
	channels, _, err := client.ListChannels("public_channel,private_channel")
	if err != nil {
		return "", err
	}
	for _, ch := range channels {
		if ch.Name == input {
			return ch.ID, nil
		}
	}
	return "", fmt.Errorf("channel %q not found", input)
}

func runHistory(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	channelID, err := resolveChannelID(client, args[0])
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

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "TIMESTAMP\tUSER\tTEXT")
	for _, msg := range allMsgs {
		text := msg.Text
		// Truncate long messages for table display.
		if len(text) > 80 {
			text = text[:77] + "..."
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", msg.TS, msg.User, text)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d message(s)\n", len(allMsgs))
	return nil
}