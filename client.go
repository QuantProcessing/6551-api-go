package opennews

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const maxRetries = 2

// Client is the OpenNews API client.
type Client struct {
	token      string
	baseURL    string
	wssURL     string
	httpClient *http.Client
	maxRows    int
}

// New creates a new OpenNews API client.
//
// token is your API token from https://6551.io/mcp.
func New(token string, opts ...Option) *Client {
	c := &Client{
		token:   token,
		baseURL: defaultBaseURL,
		wssURL:  defaultWSSURL,
		maxRows: defaultMaxRows,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	return c
}

// clampLimit clamps a user-supplied limit to [1, maxRows].
func (c *Client) clampLimit(limit int) int {
	if limit < 1 {
		limit = 1
	}
	if limit > c.maxRows {
		limit = c.maxRows
	}
	return limit
}

// ----- Internal HTTP helpers -----

func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		var reqBody io.Reader
		if body != nil {
			data, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("marshal request body: %w", err)
			}
			reqBody = bytes.NewReader(data)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue // retry on connection errors
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response: %w", err)
			continue
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}

		return respBody, nil
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", maxRetries+1, lastErr)
}

func (c *Client) getJSON(ctx context.Context, path string, result interface{}) error {
	data, err := c.doRequest(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, result)
}

func (c *Client) postJSON(ctx context.Context, path string, body, result interface{}) error {
	data, err := c.doRequest(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, result)
}

