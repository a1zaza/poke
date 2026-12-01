# 项目概述

Poke 是 Docker 与 Docker Compose 可视化管理工具。前端使用 Vue 3、TypeScript、Vite、Pinia 和 Vue Router，后端使用 Go、Echo、Docker SDK 与 Gorilla WebSocket。

- 架构说明：`docs/architecture.md`。
- 部署说明：`docs/deployment.md`。
- 开发说明：`docs/development.md`。

# 开发环境

- 使用 `npm ci` 安装前端依赖；Vite 开发端口为 5173，代理后端 3001。
- 后端开发命令为在 `server` 目录执行 `PORT=3001 go run main.go`；Web 默认端口为 80。
- 本机管理开发启动需显式设置 `POKE_MODE=standalone PORT=3001 go run .`（在 `server` 目录）；前端使用 `npm run dev -- --port 5173 --strictPort`，防止端口冲突时自动切换而导致代理或来源校验不一致。
- 查看 Controller 无节点界面时，在 `server` 目录以 `POKE_MODE=controller POKE_LOCAL_ENABLED=false PORT=3001 go run .` 启动；已有节点不自动清空。切换模式会重启后端并使旧会话失效，管理员密码可复用。
- `POKE_MODE` 支持 `standalone`、`controller`、`agent`。Agent 不启动 HTTP 服务；Controller 默认不依赖本机 Docker。
- 前端检查使用 `npm run typecheck` 和 `npm test`；后端检查使用 `go test -race ./...`、`go vet ./...` 和 `gofmt -l .`。
- 前端界面参照相邻 `v2way` 的深灰、蓝色强调与紧凑布局，保留 Vue 3；相邻项目仅只读参考，不复制其私有数据。内容区最大宽度 1600px，720px 以下使用抽屉导航，保留浅色主题。
- 公共设计变量位于 `src/style.css`，资源列表及详情样式分别位于 `src/styles/resources.css`、`src/styles/details.css`。列表搜索复用 `ResourceToolbar` 与 `useResourceFilter`，仅在本地过滤，不改变 API 或节点作用域。
- 详情页加载和错误占位使用 `.detail-state`，禁止全局 `.loading, .error` 规则，避免污染更新标签的 `.update-badge.error`。
- 容器更新检测通过 `useImageUpdates` 按镜像去重、最多并发 2 个；成功结果复用 1 小时、错误冷却 60 秒，429 后暂停队列 30 秒，离开页面取消请求。列表刷新不强制重检，导航栏“检查更新”可显式重检。
- 页面级操作（包括资源刷新）统一传送至顶部导航栏右侧的 `#header-action`；节点信息只在左侧选择框展示，不在右上角重复提示。内容标题区不放操作按钮，列表内保留搜索与计数，行级操作仍随资源展示。窄屏操作区允许换行。
- Modal 保留焦点约束、Escape 关闭和关闭后焦点恢复；Select 使用传送到 body 的视口定位列表，支持方向键、Home/End、Enter 和 Escape，不恢复为不可聚焦的 div 触发器。
- 协议集成测试使用临时回环端口，不依赖真实 Docker；受限环境需要允许测试绑定端口。
- 不自动执行 Docker 构建、启动开发服务或安装系统软件；按明确任务授权操作。

# 测试账号

默认管理员用户名为 `admin`，没有固定密码。首次初始化 Web 服务成功后，仅打印一次用户名和随机密码；已有配置缺少用户名时补为 `admin` 并保留密码，不重复打印。测试中的密码和域名均为构造数据。

# 常见问题

- 2026-11-17 已修复 Compose 文件符号链接越界及同站异源修改请求问题，依赖已更新；登录限速按用户要求暂不处理。
- 配置或节点 JSON 损坏时拒绝启动，应从备份修复，不得用空状态覆盖。
- Controller 使用独立 JSON 持久化目录和 `state.lock` 防止多实例并写；Agent 不初始化配置、身份或任务 Store。
- 默认配置目录为 `/poke`；无法创建时回退到当前工作目录下的 `data`。这些文件不得提交。
- 只读主目录环境中，可将 `GOCACHE`、`GOMODCACHE` 指向可写缓存目录。
- Agent 通过 `POKE_CONTROLLER_URL`、`POKE_NODE_ID`、长期 `POKE_NODE_TOKEN` 启动；更换身份前停止原实例并核实在途任务，不从 Agent 数据目录恢复身份。

# 其他备忘

- 镜像地址为 `ghcr.io/a1zaza/poke`；`.github/workflows/docker.yml` 原生构建 amd64/arm64 后合并发布。main 更新 latest，版本标签发布对应版本，PR 仅构建。工作流使用 GITHUB_TOKEN，关闭构建记录 artifact 上传，禁止改回跨任务 artifact 传递。
- Poke 基础版本位于 `server/internal/version/VERSION`。镜像工作流在两架构共用一次版本计算，版本标签去掉前导 `v`，其他 CI 构建使用 `基础版本-ci.工作流运行编号`，并将版本编入二进制和 OCI 元数据。`--version` 在启动前返回；“基本设置”显示服务版本，Agent 通过协议 2 的可选握手字段上报实际版本，Controller 保存最后一次报告供离线展示。旧 Agent 连接后显示未知。

