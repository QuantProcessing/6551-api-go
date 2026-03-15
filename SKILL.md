---
name: 6551-api-go
description: "Go SDK for 6551.io platform — OpenNews (72+ real-time crypto news sources, AI ratings, trading signals, WebSocket subscriptions) + OpenTwitter (user profiles, tweet search, deleted tweets, KOL tracking, follower events, account monitoring). Full coverage of all 23 MCP tools."

user-invocable: true
metadata:
  openclaw:
    requires:
      env:
        - OPENNEWS_TOKEN
      bins:
        - go
    primaryEnv: OPENNEWS_TOKEN
    emoji: "\U0001F4F0"
    install:
      - id: go
        kind: manual
        label: Go (1.21+)
    os:
      - darwin
      - linux
      - win32
  version: 1.0.0
---

# 6551 API Go SDK Skill

Go SDK for the [6551.io](https://6551.io) platform, providing typed Go methods for all **23 MCP tools** across two services:
- **OpenNews** — 72+ real-time crypto & financial news sources with AI analysis
- **OpenTwitter** — Twitter/X data: profiles, tweets, followers, KOL tracking

**Get your token**: https://6551.io/mcp

Module: `github.com/QuantProcessing/6551-api-go`

## How to Use This Library

When the user wants to integrate 6551.io news or Twitter data into their Go project, follow these steps:

### Step 1: Add the dependency

```bash
go get github.com/QuantProcessing/6551-api-go
```

### Step 2: Import the packages

```go
// For OpenNews (crypto news, AI ratings, trading signals)
import opennews "github.com/QuantProcessing/6551-api-go"

// For OpenTwitter (user profiles, tweets, followers, KOL tracking)
import "github.com/QuantProcessing/6551-api-go/twitter"

// Import both if needed
import (
	opennews "github.com/QuantProcessing/6551-api-go"
	"github.com/QuantProcessing/6551-api-go/twitter"
)
```

### Step 3: Create a client

Both clients use Bearer token auth. The same token works for both services:

```go
// From environment variable
token := os.Getenv("OPENNEWS_TOKEN")

// OpenNews client
newsClient := opennews.New(token)

// OpenTwitter client
twitterClient := twitter.New(token)
```

### Step 4: Ensure OPENNEWS_TOKEN is configured

The user must set the `OPENNEWS_TOKEN` environment variable with a token from https://6551.io/mcp.

---

## OpenNews — Quick Reference

### Client

```go
client := opennews.New(token,
	opennews.WithBaseURL("https://ai.6551.io"),   // default
	opennews.WithWSSURL("wss://ai.6551.io/open/news_wss"), // default
	opennews.WithMaxRows(100),                     // default
	opennews.WithHTTPClient(customHTTPClient),
)
```

### Methods (11 total)

| Method | Description |
|--------|-------------|
| `GetNewsSources(ctx)` | Get all news source categories (72+ across 5 engines) |
| `ListNewsTypes(ctx)` | Flat list of news type codes for filtering |
| `GetLatestNews(ctx, limit)` | Most recent news, newest first |
| `SearchNews(ctx, keyword, limit)` | Full-text keyword search |
| `SearchNewsByCoin(ctx, coin, limit)` | Filter by coin symbol (BTC, ETH, etc.) |
| `GetNewsBySource(ctx, engineType, newsType, limit)` | Specific source (e.g. "news"+"Bloomberg") |
| `GetNewsByEngine(ctx, engineType, limit)` | Engine type: news/listing/onchain/meme/market |
| `SearchNewsAdvanced(ctx, *SearchRequest)` | Combined filters: coins + keyword + engines + hasCoin |
| `GetHighScoreNews(ctx, minScore, limit)` | AI score ≥ threshold, sorted desc |
| `GetNewsBySignal(ctx, signal, limit)` | Signal: "long" / "short" / "neutral" |
| `SubscribeLatestNews(ctx, *SubscribeOptions)` | WebSocket real-time subscription |

### Key Types

> **Note**: `FlexString` and `FlexInt64` are custom types that handle API responses returning mixed types (string/number/array). They work like `string` and `int64` in your code — use `.String()` and `.Int64()` to extract values.

```go
type Article struct {
	ID         FlexString  // API returns number or string
	Text       string
	NewsType   string
	EngineType string
	Link       string
	Coins      []Coin      // [{Symbol, MarketType, Match}]
	AIRating   *AIRating   // {Score, Grade, Signal, Status, Summary, EnSummary}
	Timestamp  FlexInt64   // API returns number or string
}

type SearchRequest struct {
	Coins       []string
	Query       string
	EngineTypes map[string][]string  // {"news": ["Bloomberg"], "listing": []}
	HasCoin     bool
	Limit, Page int
}
```

### Usage Examples

```go
// Latest news
result, _ := client.GetLatestNews(ctx, 10)

// Search by keyword
result, _ := client.SearchNews(ctx, "bitcoin", 10)

// Search by coin
result, _ := client.SearchNewsByCoin(ctx, "ETH", 10)

// Bloomberg only
result, _ := client.GetNewsBySource(ctx, "news", "Bloomberg", 10)

// High-impact news (score ≥ 80)
result, _ := client.GetHighScoreNews(ctx, 80, 10)

// Bullish signals only
result, _ := client.GetNewsBySignal(ctx, "long", 10)

// Advanced multi-filter
result, _ := client.SearchNewsAdvanced(ctx, &opennews.SearchRequest{
	Coins:       []string{"BTC", "ETH"},
	Query:       "ETF",
	EngineTypes: map[string][]string{"news": {"Bloomberg", "Reuters"}},
	Limit:       20,
})

// WebSocket real-time
articles, _ := client.SubscribeLatestNews(ctx, &opennews.SubscribeOptions{
	WaitSeconds: 15,
	MaxItems:    10,
	Coins:       []string{"BTC"},
})
```

---

## OpenTwitter — Quick Reference

### Client

```go
client := twitter.New(token,
	twitter.WithBaseURL("https://ai.6551.io"), // default
	twitter.WithHTTPClient(customHTTPClient),
)
```

### Methods (12 total)

| Method | Description |
|--------|-------------|
| `GetUser(ctx, username)` | User profile by username |
| `GetUserByID(ctx, userID)` | User profile by numeric ID |
| `GetUserTweets(ctx, username, limit, replies, retweets)` | Recent tweets |
| `SearchTwitter(ctx, *SearchRequest)` | Basic search: keywords, fromUser, hashtag, minLikes |
| `SearchTwitterAdvanced(ctx, *AdvancedSearchRequest)` | Full filters: date range, lang, engagement thresholds |
| `GetFollowerEvents(ctx, username, isFollow, limit)` | Follow/unfollow events |
| `GetDeletedTweets(ctx, username, limit)` | Deleted tweets |
| `GetKOLFollowers(ctx, username)` | KOL followers |
| `GetArticleByID(ctx, articleID)` | Tweet by ID |
| `GetWatch(ctx)` | List monitored accounts |
| `AddWatch(ctx, username)` | Add to monitor list |
| `DeleteWatch(ctx, watchID)` | Remove from monitor list |

### Key Types

```go
type User struct {
	ID, Username, Name, Description string
	FollowersCount, FollowingCount, TweetCount int
	Verified bool
}

type Tweet struct {
	ID, Text, AuthorUsername, CreatedAt string
	LikeCount, RetweetCount, ReplyCount int
}

type AdvancedSearchRequest struct {
	Keywords, FromUser, ToUser, MentionUser, Hashtag string
	ExcludeReplies, ExcludeRetweets bool
	MinLikes, MinRetweets, MinReplies int
	SinceDate, UntilDate, Lang, Product string  // Product: "Top" or "Latest"
	Limit int
}
```

### Usage Examples

```go
// User profile
user, _ := client.GetUser(ctx, "VitalikButerin")

// User tweets
tweets, _ := client.GetUserTweets(ctx, "VitalikButerin", 20, false, false)

// Search
tweets, _ := client.SearchTwitter(ctx, &twitter.SearchRequest{
	Keywords: "ethereum merge",
	MinLikes: 100,
	Limit:    10,
})

// Advanced search
tweets, _ := client.SearchTwitterAdvanced(ctx, &twitter.AdvancedSearchRequest{
	Keywords:  "crypto",
	Lang:      "en",
	SinceDate: "2025-01-01",
	MinLikes:  500,
	Product:   "Top",
	Limit:     20,
})

// Follower events
events, _ := client.GetFollowerEvents(ctx, "elonmusk", true, 20)

// Deleted tweets
deleted, _ := client.GetDeletedTweets(ctx, "elonmusk", 10)

// KOL followers
kols, _ := client.GetKOLFollowers(ctx, "some_project")

// Monitoring
items, _ := client.GetWatch(ctx)
client.AddWatch(ctx, "new_account")
client.DeleteWatch(ctx, 123)
```

---

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `OPENNEWS_TOKEN` | Yes | API token from https://6551.io/mcp (works for both News and Twitter) |

## Common Mistakes

- **Empty token** → all requests return 401 Unauthorized
- **Exceeding limit** → clamped to max 100 automatically
- **WebSocket timeout too short** → may get 0 results during quiet periods, use ≥ 10s
- **Mixing up `SearchRequest` types** → `opennews.SearchRequest` vs `twitter.SearchRequest` are different structs
