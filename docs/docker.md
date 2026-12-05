# 镜像发布与部署

## GitHub Actions 发布流程

`.github/workflows/release.yml` 采用标签发布流程：

1. 推送 `v*` 标签后触发，例如 `v0.1.0` 或 `v0.2.0-rc.1`。
2. 检查 Dockerfile 中的 Go、Bun 版本与 `go.mod`、`web/package.json` 一致。
3. 使用 QEMU 和 Buildx 构建 `linux/amd64`、`linux/arm64` 镜像，复用 GitHub Actions 构建缓存。
4. 使用内置 `GITHUB_TOKEN` 登录 GHCR，推送 `ghcr.io/example-owner/example-repo:<标签>`。
5. 创建 GitHub Release：标题为标签加一言，接口不可用时使用固定句子；更新日志列出从上一个 `v*` 标签到本次标签之间的提交，首次发布列出全部提交。

包含 `-rc`、`-alpha` 或 `-beta` 的标签会标记为预发布。镜像只打原始版本标签，不生成 `latest`；部署和回滚均使用明确的版本号。普通分支推送和 Pull Request 不触发镜像发布。

工作流从 `GITHUB_REPOSITORY` 自动生成小写镜像名称，仓库转移或改名后无需手动修改工作流。文档中的 `example-owner/example-repo` 仅为示例，拉取和部署时请替换为自己的小写仓库名称。

## 发布版本

先提交并推送本次要发布的代码及工作流，再执行：

```sh
make lint && make test
git tag v0.1.0
git push origin v0.1.0
```

工作流负责构建和发布；代码检查、测试在打标签前运行。GitHub Actions 运行页可查看构建进度、镜像摘要及发布结果。

发布任务声明了 `contents: write` 和 `packages: write`，分别用于创建 GitHub Release 和推送 GHCR。默认使用 GitHub 自动生成的短期 `GITHUB_TOKEN`，不需要在仓库 Secrets 中保存发布用 PAT。仓库或组织需要允许 GitHub Actions 执行相应工作流；已有 GHCR 包如未关联当前仓库，需在包设置中授予该仓库 Actions 写入权限。

GHCR 包页面的简介来自 README 顶部 `ghcr-description` 标记之间的文字。该文字不能为空，也不能包含半角逗号。工作流将简介写入多架构镜像索引，并添加源仓库、版本和提交标识。

## 拉取和运行镜像

```sh
docker pull ghcr.io/example-owner/example-repo:v0.1.0
cp .env.example .env
# 按 docs/deployment.md 填写实际运行配置
docker run -d \
  --name youtube-choujiang \
  --restart unless-stopped \
  --env-file .env \
  -e APP_URL=http://localhost:1323 \
  -e SERVER_HOST=0.0.0.0 \
  -e SERVER_PORT=1323 \
  -e DB_PATH=/app/data/app.db \
  -p 1323:1323 \
  -v giveaway_app_data:/app/data \
  ghcr.io/example-owner/example-repo:v0.1.0
```

正式部署时，将 `APP_URL` 改为实际 HTTPS 地址，并按照 [部署准备](deployment.md) 配置 Google 回调、加密密钥、反向代理及数据库。容器自动选择对应 CPU 架构，并以 UID/GID 1000 运行；SQLite 数据需要持久挂载到 `/app/data`。

若包是私有的，先运行 `docker login ghcr.io`。用户名为 GitHub 账号，密码使用有该包读取权限及 `read:packages` 范围的 PAT。公开包可匿名拉取；包的公开或私有状态由 GHCR 包设置决定，不由本工作流自动更改。

## 本地构建

现有 Compose 部署命令仍在本地构建镜像：

```sh
docker compose up -d --build --wait
```

Dockerfile 自带完整构建阶段，不依赖宿主机的 `server`、`static/` 或 `web/dist/`。前端由 Node + Bun 构建，后端以 `CGO_ENABLED=0` 交叉编译；最终 Alpine 镜像仅运行 Go 服务。

`.dockerignore` 排除 `.git`、`.env`、私钥、数据库、临时目录和本地构建产物。Google OAuth 凭据、YouTube API Key、数据加密密钥应在运行时通过环境变量提供，不作为镜像构建参数，也不需要交给发布工作流。
