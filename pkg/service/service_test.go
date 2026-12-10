package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"giveaway/configs"
	"giveaway/pkg/database"
	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/google/uuid"
)

func setup(t *testing.T) (*Service, context.Context, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cfg := configs.Config{
		Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "test.db") + "?_txlock=immediate&_pragma=foreign_keys(1)",
		Key: []byte("a-32-byte-key-for-the-test-suite"), YouTubeKey: "test-key", SessionTTL: time.Hour,
		ClientID: "test-client", ClientSecret: "test-secret", RedirectURI: "http://localhost:5173/api/v1/auth/youtube/callback",
		AdminEmail: "admin@example.com",
	}
	if pg := os.Getenv("GIVEAWAY_TEST_POSTGRES"); pg != "" {
		cfg.Driver = "postgres"
		base, err := sql.Open("pgx", pg)
		if err != nil {
			t.Fatal(err)
		}
		schema := fmt.Sprintf("giveaway_test_%d", time.Now().UnixNano())
		if _, err := base.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = base.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
			_ = base.Close()
		})
		u, err := url.Parse(pg)
		if err != nil {
			t.Fatal(err)
		}
		values := u.Query()
		values.Set("search_path", schema)
		u.RawQuery = values.Encode()
		cfg.DSN = u.String()
	}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	s := New(ctx, repo.New(pool, cfg.Driver), cfg)
	t.Cleanup(s.Wait)
	s.now = func() time.Time { return time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC) }
	admin := uuid.NewString()
	_, err = s.db.UpsertGoogleUser(ctx, repo.UpsertGoogleUserParams{ID: admin, Email: cfg.AdminEmail,
		GoogleSubject: sql.NullString{String: "google-admin-test", Valid: true}, DisplayName: "Test administrator", IsAdmin: true})
	check(t, err)
	return s, ctx, admin
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func requireKey(t *testing.T, err error, key string) {
	t.Helper()
	var typed *model.Error
	if !errors.As(err, &typed) || typed.Key != key {
		t.Fatalf("want %s, got %v", key, err)
	}
}

