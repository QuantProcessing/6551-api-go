package opennews

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FlexString handles JSON values that may be a string, number, or array.
// The API returns Article.ID as a number and Coin.Match as either a string or array.
type FlexString string

// UnmarshalJSON implements json.Unmarshaler for FlexString.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	// Try string first
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	// Try number
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexString(n.String())
		return nil
	}
	// Try array of strings
	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil {
		*f = FlexString(strings.Join(arr, ","))
		return nil
	}
	// Fallback: use raw value as string
	*f = FlexString(string(data))
	return nil
}

// String returns the underlying string value.
func (f FlexString) String() string {
	return string(f)
}

// MarshalJSON implements json.Marshaler for FlexString.
func (f FlexString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(f))
}

// FlexInt64 handles JSON values that may be a number or a numeric string.
// The API sometimes returns timestamps as strings instead of numbers.
type FlexInt64 int64

// UnmarshalJSON implements json.Unmarshaler for FlexInt64.
func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	// Try number first
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexInt64(n)
		return nil
	}
	// Try string
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		var parsed int64
		if _, err := fmt.Sscanf(s, "%d", &parsed); err == nil {
			*f = FlexInt64(parsed)
			return nil
		}
	}
	*f = 0
	return nil
}

// Int64 returns the underlying int64 value.
func (f FlexInt64) Int64() int64 {
	return int64(f)
}

// Coin represents a cryptocurrency mentioned in a news article.
type Coin struct {
	Symbol     string     `json:"symbol"`
	MarketType string     `json:"market_type"`
	Match      FlexString `json:"match"`
}

// AIRating represents the AI analysis result for a news article.
type AIRating struct {
	Score     int    `json:"score"`
	Grade     string `json:"grade"`
	Signal    string `json:"signal"`    // "long", "short", "neutral"
	Status    string `json:"status"`    // "done", "pending", etc.
	Summary   string `json:"summary"`   // Chinese summary
	EnSummary string `json:"enSummary"` // English summary
}

// Article represents a single news article from the OpenNews API.
type Article struct {
	ID         FlexString `json:"id"`
	Text       string     `json:"text"`
	NewsType   string     `json:"newsType"`
	EngineType string     `json:"engineType"`
	Link       string     `json:"link"`
	Coins      []Coin     `json:"coins"`
	AIRating   *AIRating  `json:"aiRating,omitempty"`
	Timestamp  FlexInt64  `json:"ts"`
}

// IDString returns the article ID as a plain string, for convenience.
func (a Article) IDString() string {
	return fmt.Sprint(a.ID)
}

// Category represents a news source category within an engine.
type Category struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	EnName    string `json:"enName"`
	AIEnabled bool   `json:"aiEnabled"`
}

// Engine represents a top-level engine type with its sub-categories.
type Engine struct {
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	EnName        string     `json:"enName"`
	CategoryCount int        `json:"category_count"`
	Categories    []Category `json:"categories"`
}

// NewsType represents a flattened news type entry for filtering.
type NewsType struct {
	Code       string `json:"code"`
	EngineType string `json:"engineType"`
	Name       string `json:"name"`
}

// ----- Request / Response types -----

// SearchRequest is the body sent to POST /open/news_search.
type SearchRequest struct {
	Coins       []string              `json:"coins,omitempty"`
	Query       string                `json:"q,omitempty"`
	EngineTypes map[string][]string   `json:"engineTypes,omitempty"`
	HasCoin     bool                  `json:"hasCoin,omitempty"`
	Limit       int                   `json:"limit"`
	Page        int                   `json:"page"`
}

// searchResponse is the raw API response from /open/news_search.
type searchResponse struct {
	Data  []Article `json:"data"`
	Total int       `json:"total"`
}

// engineTreeResponse is the raw API response from /open/news_type.
type engineTreeResponse struct {
	Data []engineTreeEntry `json:"data"`
}

type engineTreeEntry struct {
	Code       string              `json:"code"`
	Name       string              `json:"name"`
	EnName     string              `json:"enName"`
	Categories []categoryTreeEntry `json:"categories"`
}

type categoryTreeEntry struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	EnName    string `json:"enName"`
	AIEnabled bool   `json:"aiEnabled"`
}

// ----- Result types -----

// NewsSourcesResult is the result of GetNewsSources.
type NewsSourcesResult struct {
	Engines     []Engine `json:"data"`
	EngineCount int      `json:"engine_count"`
}

// NewsTypesResult is the result of ListNewsTypes.
type NewsTypesResult struct {
	Types []NewsType `json:"data"`
	Count int        `json:"count"`
}

// NewsResult is the common result for news query methods.
type NewsResult struct {
	Articles []Article `json:"data"`
	Count    int       `json:"count"`
	Total    int       `json:"total"`
}

// ----- WebSocket types -----

// SubscribeOptions configures a WebSocket news subscription.
type SubscribeOptions struct {
	// WaitSeconds is how long to listen for news (1-30, default 10).
	WaitSeconds int
	// MaxItems is the maximum number of items to collect (1-20, default 5).
	MaxItems int
	// Coins filters by coin symbols, e.g. []string{"BTC", "ETH"}.
	Coins []string
	// EngineTypes filters by engine type, e.g. map[string][]string{"news": {"Bloomberg"}}.
	EngineTypes map[string][]string
	// HasCoin if true only receives news with coin tags.
	HasCoin bool
}

// wsRequest is a JSON-RPC request sent over WebSocket.
type wsRequest struct {
	Method string      `json:"method"`
	ID     string      `json:"id"`
	Params interface{} `json:"params,omitempty"`
}

// wsSubscribeParams are the parameters for news.subscribe.
type wsSubscribeParams struct {
	EngineTypes map[string][]string `json:"engineTypes,omitempty"`
	Coins       []string            `json:"coins,omitempty"`
	HasCoin     bool                `json:"hasCoin,omitempty"`
}
