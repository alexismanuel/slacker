// Package slackclient provides a read-only HTTP client for the Slack API that supports
// xoxc- token + d= cookie authentication (Slack Desktop session tokens).
//
// This package intentionally only implements read endpoints (list, history, search).
// Write operations (post, update, delete, upload, react) are out of scope — slacker
// is a read-only tool by design.
package slackclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Client wraps the Slack Web API with xoxc + d-cookie auth.
type Client struct {
	xoxc    string
	dCookie string
	baseURL  string
	http     *http.Client
}

// New creates a Slack API client.
func New(xoxcToken, dCookie string) *Client {
	return &Client{
		xoxc:    xoxcToken,
		dCookie: dCookie,
		baseURL:  "https://slack.com/api/",
		http:     &http.Client{},
	}
}

// WithHTTPClient sets a custom HTTP client (for testing).
func (c *Client) WithHTTPClient(hc *http.Client) *Client {
	c.http = hc
	return c
}

func (c *Client) do(method string, params url.Values) ([]byte, error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("token", c.xoxc)

	req, err := http.NewRequest(method, c.baseURL+method, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+c.xoxc)
	req.Header.Set("Cookie", "d="+c.dCookie)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func (c *Client) get(method string, params url.Values) ([]byte, error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("token", c.xoxc)

	u := c.baseURL + method + "?" + params.Encode()
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.xoxc)
	req.Header.Set("Cookie", "d="+c.dCookie)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// AuthTest verifies the token is valid.
func (c *Client) AuthTest() (*AuthTestResponse, error) {
	body, err := c.get("auth.test", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		AuthTestResponse
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("auth.test: %s", result.Error)
	}
	return &result.AuthTestResponse, nil
}

// AuthTestResponse is the response from auth.test.
type AuthTestResponse struct {
	URL          string `json:"url"`
	Team         string `json:"team"`
	User         string `json:"user"`
	TeamID       string `json:"team_id"`
	UserID       string `json:"user_id"`
	EnterpriseID string `json:"enterprise_id,omitempty"`
	IsEnterprise bool   `json:"is_enterprise_install"`
}

// Channel represents a Slack channel.
type Channel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	IsPrivate   bool   `json:"is_private"`
	IsArchived  bool   `json:"is_archived"`
	IsGeneral   bool   `json:"is_general"`
	IsMember    bool   `json:"is_member"`
	NumMembers  int    `json:"num_members"`
	Topic       TextItem `json:"topic"`
	Purpose     TextItem `json:"purpose"`
}

// TextItem is a Slack text item (for topic/purpose).
type TextItem struct {
	Value string `json:"value"`
}

// ListChannels lists all channels the user can see.
func (c *Client) ListChannels(types string) ([]Channel, string, error) {
	if types == "" {
		types = "public_channel,private_channel"
	}
	params := url.Values{
		"limit": {"200"},
		"types": {types},
	}

	var allChannels []Channel
	cursor := ""

	for {
		p := url.Values{}
		for k, v := range params {
			p[k] = v
		}
		if cursor != "" {
			p.Set("cursor", cursor)
		}

		body, err := c.get("conversations.list", p)
		if err != nil {
			return nil, "", err
		}

		var result struct {
			OK       bool      `json:"ok"`
			Error    string    `json:"error"`
			Channels []Channel `json:"channels"`
			ResponseMetadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, "", err
		}
		if !result.OK {
			return nil, "", fmt.Errorf("conversations.list: %s", result.Error)
		}

		allChannels = append(allChannels, result.Channels...)
		cursor = result.ResponseMetadata.NextCursor
		if cursor == "" {
			break
		}
	}

	return allChannels, cursor, nil
}

// Message represents a Slack message.
type Message struct {
	Type        string `json:"type"`
	User        string `json:"user"`
	Text        string `json:"text"`
	TS          string `json:"ts"`
	ThreadTS    string `json:"thread_ts"`
	SubType     string `json:"subtype"`
	ReplyCount  int    `json:"reply_count"`
	IsLocked    bool   `json:"is_locked"`
	ClientMsgID  string `json:"client_msg_id,omitempty"`
}

