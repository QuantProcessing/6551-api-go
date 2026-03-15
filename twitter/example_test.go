package twitter_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/QuantProcessing/6551-api-go/twitter"
)

func getClient(t *testing.T) *twitter.Client {
	t.Helper()
	token := os.Getenv("TWITTER_TOKEN")
	if token == "" {
		token = os.Getenv("OPENNEWS_TOKEN")
	}
	if token == "" {
		t.Skip("TWITTER_TOKEN/OPENNEWS_TOKEN not set, skipping integration test")
	}
	return twitter.New(token)
}

func Example() {
	token := os.Getenv("TWITTER_TOKEN")
	if token == "" {
		token = os.Getenv("OPENNEWS_TOKEN")
	}
	if token == "" {
		fmt.Println("Set TWITTER_TOKEN or OPENNEWS_TOKEN to run this example")
		return
	}

	client := twitter.New(token)
	ctx := context.Background()

	// Get user profile
	user, err := client.GetUser(ctx, "elonmusk")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("User: %s (@%s) — %d followers\n", user.Name, user.Username, user.FollowersCount)
}

func TestGetUser(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	user, err := client.GetUser(ctx, "elonmusk")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("User: %s (@%s), followers: %d", user.Name, user.Username, user.FollowersCount)
}

func TestGetUserByID(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	user, err := client.GetUserByID(ctx, "44196397") // elonmusk
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("User: %s (@%s)", user.Name, user.Username)
}

func TestGetUserTweets(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	tweets, err := client.GetUserTweets(ctx, "elonmusk", 5, false, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Got %d tweets", len(tweets))
	for _, tw := range tweets {
		t.Logf("  [%s] %s", tw.CreatedAt, truncate(tw.Text, 80))
	}
}

func TestSearchTwitter(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	tweets, err := client.SearchTwitter(ctx, &twitter.SearchRequest{
		Keywords: "bitcoin",
		Limit:    5,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d tweets for 'bitcoin'", len(tweets))
}

func TestSearchTwitterAdvanced(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	tweets, err := client.SearchTwitterAdvanced(ctx, &twitter.AdvancedSearchRequest{
		Keywords: "crypto",
		MinLikes: 100,
		Lang:     "en",
		Product:  "Top",
		Limit:    5,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Found %d tweets with advanced search", len(tweets))
}

func TestGetFollowerEvents(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	events, err := client.GetFollowerEvents(ctx, "elonmusk", true, 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Got %d follower events", len(events))
}

func TestGetDeletedTweets(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	tweets, err := client.GetDeletedTweets(ctx, "elonmusk", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Got %d deleted tweets", len(tweets))
}

func TestGetKOLFollowers(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	data, err := client.GetKOLFollowers(ctx, "elonmusk")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("KOL followers data: %s", truncate(string(data), 200))
}

func TestGetArticleByID(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	data, err := client.GetArticleByID(ctx, "1234567890")
	if err != nil {
		t.Log("Expected error for fake ID:", err)
		return
	}
	t.Logf("Article data: %s", truncate(string(data), 200))
}

func TestGetWatch(t *testing.T) {
	client := getClient(t)
	ctx := context.Background()

	items, err := client.GetWatch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Got %d watch items", len(items))
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
