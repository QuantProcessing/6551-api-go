package twitter

import "encoding/json"

// User represents a Twitter/X user profile.
type User struct {
	ID              string `json:"id"`
	Username        string `json:"username"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	ProfileImageURL string `json:"profileImageUrl"`
	FollowersCount  int    `json:"followersCount"`
	FollowingCount  int    `json:"followingCount"`
	TweetCount      int    `json:"tweetCount"`
	Verified        bool   `json:"verified"`
	CreatedAt       string `json:"createdAt"`
}

// Tweet represents a single tweet.
type Tweet struct {
	ID             string          `json:"id"`
	Text           string          `json:"text"`
	AuthorID       string          `json:"authorId"`
	AuthorUsername string          `json:"authorUsername"`
	AuthorName     string          `json:"authorName"`
	CreatedAt      string          `json:"createdAt"`
	LikeCount      int             `json:"likeCount"`
	RetweetCount   int             `json:"retweetCount"`
	ReplyCount     int             `json:"replyCount"`
	QuoteCount     int             `json:"quoteCount"`
	ViewCount      int             `json:"viewCount"`
	Lang           string          `json:"lang"`
	IsReply        bool            `json:"isReply"`
	IsRetweet      bool            `json:"isRetweet"`
	Media          json.RawMessage `json:"media,omitempty"`
}

// FollowerEvent represents a follow/unfollow event.
type FollowerEvent struct {
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	IsFollow  bool   `json:"isFollow"`
	Timestamp int64  `json:"ts"`
}

// KOLFollower represents a KOL (Key Opinion Leader) who follows a user.
type KOLFollower struct {
	UserID         string `json:"userId"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	FollowersCount int    `json:"followersCount"`
}

// WatchItem represents a monitored Twitter user.
type WatchItem struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// ----- Request types -----

// UserTweetsRequest configures GetUserTweets.
type UserTweetsRequest struct {
	Username        string `json:"username"`
	MaxResults      int    `json:"maxResults"`
	Product         string `json:"product"` // "Latest" or "Top"
	IncludeReplies  bool   `json:"includeReplies"`
	IncludeRetweets bool   `json:"includeRetweets"`
}

// SearchRequest configures SearchTwitter.
type SearchRequest struct {
	Keywords string `json:"keywords,omitempty"`
	FromUser string `json:"fromUser,omitempty"`
	Hashtag  string `json:"hashtag,omitempty"`
	MinLikes int    `json:"minLikes,omitempty"`
	Limit    int    `json:"maxResults"`
}

// AdvancedSearchRequest configures SearchTwitterAdvanced.
type AdvancedSearchRequest struct {
	Keywords        string `json:"keywords,omitempty"`
	FromUser        string `json:"fromUser,omitempty"`
	ToUser          string `json:"toUser,omitempty"`
	MentionUser     string `json:"mentionUser,omitempty"`
	Hashtag         string `json:"hashtag,omitempty"`
	ExcludeReplies  bool   `json:"excludeReplies,omitempty"`
	ExcludeRetweets bool   `json:"excludeRetweets,omitempty"`
	MinLikes        int    `json:"minLikes,omitempty"`
	MinRetweets     int    `json:"minRetweets,omitempty"`
	MinReplies      int    `json:"minReplies,omitempty"`
	SinceDate       string `json:"sinceDate,omitempty"` // YYYY-MM-DD
	UntilDate       string `json:"untilDate,omitempty"` // YYYY-MM-DD
	Lang            string `json:"lang,omitempty"`
	Product         string `json:"product,omitempty"` // "Top" or "Latest"
	Limit           int    `json:"maxResults"`
}

// ----- Response wrapper (internal) -----

type apiResponse struct {
	Data json.RawMessage `json:"data"`
}