// ChannelHistory fetches messages from a channel.
func (c *Client) ChannelHistory(channelID string, limit int, cursor string) ([]Message, string, error) {
	if limit <= 0 {
		limit = 100
	}
	params := url.Values{
		"channel": {channelID},
		"limit":   {strconv.Itoa(limit)},
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}

	body, err := c.get("conversations.history", params)
	if err != nil {
		return nil, "", err
	}

	var result struct {
		OK              bool      `json:"ok"`
		Error           string    `json:"error"`
		Messages        []Message `json:"messages"`
		ResponseMetadata struct {
			NextCursor string `json:"next_cursor"`
		} `json:"response_metadata"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", err
	}
	if !result.OK {
		return nil, "", fmt.Errorf("conversations.history: %s", result.Error)
	}
	return result.Messages, result.ResponseMetadata.NextCursor, nil
}

// ThreadReplies fetches replies in a thread.
func (c *Client) ThreadReplies(channelID, threadTS string, limit int, cursor string) ([]Message, string, error) {
	if limit <= 0 {
		limit = 100
	}
	params := url.Values{
		"channel": {channelID},
		"ts":      {threadTS},
		"limit":   {strconv.Itoa(limit)},
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}

	body, err := c.get("conversations.replies", params)
	if err != nil {
		return nil, "", err
	}

	var result struct {
		OK              bool      `json:"ok"`
		Error           string    `json:"error"`
		Messages        []Message `json:"messages"`
		ResponseMetadata struct {
			NextCursor string `json:"next_cursor"`
		} `json:"response_metadata"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", err
	}
	if !result.OK {
		return nil, "", fmt.Errorf("conversations.replies: %s", result.Error)
	}
	return result.Messages, result.ResponseMetadata.NextCursor, nil
}

// SearchResult represents a message from search.messages.
type SearchResult struct {
	Type      string `json:"type"`
	User      string `json:"user"`
	Text      string `json:"text"`
	TS        string `json:"ts"`
	Channel   struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"channel"`
	PreviousMessage *SearchResult `json:"previous_message,omitempty"`
}

// SearchResponse is the response from search.messages.
type SearchResponse struct {
	Total      int            `json:"total"`
	Messages   []SearchResult `json:"matches"`
	NextCursor string         `json:"-"`
}

// SearchMessages searches Slack messages.
func (c *Client) SearchMessages(query string, count int, page int) (*SearchResponse, error) {
	if count <= 0 {
		count = 20
	}
	params := url.Values{
		"query": {query},
		"count": {strconv.Itoa(count)},
	}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}

	body, err := c.get("search.messages", params)
	if err != nil {
		return nil, err
	}

	var result struct {
		OK    bool `json:"ok"`
		Error string `json:"error"`
		Messages struct {
			Total   int            `json:"total"`
			Matches []SearchResult `json:"matches"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("search.messages: %s", result.Error)
	}

	return &SearchResponse{
		Total:    result.Messages.Total,
		Messages: result.Messages.Matches,
	}, nil
}

// DMChannel represents a direct message channel.
type DMChannel struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	IsIM    bool   `json:"is_im"`
	IsMPIM  bool   `json:"is_mpim"`
	Created JSONInt `json:"created"`
}

// JSONInt handles JSON numbers that may be int or float.
type JSONInt int

func (ji *JSONInt) UnmarshalJSON(b []byte) error {
	var v json.Number
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	i, err := v.Int64()
	if err != nil {
		var f float64
		if f, err = v.Float64(); err != nil {
			return err
		}
		i = int64(f)
	}
	*ji = JSONInt(i)
	return nil
}

