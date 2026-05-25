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

var (
	channelsPrivate bool
	channelsAll     bool
)

var channelsCmd = &cobra.Command{
	Use:   "channels",
	Short: "List Slack channels",
	Long: `List channels visible to your Slack desktop session.

By default shows public channels you are a member of. Use flags to include
private channels or show all channels regardless of membership.`,
	Args: cobra.NoArgs,
	RunE: runChannels,
}

func init() {
	channelsCmd.Flags().BoolVar(&channelsPrivate, "private", false, "include private channels")
	channelsCmd.Flags().BoolVar(&channelsAll, "all", false, "show all channels (including non-member)")
	rootCmd.AddCommand(channelsCmd)
}

func newClient() (*slackclient.Client, error) {
	creds, err := auth.ReadCredentials()
	if err != nil {
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	return slackclient.New(creds.XoxcToken, auth.FormatDCookie(creds.DCookie)), nil
}

func runChannels(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	types := "public_channel"
	if channelsPrivate {
		types = "public_channel,private_channel"
	}

	channels, _, err := client.ListChannels(types)
	if err != nil {
		return err
	}

	// Filter non-member channels unless --all.
	if !channelsAll {
		var filtered []slackclient.Channel
		for _, ch := range channels {
			if ch.IsMember {
				filtered = append(filtered, ch)
			}
		}
		channels = filtered
	}

	if flagJSON {
		out, _ := json.MarshalIndent(channels, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tPRIVATE\tARCHIVED\tMEMBERS")
	for _, ch := range channels {
		private := "no"
		if ch.IsPrivate {
			private = "yes"
		}
		archived := "no"
		if ch.IsArchived {
			archived = "yes"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", ch.ID, ch.Name, private, archived, ch.NumMembers)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d channel(s)\n", len(channels))
	return nil
}