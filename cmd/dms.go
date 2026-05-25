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
	dmAll bool
)

var dmsCmd = &cobra.Command{
	Use:   "dms",
	Short: "List DM and group DM conversations",
	Long: `List your direct message (IM) and group DM (MPIM) conversations.

By default shows only IMs. Use --all to include MPIMs (group DMs).

Resolves user IDs to display names automatically.`,
	Args: cobra.NoArgs,
	RunE: runDMs,
}

func init() {
	dmsCmd.Flags().BoolVar(&dmAll, "all", false, "include MPIMs (group DMs)")
	rootCmd.AddCommand(dmsCmd)
}

func runDMs(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	types := "im"
	if dmAll {
		types = "im,mpim"
	}

	dms, err := client.ListDMs(types)
	if err != nil {
		return err
	}

	// Resolve user IDs to names.
	names, err := client.ListUsers()
	if err != nil {
		// Fall back to showing raw IDs if user lookup fails.
		names = make(slackclient.UserMap)
	}

	if flagJSON {
		type dmDisplay struct {
			ID       string `json:"id"`
			Type     string `json:"type"`
			User     string `json:"user_id"`
			UserName string `json:"user_name,omitempty"`
		}
		var out []dmDisplay
		for _, dm := range dms {
			d := dmDisplay{
				ID:   dm.ID,
				User: dm.User,
			}
			if dm.IsMPIM {
				d.Type = "mpim"
			} else {
				d.Type = "im"
			}
			if n, ok := names[dm.User]; ok {
				d.UserName = n
			}
			out = append(out, d)
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTYPE\tNAME")
	for _, dm := range dms {
		typ := "IM"
		if dm.IsMPIM {
			typ = "MPIM"
		}
		name := dm.User
		if n, ok := names[dm.User]; ok {
			name = n
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", dm.ID, typ, name)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d conversation(s)\n", len(dms))
	return nil
}