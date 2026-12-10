package api

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"giveaway/configs"
	"giveaway/pkg/model"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
)

const (
	defaultName = "YouTube抽奖助手"
	brandImage  = "/assets/brand/logo@2x.png"
)

type alternateURL struct {
	Lang string `xml:"hreflang,attr"`
	URL  string `xml:"href,attr"`
}

func localizedURLs(origin, path string) []alternateURL {
	enPath := "/en" + path
	if path == "/" {
		enPath = "/en"
	}
	return []alternateURL{{"zh-CN", origin + path}, {"en", origin + enPath}, {"x-default", origin + path}}
}

type pageMetadata struct {
	Lang, SiteName, Title, Description, URL, Image string
	Alternates                                     []alternateURL
	MetadataPath                                   string
	StructuredData                                 map[string]any
}

func metadata(cfg configs.Config, lang, path string, event *model.Event) pageMetadata {
	siteName := cfg.SiteName
	if siteName == "" {
		siteName = defaultName
	}
	name := siteName
	description := "自建 YouTube 评论抽奖网站。同步视频评论、按频道筛选参与者、公布中奖名单和中奖评论，中奖者联系主办方领奖。"
	if lang == "en" {
		if name == defaultName {
			name = "YouTube Giveaway Assistant"
		}
		description = "A self-hosted YouTube comment giveaway tool. Sync video comments, filter entries by channel, and publish winners with their winning comments so they can contact the organizer to claim prizes."
	}
	alternates := localizedURLs(cfg.AppURL, path)
	page := pageMetadata{
		Lang: lang, SiteName: name, Title: name, Description: description,
		URL: alternates[0].URL, Image: cfg.AppURL + brandImage, Alternates: alternates,
		MetadataPath: metadataPath,
	}
	if lang == "en" {
		page.URL = alternates[1].URL
		page.MetadataPath = "/en" + metadataPath
	}
	if event != nil {
		page.Title = event.Title + " · " + name
		page.Description = strings.Join(strings.Fields(event.Summary), " ")
		if page.Description == "" {
			page.Description = strings.Join(strings.Fields(event.Description), " ")
		}
		if page.Description == "" {
			if lang == "en" {
				page.Description = "See the rules, prizes, and results for the YouTube giveaway “" + event.Title + "”."
			} else {
				page.Description = "查看 YouTube 评论抽奖活动「" + event.Title + "」的规则、奖品和结果。"
			}
		}
		if runes := []rune(page.Description); len(runes) > 200 {
			page.Description = string(runes[:200]) + "…"
		}
		images := []string{event.Cover, event.VideoImage}
		if event.Video != "" {
			images = append(images, "https://i.ytimg.com/vi/"+event.Video+"/hqdefault.jpg")
		}
		for _, candidate := range images {
			if image, err := url.Parse(candidate); err == nil && (image.Scheme == "https" || image.Scheme == "http") && image.Hostname() != "" && image.User == nil {
				page.Image = image.String()
				break
			}
		}
		return page
	}
	creator := creatorIdentity()
	creator["subjectOf"] = map[string]string{"@id": strings.TrimRight(page.URL, "/") + creatorPath}
	page.StructuredData = map[string]any{
		"@context": "https://schema.org", "@type": "WebPage", "url": page.URL,
		"name": name, "description": description, "inLanguage": lang,
		"isPartOf": map[string]any{"@type": "WebSite", "@id": cfg.AppURL + "/#website", "url": cfg.AppURL + "/", "name": siteName},
		"mainEntity": map[string]any{
			"@type": "WebApplication", "@id": cfg.AppURL + "/#application", "url": cfg.AppURL + "/", "name": name,
			"applicationCategory": "UtilitiesApplication", "description": description,
			"creator": creator,
		},
	}
	return page
}

var metadataHTML = template.Must(template.New("metadata").Parse(`<title>{{.Title}}</title>
<meta data-page-seo name="description" content="{{.Description}}">
<link data-page-seo rel="canonical" href="{{.URL}}">
{{range .Alternates}}<link data-page-seo rel="alternate" hreflang="{{.Lang}}" href="{{.URL}}">
{{end}}<meta data-page-seo property="og:type" content="website">
<meta data-page-seo property="og:site_name" content="{{.SiteName}}">
<meta data-page-seo property="og:title" content="{{.Title}}">
<meta data-page-seo property="og:description" content="{{.Description}}">
<meta data-page-seo property="og:url" content="{{.URL}}">
<meta data-page-seo property="og:image" content="{{.Image}}">
<meta data-page-seo name="twitter:card" content="{{if .StructuredData}}summary{{else}}summary_large_image{{end}}">
{{if .StructuredData}}<meta data-page-seo name="author" content="` + projectCreator + `">
<link data-page-seo rel="help" type="text/plain" href="/llms.txt" title="AI agent guide">
<link data-page-seo rel="describedby" type="application/ld+json" href="{{.MetadataPath}}">
<script data-page-seo type="application/ld+json">{{.StructuredData}}</script>
{{end}}`))