func TestGiveawayLifecycle(t *testing.T) {
	s, ctx, admin := setup(t)
	failure := atomic.Bool{}
	failure.Store(true)
	a, b, c, owner := "UC"+strings.Repeat("a", 22), "UC"+strings.Repeat("b", 22), "UC"+strings.Repeat("c", 22), "UC"+strings.Repeat("x", 22)
	now := s.seconds()
	comment := func(id, channel, name, text string, offset int64) string {
		date := time.Unix(now+offset, 0).UTC().Format(time.RFC3339)
		return fmt.Sprintf(`{"id":%q,"snippet":{"authorDisplayName":%q,"authorChannelId":{"value":%q},"textDisplay":%q,"publishedAt":%q,"updatedAt":%q}}`, id, name, channel, text, date, date)
	}
	thread := func(payload string, replies int) string {
		return fmt.Sprintf(`{"snippet":{"topLevelComment":%s,"totalReplyCount":%d}}`, payload, replies)
	}
	yt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/videos":
			_, _ = fmt.Fprintf(w, `{"items":[{"snippet":{"title":"One video","channelId":%q}}]}`, owner)
		case "/commentThreads":
			if r.URL.Query().Get("pageToken") == "more" {
				if failure.Load() {
					w.WriteHeader(403)
					_, _ = fmt.Fprint(w, `{"error":{"errors":[{"reason":"quotaExceeded"}]}}`)
					return
				}
				_, _ = fmt.Fprintf(w, `{"items":[%s,%s,%s]}`,
					thread(comment("a2", a, "AlanTechnology", "HELLO again", -300), 0),
					thread(comment("ignored", c, "Boundary", "hello", -60), 0),
					thread(comment("owner", owner, "Host", "hello", -400), 0))
				return
			}
			_, _ = fmt.Fprintf(w, `{"nextPageToken":"more","items":[%s]}`, thread(comment("a1", a, "AlanTechnology", "hello", -600), 1))
		case "/comments":
			_, _ = fmt.Fprintf(w, `{"items":[%s]}`, comment("reply", b, "LuckyUser", "hello", -200))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(yt.Close)
	s.YT.Base = yt.URL
	input := model.EventInput{Title: "Monthly draw", Slug: "monthly-draw", Video: "https://youtu.be/dQw4w9WgXcQ",
		Zone: "Asia/Shanghai", Start: now - 600, End: now - 60, ClaimBy: now + 3600, Visible: true,
		Config: model.Rules{Replies: true, ExcludeOwner: true, Keyword: "hello"},
		Awards: []model.Award{{Name: "First", Prize: " Gift card ", Quantity: 1}, {Name: "Second", Prize: "Sticker pack", Quantity: 1}},
	}
	for _, award := range []model.Award{{Name: "First", Quantity: 1}, {Prize: "Gift card", Quantity: 1}, {Name: "First", Prize: "Gift card"}} {
		invalid := input
		invalid.Slug = "invalid-award"
		invalid.Awards = []model.Award{award}
		_, err := s.SaveEvent(ctx, admin, "", invalid)
		requireKey(t, err, "invalid")
	}
	eventID, err := s.SaveEvent(ctx, admin, "", input)
	check(t, err)
	check(t, s.PublishEvent(ctx, admin, eventID))
	check(t, s.StartSync(ctx, admin, eventID, false))
	s.Wait()
	state, err := s.AdminEvent(ctx, eventID)
	check(t, err)
	if state.SyncState != "failed" || state.SyncError != "youtubeQuota" {
		t.Fatalf("sync state: %+v", state)
	}
	requireKey(t, s.ExecuteDraw(ctx, admin, eventID), "needsSync")
	failure.Store(false)
	check(t, s.StartSync(ctx, admin, eventID, true)) // Final sync is always full.
	s.Wait()
	state, err = s.AdminEvent(ctx, eventID)
	check(t, err)
	if state.SyncState != "success" || state.Eligible != 2 || state.SyncCount != 5 {
		t.Fatalf("sync state: %+v", state)
	}
	runTogether(t, func() error { return s.ExecuteDraw(ctx, admin, eventID) })
	public, err := s.PublicEvent(ctx, input.Slug)
	check(t, err)
	if public.Status != "drawn" || len(public.Winners) != 0 {
		t.Fatalf("results published early: %+v", public)
	}
	winners, err := s.db.GiveawayWinners(ctx, eventID)
	check(t, err)
	if len(winners) != 2 || winners[0].ChannelHash == winners[1].ChannelHash {
		t.Fatalf("invalid draw: %+v", winners)
	}
	for _, winner := range winners {
		want := map[string]int64{"a1": now - 600, "reply": now - 200}[winner.CommentID]
		if winner.CommentBody != "hello" || want == 0 || winner.CommentPublishedAt != want {
			t.Fatalf("winning comment snapshot differs from the sampled comment: %+v", winner)
		}
	}
	prizes := map[string]string{}
	for _, winner := range winners {
		prizes[winner.AwardName] = winner.PrizeName
	}
	if prizes["First"] != "Gift card" || prizes["Second"] != "Sticker pack" {
		t.Fatalf("award prize text was not kept with the winners: %+v", prizes)
	}
	wins, err := s.Wins(ctx)
	check(t, err)
	if len(wins) != 2 || wins[0].Status != "unpublished" {
		t.Fatalf("unpublished winners are not marked in the admin view: %+v", wins)
	}
	check(t, s.PublishResults(ctx, admin, eventID))
	check(t, s.PublishResults(ctx, admin, eventID))
	public, err = s.PublicEvent(ctx, input.Slug)
	check(t, err)
	for _, winner := range public.Winners {
		if winner.Comment != "hello" || winner.CommentPublishedAt == 0 || winner.CommentPublishedAt == winner.DrawnAt {
			t.Fatalf("published comment or original timestamp is missing: %+v", winner)
		}
	}
	results, err := s.PublicResults(ctx)
	check(t, err)
	if len(results) != 1 || results[0].Slug != input.Slug || len(results[0].Winners) != len(winners) {
		t.Fatalf("published results missing from the public winners page: %+v", results)
	}
	data, err := json.Marshal([]any{public, results})
	check(t, err)
	for _, secret := range []string{a, b, "AlanTechnology", "LuckyUser", "commentId", "channelHash", winners[0].ID} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("public data leaked %s", secret)
		}
	}
	wins, err = s.Wins(ctx)
	check(t, err)
	for _, win := range wins {
		if win.Status != "published" || (win.Name != "AlanTechnology" && win.Name != "LuckyUser") ||
			!strings.Contains(win.CommentURL, "lc="+map[string]string{"AlanTechnology": "a1", "LuckyUser": "reply"}[win.Name]) {
			t.Fatalf("admin view cannot identify the winner who gets in touch: %+v", win)
		}
	}
	s.now = func() time.Time { return time.Unix(now+3605, 0) }
	public, err = s.PublicEvent(ctx, input.Slug)
	check(t, err)
	if public.Status != "completed" {
		t.Fatalf("event did not complete after the claim deadline: %s", public.Status)
	}
	s.now = func() time.Time { return time.Unix(now+int64(retention.Seconds())+10, 0) }
	check(t, s.Maintain(ctx))
	comments, err := s.Comments(ctx, eventID, "", 1)
	check(t, err)
	if len(comments) != 5 {
		t.Fatalf("participation comments were removed by maintenance: %d", len(comments))
	}
	public, err = s.PublicEvent(ctx, input.Slug)
	check(t, err)
	if len(public.Winners) != len(winners) {
		t.Fatal("winning records were removed by maintenance")
	}
	for i, winner := range public.Winners {
		if winner.Comment != winners[i].CommentBody || winner.CommentPublishedAt != winners[i].CommentPublishedAt {
			t.Fatal("winning comment snapshots changed during maintenance")
		}
	}
	retained, err := s.db.GiveawayWinners(ctx, eventID)
	check(t, err)
	for i, winner := range retained {
		original := winners[i]
		if winner.ID != original.ID || winner.ChannelHash != original.ChannelHash || winner.Author != original.Author || winner.CommentID != original.CommentID {
			t.Fatal("winner identity or participation record changed during maintenance")
		}
	}
}

