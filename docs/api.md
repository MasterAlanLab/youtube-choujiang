# API

统一前缀为 `/api/v1`。JSON 响应为 `{"code":0,"data":{},"message":"操作成功"}`。错误响应使用对应 HTTP 失败状态，`data` 为 null，`error` 为稳定的错误标识。默认使用中文响应；发送 `Accept-Language: en` 可获取英文响应。

写请求需要 `X-Giveaway-Request: 1`。浏览器请求存在 Origin 时，Origin 必须在服务端配置的允许列表内。写请求体限 64 KiB。Google 管理员和 YouTube 领奖使用不同的 HttpOnly 会话。

## 公开与认证

| 方法 | 路径 | 结果 |
| --- | --- | --- |
| GET | /health | 健康状态 |
| GET | /settings | 站点品牌、运营联系方式和 API 配置状态 |
| GET | /giveaways | 已公开活动 |
| GET | /giveaways/:slug | 活动、服务器时间、奖品、已公布的脱敏结果 |
| GET | /auth/google | 启动后台 Google 登录，return 可选 /admin 或 /en/admin |
| GET | /auth/session | 当前 Google 管理员的 ID、邮箱、昵称、头像及管理员权限 |
| POST | /auth/logout | 结束网站账号会话 |
| GET | /auth/youtube | 启动 YouTube OAuth，return 可选 /my/prizes 或 /en/my/prizes，兼容旧 /zh-cn/my/prizes |
| GET | /auth/youtube/callback | 校验并消费 state，按数据库中保存的授权用途完成 Google 后台登录或 YouTube 领奖验证 |
| POST | /auth/youtube/logout | 结束 YouTube 领奖会话 |
| GET | /me/prizes | 当前 YouTube 频道可查看的中奖记录 |
| POST | /me/prizes/:id/claim | 领取奖品，人工发放接收 contact 字段 |
| GET | /me/prizes/:id/content | 重看当前频道已领取的奖品 |

## 管理后台

以下路由需要网站会话及管理员权限。

| 方法 | 路径 | 操作 |
| --- | --- | --- |
| GET / POST | /admin/giveaways | 活动列表 / 创建草稿 |
| GET / PATCH | /admin/giveaways/:id | 查看或更新草稿 |
| POST | /admin/giveaways/:id/publish | 发布活动 |
| POST | /admin/giveaways/:id/cancel | 取消未开奖活动 |
| POST | /admin/giveaways/:id/sync | 启动完整同步，可传 mode=incremental |
| GET | /admin/giveaways/:id/comments | 评论与排除原因，可传 search、page |
| POST | /admin/giveaways/:id/draw | 冻结正式抽奖结果 |
| POST | /admin/giveaways/:id/publish-results | 预留奖品并公布中奖结果 |
| GET / POST | /admin/prizes | 奖品列表 / 添加奖品 |
| PATCH | /admin/prizes/:id | 更新奖品信息 |
| POST | /admin/prizes/:id/inventory | 导入 code 和 expiry 数组 |
| GET | /admin/inventory | 库存状态和卡密指纹 |
| POST | /admin/inventory/:id/disable | 禁用未分配卡密 |
| GET | /admin/winners | 中奖、通知和领取记录 |
| GET | /admin/winners/:id/contact | 查看已申请人工发放的资料 |
| POST | /admin/winners/:id/notify | 标记已人工通知 |
| POST | /admin/winners/:id/fulfill | 确认已完成发放 |
| GET | /admin/audit | 最近的操作记录 |

API 的时间字段统一为 Unix 秒。可选截止时间用 `0` 表示未设定。数据类型见 [Go 模型](../pkg/model/model.go) 和 [前端类型](../web/src/api/types.ts)。

中奖记录包含 `comment`（实际抽中评论的原文）和 `commentPublishedAt`（该评论的发表时间）。公开中奖名单、本人奖品和后台记录均使用抽奖时保存的评论快照；页面按活动时区显示到秒。既有中奖记录在升级时从尚未清理的评论缓存补全，无法补全的记录显示评论信息暂不可用。
