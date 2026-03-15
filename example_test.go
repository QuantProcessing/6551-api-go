package opennews_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	opennews "github.com/QuantProcessing/6551-api-go"
)

func getClient(t *testing.T) *opennews.Client {
	t.Helper()
	token := os.Getenv("OPENNEWS_TOKEN")
	if token == "" {
		t.Skip("OPENNEWS_TOKEN not set, skipping integration test")
	}
	return opennews.New(token)
}

func Example() {
	token := os.Getenv("OPENNEWS_TOKEN")
	if token == "" {
		fmt.Println("Set OPENNEWS_TOKEN to run this example")
		return
	}

	client := opennews.New(token)
	ctx := context.Background()

	// 1. Get all news sources
	sources, err := client.GetNewsSources(ctx)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Found %d engine types\n", sources.EngineCount)

	// 2. Get latest news
	latest, err := client.GetLatestNews(ctx, 5)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Got %d latest articles\n", latest.Count)

	// 3. Search by keyword
	results, err := client.SearchNews(ctx, "bitcoin", 5)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Found %d articles for 'bitcoin'\n", results.Count)
}

func TestGetNewsSources(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetNewsSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.EngineCount == 0 {
		t.Error("expected at least one engine type")
	}
	for _, e := range result.Engines {
		t.Logf("Engine: %s (%s), categories: %d", e.Code, e.EnName, e.CategoryCount)
	}
}

func TestListNewsTypes(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.ListNewsTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Count == 0 {
		t.Error("expected at least one news type")
	}
	t.Logf("Found %d news types", result.Count)
}

func TestGetLatestNews(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetLatestNews(ctx, 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Got %d articles (total: %d)", result.Count, result.Total)
	for _, a := range result.Articles {
		t.Logf("[%s/%s] %s", a.EngineType, a.NewsType, truncate(a.Text, 80))
	}
}

func TestSearchNews(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.SearchNews(ctx, "bitcoin", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d articles for 'bitcoin'", result.Count)
}

func TestSearchNewsByCoin(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.SearchNewsByCoin(ctx, "BTC", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d articles for BTC", result.Count)
}

func TestGetNewsBySource(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetNewsBySource(ctx, "news", "Bloomberg", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d Bloomberg articles", result.Count)
}

func TestGetNewsByEngine(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetNewsByEngine(ctx, "news", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d news engine articles", result.Count)
}

func TestSearchNewsAdvanced(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.SearchNewsAdvanced(ctx, &opennews.SearchRequest{
		Coins:       []string{"BTC", "ETH"},
		EngineTypes: map[string][]string{"news": {"Bloomberg", "Reuters"}},
		Limit:       5,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d articles with advanced search", result.Count)
}

func TestGetHighScoreNews(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetHighScoreNews(ctx, 70, 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d high-score articles", result.Count)
	for _, a := range result.Articles {
		if a.AIRating != nil {
			t.Logf("  Score: %d, Signal: %s — %s", a.AIRating.Score, a.AIRating.Signal, truncate(a.Text, 60))
		}
	}
}

func TestGetNewsBySignal(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	result, err := client.GetNewsBySignal(ctx, "long", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d bullish articles", result.Count)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
