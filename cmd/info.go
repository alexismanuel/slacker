package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <channel-id-or-name | @username>",
	Short: "Show detailed info about a channel or DM",
	Long: `Show metadata for a Slack channel or DM conversation.

Accepts a channel ID (C..., G..., D...), a channel name, or a @username
to open and display DM channel info.`,
	Args: cobra.ExactArgs(1),
	RunE: runInfo,
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

func runInfo(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	channelID, err := resolveChannelOrDMID(client, args[0])
	if err != nil {
		return err
	}

	info, err := client.ChannelInfo(channelID)
	if err != nil {
		return err
	}

	if flagJSON {
		out, _ := json.MarshalIndent(info, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)

	fmt.Fprintf(w, "ID:\t%s\n", info.ID)
	fmt.Fprintf(w, "Name:\t%s\n", info.NameNormalized)
	if info.IsIM {
		fmt.Fprintf(w, "Type:\tDM\n")
	} else if info.IsMPIM {
		fmt.Fprintf(w, "Type:\tGroup DM\n")
	} else if info.IsPrivate {
		fmt.Fprintf(w, "Type:\tPrivate channel\n")
	} else {
		fmt.Fprintf(w, "Type:\tPublic channel\n")
	}
	fmt.Fprintf(w, "Archived:\t%v\n", info.IsArchived)
	fmt.Fprintf(w, "Member:\t%v\n", info.IsMember)
	if !info.IsIM {
		fmt.Fprintf(w, "Members:\t%d\n", info.NumMembers)
	}
	if info.Creator != "" {
		fmt.Fprintf(w, "Created by:\t%s\n", info.Creator)
	}
	if info.Created != 0 {
		fmt.Fprintf(w, "Created at:\t%s\n", time.Unix(int64(info.Created), 0).UTC().Format(time.RFC3339))
	}
	if info.Topic.Value != "" {
		fmt.Fprintf(w, "Topic:\t%s\n", info.Topic.Value)
	}
	if info.Purpose.Value != "" {
		fmt.Fprintf(w, "Purpose:\t%s\n", info.Purpose.Value)
	}

	w.Flush()
	return nil
}