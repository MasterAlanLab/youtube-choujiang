# YouTube抽奖助手

<!-- ghcr-description:start -->
YouTube 评论抽奖与自助领奖工具。支持 Google 登录、中奖名单展示和奖品管理。
<!-- ghcr-description:end -->

用 YouTube Data API 读取视频评论，按频道 ID 去重，活动截止后由管理员抽奖。公开页面展示脱敏名单，中奖者使用参与抽奖的 YouTube 频道验证身份并自助领取奖品。

采用 Go、Echo v5、sqlc、SQLite/PostgreSQL、Solid 2、Vite、Tailwind CSS v4 和 Bun。

## 本地启动

需要 Go 1.26、Bun 1.4.5、Node.js 22.12+ 和 Python 3（生成数据库适配器时使用）。

```sh
cp .env.example .env
make deps
make dev
```

- 默认中文首页 `http://localhost:5173/`
- 进行中页面演示 `http://localhost:5173/demo`
- 开奖页面演示 `http://localhost:5173/demo/results`
- 管理后台 `http://localhost:5173/admin`
- 可通过语言菜单切换英文，对应页面使用 `/en` 前缀。旧 `/zh-cn` 链接会重定向到中文页面。

SQLite 默认使用 `app.db`。首次运行时自动执行迁移。未发布活动时首页显示明确标记的独立样例。样例不会修改数据库。

后台仅支持 Google 登录。将 `.env` 的 `ADMIN_EMAIL` 设为自己的 Google 邮箱（示例：`admin@example.com`），配置 Google OAuth 客户端后，使用该邮箱对应的 Google 账号登录即可自动成为管理员。后台会显示该账号的邮箱、昵称和头像。示例邮箱不能直接用于实际登录。

使用 `openssl rand -base64 32` 生成并保存 `DATA_ENCRYPTION_KEY`。加密密钥用于保护卡密、专属内容和人工发放信息，也用于频道身份摘要。已有数据时更换密钥会使已有奖品无法解密，并使已有频道身份失效。

应用运行配置统一写在项目根目录的 `.env`，`.env.example` 提供示例。真实评论同步使用 `YOUTUBE_API_KEY`，后台 Google 登录与领奖验证共用 `GOOGLE_CLIENT_ID` 和 `GOOGLE_CLIENT_SECRET`。管理后台显示配置状态和对应变量名。修改配置后重启本地进程，Compose 部署则运行 `docker compose up -d --force-recreate app`。

内置中英文政策页面：隐私政策 `/legal/privacy-policy`、服务条款 `/legal/terms`、Cookie 政策 `/legal/cookies`；英文页面使用 `/en` 前缀。页脚、管理后台和授权前提示提供入口。

运营者和联系邮箱通过未提交的运行环境变量 `OPERATOR_NAME`、`OPERATOR_CONTACT` 提供，源码不包含真实运营信息。名称、邮箱、域名及镜像地址均使用中性示例，部署时应替换为自己的配置。Google OAuth 控制台的隐私政策地址应填写正式站点的完整 HTTPS 地址，例如 `https://draw.example.com/legal/privacy-policy`。`PRIVACY_POLICY_URL` 仅用于另外配置的外部隐私政策链接。配置步骤见 [运营与 Google Cloud 指南](docs/operations.md)。

## Docker Compose 部署

首次部署前，请按 [部署准备与凭据获取](docs/deployment.md) 准备服务器、域名、Google API/OAuth 凭据和加密密钥。文档包含获取入口、`.env` 填写示例、管理员初始化和上线验证步骤。

```sh
cp .env.example .env
docker compose up -d --build --wait
```

默认访问 `http://localhost:1323/`，管理后台在 `/admin`，领奖页在 `/my/prizes`。访问 `/admin/login` 点击 Google 登录，仅 `ADMIN_EMAIL` 对应的已验证 Google 邮箱可进入后台。后台与领奖共用已登记的 `/api/v1/auth/youtube/callback` 回调地址。

升级到 Google 登录时，迁移会移除旧密码字段、注销旧后台会话并撤销原手动管理员标记。已有活动、开奖和奖品记录会保留。

应用启动时会执行数据库迁移。默认 SQLite 数据存放在 `app_data` 命名卷，普通 `docker compose down` 会保留数据。若已有旧版部署的 `./data/app.db`，启动新版前在 `.env` 设置 `GIVEAWAY_DATA_SOURCE=./data`，容器仍会使用原有文件。宿主机上的绑定目录须允许 UID 1000 写入。[Docker 卷文档](https://docs.docker.com/engine/storage/volumes/)

对外部署时，把 `APP_URL` 设为浏览器访问的 HTTPS 地址，并把相同地址下的 `/api/v1/auth/youtube/callback` 注册到 Google Cloud。应用会根据 HTTPS 自动启用安全 Cookie。如果反向代理与应用运行在同一宿主机，可以设置 `GIVEAWAY_BIND_ADDRESS=127.0.0.1`。在代理会覆盖客户端转发头的情况下启用 `TRUST_PROXY=true`。使用真实 YouTube 接口或导入卡密前，在 `.env` 持久保存 `DATA_ENCRYPTION_KEY`，并随数据库备份。

使用 Compose 自带的 PostgreSQL 时，在 `.env` 设置 `DB_DRIVER=postgres` 和 `DB_PASSWORD`。默认连接 `postgres:5432`，数据库名为 `giveaway`。使用已有 PostgreSQL 时，可在 `.env` 设置 `DATABASE_URL` 和 `DB_DRIVER=postgres`，然后按默认命令启动应用。

```sh
docker compose --profile postgres up -d --build --wait
```

## GitHub Actions 镜像发布

推送 `v*` 标签会触发 [发布工作流](.github/workflows/release.yml)，构建 `linux/amd64` 和 `linux/arm64` 镜像，推送到 `ghcr.io/example-owner/example-repo:<标签>`，随后创建包含更新日志的 GitHub Release。镜像只使用版本标签，不生成 `latest`。

```sh
make lint && make test
git tag v0.1.0
git push origin v0.1.0
```

发版前应先提交并推送对应代码。工作流使用 GitHub 自动提供的 `GITHUB_TOKEN`，无需额外配置发布用 PAT；应用的 Google 凭据、API Key 和加密密钥仅在容器运行时提供。镜像拉取和部署方式见 [镜像发布与部署](docs/docker.md)。

## 宿主机构建

```sh
make tools
make build
make run
```

Go 进程在 `1323` 同时提供 API 和静态文件。以 `make run` 独立运行时，`APP_URL` 应填写实际访问地址。

## 验证

```sh
make test
make lint
make sqlc-generate
```

默认业务集成测试使用 SQLite。设置 `GIVEAWAY_TEST_POSTGRES` 为测试数据库连接后可运行同一套测试，测试会创建并删除独立 schema。

接口清单见 [API](docs/api.md)。活动状态机、后台流程以及数据保留说明见 [运营指南](docs/operations.md)。
