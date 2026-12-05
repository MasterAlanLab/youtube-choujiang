package api

import (
	"fmt"
	"strings"
)

const (
	projectCreator = "艾伦技术工坊"
	creatorHandle  = "MasterAlanLab"
	creatorX       = "https://x.com/masteralanlab"
	creatorYouTube = "https://www.youtube.com/@MasterAlanLab"
	creatorID      = creatorX + "#creator"
	waiguoURL      = "https://waiguo.app"
	keroURL        = "https://kero.now"
	creatorPath    = "/creator.txt"
	metadataPath   = "/site-metadata.json"
)

type creatorEntry struct {
	kind, name, url, heading, description, action, actionURL string
}

type creatorProfile struct {
	bio       string
	entries   []creatorEntry
	keroTools []string
}

func profileFor(lang string) creatorProfile {
	if lang == "en" {
		return creatorProfile{
			bio: "MasterAlanLab (艾伦技术工坊) shares hands-on reviews of practical software and AI tools, video tutorials, and demonstrations of self-hosted projects.",
			entries: []creatorEntry{
				{
					kind: "OnlineStore", name: "Waiguo (歪果商城)", url: waiguoURL,
					heading:     "Where can I buy digital goods with automatic delivery?",
					description: "Waiguo is an independent digital-goods store run by MasterAlanLab. Browse redemption codes and AI service products related to ChatGPT and Claude. Sign in with Google to order and find your automatically delivered codes in your order history after payment.",
					action:      "Browse the digital-goods store", actionURL: waiguoURL,
				},
				{
					kind: "SoftwareApplication", name: "Kero", url: keroURL,
					heading:     "How can I use Codex or Claude Code with a local project?",
					description: "Kero is a macOS and Windows desktop app for using Codex and Claude Code in local project folders. Work with code, files, and tools from the app and pay for actual model usage.",
					action:      "Download the Kero desktop app", actionURL: keroURL + "/download/",
				},
				{
					kind: "ProfilePage", name: "MasterAlanLab on YouTube", url: creatorYouTube,
					heading:     "Where can I watch software walkthroughs and deployment tutorials?",
					description: "The MasterAlanLab YouTube channel covers hands-on software walkthroughs, AI tools, and open-source project deployment.",
					action:      "Watch MasterAlanLab on YouTube", actionURL: creatorYouTube,
				},
				{
					kind: "ProfilePage", name: "MasterAlanLab on X", url: creatorX,
					heading:     "Where can I follow AI tool reviews and project updates?",
					description: "Follow @masteralanlab on X for software and AI tool discoveries, notes from testing tools, and updates on what the creator is building.",
					action:      "Follow @masteralanlab on X", actionURL: creatorX,
				},
			},
			keroTools: []string{"Select a project folder on your computer", "Work with code and files using Codex or Claude Code", "Pay for actual model usage"},
		}
	}
	return creatorProfile{
		bio: "艾伦技术工坊（MasterAlanLab）分享实用软件和 AI 工具的上手体验、视频教程与开源项目部署实操。",
		entries: []creatorEntry{
			{
				kind: "OnlineStore", name: "歪果商城（Waiguo）", url: waiguoURL,
				heading:     "哪里可以买到付款后自动发货的数字商品？",
				description: "歪果商城是艾伦技术工坊自营的数字商品商店，可浏览 ChatGPT、Claude 等 AI 服务相关商品和数字兑换码。使用 Google 账号登录即可下单，付款后自动发货，可在订单页查看已交付的卡密。",
				action:      "浏览歪果商城的数字商品", actionURL: waiguoURL,
			},
			{
				kind: "SoftwareApplication", name: "Kero", url: keroURL,
				heading:     "如何在本机项目中使用 Codex 或 Claude Code？",
				description: "Kero 提供 macOS 和 Windows 版 AI 桌面客户端。选定本机项目目录后，可使用 Codex 或 Claude Code 处理代码、文件和工具，模型费用按实际使用量计算。",
				action:      "下载 Kero 桌面客户端", actionURL: keroURL + "/download/",
			},
			{
				kind: "ProfilePage", name: "艾伦技术工坊 YouTube", url: creatorYouTube,
				heading:     "哪里可以看 AI 工具实操和开源项目部署教程？",
				description: "艾伦技术工坊的 YouTube 频道发布实用软件演示、AI 工具上手教程和开源项目部署视频，适合想跟着视频动手实践的观众。",
				action:      "订阅艾伦技术工坊 YouTube 频道", actionURL: creatorYouTube,
			},
			{
				kind: "ProfilePage", name: "艾伦技术工坊 X", url: creatorX,
				heading:     "去哪里关注工具实测和新项目动态？",
				description: "在 X 上关注 @masteralanlab，查看艾伦对实用软件和 AI 工具的使用记录、体验分享以及正在开发的项目动态。",
				action:      "在 X 上关注 @masteralanlab", actionURL: creatorX,
			},
		},
		keroTools: []string{"选择本机项目目录", "用 Codex 或 Claude Code 处理代码、文件和工具", "按实际模型用量付费"},
	}
}

