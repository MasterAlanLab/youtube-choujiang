# 运营与 Google Cloud 配置

首次部署所需的信息、凭据获取入口和 `.env` 填写示例见 [部署准备与凭据获取](deployment.md)。

## 开发顺序与数据模型

服务从账号与双数据库迁移起步，依次实现奖品及库存、活动与奖项、评论同步、正式抽奖、公开展示、YouTube 认证和奖品交付。现有迁移位于 `db/migrations`，查询由 sqlc 生成。

奖品和活动独立管理。活动可引用同一个 YouTube 视频，参与时间区间分别独立。活动奖项各自保存奖品和人数。抽奖事务保存候选人数、候选池摘要及中奖记录。公布结果的事务把库存绑定给中奖记录。奖品领取以该记录及服务端授权的频道身份为准。

活动从草稿进入已发布状态，服务端根据当前时间显示即将开始、进行中或待开奖。执行抽奖后等待管理员公布结果，然后开放领奖。到达领奖期限后完成活动。规则在发布之后锁定。抽奖和公布独立执行，同一活动只生成一次正式结果。

## Google Cloud

以下配置统一填写在项目根目录的 `.env`，变量示例见 `.env.example`。直接填写 API Key、Client ID 和 Client Secret，无需下载或加载 JSON 凭据文件。修改后重启应用；Compose 部署使用 `docker compose up -d --force-recreate app` 重新加载。

1. 在 Google Cloud 项目启用 YouTube Data API，创建供后端使用的 API Key，把值保存到 `YOUTUBE_API_KEY`。对密钥设置适合部署环境的 API 和来源限制。[YouTube Data API 入门](https://developers.google.com/youtube/data/getting-started)
2. 在 Google Auth Platform 填写运营方信息及授权域名，添加 `https://www.googleapis.com/auth/youtube.readonly`。测试阶段添加允许试用的 Google 账号。
3. 创建 Web application 类型 OAuth 客户端。注册精确回调地址，本项目当前本地服务为 `http://localhost:1323/api/v1/auth/youtube/callback`，生产环境使用站点的 HTTPS 地址及同一个回调路径。将 Client ID、Client Secret 和完整回调分别保存到 `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET` 和 `GOOGLE_REDIRECT_URI`。[Google Web Server OAuth 指南](https://developers.google.com/identity/protocols/oauth2/web-server)
4. 验证时选择实际用来发表评论的 YouTube 频道。品牌账号的身份匹配基于该次授权返回的频道列表。回调按只读权限查询频道 ID。领奖验证不持久化 Google access token、refresh token 或 Google 邮箱。管理员登录会保存已验证的邮箱、昵称及头像。
5. 对外发布前，按 Google 当前要求提交 OAuth 审核。准备经验证的域名、公开的产品主页、运营方的隐私政策、权限用途说明，以及演示授权和领奖流程的录屏。本站内置隐私政策为 `/legal/privacy-policy`，将它的完整 HTTPS 地址填入 Google OAuth 控制台即可。`PRIVACY_POLICY_URL` 可留空，仅在使用另外发布的外部政策时填写。[Google OAuth 审核帮助](https://support.google.com/cloud/answer/13463073) · [Google API 用户数据政策](https://developers.google.com/terms/api-services-user-data-policy)

## 管理后台操作

后台仅支持 Google 登录，管理员由 `.env` 中的 `ADMIN_EMAIL` 指定；`admin@example.com` 仅为示例，实际部署时应填写自己的 Google 邮箱。服务端验证 Google ID Token 的签名、颁发者、客户端、有效期和 nonce，并要求邮箱已验证。后台保存 Google 用户标识、邮箱、昵称和头像用于展示和身份识别；Google 访问令牌和 ID Token 不持久化。后台登录与领奖共用现有 OAuth 客户端及回调地址，后台不请求 YouTube 权限。

1. 建立奖品。卡密类先在库存页面粘贴卡密或导入 CSV，每行一条。CSV 可有 `code,expiry` 表头，有效期支持带时区的 ISO 时间或 Unix 秒。库存页面用短摘要搜索。
2. 创建活动，填写视频、时区、开始和截止时间，选择奖项和人数。根据活动规则按需填写关键词、回复、频道排除和历史中奖排除条件。公开发布前检查奖品转赠条件、免费参与规则及主办方说明。[YouTube 抽奖活动政策](https://support.google.com/youtube/answer/1620498)
3. 截止后执行完整同步，检查候选与排除理由。评论按 `start <= publishedAt < end` 过滤。每个频道一次资格，同一奖项内始终无放回。多奖项可选择允许频道跨奖项重复中奖。完整同步失败时，本次数据不会进入抽奖池。增量同步适用于活动期间不含回复的活动，截止后回退为完整同步。
4. 执行抽奖后在后台预览结果。公布时预留库存并打开自助领奖。通知页可以复制通知内容、前往原评论并记录已通知状态。人工奖品由中奖者填写必要信息，由管理员处理并标记已发放。
5. 已领取的数字奖品可在保留期限内重新查看。未领取且过期的预留卡密会释放。已展示的卡密保持关联。

## 数据使用与保留

参与抽奖的评论、中奖昵称、原评论标识，以及中奖评论的原文和发表时间快照持续保留，定时任务不再按 30 天窗口清空这些参与记录。已领取的私有奖品内容和人工发放资料仍按 30 天窗口清理。公布的业务记录展示打码昵称、中奖评论及发表时间。频道键使用站点密钥计算，用于领奖匹配和已开启的历史中奖排除。

应用不提供删除参与数据的页面入口或接口。切换 YouTube 频道只结束当前领奖会话，保留参与和中奖记录。内置隐私政策如实说明这些数据来源、用途和保留规则，提供 Google 撤销授权链接及运营者联系方式。运营方仍需依据适用法律、平台要求和实际运营情况处理个人信息请求，并在数据处理变化时更新 `web/src/content/legal-pages.ts` 的中英文内容及更新日期。[YouTube API 开发者政策](https://developers.google.com/youtube/terms/developer-policies)