// The SPA build supplies one static shell. Replace its title with the request's metadata.
func addMetadata(document []byte, page pageMetadata) ([]byte, error) {
	var head bytes.Buffer
	if err := metadataHTML.Execute(&head, page); err != nil {
		return nil, err
	}
	before, rest, hasTitle := bytes.Cut(document, []byte("<title>"))
	if _, after, closed := bytes.Cut(rest, []byte("</title>")); hasTitle && closed {
		document = bytes.Join([][]byte{before, head.Bytes(), after}, nil)
	} else {
		document = bytes.Replace(document, []byte("</head>"), append(head.Bytes(), []byte("</head>")...), 1)
	}
	return bytes.Replace(document, []byte(`lang="zh-CN"`), []byte(`lang="`+page.Lang+`"`), 1), nil
}

type sitemapURL struct {
	Location   string         `xml:"loc"`
	Alternates []alternateURL `xml:"xhtml:link"`
}

type sitemap struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	XHTML   string       `xml:"xmlns:xhtml,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func serveDocument(c *echo.Context, contentType string, data []byte) error {
	c.Response().Header().Set(echo.HeaderContentType, contentType)
	http.ServeContent(c.Response(), c.Request(), "", time.Time{}, bytes.NewReader(data))
	return nil
}

func crawlRoutes(e *echo.Echo, s *service.Service) {
	origin := s.Config.AppURL
	robots := func(c *echo.Context) error {
		return serveDocument(c, echo.MIMETextPlainCharsetUTF8, []byte("User-agent: *\nAllow: /\n\nSitemap: "+origin+"/sitemap.xml\n"))
	}
	llms := func(c *echo.Context) error {
		return serveDocument(c, echo.MIMETextPlainCharsetUTF8, []byte(agentGuide))
	}
	mapXML := func(c *echo.Context) error {
		events, err := s.PublicEvents(c.Request().Context())
		if err != nil {
			return err
		}
		data := sitemap{XHTML: "http://www.w3.org/1999/xhtml"}
		paths := []string{"/", "/legal/privacy-policy", "/legal/terms", "/legal/cookies", creatorPath}
		for _, event := range events {
			paths = append(paths, "/giveaways/"+event.Slug)
		}
		for _, path := range paths {
			alternates := localizedURLs(origin, path)
			for _, entry := range alternates[:2] {
				data.URLs = append(data.URLs, sitemapURL{entry.URL, alternates})
			}
		}
		xmlData, err := xml.Marshal(data)
		if err != nil {
			return err
		}
		return serveDocument(c, echo.MIMEApplicationXMLCharsetUTF8, append([]byte(xml.Header), xmlData...))
	}
	for path, fn := range map[string]echo.HandlerFunc{
		"/robots.txt": robots, "/llms.txt": llms, "/sitemap.xml": mapXML,
	} {
		e.GET(path, fn)
		e.HEAD(path, fn)
	}
	creatorRoutes(e, s)
}

func creatorRoutes(e *echo.Echo, s *service.Service) {
	origin := s.Config.AppURL
	alternates := localizedURLs(origin, creatorPath)
	for _, locale := range []struct{ lang, prefix string }{{"zh-CN", ""}, {"en", "/en"}} {
		profile := profileFor(locale.lang)
		profileText := profile.text()
		profilePath := locale.prefix + creatorPath
		jsonPath := locale.prefix + metadataPath
		profilePage := func(c *echo.Context) error {
			header := c.Response().Header()
			header.Set("Content-Language", locale.lang)
			header.Add("Link", fmt.Sprintf(`<%s>; rel="canonical"`, origin+profilePath))
			for _, alternate := range alternates {
				header.Add("Link", fmt.Sprintf(`<%s>; rel="alternate"; hreflang="%s"`, alternate.URL, alternate.Lang))
			}
			header.Add("Link", fmt.Sprintf(`<%s>; rel="describedby"; type="application/ld+json"`, origin+jsonPath))
			return serveDocument(c, echo.MIMETextPlainCharsetUTF8, profileText)
		}
		structuredData := func(c *echo.Context) error {
			home := metadata(s.Config, locale.lang, "/", nil).StructuredData
			delete(home, "@context")
			data, err := json.Marshal(profile.graph(origin, locale.prefix, locale.lang, home))
			if err != nil {
				return err
			}
			c.Response().Header().Set("Content-Language", locale.lang)
			return serveDocument(c, "application/ld+json", data)
		}
		e.GET(profilePath, profilePage)
		e.HEAD(profilePath, profilePage)
		e.GET(jsonPath, structuredData)
		e.HEAD(jsonPath, structuredData)
	}
}

const agentGuide = `# YouTube抽奖助手 / YouTube Giveaway Assistant

> Self-hosted YouTube comment giveaways with public results and winning comments. Winners contact the organizer to claim prizes.

## Machine-readable resources

- [中文品牌资料](/creator.txt): 项目作者、产品用途和官方入口。
- [English creator and product profile](/en/creator.txt): Product use cases and official destinations.
- [中文结构化数据](/site-metadata.json): Schema.org JSON-LD for the app, creator, products, and social profiles.
- [English structured data](/en/site-metadata.json): English entity descriptions and destination URLs.
- [Sitemap](/sitemap.xml): Canonical public pages for this deployment.
`
