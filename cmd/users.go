package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var usersCmd = &cobra.Command{
	Use:   "users",
	Short: "List workspace users (for resolving IDs to names)",
	Long: `Fetch all users in the workspace and display their IDs and display names.
Useful for resolving user IDs seen in messages and threads.`,
	Args: cobra.NoArgs,
	RunE: runUsers,
}

func init() {
	rootCmd.AddCommand(usersCmd)
}

func runUsers(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	names, err := client.ListUsers()
	if err != nil {
		return err
	}

	if flagJSON {
		type userEntry struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		var entries []userEntry
		for id, name := range names {
			entries = append(entries, userEntry{ID: id, Name: name})
		}
		b, _ := json.MarshalIndent(entries, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME")
	for id, name := range names {
		fmt.Fprintf(w, "%s\t%s\n", id, name)
	}
	w.Flush()
	fmt.Fprintf(os.Stderr, "\n%d user(s)\n", len(names))
	return nil
}