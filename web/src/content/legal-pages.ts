import type { Locale } from "../i18n";

export type LegalPageKind = "privacy" | "terms" | "cookies";

interface LegalSection {
  id: string;
  heading: string;
  paragraphs: string[];
  links?: { label: string; href: string }[];
  table?: { headings: string[]; rows: string[][] };
}

interface LegalPageContent {
  title: string;
  description: string;
  sections: LegalSection[];
}

export const legalUpdatedAt = "2026-12-04";

export const legalPages: Record<
  Locale,
  Record<LegalPageKind, LegalPageContent>
> = {
  "zh-CN": {
    privacy: {
      title: "隐私政策",
      description:
        "了解我们如何处理抽奖活动、Google 登录和领奖过程中涉及的信息，以及你可以如何管理这些信息。",
      sections: [
        {
          id: "scope",
          heading: "适用范围",
          paragraphs: [
            "本政策适用于本站提供的 YouTube 评论抽奖、结果展示和领奖服务。本站运营者及联系方式见本页信息；具体活动的主办方、参与规则和奖品说明以活动页面公示为准。浏览公开活动和本政策无需登录。",
          ],
        },
        {
          id: "collection",
          heading: "我们处理哪些信息",
          paragraphs: [
            "活动主办方同步指定 YouTube 视频的公开评论时，本站会记录评论标识、评论者昵称、评论原文、发表时间，以及用于匹配频道的标识摘要。中奖后，还会记录所属活动、奖项、开奖时间、通知情况和领奖状态。",
            "你领取需要人工发放的奖品时，我们保存你主动填写的必要联系或发放资料。请只填写该奖品所需的信息，不要提交账号密码、支付密码等无关敏感信息。",
            "为完成访问、安全防护及故障排查，服务器会处理必要的技术信息，例如用于限流的 IP 地址，以及请求路径、时间、状态和请求标识。",
          ],
        },
        {
          id: "google",
          heading: "Google 登录与 YouTube 授权",
          paragraphs: [
            "管理员通过 Google 登录时，本站请求基本身份、邮箱和个人资料权限，保存 Google 用户标识、已验证邮箱、名称和头像，用于识别管理员和展示账号信息。普通领奖用户不通过此流程建立管理员账号。",
            "领奖验证只请求 YouTube 只读权限，用于查询你授权账号拥有的频道，并与中奖频道匹配。频道标识会转换为站点专用摘要。该验证流程不持久保存你的 Google 邮箱、Google 访问令牌或刷新令牌；管理员登录取得的 Google 令牌同样不持久保存。",
            "本站使用 YouTube API 服务，不获取你的 Google 密码，也不会代表你发表评论、点赞、订阅频道或修改 YouTube 内容。你可以在 Google 账号的第三方连接设置中撤销授权。撤销授权会阻止后续授权访问，但不会自动删除本站已保存的活动记录。",
          ],
          links: [
            {
              label: "Google 隐私政策",
              href: "https://policies.google.com/privacy",
            },
            {
              label: "管理 Google 第三方连接与授权",
              href: "https://myaccount.google.com/connections",
            },
          ],
        },
        {
          id: "use",
          heading: "信息的用途与公开展示",
          paragraphs: [
            "这些信息用于核对参与条件、去重、执行已公布的抽奖规则、匹配中奖频道、展示结果、发放奖品、处理咨询及防止滥用。启用历史中奖排除规则的活动，会使用频道摘要核对历史中奖记录。",
            "公布的中奖名单会展示打码昵称、奖项、中奖评论原文及其发表时间。打码昵称不代表评论内容已匿名化；评论原文本身可能包含你在 YouTube 公开发布的信息。人工发放资料和私有奖品内容不会随中奖名单公开展示，授权管理员会因活动管理或奖品发放需要访问相关资料。",
          ],
        },
        {
          id: "sharing",
          heading: "信息共享与第三方服务",
          paragraphs: [
            "我们不出售个人信息，也不将 Google 用户数据用于广告或广告画像。除本政策说明的公开结果外，信息仅在提供服务所需的范围内供活动管理人员及必要的基础设施服务商处理，或在法律要求、维护用户和服务安全所必需时提供。",
            "Google 和 YouTube 会按各自政策处理登录、授权及 API 请求。活动页面的封面、奖品图片或头像可能来自第三方图片地址；加载这些图片时，你的浏览器会向相应提供方发送 IP 地址等访问所需信息。访问 YouTube 或其他外部链接后，适用对方的隐私与 Cookie 政策。",
            "信息可能由运营者及基础设施服务商在你所在国家或地区以外处理。具体活动如涉及其他发放服务商或额外资料，应由主办方在收集前另行说明。",
          ],
        },
        {
          id: "retention",
          heading: "信息保存期限",
          paragraphs: [
            "活动评论、中奖评论快照、频道摘要及活动和中奖记录作为活动历史持续保留，当前没有按 30 天自动清空这些参与记录的机制。退出登录、切换频道、清除 Cookie 或撤销 Google 授权均不会自动删除这些记录。",
            "已领取奖品的私有内容及人工发放资料在领取 30 天后停止提供，并由定期维护任务清理；已到领奖截止时间且未领取的中奖记录中的私有内容也会被清理。活动、中奖及领奖状态记录仍会保留。请及时保存你领取的奖品内容。",
            "授权流程记录和身份验证会话会在到期后清理。管理员资料与必要操作日志用于持续管理和安全追溯；如需处理个人信息，请按下文方式联系运营者。",
          ],
        },
        {
          id: "choices",
          heading: "你的选择与请求",
          paragraphs: [
            "你可以选择不进行 Google 授权；这不影响浏览公开页面，但无法完成需要频道身份验证的领奖。你也可以结束当前领奖会话、撤销 Google 授权，或通过浏览器清理本站 Cookie 和本地存储。",
            "如需访问、更正、删除或限制处理与你相关的信息，请通过本页联系方式联系运营者，并提供活动名称和可核实的频道信息。我们会核实身份，并依据适用法律及平台要求处理你的请求。本站目前没有自助删除参与或中奖记录的功能，不承诺通过退出或撤销授权自动删除历史记录。对本站数据的处理不会修改或删除 YouTube 上的原始评论。",
          ],
        },
        {
          id: "security",
          heading: "信息安全与未成年人",
          paragraphs: [
            "本站通过访问权限控制、会话验证及私有奖品和人工发放资料加密等措施保护信息。频道摘要用于减少直接暴露原始频道标识，并不等同于不可识别的匿名数据。互联网传输和存储无法保证绝对安全，请妥善保管 Google 账号及领取到的奖品内容。",
            "本服务不面向儿童。未成年人应符合所在地及具体活动的年龄要求，并在法律允许、监护人同意的情况下使用。发现涉及未成年人的不当信息处理时，请联系运营者。",
          ],
        },
        {
          id: "updates",
          heading: "Cookie 与政策更新",
          paragraphs: [
            "本站使用的身份验证 Cookie 和主题偏好存储详见 Cookie 政策。信息处理方式发生变化时，我们会更新本政策及日期；需要另行取得授权或同意的，会在相应处理开始前说明。你可以通过本页联系方式提出隐私相关问题或投诉。",
          ],
        },
      ],
    },
    terms: {
      title: "服务条款",
      description:
        "使用本站参与 YouTube 评论抽奖、查看开奖结果及领取奖品时适用的规则。",
      sections: [
        {
          id: "scope",
          heading: "服务与条款的适用",
          paragraphs: [
            "本站提供活动展示、公开评论整理、抽奖结果展示和奖品领取工具。继续使用相关功能前，请阅读本条款及隐私政策。具体活动由活动页面标示的主办方组织，参与条件、活动时区、奖品内容和截止时间以该活动公布的规则为准。",
          ],
        },
        {
          id: "eligibility",
          heading: "免费参与与活动规则",
          paragraphs: [
            "本站活动免费参与，无需向本站支付抽奖费用或购买商品。你应符合活动公布的年龄、地区及其他合法参与条件，并遵守 YouTube 社区准则。点赞、订阅等操作不应被用于人为操纵平台指标。",
            "活动可按已公布的规则设置评论时间范围、关键词、回复、频道排除及历史中奖排除条件。评论以 YouTube 返回的发表时间及活动所示时区判断；能否进入抽奖范围以同步结果和有效规则为准。多次留言不当然增加同一频道的中奖机会，跨奖项是否允许重复中奖由活动规则决定。",
          ],
          links: [
            {
              label: "YouTube 社区准则",
              href: "https://www.youtube.com/howyoutubeworks/policies/community-guidelines/",
            },
          ],
        },
        {
          id: "results",
          heading: "开奖与结果公布",
          paragraphs: [
            "活动主办方在完成评论同步和资格核对后组织开奖，并在本站公布结果。页面显示的开奖时间可能因同步失败、平台 API 限制或故障调整；主办方应说明重要变更，并按已公布规则处理。参与活动不保证中奖。伪造身份、刷量、冒领或其他违反规则的行为可导致资格被取消。",
          ],
        },
        {
          id: "claims",
          heading: "身份验证与奖品领取",
          paragraphs: [
            "领奖时须通过 Google 授权验证参与抽奖的 YouTube 频道，授权其他频道可能无法匹配中奖记录。管理员登录仅限获授权的 Google 管理员账号，不为普通领奖用户提供后台权限。",
            "请在活动所示截止时间内领取，并核对奖品的使用条件及有效期。人工发放奖品需要你提供真实、准确且必要的发放资料；不完整或错误的信息可能影响发放。",
            "卡密和专属内容展示后请自行妥善保存，不要公开或转发。本站通常只在领取后的 30 天内提供已领取私有内容的再次查看。未及时领取、内容已清理或奖品自身到期的处理，以活动规则及适用法律为准；如遇发放问题，请联系主办方。",
          ],
        },
        {
          id: "third-parties",
          heading: "YouTube 与第三方服务",
          paragraphs: [
            "本站使用 YouTube API 服务。使用相关功能也表示你同意受 YouTube 服务条款约束。Google 登录、YouTube 授权以及外部网站或奖品服务同时适用相应提供方的规则。",
            "YouTube 和 Google 不是本站活动的主办方、赞助方或背书方。在适用法律允许的范围内，参与者免除 YouTube 与该活动有关的责任；这不限制法律规定不得排除的权利或责任。",
          ],
          links: [
            {
              label: "YouTube 服务条款",
              href: "https://www.youtube.com/t/terms",
            },
            {
              label: "YouTube 抽奖活动政策",
              href: "https://support.google.com/youtube/answer/1620498",
            },
          ],
        },
        {
          id: "conduct",
          heading: "使用规范与内容权利",
          paragraphs: [
            "不得利用本站实施违法行为、冒用他人频道、窃取奖品、绕过身份验证、访问他人私有资料、传播恶意内容，或以自动化请求干扰服务。主办方应按公布的规则处理违规行为及争议。",
            "本站的名称、标识、页面设计和软件，以及第三方品牌和内容，分别属于相应权利人。你在 YouTube 发布内容的权利不会因参与本站活动而转让给本站；中奖评论可能按隐私政策作为活动结果的一部分展示。",
          ],
        },
        {
          id: "availability",
          heading: "服务变更与责任",
          paragraphs: [
            "我们会合理维护服务，但无法保证网络、Google、YouTube 或其他第三方服务始终可用。发生故障、规则变更或服务中止时，主办方应合理处理已公布活动及待发放奖品。对依法不得排除或限制的责任，本条款不作排除或限制，也不影响你所在地法律赋予的强制性权利。",
          ],
        },
        {
          id: "disputes",
          heading: "咨询、争议与条款更新",
          paragraphs: [
            "如对资格、开奖或奖品发放有疑问，请提供活动名称和相关事实，通过本页或活动页面的联系方式与运营者、主办方协商。无法协商解决的，可依法向有管辖权的机构寻求处理。条款更新会在本页公布并更新日期，重大变更会作适当提示，不追溯剥夺已经产生且依法受保护的权益。",
          ],
        },
      ],
    },
    cookies: {
      title: "Cookie 政策",
      description:
        "本站使用哪些 Cookie 和浏览器存储、它们的用途与保存期限，以及如何管理它们。",
      sections: [
        {
          id: "scope",
          heading: "Cookie 与本地存储是什么",
          paragraphs: [
            "Cookie 是浏览器为网站保存、并在后续请求中发送的小段数据；本地存储保存在当前浏览器中，不会像 Cookie 一样随每个请求自动发送。本站用它们维持身份验证、保护授权流程及记住主题偏好。语言由页面网址决定，不另设语言 Cookie。",
          ],
        },
        {
          id: "inventory",
          heading: "本站使用的项目",
          paragraphs: [
            "身份验证 Cookie 由本站设置，不同登录流程使用的项目不同。它们设置为 HttpOnly、SameSite=Lax；正式 HTTPS 部署同时启用 Secure。下列期限为当前应用规则，管理员会话期限可由运营者配置。",
          ],
          table: {
            headings: ["名称", "类型", "用途", "保存期限"],
            rows: [
              [
                "session_token",
                "必要 Cookie",
                "维持获授权管理员的登录状态",
                "默认 24 小时；以运营配置为准",
              ],
              [
                "claim_token",
                "必要 Cookie",
                "验证领奖频道并访问自己的奖品",
                "30 分钟",
              ],
              [
                "youtube_oauth",
                "必要 Cookie",
                "核对 Google / YouTube 授权请求，防止请求被冒用",
                "最长 10 分钟；回调后清除",
              ],
              [
                "youtube_return",
                "必要 Cookie",
                "授权完成后返回对应页面",
                "最长 10 分钟；回调后清除",
              ],
              [
                "giveaway-theme",
                "本地存储",
                "记住你选择的浅色或深色主题",
                "直到你清除本站数据或浏览器自动清理",
              ],
            ],
          },
        },
        {
          id: "third-parties",
          heading: "第三方 Cookie 与跟踪",
          paragraphs: [
            "本站目前未接入广告、跨站跟踪或第三方统计 Cookie，也没有这些用途的可选开关。Google 登录及 YouTube 授权在 Google 页面完成，Google 可能按照自身政策使用 Cookie。外部图片及链接也可能使浏览器连接相应提供方，第三方的 Cookie 不由本站控制。",
          ],
          links: [
            {
              label: "Google 关于 Cookie 的说明",
              href: "https://policies.google.com/technologies/cookies",
            },
          ],
        },
        {
          id: "manage",
          heading: "如何管理与清除",
          paragraphs: [
            "你可以在浏览器的隐私或网站数据设置中，查看、阻止或删除本站 Cookie 和本地存储。阻止必要 Cookie 可能导致管理员登录、频道验证或领奖失败；清除主题偏好后，网站会恢复默认主题。",
            "退出登录会结束对应会话。清除 Cookie 只影响当前浏览器的状态，不会删除服务器上的活动、中奖和领奖记录，也不等同于撤销 Google 授权。如需撤销授权，请访问 Google 的第三方连接设置；如需处理本站保存的信息，请联系运营者。",
          ],
          links: [
            {
              label: "管理 Google 第三方连接与授权",
              href: "https://myaccount.google.com/connections",
            },
          ],
        },
        {
          id: "updates",
          heading: "政策更新与联系",
          paragraphs: [
            "如将来新增分析、广告或其他非必要用途的技术，我们会先更新本政策，并在适用要求下提供相应说明和选择。有关当前存储项目或个人信息的问题，可通过本页联系方式联系运营者，并一并阅读隐私政策。",
          ],
        },
      ],
    },
  },
  en: {
    privacy: {
      title: "Privacy policy",
      description:
        "How we handle information for giveaways, Google sign-in and prize claims, and how you can manage it.",
      sections: [
        {
          id: "scope",
          heading: "Scope",
          paragraphs: [
            "This policy covers this site's YouTube comment giveaways, published results and prize claims. The operator and contact details appear on this page. Each activity identifies its organizer and its own eligibility, rules and prizes. You can browse public activities and this policy without signing in.",
          ],
        },
        {
          id: "collection",
          heading: "Information we process",
          paragraphs: [
            "When an organizer imports public comments from a specified YouTube video, we record comment identifiers, author names, comment text, publication times and derived identifiers for matching channels. Winner records also contain the activity, award, draw time, notification history and claim status.",
            "For prizes requiring manual fulfillment, we store the necessary contact or delivery details you submit. Provide only what is needed for that prize, and do not submit passwords or unrelated sensitive information.",
            "To serve requests, prevent abuse and diagnose problems, servers process necessary technical information, such as IP addresses for rate limiting and request paths, times, status codes and identifiers.",
          ],
        },
        {
          id: "google",
          heading: "Google sign-in and YouTube authorization",
          paragraphs: [
            "Administrator sign-in requests basic identity, email and profile permissions. We store the Google user identifier, verified email, name and avatar to identify authorized administrators and display their profiles. The prize claim flow does not create an administrator account.",
            "Prize verification requests YouTube read-only access to identify channels owned by the authorized account and match the winning channel. Channel IDs are converted to site-specific identifiers. This flow does not persist your Google email, Google access tokens or refresh tokens. Google tokens obtained during administrator sign-in are not persisted either.",
            "This site uses YouTube API Services. We do not receive your Google password or post comments, like videos, subscribe to channels or modify YouTube content on your behalf. You can revoke access through your Google account's third-party connections settings. Revocation prevents further authorized access but does not automatically erase existing activity records stored here.",
          ],
          links: [
            {
              label: "Google Privacy Policy",
              href: "https://policies.google.com/privacy",
            },
            {
              label: "Manage Google third-party connections",
              href: "https://myaccount.google.com/connections",
            },
          ],
        },
        {
          id: "use",
          heading: "Uses and public results",
          paragraphs: [
            "We use this information to check eligibility, remove duplicates, apply published rules, match winning channels, display results, fulfill prizes, answer questions and prevent abuse. Activities that exclude previous winners use channel identifiers to check past results.",
            "Published winner lists show masked names, awards, winning comment text and publication times. Masking a name does not anonymize the comment itself, which may contain information you published on YouTube. Private prize content and manual fulfillment details are not published in winner lists. Authorized administrators can access relevant information to manage activities and fulfill prizes.",
          ],
        },
        {
          id: "sharing",
          heading: "Sharing and third-party services",
          paragraphs: [
            "We do not sell personal information or use Google user data for advertising or advertising profiles. Apart from the public results described here, information is handled by activity administrators and necessary infrastructure providers only as needed to deliver the service, or where required by law or necessary to protect users and the service.",
            "Google and YouTube process sign-in, authorization and API requests under their own policies. Activity covers, prize images and avatars may load from third-party addresses; your browser sends the provider information needed for those requests, such as your IP address. External sites, including YouTube, apply their own privacy and cookie policies.",
            "The operator and infrastructure providers may process information outside your country or region. Organizers must explain any additional fulfillment providers or data collection before requesting additional information.",
          ],
        },
        {
          id: "retention",
          heading: "Retention",
          paragraphs: [
            "Activity comments, winning comment snapshots, channel identifiers and activity and winner records are retained as activity history. There is currently no automatic 30-day deletion of these records. Signing out, switching channels, clearing cookies or revoking Google access does not automatically erase them.",
            "Private prize content and manual fulfillment details stop being available 30 days after the claim and are cleared by scheduled maintenance. Private content in unclaimed winner records is also cleared once the claim deadline has passed. Activity, winner and claim status records remain. Save your prize content promptly.",
            "Authorization flow records and authentication sessions are cleared after expiry. Administrator profiles and necessary audit logs support ongoing operation and security. Contact the operator for requests concerning personal information.",
          ],
        },
        {
          id: "choices",
          heading: "Your choices and requests",
          paragraphs: [
            "You may decline Google authorization and continue browsing public pages, but cannot complete a prize claim that requires channel verification. You can also end your claim session, revoke Google access or clear this site's cookies and local storage through your browser.",
            "To request access, correction, deletion or restrictions on processing, contact the operator using the details on this page and provide the activity name and verifiable channel information. We will verify your identity and handle requests according to applicable law and platform requirements. There is currently no self-service deletion of activity or winner records, and signing out or revoking access does not automatically delete history. Handling information stored here does not modify or delete the original YouTube comment.",
          ],
        },
        {
          id: "security",
          heading: "Security and minors",
          paragraphs: [
            "We use access controls, session verification and encryption for private prize content and manual fulfillment details. Derived channel identifiers reduce direct exposure of raw channel IDs but do not make the data anonymous. No transmission or storage system is absolutely secure. Protect your Google account and prize content.",
            "This service is not directed at children. Minors must meet local and activity-specific age requirements and may use it only where permitted by law and with a guardian's consent. Contact the operator if you believe information about a minor has been handled improperly.",
          ],
        },
        {
          id: "updates",
          heading: "Cookies and policy updates",
          paragraphs: [
            "Our Cookie policy describes authentication cookies and theme storage. We will update this policy and its date when processing changes, and explain any new use requiring authorization or consent before it begins. Use the contact details on this page for privacy questions or complaints.",
          ],
        },
      ],
    },
    terms: {
      title: "Terms of service",
      description:
        "Rules for using this site to enter YouTube comment giveaways, view results and claim prizes.",
      sections: [
        {
          id: "scope",
          heading: "Service and scope",
          paragraphs: [
            "This site provides activity listings, public comment processing, result displays and prize claim tools. Read these terms and the Privacy policy before continuing with the relevant features. Each activity is run by the organizer identified on its page; its published rules specify eligibility, time zone, prizes and deadlines.",
          ],
        },
        {
          id: "eligibility",
          heading: "Free participation and activity rules",
          paragraphs: [
            "Participation is free. You do not need to pay this site an entry fee or buy a product. You must meet the activity's lawful age, location and other eligibility requirements and follow YouTube's Community Guidelines. Likes, subscriptions and similar actions must not be used to manipulate platform metrics.",
            "Published rules may specify comment time windows, keywords, replies, channel exclusions and past-winner exclusions. Comment timing uses publication times returned by YouTube and the activity's stated time zone. Eligibility depends on synchronized data and valid rules. Repeated comments do not necessarily increase a channel's chances. Whether a channel may win across multiple awards depends on the activity's rules.",
          ],
          links: [
            {
              label: "YouTube Community Guidelines",
              href: "https://www.youtube.com/howyoutubeworks/policies/community-guidelines/",
            },
          ],
        },
        {
          id: "results",
          heading: "Draws and published results",
          paragraphs: [
            "Organizers conduct draws after importing comments and checking eligibility, then publish results here. Estimated draw times may change because of synchronization failures, API limits or outages. Organizers should explain material changes and follow the published rules. Participation does not guarantee a prize. Impersonation, artificial engagement, fraudulent claims or other rule violations may result in disqualification.",
          ],
        },
        {
          id: "claims",
          heading: "Verification and prize claims",
          paragraphs: [
            "Claims require Google authorization to verify the YouTube channel used to participate. A different channel may not match the winner record. Administrator sign-in is restricted to authorized Google administrator accounts and does not give claimants access to the admin area.",
            "Claim within the published deadline and check the prize's conditions and expiry. Manual fulfillment requires accurate and necessary contact or delivery information. Missing or incorrect details may delay or prevent delivery.",
            "Save redemption codes and private content when shown, and keep them confidential. Private claimed content is normally available to view again for 30 days after claiming. Missed claims, cleared content and expired prizes are handled under the activity's rules and applicable law. Contact the organizer about fulfillment problems.",
          ],
        },
        {
          id: "third-parties",
          heading: "YouTube and third-party services",
          paragraphs: [
            "This site uses YouTube API Services. By using the relevant features, you also agree to be bound by the YouTube Terms of Service. Google sign-in, YouTube authorization, external websites and prize services are subject to their providers' rules.",
            "YouTube and Google do not organize, sponsor or endorse this site's activities. To the extent permitted by law, participants release YouTube from liability related to the activity. This does not limit rights or liabilities that cannot lawfully be excluded.",
          ],
          links: [
            {
              label: "YouTube Terms of Service",
              href: "https://www.youtube.com/t/terms",
            },
            {
              label: "YouTube contest policies",
              href: "https://support.google.com/youtube/answer/1620498",
            },
          ],
        },
        {
          id: "conduct",
          heading: "Acceptable use and content rights",
          paragraphs: [
            "Do not use the site unlawfully, impersonate channels, steal prizes, bypass verification, access another person's private information, distribute malicious content or disrupt the service with automated requests. Organizers should handle violations and disputes under the published rules.",
            "The site's name, logo, design and software, and third-party brands and content, belong to their respective rights holders. Entering an activity does not transfer ownership of your YouTube content to this site. Winning comments may be displayed as part of activity results under the Privacy policy.",
          ],
        },
        {
          id: "availability",
          heading: "Availability, changes and liability",
          paragraphs: [
            "We take reasonable steps to maintain the service but cannot guarantee that networks, Google, YouTube or other providers will always be available. Organizers should reasonably handle published activities and pending prizes when outages, rule changes or service termination occur. These terms do not exclude or restrict liability that cannot lawfully be excluded or affect mandatory rights under the law where you live.",
          ],
        },
        {
          id: "disputes",
          heading: "Questions, disputes and updates",
          paragraphs: [
            "For questions about eligibility, draws or fulfillment, provide the activity name and relevant facts using the contact details on this page or the activity page. If a dispute cannot be resolved by discussion, you may seek relief from a competent authority under applicable law. Updates are published here with a revised date, with appropriate notice of material changes. They do not retrospectively remove accrued rights protected by law.",
          ],
        },
      ],
    },
    cookies: {
      title: "Cookie policy",
      description:
        "The cookies and browser storage this site uses, their purposes and lifetimes, and how to manage them.",
      sections: [
        {
          id: "scope",
          heading: "Cookies and local storage",
          paragraphs: [
            "Cookies are small pieces of data a browser stores for a site and sends with later requests. Local storage stays in the browser and is not automatically sent with each request. We use these technologies for authentication, authorization security and theme preferences. Language is determined by the page URL, without a separate language cookie.",
          ],
        },
        {
          id: "inventory",
          heading: "What this site stores",
          paragraphs: [
            "This site sets authentication cookies as needed for each sign-in flow. They use HttpOnly and SameSite=Lax, with Secure enabled for production HTTPS. The lifetimes below reflect the current application; the operator can configure the administrator session lifetime.",
          ],
          table: {
            headings: ["Name", "Type", "Purpose", "Lifetime"],
            rows: [
              [
                "session_token",
                "Essential cookie",
                "Keep an authorized administrator signed in",
                "24 hours by default; configured by the operator",
              ],
              [
                "claim_token",
                "Essential cookie",
                "Verify a claimant's channels and access their prizes",
                "30 minutes",
              ],
              [
                "youtube_oauth",
                "Essential cookie",
                "Validate Google / YouTube authorization requests against forgery",
                "Up to 10 minutes; cleared after the callback",
              ],
              [
                "youtube_return",
                "Essential cookie",
                "Return to the appropriate page after authorization",
                "Up to 10 minutes; cleared after the callback",
              ],
              [
                "giveaway-theme",
                "Local storage",
                "Remember the chosen light or dark theme",
                "Until you or your browser clear this site's data",
              ],
            ],
          },
        },
        {
          id: "third-parties",
          heading: "Third-party cookies and tracking",
          paragraphs: [
            "This site currently has no advertising, cross-site tracking or third-party analytics cookies, and no optional switches for these purposes. Google sign-in and YouTube authorization take place on Google pages, where Google may use its own cookies. External images and links may connect your browser to other providers, whose cookies are outside this site's control.",
          ],
          links: [
            {
              label: "How Google uses cookies",
              href: "https://policies.google.com/technologies/cookies",
            },
          ],
        },
        {
          id: "manage",
          heading: "Managing and clearing data",
          paragraphs: [
            "Use your browser's privacy or site data settings to inspect, block or remove this site's cookies and local storage. Blocking essential cookies may prevent administrator sign-in, channel verification or prize claims. Clearing theme storage restores the default theme.",
            "Signing out ends the corresponding session. Clearing cookies changes the current browser's state; it does not delete server-side activity, winner or claim records, or revoke Google authorization. Revoke access through Google third-party connections. Contact the operator about information stored by this site.",
          ],
          links: [
            {
              label: "Manage Google third-party connections",
              href: "https://myaccount.google.com/connections",
            },
          ],
        },
        {
          id: "updates",
          heading: "Updates and contact",
          paragraphs: [
            "If we introduce analytics, advertising or other non-essential technologies, we will first update this policy and provide information and choices as applicable. Contact the operator using the details on this page with questions about browser storage or personal information, and read the Privacy policy alongside this page.",
          ],
        },
      ],
    },
  },
};