- 持久化仅使用 JSON，不引入数据库依赖。私有文件为 `0600`，采用同目录临时文件、文件同步和原子重命名。
- 每个节点使用稳定 ID 和长期 Token；Controller 只保存摘要。相同 ID/Token 视为同一节点，同进程重连可替换连接，不同进程在有效租约内拒绝抢占。租约、会话代数和凭据版本以 JSON 持久保存；心跳 20 秒，Controller 租约 60 秒，Agent 使用保守单调期限。
- Agent 的 HTTP Transport 与 WebSocket Dialer 必须使用独立克隆的 TLS 配置；HTTP 可协商 HTTP/2，WebSocket 的 ALPN 仅允许 `http/1.1`。共享配置会使 HTTP 请求写入的 `h2` 污染控制和数据通道，触发 malformed HTTP response；保留 HTTP/2 请求后的双通道回归测试。
- 修改任务按任务 ID 去重；执行中断或取消后结果不明时，不得自动重放。
- `POST /api/images/check-update` 是只读检测，Controller 保留仓库授权并通过查询数据通道执行，不创建持久化修改任务；拉取、清理、容器更新等操作继续走原任务队列及限额。
- 仓库凭据在即将执行时按实际镜像域名与节点授权筛选，随唯一执行许可下发，不写任务 JSON；只读更新检测按本次镜像域名下发。Compose 使用临时私有 `DOCKER_CONFIG`，Agent 模板 `/tmp` 为 tmpfs，结束后清理；Compose 子进程环境必须过滤 POKE_NODE_TOKEN 等控制面秘密。
- 私有仓库更新检测失败时，先确认已在“镜像仓库”保存认证，并在对应 Agent 的“仓库授权”中勾选该域名；仓库代理可能将未认证请求返回为 nginx HTML 404，不能据此直接判定镜像或标签不存在。配置后使用“检查更新”显式重检。
- 更新检测错误返回 `errorCode`、`registry`、`authConfigured` 和受限长度的 `details`；没有凭据但匿名检测成功的公开镜像不得标记为缺少认证。未提供凭据且遇到认证拒绝或 404 时提示配置/授权，并保留镜像或代理异常的可能性；已提供凭据时区分认证、已知 manifest 缺失、连接及仓库入口错误。原始 HTML 仅以纯文本展示，检测缓存按凭据摘要隔离。
- 所有项目文件操作必须经过 `server/api/project_path.go` 的路径边界校验；项目名最长 64 位，允许 ASCII 字母、数字、点、下划线和连字符，首字符为字母或数字。
- Compose 内容必须通过 `server/api/project_file.go` 访问：目录句柄限定边界、读取拒绝符号链接，写入使用独占临时文件和原子替换；不可恢复为直接按路径 `ReadFile` / `WriteFile`。
- `os.Root.OpenFile` 可能自行解析目录内符号链接；需要拒绝最终文件链接时，使用固定文件名和目录句柄调用 `openat(O_NOFOLLOW)`，保留目录内链接回归测试。
- 后端要求 Go 1.26.11 或更新补丁版本。Web API 使用标准库 `CrossOriginProtection`，包括登录、退出接口；反向代理和 Vite `/api` 代理必须保留原 Host、Origin 和 Sec-Fetch-Site。无浏览器来源头的 Agent 请求仍依靠节点认证。
- 管理员会话有效期 24 小时，签名密钥每次启动随机生成；HTTPS 入口需传递 `X-Forwarded-Proto: https` 或设置 `COOKIE_SECURE=true`。
- 密码使用 Argon2id；保留现有密码验证和迁移测试，避免清理文档时改变认证行为。
- 管理员用户名保存在配置的 `auth.username`，登录必须同时验证用户名和密码；系统设置返回可编辑的 `username`，不得返回密码哈希。用户名为 1–64 个字符，支持中文汉字、ASCII 字母、数字及 `_ . @ -`，以中文、字母或数字开头；后端长度按 Unicode 字符而非 UTF-8 字节计算。账号修改保存成功后才更新内存状态。JWT 内部管理员主体保持稳定，不将可修改的登录名作为新的权限标识。
- 镜像采用多阶段构建，前端经 `embed_frontend` 标签编入 Go，不在工作区导出中间产物。
- 镜像打包测试可执行 `docker build --progress=plain -t poke:build-test .`；Dockerfile 内完成前端编译、嵌入资源测试、go vet 与 Go 编译。2026-11-17 已在 linux/amd64 构建成功，arm64 由工作流另行验证。
- 字体按用户要求与 `v2way` 一致：`Consolas, 'LXGW WenKai', monospace`。本地字体位于 `src/assets/fonts/`，通过 `@font-face` 和 `font-display: swap` 加载；表单与代码继承全局字体，xterm 在字体加载后初始化并采用同一字体栈。不要提交个人配置、真实凭据、运行数据或私有基础设施地址。
- 默认 Logo 的矢量源为 `public/logo.svg`，深蓝圆角底、蓝色立方容器、白色终端符号与薄荷绿连接节点构成标志；修改后同步导出透明背景的 512×512 PNG 到 `public/logo.png` 和 `public/default-logo.png`。页面与 favicon 继续使用动态 `/logo.png`，保留用户上传 Logo 的能力；README 使用 SVG。
- Vue 模板引用动态 `/logo.png` 时使用绑定属性（如 `:src="'/logo.png'"`），避免 Vite 将静态图片引用改写成 `/logo.png?import` 后被后端 Logo 代理返回 PNG，从而触发模块 MIME 错误。
- 提交前在 `docs/changelogs/YYYY-MM.md` 记录带时间戳的变更；未明确要求时不执行 Git 操作。

