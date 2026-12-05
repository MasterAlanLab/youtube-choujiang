package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"giveaway/pkg/model"
)

var videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
var channelID = regexp.MustCompile(`^UC[A-Za-z0-9_-]{22}$`)

func VideoID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if videoID.MatchString(input) {
		return input, nil
	}
	if !strings.Contains(input, "://") {
		input = "https://" + input
	}
	u, err := url.Parse(input)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", model.Fail(400, "badVideo")
	}
	path := strings.Split(strings.Trim(u.Path, "/"), "/")
	id := ""
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be", "www.youtu.be":
		if len(path) == 1 {
			id = path[0]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		if u.Path == "/watch" {
			id = u.Query().Get("v")
		}
		if len(path) == 2 && (path[0] == "shorts" || path[0] == "live") {
			id = path[1]
		}
	}
	if !videoID.MatchString(id) {
		return "", model.Fail(400, "badVideo")
	}
	return id, nil
}

type YouTube struct {
	Key, Base string
	Client    *http.Client
}
type Video struct {
	Title, Image, Channel string
}
type YouTubeComment struct {
	ID, Author, Channel, Text string
	Published, Updated        time.Time
}
type youtubeComment struct {
	ID      string `json:"id"`
	Snippet struct {
		Author        string `json:"authorDisplayName"`
		AuthorChannel struct {
			Value string `json:"value"`
		} `json:"authorChannelId"`
		Body      string    `json:"textDisplay"`
		Published time.Time `json:"publishedAt"`
		Updated   time.Time `json:"updatedAt"`
	} `json:"snippet"`
}

func (c youtubeComment) comment() YouTubeComment {
	return YouTubeComment{ID: c.ID, Author: c.Snippet.Author, Channel: c.Snippet.AuthorChannel.Value, Text: c.Snippet.Body,
		Published: c.Snippet.Published, Updated: c.Snippet.Updated}
}

type youtubePage[T any] struct {
	Next  string `json:"nextPageToken"`
	Items []T    `json:"items"`
}

func (yt YouTube) get(ctx context.Context, endpoint string, params url.Values, bearer string, output any) error {
	if bearer == "" {
		if yt.Key == "" {
			return model.Fail(503, "youtubeConfig")
		}
		params.Set("key", yt.Key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, yt.Base+"/"+endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return model.Fail(502, "youtubeUnavailable")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := yt.Client.Do(req)
	if err != nil {
		return model.Fail(502, "youtubeUnavailable")
	}
	defer func() { _ = resp.Body.Close() }()
	body := io.LimitReader(resp.Body, 8<<20)
	if resp.StatusCode != 200 {
		var issue struct {
			Error struct {
				Errors []struct{ Reason string } `json:"errors"`
			}
		}
		_ = json.NewDecoder(body).Decode(&issue)
		for _, entry := range issue.Error.Errors {
			if entry.Reason == "quotaExceeded" || entry.Reason == "dailyLimitExceeded" || entry.Reason == "rateLimitExceeded" {
				return model.Fail(503, "youtubeQuota")
			}
		}
		return model.Fail(502, "youtubeUnavailable")
	}
	if err := json.NewDecoder(body).Decode(output); err != nil {
		return model.Fail(502, "youtubeUnavailable")
	}
	return nil
}

func (yt YouTube) Video(ctx context.Context, id string) (Video, error) {
	var result youtubePage[struct {
		Snippet struct {
			Title      string
			ChannelID  string
			Thumbnails map[string]struct{ URL string }
		}
	}]
	err := yt.get(ctx, "videos", url.Values{"part": {"snippet"}, "id": {id}}, "", &result)
	if err != nil {
		return Video{}, err
	}
	if len(result.Items) != 1 {
		return Video{}, model.Fail(404, "youtubeUnavailable")
	}
	item := result.Items[0].Snippet
	video := Video{Title: item.Title, Channel: item.ChannelID}
	for _, quality := range []string{"maxres", "standard", "high", "medium", "default"} {
		if candidate := item.Thumbnails[quality].URL; candidate != "" && safeURL(candidate) {
			video.Image = candidate
			break
		}
	}
	return video, nil
}

func fetchPages[T any](ctx context.Context, yt YouTube, endpoint string, params url.Values, bearer string, consume func(T) (bool, error)) error {
	seen := map[string]bool{}
	for {
		var page youtubePage[T]
		if err := yt.get(ctx, endpoint, params, bearer, &page); err != nil {
			return err
		}
		for _, item := range page.Items {
			more, err := consume(item)
			if err != nil || !more {
				return err
			}
		}
		if page.Next == "" {
			return nil
		}
		if seen[page.Next] {
			return model.Fail(502, "youtubeUnavailable")
		}
		seen[page.Next] = true
		params.Set("pageToken", page.Next)
	}
}

func (yt YouTube) Comments(ctx context.Context, id string, replies bool, since time.Time, collect func(YouTubeComment) error) error {
	type thread struct {
		Snippet struct {
			Top     youtubeComment `json:"topLevelComment"`
			Replies int            `json:"totalReplyCount"`
		}
	}
	return fetchPages(ctx, yt, "commentThreads", url.Values{"part": {"snippet"}, "videoId": {id},
		"maxResults": {"100"}, "order": {"time"}, "textFormat": {"plainText"}}, "", func(row thread) (bool, error) {
		item := row.Snippet.Top.comment()
		if !replies && !since.IsZero() && item.Published.Before(since) {
			return false, nil
		}
		if err := collect(item); err != nil {
			return false, err
		}
		if !replies || row.Snippet.Replies == 0 {
			return true, nil
		}
		err := fetchPages(ctx, yt, "comments", url.Values{"part": {"snippet"}, "parentId": {item.ID},
			"maxResults": {"100"}, "textFormat": {"plainText"}}, "", func(item youtubeComment) (bool, error) {
			return true, collect(item.comment())
		})
		return err == nil, err
	})
}

func (yt YouTube) Channels(ctx context.Context, bearer string) ([]string, error) {
	result := []string{}
	err := fetchPages(ctx, yt, "channels", url.Values{"part": {"id"}, "mine": {"true"}, "maxResults": {"50"}}, bearer,
		func(item struct{ ID string }) (bool, error) {
			if channelID.MatchString(item.ID) {
				result = append(result, item.ID)
			}
			return true, nil
		})
	return result, err
}
