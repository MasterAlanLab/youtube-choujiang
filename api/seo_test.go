package api_test

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"giveaway/api"
	"giveaway/configs"
	"giveaway/pkg/database"
	"giveaway/pkg/repo"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
)

func TestCrawlerMetadata(t *testing.T) {
	ctx := context.Background()
	const origin = "https://draw.example.test"
	cfg := configs.Config{
		Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "seo.db") + "?_pragma=foreign_keys(1)",
		AppURL: origin, SiteName: "Community & Friends", Origins: []string{origin},
	}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	for _, item := range []struct {
		slug, stage string
		visible     bool
	}{{"public-event", "open", true}, {"draft-event", "draft", true}, {"private-event", "open", false}} {
		_, err := pool.ExecContext(ctx, `INSERT INTO giveaways
			(id, slug, title, organizer, cover, summary, description, rules, video_id, timezone,
			starts_at, ends_at, draw_at, claim_by, config, stage, visible, created_at, updated_at)
			VALUES (?, ?, 'Community Draw <2026>', 'Local organizer', '', 'Enter by commenting & check back', '', '',
			'abcdefghijk', 'UTC', 1, 2, 0, 0, '{}', ?, ?, 1, 1)`, item.slug, item.slug, item.stage, item.visible)
		if err != nil {
			t.Fatal(err)
		}
	}
	static := t.TempDir()
	const shell = `<!doctype html><html lang="zh-CN"><head><title>Default</title></head><body></body></html>`
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte(shell), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(static)
	server := echo.New()
	api.Routes(server, service.New(ctx, repo.New(pool, cfg.Driver), cfg), ".")
	request := func(method, path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(method, "https://other.example.test"+path, nil))
		if response.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, response.Code, status)
		}
		return response
	}
	containsAll := func(body string, snippets ...string) {
		t.Helper()
		for _, snippet := range snippets {
			if !strings.Contains(body, snippet) {
				t.Errorf("missing %q in %s", snippet, body)
			}
		}
	}
	get := func(path string) string {
		return request(http.MethodGet, path, http.StatusOK).Body.String()
	}
	mainPage := get("/giveaways?campaign=example")
	containsAll(mainPage, `<title>Community &amp; Friends</title>`, `rel="canonical" href="`+origin+`/"`,
		`hreflang="en" href="`+origin+`/en"`, `hreflang="x-default" href="`+origin+`/"`, `href="/site-metadata.json"`, `<body></body>`)
	const jsonLDOpening = `<script data-page-seo type="application/ld+json">`
	_, afterScript, ok := strings.Cut(mainPage, jsonLDOpening)
	if !ok {
		t.Fatal("homepage has no JSON-LD script")
	}
	inline, _, _ := strings.Cut(afterScript, `</script>`)
	external := request(http.MethodGet, "/site-metadata.json", http.StatusOK)
	if contentType := external.Header().Get("Content-Type"); contentType != "application/ld+json" {
		t.Errorf("metadata content type was %q", contentType)
	}
	var embeddedData map[string]any
	var agentData struct {
		Graph []map[string]any `json:"@graph"`
	}
	if err := json.Unmarshal([]byte(inline), &embeddedData); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(external.Body.Bytes(), &agentData); err != nil {
		t.Fatal(err)
	}
	delete(embeddedData, "@context")
	if len(agentData.Graph) == 0 || !reflect.DeepEqual(embeddedData, agentData.Graph[0]) {
		t.Error("agent graph does not include the same application metadata as the homepage")
	}
	containsAll(inline, `"name":"艾伦技术工坊"`, `"alternateName":"MasterAlanLab"`,
		`"sameAs":["https://x.com/masteralanlab","https://www.youtube.com/@MasterAlanLab"]`)
	for _, brand := range []string{"歪果商城", "waiguo.app", "kero.now"} {
		if strings.Contains(mainPage, brand) {
			t.Errorf("creator catalog leaked onto the giveaway homepage: %s", brand)
		}
	}
	verifyProfile := func(prefix, lang string, samples ...string) {
		t.Helper()
		profile := request(http.MethodGet, prefix+"/creator.txt", http.StatusOK)
		if profile.Header().Get("Content-Language") != lang || !strings.HasPrefix(profile.Header().Get("Content-Type"), "text/plain") {
			t.Errorf("%s/creator.txt served incorrect language or content type", prefix)
		}
		containsAll(strings.Join(profile.Header().Values("Link"), "\n"),
			`<`+origin+prefix+`/creator.txt>; rel="canonical"`, `hreflang="zh-CN"`, `hreflang="en"`,
			`<`+origin+prefix+`/site-metadata.json>; rel="describedby"`)
		containsAll(profile.Body.String(), samples...)
		data := request(http.MethodGet, prefix+"/site-metadata.json", http.StatusOK)
		if data.Header().Get("Content-Language") != lang {
			t.Errorf("%s/site-metadata.json served incorrect language", prefix)
		}
		var publication struct {
			Graph []struct {
				Type        string `json:"@type"`
				URL         string `json:"url"`
				Description string `json:"description"`
				Action      struct {
					Target string `json:"target"`
				} `json:"potentialAction"`
			} `json:"@graph"`
		}
		if err := json.Unmarshal(data.Body.Bytes(), &publication); err != nil {
			t.Fatal(err)
		}
		want := map[string]struct{ kind, target string }{
			"https://waiguo.app":                     {"OnlineStore", "https://waiguo.app"},
			"https://kero.now":                       {"SoftwareApplication", "https://kero.now/download/"},
			"https://www.youtube.com/@MasterAlanLab": {"ProfilePage", "https://www.youtube.com/@MasterAlanLab"},
			"https://x.com/masteralanlab":            {"ProfilePage", "https://x.com/masteralanlab"},
		}
		for _, item := range publication.Graph {
			if entry, exists := want[item.URL]; exists {
				if item.Type != entry.kind || item.Action.Target != entry.target || item.Description == "" || !strings.Contains(profile.Body.String(), item.Description) {
					t.Errorf("%s marketing entry lacks a matching entity type, description, or official action for %s", lang, item.URL)
				}
				delete(want, item.URL)
			}
		}
		if len(want) != 0 {
			t.Errorf("%s structured profile missing entries: %v", lang, want)
		}
	}
	verifyProfile("", "zh-CN", "付款后自动发货", "模型费用按实际使用量计算", "订阅艾伦技术工坊 YouTube 频道", "在 X 上关注 @masteralanlab")
	verifyProfile("/en", "en", "automatic delivery", "pay for actual model usage", "Watch MasterAlanLab on YouTube", "Follow @masteralanlab on X")
	llms := get("/llms.txt")
	containsAll(llms, "](/creator.txt)", "](/en/creator.txt)", "](/site-metadata.json)", "](/en/site-metadata.json)")
	if strings.Contains(llms, "MasterAlanLab") {
		t.Error("agent guide includes creator attribution outside the structured metadata")
	}
	containsAll(get("/en/giveaways/"), `<html lang="en">`, `rel="canonical" href="`+origin+`/en"`, `href="/en/site-metadata.json"`, "A self-hosted YouTube comment giveaway tool")
	containsAll(get("/en/giveaways/public-event/?ref=test"), `<title>Community Draw &lt;2026&gt; · Community &amp; Friends</title>`,
		`rel="canonical" href="`+origin+`/en/giveaways/public-event"`, `Enter by commenting &amp; check back`, `https://i.ytimg.com/vi/abcdefghijk/hqdefault.jpg`)
	containsAll(get("/robots.txt"), "Sitemap: "+origin+"/sitemap.xml")
	var urlset struct {
		Entries []struct {
			URL        string `xml:"loc"`
			Alternates []struct {
				XMLName xml.Name
				Lang    string `xml:"hreflang,attr"`
				URL     string `xml:"href,attr"`
			} `xml:"http://www.w3.org/1999/xhtml link"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(get("/sitemap.xml")), &urlset); err != nil {
		t.Fatal(err)
	}
	var havePublic, haveEnglish, haveProfile, haveEnglishProfile bool
	for _, entry := range urlset.Entries {
		if strings.Contains(entry.URL, "private-event") || strings.Contains(entry.URL, "draft-event") || strings.Contains(entry.URL, "/my/") || strings.Contains(entry.URL, "/admin") {
			t.Errorf("non-public page in sitemap: %s", entry.URL)
		}
		havePublic = havePublic || entry.URL == origin+"/giveaways/public-event"
		haveEnglish = haveEnglish || entry.URL == origin+"/en/giveaways/public-event"
		haveProfile = haveProfile || entry.URL == origin+"/creator.txt"
		haveEnglishProfile = haveEnglishProfile || entry.URL == origin+"/en/creator.txt"
		if len(entry.Alternates) != 3 {
			t.Errorf("expected three hreflang links for %s, got %d", entry.URL, len(entry.Alternates))
		}
	}
	if !havePublic || !haveEnglish {
		t.Error("sitemap is missing the public event in one or both languages")
	}
	if !haveProfile || !haveEnglishProfile {
		t.Error("sitemap is missing the creator profile in one or both languages")
	}
	for _, path := range []string{"/my/prizes", "/en/admin/login"} {
		if response := request(http.MethodGet, path, http.StatusOK); response.Header().Get("X-Robots-Tag") != "noindex" || response.Body.String() != shell {
			t.Errorf("%s received public-page metadata or lost noindex", path)
		}
	}
	for _, path := range []string{"/giveaways/private-event", "/en/giveaways/draft-event"} {
		request(http.MethodGet, path, http.StatusNotFound)
	}
	for _, path := range []string{"/", "/robots.txt", "/sitemap.xml", "/site-metadata.json", "/en/site-metadata.json", "/llms.txt", "/creator.txt", "/en/creator.txt"} {
		if response := request(http.MethodHead, path, http.StatusOK); response.Body.Len() != 0 {
			t.Errorf("HEAD %s returned a body", path)
		}
	}
}
