# 部署准备与凭据获取

应用配置统一保存在项目根目录的 `.env`，变量示例是 [`.env.example`](../.env.example)。以下以 Docker Compose、默认 SQLite 和正式 HTTPS 域名部署为例。

## 需要准备的信息

| 信息                                   | 用途与配置项                                                               | 去哪里获取                                               |
| -------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------- |
| 服务器公网 IP、登录方式和系统版本      | 上传项目、执行 Compose、配置域名解析                                       | 服务器提供商控制台；登录方式通常为 SSH 用户、端口和密钥  |
| 站点域名及 DNS 管理权限                | `APP_URL`，例如 `https://draw.example.com`                                 | 域名注册商或 DNS 服务商控制台                            |
| HTTPS 证书和反向代理                   | 接收公开访问并转发到应用的 `1323` 端口                                     | 服务器上已有的 Nginx、Traefik 或站点管理面板             |
| 可管理 Google Cloud 项目的 Google 账号 | 创建以下 API Key 和 OAuth 客户端                                           | [Google Cloud 控制台](https://console.cloud.google.com/) |
| YouTube Data API Key                   | `YOUTUBE_API_KEY`，用于读取公开视频评论                                    | Google Cloud 的「API 和服务 → 凭据」                     |
| OAuth Client ID、Client Secret         | `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET`，仅用于后台 Google 登录         | Google Auth Platform 的「Clients」                       |
| 固定的数据加密密钥                     | `DATA_ENCRYPTION_KEY`，用于计算参与频道摘要（去重、历史中奖排除）          | 首次部署时自行生成；已有数据时沿用原密钥                 |
| 主办方名称、联系邮箱、公开隐私政策地址 | `OPERATOR_NAME`、`OPERATOR_CONTACT`、`PRIVACY_POLICY_URL`                  | 由运营方提供；Google 授权页面也需要填写支持邮箱等信息    |
| 管理员 Google 邮箱                     | `ADMIN_EMAIL=admin@example.com`，首次 Google 登录自动建立管理员资料      | 使用该邮箱对应的 Google 账号；无需设置网站密码           |
| 中奖者联系领奖的邮箱、Telegram 链接    | `PRIZE_CONTACT_EMAIL`、`PRIZE_CONTACT_TELEGRAM`，显示在中奖名单和活动页  | 由运营方提供；Telegram 填完整 HTTPS 链接，如 `https://t.me/example` |

默认使用 SQLite，无需单独申请数据库或准备数据库密码。只有改用 PostgreSQL 时才需要额外的数据库连接信息，见下文。

## 1. 准备服务器和域名

服务器需要安装 Docker Engine 和 Compose 插件。按服务器的实际操作系统参考 [Docker Engine 安装文档](https://docs.docker.com/engine/install/) 和 [Compose 插件安装文档](https://docs.docker.com/compose/install/linux/)。安装后确认：

```sh
docker version
docker compose version
```

将域名的 DNS 记录指向提供网站入口的服务器，为域名启用 HTTPS。服务器需要能访问 Google 授权及 YouTube API；直接在服务器构建镜像时，还需要能下载基础镜像和项目依赖。

`APP_URL` 填写浏览器最终访问的完整来源，例如 `https://draw.example.com`，包含协议和必要的端口，不带 `/zh-cn` 等路径。

如果 Nginx 直接运行在宿主机，可将应用端口绑定到 `127.0.0.1`，代理目标使用 `http://127.0.0.1:1323`。如果代理本身也运行在容器中，需要按其 Docker 网络配置连接应用；同一网络中可使用应用服务名 `app:1323`。

## 2. 获取 YouTube Data API Key

Google API 支持用 OAuth 访问令牌替代 API Key；当前项目的后台评论同步使用 API Key，OAuth 仅用于后台 Google 登录，参与者无需授权。只填写 Client ID 和 Client Secret 不会自动获得用户访问令牌；若采用 OAuth 评论同步，还需要主办方授权和相应的令牌管理。[YouTube 身份验证说明](https://developers.google.com/youtube/data/guides/authentication)

1. 打开 [Google Cloud 控制台](https://console.cloud.google.com/)，创建或选择用于本站的项目。
2. 进入「API 和服务 → 库」，搜索并启用 **YouTube Data API v3**。
3. 进入「API 和服务 → 凭据」，选择「创建凭据 → API 密钥」。将获得的值填写到 `.env` 的 `YOUTUBE_API_KEY`。
4. 将该密钥的 API 限制设置为 YouTube Data API v3。本项目由服务器调用 API，有固定出口公网 IP 时，可使用 IP 地址限制。[YouTube 身份验证说明](https://developers.google.com/youtube/data/guides/authentication?hl=zh-cn) · [Google API Key 限制说明](https://docs.cloud.google.com/docs/authentication/api-keys)

这里需要限制的 IP 是访问 Google 时的出口公网 IP；使用 NAT 或出站代理时，需向服务器或网络服务商确认。

## 3. 获取 Google OAuth 凭据

在同一个 Google Cloud 项目中配置 Google Auth Platform：

1. **Branding**：填写应用名称「YouTube抽奖助手」、用户支持邮箱、开发者联系邮箱，以及站点主页、隐私政策和授权域名等信息。
2. **Audience**：选择 External。测试阶段将实际管理员邮箱添加为测试用户；文档中的 `admin@example.com` 仅为示例，需替换为自己的 Google 邮箱。
3. **Data Access**：只需添加后台登录所需的 `openid`、`email`、`profile`。本项目不再请求 `https://www.googleapis.com/auth/youtube.readonly`；如之前添加过，可以移除。[Google 授权页面配置步骤](https://developers.google.com/workspace/guides/configure-oauth-consent) · [Google 权限列表](https://developers.google.com/identity/protocols/oauth2/scopes)

进入 **Clients → Create client**，应用类型选择 **Web application**，在 **Authorized redirect URIs** 填入：

```text
https://draw.example.com/api/v1/auth/youtube/callback
```

将域名换成自己的实际域名。这个地址应填写在「重定向 URI」字段，必须与应用发送的地址完全一致，包括协议、域名、端口和路径。[Google Web Server OAuth 说明](https://developers.google.com/identity/protocols/oauth2/web-server)

「已获授权的 JavaScript 来源」和「已获授权的重定向 URI」是两个独立字段。前者填写域名来源，不带路径；本项目的回调需要在后者登记完整路径。例如本地应用地址为 `http://localhost:1323` 时，回调填写 `http://localhost:1323/api/v1/auth/youtube/callback`。遇到 `redirect_uri_mismatch`，先核对该客户端的重定向 URI 列表。

创建后，把 Client ID 和 Client Secret 分别填入 `.env` 的 `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET`。创建时及时保存 Client Secret；本项目直接读取这两个值，无需下载 JSON 凭据文件。

`GOOGLE_REDIRECT_URI` 可以省略，应用默认使用 `APP_URL` 加上 `/api/v1/auth/youtube/callback`。如果显式填写，必须与这个地址一致。中文和英文页面共用同一个回调地址，路径中不加 `/zh-cn`。

测试时使用管理员 Google 账号登录后台。只请求 `openid email profile` 时通常无需敏感权限审核；如 Google 控制台仍提示验证，按要求准备域名所有权、主页和隐私政策。[Google OAuth 验证指引](https://support.google.com/cloud/answer/13463073)

## 4. 准备加密密钥和运营方信息

首次部署且没有已有业务数据时，在自己的终端生成加密密钥：

```sh
openssl rand -base64 32
```

将输出完整保存到 `DATA_ENCRYPTION_KEY`，并随数据库备份。迁移或重新部署已有数据时，使用原来的密钥；更换它会改变频道身份匹配结果，去重和历史中奖排除将无法匹配旧记录。

本站已内置 `/legal/privacy-policy`、`/legal/terms` 和 `/legal/cookies` 三个中英文政策页面；英文页面使用 `/en` 前缀。运营者和联系邮箱从运行环境变量 `OPERATOR_NAME`、`OPERATOR_CONTACT` 读取，默认均为空。真实配置只应保存在未提交的 `.env` 或部署环境中；文档中的 `Example Operator`、`support@example.com` 均为示例。页面会读取部署时设置的公开运营信息。

Google OAuth 控制台的隐私政策地址可直接填写 `https://你的域名/legal/privacy-policy`；需要单独填写服务条款时，使用 `https://你的域名/legal/terms`。使用本站内置政策时，`PRIVACY_POLICY_URL` 可以留空；如另外发布外部政策，可填写其公开 HTTPS 地址，授权前提示将使用该链接。政策内容应与实际数据处理和运营安排保持一致，相关行为见 [运营指南](operations.md#数据使用与保留)。

## 5. 填写 .env 并启动

在项目根目录执行以下命令。已有 `.env` 时会保留原文件：

```sh
test -f .env || cp .env.example .env
```

编辑 `.env`，把以下示例中的占位内容换成实际值。此例假设反向代理运行在宿主机并覆盖客户端转发头：

```dotenv
APP_URL=https://draw.example.com
YOUTUBE_API_KEY=填入API密钥
GOOGLE_CLIENT_ID=填入OAuth客户端ID
GOOGLE_CLIENT_SECRET=填入OAuth客户端密钥
ADMIN_EMAIL=admin@example.com
DATA_ENCRYPTION_KEY=填入生成的加密密钥

SITE_NAME=YouTube抽奖助手
OPERATOR_NAME=填入主办方名称
OPERATOR_CONTACT=contact@example.com
PRIZE_CONTACT_EMAIL=prizes@example.com
PRIZE_CONTACT_TELEGRAM=https://t.me/example
PRIVACY_POLICY_URL=

DB_DRIVER=sqlite
COOKIE_SECURE=true
CORS_ALLOW_ORIGINS=https://draw.example.com
TRUST_PROXY=true
GIVEAWAY_BIND_ADDRESS=127.0.0.1
GIVEAWAY_PORT=1323
```

`GOOGLE_REDIRECT_URI` 由 `APP_URL` 自动推导，无需重复填写。默认 SQLite 使用 Compose 的 `app_data` 命名卷，容器内路径固定为 `/app/data/app.db`。

启动并等待健康检查通过：

```sh
docker compose up -d --build --wait
docker compose ps
```

网站默认使用中文，英文页面使用 `/en` 前缀，可通过页面语言菜单切换。在 `.env` 将 `ADMIN_EMAIL` 设置为实际管理员的 Google 邮箱（`admin@example.com` 仅为示例），访问 `https://draw.example.com/admin/login`，使用该邮箱对应的 Google 账号登录即可管理活动。只有 Google 返回已验证邮箱且匹配 `ADMIN_EMAIL` 时才会创建后台会话。

后台登录请求 `openid email profile`，获取 Google 用户标识、已验证邮箱、昵称和头像，回调使用已登记的 `/api/v1/auth/youtube/callback`。参与者和中奖者不需要登录或授权。[Google OpenID Connect 说明](https://developers.google.com/identity/openid-connect/openid-connect)

后续仅修改 `.env` 时，使用以下命令重新加载配置：

```sh
docker compose up -d --force-recreate app
```

## 6. 上线前验证

1. 打开站点和管理后台，确认 HTTPS 访问正常。
2. 在「系统设置」确认 YouTube Data API、Google 登录都显示「已配置」，领奖联系邮箱和 Telegram 显示正确。该状态表示所需变量非空，实际凭据是否可用还需继续验证。
3. 为真实的公开视频创建测试活动并同步评论，确认 API Key、网络和 API 配额可用。
4. 打开 `/winners`，确认领奖联系方式显示正确、邮箱和 Telegram 链接可以打开。
5. 备份业务数据和 `.env` 中的加密密钥。默认 SQLite 数据保存在 `app_data` 卷；重建容器时保留该卷。

## 可选：使用 PostgreSQL

使用 Compose 内置 PostgreSQL 时，自行设置数据库密码，在 `.env` 配置：

```dotenv
DB_DRIVER=postgres
DB_HOST=postgres
DB_PORT=5432
DB_USERNAME=postgres
DB_PASSWORD=填入数据库密码
DB_NAME=giveaway
DB_SSLMODE=disable
```

启动时增加 profile：

```sh
docker compose --profile postgres up -d --build --wait
```

如果使用已有数据库，向数据库管理方获取主机、端口、数据库名、用户名、密码和 SSL 要求，填写相应 `DB_*`；也可以直接填写其提供的 `DATABASE_URL`，该值优先于 `DB_*`。仅使用外部数据库时，无需启用 `postgres` profile。