// searchNews is the internal method that calls POST /open/news_search.
func (c *Client) searchNews(ctx context.Context, req *SearchRequest) (*searchResponse, error) {
	var resp searchResponse
	if err := c.postJSON(ctx, "/open/news_search", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// getEngineTree calls GET /open/news_type.
func (c *Client) getEngineTree(ctx context.Context) (*engineTreeResponse, error) {
	var resp engineTreeResponse
	if err := c.getJSON(ctx, "/open/news_type", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// =====================================================================
// Public SDK Methods — maps 1:1 to MCP tools
// =====================================================================

// GetNewsSources returns all available news source categories and their metadata.
// Equivalent to MCP tool: get_news_sources.
func (c *Client) GetNewsSources(ctx context.Context) (*NewsSourcesResult, error) {
	tree, err := c.getEngineTree(ctx)
	if err != nil {
		return nil, err
	}

	engines := make([]Engine, 0, len(tree.Data))
	for _, e := range tree.Data {
		cats := make([]Category, 0, len(e.Categories))
		for _, cat := range e.Categories {
			cats = append(cats, Category{
				Code:      cat.Code,
				Name:      cat.Name,
				EnName:    cat.EnName,
				AIEnabled: cat.AIEnabled,
			})
		}
		engines = append(engines, Engine{
			Code:          e.Code,
			Name:          e.Name,
			EnName:        e.EnName,
			CategoryCount: len(cats),
			Categories:    cats,
		})
	}

	return &NewsSourcesResult{
		Engines:     engines,
		EngineCount: len(engines),
	}, nil
}

// ListNewsTypes returns a flat list of all available news type codes for filtering.
// Equivalent to MCP tool: list_news_types.
func (c *Client) ListNewsTypes(ctx context.Context) (*NewsTypesResult, error) {
	tree, err := c.getEngineTree(ctx)
	if err != nil {
		return nil, err
	}

	var types []NewsType
	for _, e := range tree.Data {
		for _, cat := range e.Categories {
			name := cat.EnName
			if name == "" {
				name = cat.Name
			}
			types = append(types, NewsType{
				Code:       cat.Code,
				EngineType: e.Code,
				Name:       name,
			})
		}
	}

	return &NewsTypesResult{
		Types: types,
		Count: len(types),
	}, nil
}

// GetLatestNews returns the most recent news articles, newest first.
// Equivalent to MCP tool: get_latest_news.
func (c *Client) GetLatestNews(ctx context.Context, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	resp, err := c.searchNews(ctx, &SearchRequest{Limit: limit, Page: 1})
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > limit {
		data = data[:limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// SearchNews searches news by keyword in text content.
// Equivalent to MCP tool: search_news.
func (c *Client) SearchNews(ctx context.Context, keyword string, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	resp, err := c.searchNews(ctx, &SearchRequest{
		Query: keyword,
		Limit: limit,
		Page:  1,
	})
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > limit {
		data = data[:limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// SearchNewsByCoin searches news related to a specific coin/token.
// Equivalent to MCP tool: search_news_by_coin.
func (c *Client) SearchNewsByCoin(ctx context.Context, coin string, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	resp, err := c.searchNews(ctx, &SearchRequest{
		Coins: []string{coin},
		Limit: limit,
		Page:  1,
	})
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > limit {
		data = data[:limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// GetNewsBySource returns news from a specific source.
// Equivalent to MCP tool: get_news_by_source.
func (c *Client) GetNewsBySource(ctx context.Context, engineType, newsType string, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	resp, err := c.searchNews(ctx, &SearchRequest{
		EngineTypes: map[string][]string{engineType: {newsType}},
		Limit:       limit,
		Page:        1,
	})
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > limit {
		data = data[:limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// GetNewsByEngine returns news filtered by engine type.
// Equivalent to MCP tool: get_news_by_engine.
func (c *Client) GetNewsByEngine(ctx context.Context, engineType string, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	resp, err := c.searchNews(ctx, &SearchRequest{
		EngineTypes: map[string][]string{engineType: {}},
		Limit:       limit,
		Page:        1,
	})
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > limit {
		data = data[:limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// SearchNewsAdvanced performs an advanced search with multiple filters.
// Equivalent to MCP tool: search_news_advanced.
func (c *Client) SearchNewsAdvanced(ctx context.Context, req *SearchRequest) (*NewsResult, error) {
	req.Limit = c.clampLimit(req.Limit)
	if req.Page < 1 {
		req.Page = 1
	}
	resp, err := c.searchNews(ctx, req)
	if err != nil {
		return nil, err
	}
	data := resp.Data
	if len(data) > req.Limit {
		data = data[:req.Limit]
	}
	return &NewsResult{Articles: data, Count: len(data), Total: resp.Total}, nil
}

// GetHighScoreNews returns news with AI score >= minScore, sorted by score descending.
// Equivalent to MCP tool: get_high_score_news.
func (c *Client) GetHighScoreNews(ctx context.Context, minScore, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	fetchLimit := limit * 3
	if fetchLimit > c.maxRows {
		fetchLimit = c.maxRows
	}

	resp, err := c.searchNews(ctx, &SearchRequest{Limit: fetchLimit, Page: 1})
	if err != nil {
		return nil, err
	}

	// Client-side filter by score
	var filtered []Article
	for _, a := range resp.Data {
		if a.AIRating != nil && a.AIRating.Score >= minScore {
			filtered = append(filtered, a)
		}
	}

	// Sort by score descending
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].AIRating.Score > filtered[j].AIRating.Score
	})

	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return &NewsResult{Articles: filtered, Count: len(filtered), Total: resp.Total}, nil
}

// GetNewsBySignal returns news filtered by trading signal type.
// Equivalent to MCP tool: get_news_by_signal.
//
// signal should be "long", "short", or "neutral".
func (c *Client) GetNewsBySignal(ctx context.Context, signal string, limit int) (*NewsResult, error) {
	limit = c.clampLimit(limit)
	fetchLimit := limit * 3
	if fetchLimit > c.maxRows {
		fetchLimit = c.maxRows
	}

	resp, err := c.searchNews(ctx, &SearchRequest{Limit: fetchLimit, Page: 1})
	if err != nil {
		return nil, err
	}

	// Client-side filter by signal
	var filtered []Article
	for _, a := range resp.Data {
		if a.AIRating != nil && a.AIRating.Signal == signal && a.AIRating.Status == "done" {
			filtered = append(filtered, a)
		}
	}

	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return &NewsResult{Articles: filtered, Count: len(filtered), Total: resp.Total}, nil
}