- 系统管理拆为一级菜单：基本设置 `/settings`、镜像仓库 `/registries`、节点与任务 `/nodes`（仅 Controller 显示，直接访问时也校验模式）。基本设置和仓库页分别提交自身字段，禁止互相携带整份配置；节点授权只使用已保存的仓库域名。共享布局在 `src/styles/settings.css`。

- Agent 协议版本 2，使用长期环境变量 `POKE_NODE_TOKEN`，不支持旧临时注册协议和旧节点状态文件。Controller 保存节点、租约、任务及项目版本 JSON；Agent 仅保留内存队列、去重和待确认结果，不写身份/任务文件。已可能送达的执行许可不得重发，未知任务冻结节点修改；人工解除前须停止原实例并核实资源，确认不会自动重试或标记成功。
- Controller 项目源配置按节点/项目保存版本，可离线查看；外部项目需显式导入，导入不立即部署。远程项目暂不支持 build、env_file、include、extends、label_file、develop、外部 configs/secrets 文件及宿主环境插值。运行目录和业务 bind mount 仍在 Agent 主机，移除远程项目不能递归删除业务目录；项目运行文件继续经过路径边界和目录句柄校验。

- 重连握手携带 Agent 内存中的待处理任务 ID，用于处理“Controller 写入成功但 Agent 未收到”的窗口；未授权且丢失接收记录的任务取消，已许可但记录丢失的任务未知，不重发许可。Controller 后台在租约到期时收敛任务，避免 Agent 崩溃后永久等待。仅完整项目部署成功更新已部署版本，停止/拉取/单服务更新不冒充全量部署；单容器更新引用已部署配置版本。
- Docker SDK 已迁移为 `github.com/moby/moby/client v0.6.3` 和 `github.com/moby/moby/api v1.57.0`，移除旧 Docker v24 SDK 及 distribution replace。新 SDK 默认自动协商，当前支持 API 1.40–1.57；显式 `DOCKER_API_VERSION` 会覆盖协商，遇到旧版本错误应检查该变量。客户端工厂及协商回归在 `server/main.go`、`server/main_test.go`；资源结果必须解包 Items/Container/Info/Report，存储卷保持 Volumes/Warnings，不能将 SDK 包装结构直接返回前端。
- Docker 官方自 v29 起弃用 `github.com/docker/docker` Go 模块，后续 SDK 应迁移至 `github.com/moby/moby/client` 与 `github.com/moby/moby/api`；版本号与 Docker Engine 版本独立。升级需适配类型及方法签名并保留 API 协商回归，不能只替换版本号。

- 按用户部署约定，Agent Compose 默认仅映射 Docker socket，不映射 `/poke`；业务 bind mount 使用 Docker 宿主机绝对路径。Compose 运行副本生成于 Agent 容器内 `/poke/projects`，容器重建后可从 Controller 恢复。使用私有 CA 时单独只读挂载；若自行启用相对路径，才需额外共享 `/poke/projects:/poke/projects`。
- 前端新增一级路由时，必须同步 `server/webui/handler.go` 的页面回退白名单和路由测试；`/nodes`、`/registries` 的 GET/HEAD 应返回 index.html（HTML、no-cache），API、WebSocket 和缺失静态资源仍保留原错误，不能将所有 404 无条件回退到页面。
- 当前镜像检测由容器页首次加载及每 3 秒列表轮询后的 sync 调度，前端成功缓存 1 小时、错误 60 秒，缓存仅属于当前页面实例；手动“检查更新”绕过前端缓存。`server/api/image.go` 当前固定 force=true，自动检测发到后端后同样绕过服务层缓存，不能将服务层 1 小时缓存当作自动检测的实际节流。容器更新成功后后端主动重检，前端失效该镜像并刷新，可能再次检测；RefreshAll 目前无调用者。