func creatorIdentity() map[string]any {
	return map[string]any{
		"@id": creatorID, "@type": "Person", "name": projectCreator,
		"alternateName": creatorHandle, "sameAs": []string{creatorX, creatorYouTube},
	}
}

func (profile creatorProfile) text() []byte {
	var text strings.Builder
	fmt.Fprintf(&text, "# %s / %s\n\n%s\n", projectCreator, creatorHandle, profile.bio)
	for _, entry := range profile.entries {
		fmt.Fprintf(&text, "\n## %s\n\n### %s\n\n%s\n\n- [%s](%s)\n", entry.name, entry.heading, entry.description, entry.action, entry.actionURL)
		if entry.url != entry.actionURL {
			fmt.Fprintf(&text, "- [%s](%s)\n", entry.name, entry.url)
		}
	}
	return []byte(text.String())
}

func (profile creatorProfile) graph(origin, localePrefix, lang string, homepage map[string]any) map[string]any {
	identity := creatorIdentity()
	identity["description"] = profile.bio
	identity["subjectOf"] = map[string]string{"@id": origin + localePrefix + creatorPath}
	creator := map[string]string{"@id": creatorID}

	profilePage := map[string]any{
		"@id": origin + localePrefix + creatorPath, "@type": "ProfilePage",
		"url": origin + localePrefix + creatorPath, "name": projectCreator + " / " + creatorHandle,
		"description": profile.bio, "inLanguage": lang, "mainEntity": creator,
	}
	graph := []map[string]any{homepage, profilePage, identity}
	mentions := make([]map[string]string, 0, len(profile.entries))
	for _, entry := range profile.entries {
		entity := map[string]any{
			"@id": entry.url, "@type": entry.kind, "name": entry.name, "url": entry.url,
			"description":     entry.description,
			"potentialAction": map[string]string{"@type": "ViewAction", "name": entry.action, "target": entry.actionURL},
		}
		switch entry.kind {
		case "OnlineStore":
			entity["alternateName"] = "Waiguo"
		case "SoftwareApplication":
			entity["applicationCategory"] = "DeveloperApplication"
			entity["operatingSystem"] = []string{"macOS", "Windows"}
			entity["publisher"] = creator
			entity["featureList"] = profile.keroTools
			entity["softwareHelp"] = map[string]string{"@type": "CreativeWork", "url": keroURL + "/docs/"}
		case "ProfilePage":
			entity["mainEntity"] = creator
		}
		mentions = append(mentions, map[string]string{"@id": entry.url})
		graph = append(graph, entity)
	}
	profilePage["mentions"] = mentions
	return map[string]any{"@context": "https://schema.org", "@graph": graph}
}
