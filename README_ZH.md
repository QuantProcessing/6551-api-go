# 6551 API Go SDK

[English](README.md) | [中文](README_ZH.md)

[6551.io](https://6551.io) 平台的 Go SDK — 完整覆盖 **OpenNews** 和 **OpenTwitter** MCP 服务器的全部接口。

> **注意**: 本项目由 AI 辅助生成，是 [opennews-mcp](https://github.com/6551Team/opennews-mcp) 和 [opentwitter-mcp](https://github.com/6551Team/opentwitter-mcp) Python MCP 服务器接口的 Go 实现，未经过严格的生产环境测试。

## 安装

```bash
go get github.com/QuantProcessing/6551-api-go
```

在 [https://6551.io/mcp](https://6551.io/mcp) 获取 API Token。

## 快速开始 — OpenNews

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

	// 获取最新新闻
	result, err := client.GetLatestNews(ctx, 10)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range result.Articles {
		fmt.Printf("[%s] %s\n", a.NewsType, a.Text)
	}
}
```

## 快速开始 — OpenTwitter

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

	// 获取用户信息
	user, err := client.GetUser(ctx, "elonmusk")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (@%s) — %d 粉丝\n", user.Name, user.Username, user.FollowersCount)
}
```

## OpenNews 方法

[opennews-mcp](https://github.com/6551Team/opennews-mcp) 的全部 11 个 MCP 工具映射为 Go 方法：

| 方法 | 说明 |
|------|------|
| `GetNewsSources(ctx)` | 获取所有新闻源分类 |
| `ListNewsTypes(ctx)` | 列出所有新闻类型代码 |
| `GetLatestNews(ctx, limit)` | 获取最新新闻 |
| `SearchNews(ctx, keyword, limit)` | 按关键词搜索 |
| `SearchNewsByCoin(ctx, coin, limit)` | 按币种搜索 |
| `GetNewsBySource(ctx, engineType, newsType, limit)` | 按指定来源过滤 |
| `GetNewsByEngine(ctx, engineType, limit)` | 按引擎类型过滤 |
| `SearchNewsAdvanced(ctx, request)` | 高级多条件搜索 |
| `GetHighScoreNews(ctx, minScore, limit)` | 获取高 AI 评分新闻 |
| `GetNewsBySignal(ctx, signal, limit)` | 按交易信号过滤 |
| `SubscribeLatestNews(ctx, opts)` | WebSocket 实时订阅 |

## OpenTwitter 方法

[opentwitter-mcp](https://github.com/6551Team/opentwitter-mcp) 的全部 12 个 MCP 工具映射为 Go 方法：

| 方法 | 说明 |
|------|------|
| `GetUser(ctx, username)` | 通过用户名获取用户资料 |
| `GetUserByID(ctx, userID)` | 通过用户 ID 获取用户资料 |
| `GetUserTweets(ctx, username, limit, replies, retweets)` | 获取用户最近推文 |
| `SearchTwitter(ctx, request)` | 搜索推文 |
| `SearchTwitterAdvanced(ctx, request)` | 高级多条件搜索 |
| `GetFollowerEvents(ctx, username, isFollow, limit)` | 关注/取关事件 |
| `GetDeletedTweets(ctx, username, limit)` | 获取已删除推文 |
| `GetKOLFollowers(ctx, username)` | 获取 KOL 粉丝 |
| `GetArticleByID(ctx, articleID)` | 通过 ID 获取推文 |
| `GetWatch(ctx)` | 列出监控账号 |
| `AddWatch(ctx, username)` | 添加监控账号 |
| `DeleteWatch(ctx, watchID)` | 删除监控账号 |

## 配置

```go
// OpenNews 客户端
newsClient := opennews.New("your-token",
	opennews.WithBaseURL("https://custom-api.example.com"),
	opennews.WithWSSURL("wss://custom-ws.example.com"),
	opennews.WithMaxRows(50),
	opennews.WithHTTPClient(customHTTPClient),
)

// Twitter 客户端
twitterClient := twitter.New("your-token",
	twitter.WithBaseURL("https://custom-api.example.com"),
	twitter.WithHTTPClient(customHTTPClient),
)
```

## AI Agent 集成

为你的 AI 编程助手安装此 Skill：

```bash
npx -y @anthropic/skills add github.com/QuantProcessing/6551-api-go
```

## 许可证

MIT
