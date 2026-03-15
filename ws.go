package opennews

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"nhooyr.io/websocket"
)

// SubscribeLatestNews connects to the WebSocket feed, subscribes with optional
// filters, and collects incoming news items for the specified duration.
//
// It returns a slice of Articles collected during the subscription window.
// Equivalent to MCP tool: subscribe_latest_news.
func (c *Client) SubscribeLatestNews(ctx context.Context, opts *SubscribeOptions) ([]Article, error) {
	if opts == nil {
		opts = &SubscribeOptions{}
	}

	// Clamp parameters
	waitSec := opts.WaitSeconds
	if waitSec < 1 {
		waitSec = 10
	}
	if waitSec > 30 {
		waitSec = 30
	}
	maxItems := opts.MaxItems
	if maxItems < 1 {
		maxItems = 5
	}
	if maxItems > 20 {
		maxItems = 20
	}

	// Connect
	wsURL := fmt.Sprintf("%s?token=%s", c.wssURL, c.token)
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("websocket dial: %w", err)
	}
	defer conn.CloseNow()

	// Subscribe
	reqID := fmt.Sprintf("req_%d_%d", nextWSID(), time.Now().Unix())
	params := wsSubscribeParams{
		EngineTypes: opts.EngineTypes,
		Coins:       opts.Coins,
		HasCoin:     opts.HasCoin,
	}
	subMsg := wsRequest{
		Method: "news.subscribe",
		ID:     reqID,
		Params: params,
	}

	data, err := json.Marshal(subMsg)
	if err != nil {
		return nil, fmt.Errorf("marshal subscribe: %w", err)
	}
	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return nil, fmt.Errorf("send subscribe: %w", err)
	}

	// Read subscription confirmation
	_, _, err = conn.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("read subscribe response: %w", err)
	}

	// Collect news
	timeout := time.Duration(waitSec) * time.Second
	var items []Article

	for len(items) < maxItems {
		readCtx, cancel := context.WithTimeout(ctx, timeout)
		_, msgData, err := conn.Read(readCtx)
		cancel()
		if err != nil {
			break // timeout or connection closed
		}

		var article Article
		if err := json.Unmarshal(msgData, &article); err != nil {
			// Try parsing as JSON-RPC notification
			var notification struct {
				Params Article `json:"params"`
			}
			if err2 := json.Unmarshal(msgData, &notification); err2 == nil && notification.Params.ID != "" {
				article = notification.Params
			} else {
				continue // skip unparseable messages
			}
		}

		if article.ID != "" {
			items = append(items, article)
		}
	}

	// Graceful close
	conn.Close(websocket.StatusNormalClosure, "done")

	return items, nil
}

// wsIDCounter provides unique request IDs.
var wsIDCounter int64

func nextWSID() int64 {
	return atomic.AddInt64(&wsIDCounter, 1)
}
