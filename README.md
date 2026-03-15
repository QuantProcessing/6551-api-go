# 6551 API Go SDK

[English](README.md) | [中文](README_ZH.md)

Go SDK for the [6551.io](https://6551.io) platform — covers both **OpenNews** and **OpenTwitter** MCP server interfaces.

> **Note**: This is an AI-assisted Go implementation of the [opennews-mcp](https://github.com/6551Team/opennews-mcp) and [opentwitter-mcp](https://github.com/6551Team/opentwitter-mcp) Python MCP server interfaces. It has not undergone rigorous production testing.

## Install

```bash
go get github.com/QuantProcessing/6551-api-go
```

Get your API token at [https://6551.io/mcp](https://6551.io/mcp).

## Quick Start — OpenNews

```go
package main

import (
	"context"
	"fmt"
	"log"

	opennews "github.com/QuantProcessing/6551-api-go"
)

func main() {
	client := opennews.New("your-token-here")
	ctx := context.Background()

	// Get latest news
	result, err := client.GetLatestNews(ctx, 10)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range result.Articles {
		fmt.Printf("[%s] %s\n", a.NewsType, a.Text)
	}
}
```

## Quick Start — OpenTwitter

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/QuantProcessing/6551-api-go/twitter"
)

func main() {
	client := twitter.New("your-token-here")
	ctx := context.Background()

	user, err := client.GetUser(ctx, "elonmusk")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (@%s) — %d followers\n", user.Name, user.Username, user.FollowersCount)
}
```

## OpenNews Methods

All 11 MCP tools from [opennews-mcp](https://github.com/6551Team/opennews-mcp) mapped to Go:

| Method | Description |
|--------|-------------|
| `GetNewsSources(ctx)` | Get all available news source categories |
| `ListNewsTypes(ctx)` | List all news type codes for filtering |
| `GetLatestNews(ctx, limit)` | Get most recent news, newest first |
| `SearchNews(ctx, keyword, limit)` | Search by keyword |
| `SearchNewsByCoin(ctx, coin, limit)` | Search by coin symbol |
| `GetNewsBySource(ctx, engineType, newsType, limit)` | Filter by specific source |
| `GetNewsByEngine(ctx, engineType, limit)` | Filter by engine type |
| `SearchNewsAdvanced(ctx, request)` | Advanced multi-filter search |
| `GetHighScoreNews(ctx, minScore, limit)` | High AI-score articles |
| `GetNewsBySignal(ctx, signal, limit)` | Filter by trading signal |
| `SubscribeLatestNews(ctx, opts)` | WebSocket real-time subscription |

## OpenTwitter Methods

All 12 MCP tools from [opentwitter-mcp](https://github.com/6551Team/opentwitter-mcp) mapped to Go:

| Method | Description |
|--------|-------------|
| `GetUser(ctx, username)` | Get user profile by username |
| `GetUserByID(ctx, userID)` | Get user profile by numeric ID |
| `GetUserTweets(ctx, username, limit, replies, retweets)` | Get user's recent tweets |
| `SearchTwitter(ctx, request)` | Search tweets by keywords |
| `SearchTwitterAdvanced(ctx, request)` | Advanced multi-filter search |
| `GetFollowerEvents(ctx, username, isFollow, limit)` | Follow/unfollow events |
| `GetDeletedTweets(ctx, username, limit)` | Get deleted tweets |
| `GetKOLFollowers(ctx, username)` | Get KOL followers |
| `GetArticleByID(ctx, articleID)` | Get tweet by ID |
| `GetWatch(ctx)` | List monitored accounts |
| `AddWatch(ctx, username)` | Add account to monitoring |
| `DeleteWatch(ctx, watchID)` | Remove from monitoring |

## Configuration

```go
// OpenNews client
newsClient := opennews.New("your-token",
	opennews.WithBaseURL("https://custom-api.example.com"),
	opennews.WithWSSURL("wss://custom-ws.example.com"),
	opennews.WithMaxRows(50),
	opennews.WithHTTPClient(customHTTPClient),
)

// Twitter client
twitterClient := twitter.New("your-token",
	twitter.WithBaseURL("https://custom-api.example.com"),
	twitter.WithHTTPClient(customHTTPClient),
)
```

## For AI Agents

Install this skill for your AI coding agent:

```bash
npx -y @anthropic/skills add github.com/QuantProcessing/6551-api-go
```

## License

MIT