// ChannelInfo fetches detailed info about a single channel.
func (c *Client) ChannelInfo(channelID string) (*ChannelInfoResponse, error) {
	params := url.Values{
		"channel": {channelID},
	}

	body, err := c.get("conversations.info", params)
	if err != nil {
		return nil, err
	}

	var result struct {
		OK       bool   `json:"ok"`
		Error    string `json:"error"`
		Channel  ChannelInfoResponse `json:"channel"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("conversations.info: %s", result.Error)
	}
	return &result.Channel, nil
}

// ChannelInfoResponse holds the full channel info from conversations.info.
type ChannelInfoResponse struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	IsPrivate     bool     `json:"is_private"`
	IsArchived    bool     `json:"is_archived"`
	IsGeneral     bool     `json:"is_general"`
	IsMember      bool     `json:"is_member"`
	IsShared      bool     `json:"is_shared"`
	IsIM          bool     `json:"is_im"`
	IsMPIM        bool     `json:"is_mpim"`
	IsGroup       bool     `json:"is_group"`
	IsChannel     bool     `json:"is_channel"`
	IsOpen        bool     `json:"is_open"`
	NumMembers    int      `json:"num_members"`
	Created       JSONInt  `json:"created"`
	Creator       string   `json:"creator"`
	NameNormalized string  `json:"name_normalized"`
	Topic         TextItem `json:"topic"`
	Purpose       TextItem `json:"purpose"`
}

// OpenConversation opens (or retrieves) a conversation with a user.
// Returns the channel ID for the DM.
func (c *Client) OpenConversation(users string) (*DMChannel, error) {
	params := url.Values{
		"users":  {users},
		"return_im": {"true"},
	}

	body, err := c.get("conversations.open", params)
	if err != nil {
		return nil, err
	}

	var result struct {
		OK       bool   `json:"ok"`
		Error    string `json:"error"`
		Channel  DMChannel `json:"channel"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("conversations.open: %s", result.Error)
	}
	return &result.Channel, nil
}

// ListDMs lists IM and MPIM conversations.
func (c *Client) ListDMs(types string) ([]DMChannel, error) {
	if types == "" {
		types = "im,mpim"
	}
	params := url.Values{
		"limit": {"200"},
		"types": {types},
	}

	var all []DMChannel
	cursor := ""

	for {
		p := url.Values{}
		for k, v := range params {
			p[k] = v
		}
		if cursor != "" {
			p.Set("cursor", cursor)
		}

		body, err := c.get("conversations.list", p)
		if err != nil {
			return nil, err
		}

		var result struct {
			OK       bool        `json:"ok"`
			Error    string      `json:"error"`
			Channels []DMChannel `json:"channels"`
			ResponseMetadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		if !result.OK {
			return nil, fmt.Errorf("conversations.list: %s", result.Error)
		}

		all = append(all, result.Channels...)
		cursor = result.ResponseMetadata.NextCursor
		if cursor == "" {
			break
		}
	}

	return all, nil
}

// User represents a Slack user profile.
type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RealName    string `json:"real_name"`
	DisplayName string `json:"profile_display_name"`
	IsBot       bool   `json:"is_bot"`
	Deleted     bool   `json:"deleted"`
	Profile     struct {
		DisplayName string `json:"display_name"`
		RealName    string `json:"real_name"`
	} `json:"profile"`
}

// UserMap is a lookup from user ID to display name.
type UserMap map[string]string

// ListUsers fetches all users and returns a map of user ID -> display name.
func (c *Client) ListUsers() (UserMap, error) {
	users, err := c.listUsersAll()
	if err != nil {
		return nil, err
	}

	m := make(UserMap, len(users))
	for _, u := range users {
		name := u.Profile.DisplayName
		if name == "" {
			name = u.Profile.RealName
		}
		if name == "" {
			name = u.RealName
		}
		if name == "" {
			name = u.Name
		}
		m[u.ID] = name
	}
	return m, nil
}

func (c *Client) listUsersAll() ([]User, error) {
	var all []User
	cursor := ""

	for {
		params := url.Values{
			"limit": {"200"},
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}

		body, err := c.get("users.list", params)
		if err != nil {
			return nil, err
		}

		var result struct {
			OK       bool   `json:"ok"`
			Error    string `json:"error"`
			Members  []User `json:"members"`
			ResponseMetadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		if !result.OK {
			return nil, fmt.Errorf("users.list: %s", result.Error)
		}

		all = append(all, result.Members...)
		cursor = result.ResponseMetadata.NextCursor
		if cursor == "" {
			break
		}
	}

	return all, nil
}