func TestWinningCommentSurvivesSourceRemoval(t *testing.T) {
	s, ctx, admin := setup(t)
	s.YT.Key = ""
	now := s.seconds()
	event, err := s.SaveEvent(ctx, admin, "", model.EventInput{
		Title: "Snapshot test", Slug: "snapshot-test", Video: "dQw4w9WgXcQ", Start: now - 300, End: now - 10, ClaimBy: now + 3600, Visible: true,
		Awards: []model.Award{{Name: "Test prize", Prize: "Comment test", Quantity: 1}},
	})
	check(t, err)
	check(t, s.PublishEvent(ctx, admin, event))
	identity := s.fingerprint("channel", "UC"+strings.Repeat("q", 22))
	const body = "666\n<script>alert('comment')</script>"
	check(t, s.db.AddComment(ctx, repo.AddCommentParams{GiveawayID: event, CommentID: "original-comment", Author: "Test author",
		ChannelHash: identity, Body: body, PublishedAt: now - 123, UpdatedAt: now - 100, RecordedAt: now}))
	_, err = s.db.SetSync(ctx, repo.SetSyncParams{ID: event, SyncState: "success", SyncAt: now, SyncCount: 1, EligibleCount: 1})
	check(t, err)
	check(t, s.ExecuteDraw(ctx, admin, event))
	check(t, s.PublishResults(ctx, admin, event))
	check(t, s.db.DeleteComments(ctx, event))
	public, err := s.PublicEvent(ctx, "snapshot-test")
	check(t, err)
	if len(public.Winners) != 1 || public.Winners[0].Comment != body || public.Winners[0].CommentPublishedAt != now-123 {
		t.Fatalf("public winning comment lost with its source: %+v", public.Winners)
	}
	wins, err := s.Wins(ctx)
	check(t, err)
	if len(wins) != 1 || wins[0].Comment != body || wins[0].CommentPublishedAt != now-123 {
		t.Fatalf("winning comment missing in the admin view: %+v", wins)
	}
	results, err := s.PublicResults(ctx)
	check(t, err)
	if len(results) != 1 || len(results[0].Winners) != 1 || results[0].Winners[0].Comment != body ||
		results[0].Winners[0].Prize != "Comment test" {
		t.Fatalf("winning comment missing on the public winners page: %+v", results)
	}
}

func runTogether(t *testing.T, operation func() error) {
	t.Helper()
	var group sync.WaitGroup
	errs := make(chan error, 6)
	for range cap(errs) {
		group.Go(func() { errs <- operation() })
	}
	group.Wait()
	close(errs)
	for err := range errs {
		check(t, err)
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVideoParsingAndMask(t *testing.T) {
	for _, input := range []string{"dQw4w9WgXcQ", "youtube.com/watch?v=dQw4w9WgXcQ", "https://youtu.be/dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ", "https://youtube.com/live/dQw4w9WgXcQ"} {
		result, err := VideoID(input)
		if err != nil || result != "dQw4w9WgXcQ" {
			t.Errorf("%q: %s %v", input, result, err)
		}
	}
	_, err := VideoID("https://youtube.com.invalid/watch?v=dQw4w9WgXcQ")
	requireKey(t, err, "badVideo")
	for input, want := range map[string]string{"AlanTechnology": "Al****gy", "张三丰": "张*丰", "张三": "张*", "💂🏾‍♀️a": "💂🏾‍♀️*"} {
		if got := Mask(input); got != want {
			t.Errorf("Mask(%q) = %q, want %q", input, got, want)
		}
	}
}
