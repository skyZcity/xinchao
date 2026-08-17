# 部署指南

## 本地开发

```bash
cp .env.example .env   # 编辑 secrets
docker compose up -d
```

## CI/CD（GitHub Actions）

### 首次设置

1. **Docker Hub 账号** — 在 <https://hub.docker.com> 注册，创建三个仓库：
   `xinchao-web`、`xinchao-server-go`、`xinchao-ai-service`（可设为私有）。

2. **GitHub Secrets** — 在仓库 Settings → Secrets and variables → Actions 中添加：
   ```
   DOCKER_USERNAME  = 你的 Docker Hub 用户名
   DOCKER_PASSWORD  = Docker Hub Access Token（Settings → Security → New access token）
   ```

3. **推送发布** — 打一个语义化版本标签即可触发构建 + 推送 + GitHub Release：
   ```bash
   git tag v1.0.0 && git push origin v1.0.0
   ```

### 流水线说明

| 文件 | 触发条件 | 内容 |
|------|---------|------|
| `.github/workflows/ci.yml` | push main / PR | Go vet + test + build；Python py_compile；vue-tsc + vitest + vite build；各服务 Docker 冒烟构建 |
| `.github/workflows/release.yml` | 语义化 tag（v*.*.*） | 多架构（amd64/arm64）Docker 镜像构建 + 推送 Docker Hub + 自动生成 GitHub Release |

### CI 缓存

- Go：`actions/setup-go` 自动缓存 `go.sum` 对应的模块
- Python pip：`setup-python` 自动缓存 requirements 依赖
- pnpm：`pnpm/action-setup` + `actions/cache` 缓存 store（key 基于 `pnpm-lock.yaml`）
- Docker Buildx：registry cache（`xinchao-<svc>:buildcache`）

## PWA 离线支持

前端已集成 `vite-plugin-pwa`（workbox generateSW 模式）：

- **应用壳缓存**：JS/CSS/HTML/SVG 在首次加载后离线可用（83 个资源，~1.2 MB）
- **数据缓存**：闪卡卡组/卡片/语法点通过 IndexedDB（`xinchao-offline`）缓存，5 分钟 TTL；API 调用网络优先，离线时自动降级到缓存
- **离线页**：`/offline.html` 在网络完全不可用时展示，联网后自动刷新
- **后台更新**：`registerType: 'autoUpdate'` — 新版本部署后下次加载自动激活

### 测试 PWA

```bash
cd web
pnpm build
pnpm exec serve dist -p 5000   # 或用任意静态服务器；必须通过 HTTPS 或 localhost
```

在 Chrome DevTools → Application → Service Workers 中验证注册状态。
