package cmd

import (
	"fmt"

	"github.com/alexismanuel/slacker/internal/slackclient"
)

// resolveChannelOrDMID resolves a channel name, channel ID, or @username to a Slack channel ID.
func resolveChannelOrDMID(client *slackclient.Client, input string) (string, error) {
	// If it looks like a channel/DM ID, return as-is.
	if len(input) > 0 && (input[0] == 'C' || input[0] == 'G' || input[0] == 'D') {
		return input, nil
	}

	// @username → open DM and return channel ID.
	if len(input) > 0 && input[0] == '@' {
		return resolveDMChannelID(client, input[1:])
	}

	// Search by channel name.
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

// resolveDMChannelID resolves a username to a DM channel ID.
func resolveDMChannelID(client *slackclient.Client, username string) (string, error) {
	users, err := client.ListUsers()
	if err != nil {
		return "", fmt.Errorf("list users: %w", err)
	}

	var userID string
	for id, name := range users {
		if name == username {
			userID = id
			break
		}
	}
	if userID == "" {
		return "", fmt.Errorf("user %q not found", username)
	}

	dm, err := client.OpenConversation(userID)
	if err != nil {
		return "", fmt.Errorf("open conversation: %w", err)
	}
	return dm.ID, nil
}