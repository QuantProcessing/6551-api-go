package twitter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://ai.6551.io"
	maxRetries     = 2
)

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// Client is the OpenTwitter API client.
type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

// New creates a new OpenTwitter API client.
//
// token is your API token from https://6551.io/mcp.
// Accepts the same token as OpenNews (TWITTER_TOKEN or OPENNEWS_TOKEN).
func New(token string, opts ...Option) *Client {
	c := &Client{
		token:   token,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ----- Internal HTTP helpers -----

func (c *Client) doPost(ctx context.Context, path string, body, result interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response: %w", err)
			continue
		}

		if resp.StatusCode >= 400 {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}

		return json.Unmarshal(respBody, result)
	}

	return fmt.Errorf("request failed after %d retries: %w", maxRetries+1, lastErr)
}

func clampLimit(limit, max int) int {
	if limit < 1 {
		limit = 1
	}
	if limit > max {
		limit = max
	}
	return limit
}

// =====================================================================
// Public SDK Methods — maps 1:1 to MCP tools
// =====================================================================

// GetUser returns Twitter user profile information by username.
// Equivalent to MCP tool: get_twitter_user.
func (c *Client) GetUser(ctx context.Context, username string) (*User, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_user_info", map[string]string{"username": username}, &resp); err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(resp.Data, &user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, nil
}

// GetUserByID returns Twitter user profile information by user ID.
// Equivalent to MCP tool: get_twitter_user_by_id.
func (c *Client) GetUserByID(ctx context.Context, userID string) (*User, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_user_by_id", map[string]string{"userId": userID}, &resp); err != nil {
		return nil, err
	}
	var user User
	if err := json.Unmarshal(resp.Data, &user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &user, nil
}

// GetUserTweets returns recent tweets from a specific user.
// Equivalent to MCP tool: get_twitter_user_tweets.
func (c *Client) GetUserTweets(ctx context.Context, username string, limit int, includeReplies, includeRetweets bool) ([]Tweet, error) {
	limit = clampLimit(limit, 100)
	body := UserTweetsRequest{
		Username:        username,
		MaxResults:      limit,
		Product:         "Latest",
		IncludeReplies:  includeReplies,
		IncludeRetweets: includeRetweets,
	}
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_user_tweets", body, &resp); err != nil {
		return nil, err
	}
	var tweets []Tweet
	if err := json.Unmarshal(resp.Data, &tweets); err != nil {
		return nil, fmt.Errorf("unmarshal tweets: %w", err)
	}
	return tweets, nil
}

// SearchTwitter searches for tweets matching criteria.
// Equivalent to MCP tool: search_twitter.
func (c *Client) SearchTwitter(ctx context.Context, req *SearchRequest) ([]Tweet, error) {
	if req.Limit == 0 {
		req.Limit = 20
	}
	req.Limit = clampLimit(req.Limit, 100)

	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_search", req, &resp); err != nil {
		return nil, err
	}
	var tweets []Tweet
	if err := json.Unmarshal(resp.Data, &tweets); err != nil {
		return nil, fmt.Errorf("unmarshal tweets: %w", err)
	}
	return tweets, nil
}

// SearchTwitterAdvanced performs advanced search with multiple filters.
// Equivalent to MCP tool: search_twitter_advanced.
func (c *Client) SearchTwitterAdvanced(ctx context.Context, req *AdvancedSearchRequest) ([]Tweet, error) {
	if req.Limit == 0 {
		req.Limit = 20
	}
	req.Limit = clampLimit(req.Limit, 100)
	if req.Product == "" {
		req.Product = "Top"
	}

	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_search", req, &resp); err != nil {
		return nil, err
	}
	var tweets []Tweet
	if err := json.Unmarshal(resp.Data, &tweets); err != nil {
		return nil, fmt.Errorf("unmarshal tweets: %w", err)
	}
	return tweets, nil
}

// GetFollowerEvents returns follow/unfollow events for a user.
// Equivalent to MCP tool: get_twitter_follower_events.
func (c *Client) GetFollowerEvents(ctx context.Context, username string, isFollow bool, limit int) ([]FollowerEvent, error) {
	limit = clampLimit(limit, 100)
	body := map[string]interface{}{
		"username":   username,
		"isFollow":   isFollow,
		"maxResults": limit,
	}
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_follower_events", body, &resp); err != nil {
		return nil, err
	}
	var events []FollowerEvent
	if err := json.Unmarshal(resp.Data, &events); err != nil {
		return nil, fmt.Errorf("unmarshal follower events: %w", err)
	}
	return events, nil
}

// GetDeletedTweets returns deleted tweets from a user.
// Equivalent to MCP tool: get_twitter_deleted_tweets.
func (c *Client) GetDeletedTweets(ctx context.Context, username string, limit int) ([]Tweet, error) {
	limit = clampLimit(limit, 100)
	body := map[string]interface{}{
		"username":   username,
		"maxResults": limit,
	}
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_deleted_tweets", body, &resp); err != nil {
		return nil, err
	}
	var tweets []Tweet
	if err := json.Unmarshal(resp.Data, &tweets); err != nil {
		return nil, fmt.Errorf("unmarshal tweets: %w", err)
	}
	return tweets, nil
}

// GetKOLFollowers returns KOL (Key Opinion Leader) followers for a user.
// Equivalent to MCP tool: get_twitter_kol_followers.
func (c *Client) GetKOLFollowers(ctx context.Context, username string) (json.RawMessage, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_kol_followers", map[string]string{"username": username}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetArticleByID returns a Twitter article by its ID.
// Equivalent to MCP tool: get_twitter_article_by_id.
func (c *Client) GetArticleByID(ctx context.Context, articleID string) (json.RawMessage, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_article_by_id", map[string]string{"id": articleID}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetWatch returns all Twitter monitoring users for the current user.
// Equivalent to MCP tool: get_twitter_watch.
func (c *Client) GetWatch(ctx context.Context) ([]WatchItem, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_watch", map[string]string{}, &resp); err != nil {
		return nil, err
	}
	var items []WatchItem
	if err := json.Unmarshal(resp.Data, &items); err != nil {
		return nil, fmt.Errorf("unmarshal watch items: %w", err)
	}
	return items, nil
}

// AddWatch adds a Twitter user to the monitoring list.
// Equivalent to MCP tool: add_twitter_watch.
func (c *Client) AddWatch(ctx context.Context, username string) (json.RawMessage, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_watch_add", map[string]string{"username": username}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// DeleteWatch removes a Twitter user from the monitoring list.
// Equivalent to MCP tool: delete_twitter_watch.
func (c *Client) DeleteWatch(ctx context.Context, watchID int) (json.RawMessage, error) {
	var resp apiResponse
	if err := c.doPost(ctx, "/open/twitter_watch_delete", map[string]int{"id": watchID}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
