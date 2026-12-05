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
	id, err := s.SavePrize(ctx, admin, "", model.PrizeInput{Name: "Voucher", Kind: "code", Enabled: true})
	check(t, err)
	n, err := s.ImportInventory(ctx, admin, id, []StockInput{{Code: "PRIVATE-A"}, {Code: "PRIVATE-B"}, {Code: "PRIVATE-A"}})
	check(t, err)
	if n != 2 {
		t.Fatalf("imported %d codes", n)
	}
	input := model.EventInput{Title: "Monthly draw", Slug: "monthly-draw", Video: "https://youtu.be/dQw4w9WgXcQ",
		Zone: "Asia/Shanghai", Start: now - 600, End: now - 60, ClaimBy: now + 3600, Visible: true,
		Config: model.Rules{Replies: true, ExcludeOwner: true, Keyword: "hello"},
		Awards: []model.AwardInput{{PrizeID: id, Name: "First", Quantity: 1}, {PrizeID: id, Name: "Second", Quantity: 1}},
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
	check(t, s.PublishResults(ctx, admin, eventID))
	check(t, s.PublishResults(ctx, admin, eventID))
	public, err = s.PublicEvent(ctx, input.Slug)
	check(t, err)
	for _, winner := range public.Winners {
		if winner.Comment != "hello" || winner.CommentPublishedAt == 0 || winner.CommentPublishedAt == winner.DrawnAt {
			t.Fatalf("published comment or original timestamp is missing: %+v", winner)
		}
	}
	data, err := json.Marshal(public)
	check(t, err)
	for _, secret := range []string{a, b, "AlanTechnology", "LuckyUser", "commentId", "channelHash", "PRIVATE-A", "PRIVATE-B", winners[0].ID} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("public data leaked %s", secret)
		}
	}
	first := winners[0]
	_, err = s.Claim(ctx, []string{s.fingerprint("channel", c)}, first.ID, "", true)
	requireKey(t, err, "notFound")
	identity := []string{first.ChannelHash}
	var value atomic.Value
	runTogether(t, func() error {
		prize, err := s.Claim(ctx, identity, first.ID, "", true)
		if err != nil {
			return err
		}
		if old := value.Load(); old != nil && old != prize.Value {
			return fmt.Errorf("different codes assigned")
		}
		value.Store(prize.Value)
		return nil
	})
	code, err := s.Claim(ctx, identity, first.ID, "", false)
	check(t, err)
	if code.Value != "PRIVATE-A" && code.Value != "PRIVATE-B" {
		t.Fatalf("invalid code: %+v", code)
	}
	s.now = func() time.Time { return time.Unix(now+3605, 0) }
	_, err = s.Claim(ctx, []string{winners[1].ChannelHash}, winners[1].ID, "", true)
	requireKey(t, err, "expired")
	check(t, s.Maintain(ctx))
	_, err = s.db.WinnerInventory(ctx, sql.NullString{String: winners[1].ID, Valid: true})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unclaimed stock was not released: %v", err)
	}
	s.now = func() time.Time { return time.Unix(now+int64(retention.Seconds())+10, 0) }
	check(t, s.Maintain(ctx))
	_, err = s.Claim(ctx, identity, first.ID, "", false)
	requireKey(t, err, "noContent")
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
	prize, err := s.SavePrize(ctx, admin, "", model.PrizeInput{Name: "Comment test", Kind: "text", Content: "Private prize", Enabled: true})
	check(t, err)
	event, err := s.SaveEvent(ctx, admin, "", model.EventInput{
		Title: "Snapshot test", Slug: "snapshot-test", Video: "dQw4w9WgXcQ", Start: now - 300, End: now - 10, ClaimBy: now + 3600, Visible: true,
		Awards: []model.AwardInput{{PrizeID: prize, Name: "Test prize", Quantity: 1}},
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
	for _, adminView := range []bool{false, true} {
		wins, err := s.Wins(ctx, []string{identity}, adminView)
		check(t, err)
		if len(wins) != 1 || wins[0].Comment != body || wins[0].CommentPublishedAt != now-123 {
			t.Fatalf("winning comment missing in admin=%t view: %+v", adminView, wins)
		}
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

func TestOAuthStateAndIdentity(t *testing.T) {
	s, ctx, _ := setup(t)
	channel := "UC" + strings.Repeat("c", 22)
	tokens := 0
	s.YT.Client = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Host {
		case "oauth2.googleapis.com":
			tokens++
			if err := r.ParseForm(); err != nil {
				return nil, err
			}
			if r.Form.Get("code_verifier") == "" {
				return nil, errors.New("missing PKCE verifier")
			}
			_, _ = fmt.Fprint(w, `{"access_token":"google-test","token_type":"Bearer","expires_in":3600}`)
		default:
			if r.URL.Query().Get("mine") != "true" || r.Header.Get("Authorization") != "Bearer google-test" {
				return nil, errors.New("invalid channel identity request")
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"id":%q}]}`, channel)
		}
		return w.Result(), nil
	})}
	dest, state, err := s.BeginOAuth(ctx, "/zh-cn/my/prizes")
	check(t, err)
	u, err := url.Parse(dest)
	check(t, err)
	if u.Query().Get("code_challenge_method") != "S256" {
		t.Fatal("missing S256")
	}
	_, err = s.OAuthCallback(ctx, "other", state, "code")
	requireKey(t, err, "oauthState")
	completed, err := s.OAuthCallback(ctx, state, state, "code")
	check(t, err)
	if completed.ReturnPath != "/zh-cn/my/prizes" || completed.Purpose != ClaimOAuth || tokens != 1 {
		t.Fatalf("invalid callback: %s, exchanges %d", completed.ReturnPath, tokens)
	}
	_, err = s.OAuthCallback(ctx, state, state, "code")
	requireKey(t, err, "oauthState")
	identity, err := s.ClaimIdentity(ctx, completed.Token)
	check(t, err)
	if len(identity) != 1 || identity[0] != s.fingerprint("channel", channel) {
		t.Fatalf("invalid identity: %#v", identity)
	}
	_, err = s.User(ctx, completed.Token)
	requireKey(t, err, "unauthenticated")
}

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
