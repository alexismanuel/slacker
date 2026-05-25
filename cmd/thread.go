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
	threadLimit int
)

var threadCmd = &cobra.Command{
	Use:   "thread <channel-id-or-name | @username> <thread-ts>",
	Short: "Fetch replies in a thread",
	Long: `Fetch all replies in a Slack thread.

Provide the channel (ID, name, or @username) and the parent message timestamp (e.g. 1779111699.093499).`,
	Args: cobra.ExactArgs(2),
	RunE: runThread,
}

func init() {
	threadCmd.Flags().IntVar(&threadLimit, "limit", 100, "max replies to fetch")
	rootCmd.AddCommand(threadCmd)
}

func runThread(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	channelID, err := resolveChannelOrDMID(client, args[0])
	if err != nil {
		return err
	}
	threadTS := args[1]

	var allMsgs []slackclient.Message
	cursor := ""
	fetched := 0

	for fetched < threadLimit {
		remaining := threadLimit - fetched
		if remaining > 200 {
			remaining = 200
		}

		msgs, next, err := client.ThreadReplies(channelID, threadTS, remaining, cursor)
		if err != nil {
			return err
		}

		allMsgs = append(allMsgs, msgs...)
		fetched += len(msgs)

		if next == "" || fetched >= threadLimit {
			break
		}
		cursor = next
	}

	if len(allMsgs) > threadLimit {
		allMsgs = allMsgs[:threadLimit]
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
		if len(text) > 80 {
			text = text[:77] + "..."
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", msg.TS, msg.User, text)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d message(s)\n", len(allMsgs))
	return nil
}