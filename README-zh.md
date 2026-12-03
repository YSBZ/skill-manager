# SkillManager

[English](README.md) | **中文**

一个「同步 skill」的工具：跟踪多个 git skill 仓、每天自动保持最新，并把选中的 skill 软链（macOS/WSL/Linux）或目录联接（Windows）进 **Claude Code 和 Codex** 的 skill 目录。以 **桌面 app（macOS / Windows）** 形态运行：原生窗口内置 daemon 与浏览器式 UI。

刻意减少定制：使用者只需提供两样东西——**① git 远程仓（skill 来源）** 和 **② 要同步进去的目录**。其余都是工具的活：自动更新、选择性 / 整仓同步、把本地手写 skill 反向收编、把本地改动贡献回上游。

核心机制：链接指向**活的 git 镜像**，每天 `fetch` 让被链接的 skill 立即最新，**零安装、零更新动作**。Claude Code 与 Codex 使用相同的 SKILL.md 格式，同一来源可映射进两边；工具依赖和客户端特有指令仍可能需要适配。

## 运行

### 桌面 app（macOS / Windows）

从 [**GitHub Releases**](https://github.com/YSBZ/skill-manager/releases/latest)下载 v1.1.3 对应平台的桌面包，无需自行构建。

- **macOS**：下载 `SkillManager-desktop-macos-v1.1.3.zip` 通用包，支持 Apple 芯片与 Intel。完整解压后双击 `SkillManager.app`，也可拖进「应用程序」。本次提供 ZIP 安装包。
- **Windows**：下载并完整解压 `SkillManager-desktop-windows-v1.1.3.zip`，保留整个目录，再运行 `SkillManager.exe`（已嵌入应用图标，双击无控制台窗口）。

> **macOS 注意**：安装包使用本地 ad-hoc 签名，未经 Apple 公证。首次打开时 Gatekeeper 可能拦截；请先确认下载来源，再按「隐私与安全性」中的系统提示操作。Apple 的说明见[此处](https://support.apple.com/en-us/102445)。

> **v1.1.3 build67 升级说明**：v1.1.0 / v1.1.1 用户可通过 GitHub 应用内更新。GitHub 历史 v6.0.x 没有用于跨版本比较的递增构建号，需从 GitHub Releases 手动完整安装一次 v1.1.3。Windows v6.0.x/v1.0.0 旧版更新器只替换 exe，升级时须完整解压 ZIP 并保留 `runtime` 文件夹。详见 [CHANGELOG.md](CHANGELOG.md)。

- 中央文件夹默认 `~/.skillmanage`（含 config.yaml、manifest.yaml、local 受管存储、lock、address、token）；首次启动自动创建。
- 在应用窗口里管理一切；标题旁的 `?` 有完整使用指南，更新日志在版本号弹层里。
- 桌面包内含应用运行所需服务，双击打开即可，不需要手动启动终端服务。Git、npm 的 JavaScript CLI（npm/npx）和固定版 Skills CLI 随包提供。运行 Skill 安装等 Node 操作需要电脑上有 Node.js 22.20.0 或更新版本；若缺少或过旧，只在进行这些操作时提示官方下载页。浏览本地内容、资讯、模型榜和重置日历不依赖 Node。

## 概念

**目标（目录 / tab）** — 你要把 skill 同步进去的地方。顶部 `+` 添加目录，选一个项目根（含 `.claude` / `.codex`）会自动展开成对应的 cc / codex 两个 tab，标签按路径自动识别（认不出标 `unknown`）。

**源** — skill 的来源，统一在左侧管理，分四类：

- **git 仓**：跟踪的远程 skill 仓，本工具维护其只读镜像。
- **本地源**：① `~/.skillmanage/local` 受管存储（收编 / 备份的真身归此）；② 你登记的任意本地文件夹（实时识别其中的 skill，不复制、不改动）。两者都是「移动」体系的**双向**参与者——可把别处的 skill 移入，也可把其中的 skill 移出（**显式移动**才写入登记文件夹；自动同步 / 对账仍只读）。
- **npx skills**：通过 `npx skills` 从 [skills.sh](https://skills.sh) 或 [skillsmp](https://skillsmp.com) 安装的 skill，canonical 在 `~/.agents/skills`，本工具只读、更新走 npx（见下「在线搜索并安装」）。
- **插件（plugins）**：harness 自带插件系统管理的 skill（`~/.claude/plugins` 等），**全局、只读**，与具体目录无关。

**交互模型**：左侧是源，是操作 skill **本体**（移动 / 删除 / 整仓同步 / 启用）的唯一入口；右侧是 skill 列表，对本体只读，但卡片上带「停用」快捷操作。

## 功能

- **选择性 / 整仓同步**：每个 tab 独立维护映射——勾选要同步的 skill，或对仓库「自动同步」整仓（上游新增自动加链、删除自动清链）。
- **分组**：把一组常用 skill 存成**命名集合**，一键**启用 / 移除**到当前目录。分组是**纯引用**——只记住「选了哪些 skill」，**不复制**任何 skill 内容，同一分组可应用到任意目录。两条创建途径：①「镜像当前项目」把该目录已启用的 skill 快照成组；②「创建空组」后用**跨源选择器**从库（git 仓 / 本地源 / npx）勾选 skill 加入。选择器里每个源带「全部启用（整仓）」开关 = 整仓自动同步（`<源>/*`，该源现有及将来全部 skill，开启后不能单独取消）；关闭则逐个勾选。分组**可随时编辑**——**点卡片**打开选择器增删、每个 skill 旁 × 可移除。应用是**叠加**启用（不影响其它已启用项），「从当前移除」只批量停用这一组。**编辑分组**（增删 skill）会自动同步到**已应用该组的目录**——新增的启用、移除的停用，从没用过该组的目录不受影响；**删除整个分组**则拆除其 skill 在**所有目录**的软链。移除 / 删除时与其它分组**共用**的 skill 都保留。左栏顶部有**来源 / 分组**分段切换，三类源（git 仓 / npx skills / 本地源）的分区现可折叠。
- **更新**：每天定时自动；仓卡片 / 仓弹窗的「同步仓库」手动触发。
  - 无本地改动 → 直接拉取上游。
  - 有本地改动（新增 / 修改 / 删除）→ 弹窗二选一：
    - **确认** = 把本地改动**全部** commit + push 到上游，再拉取更新；
    - **仅更新** = 只拉取上游更新并**保留**本地改动（不上传）。非冲突的改动会保留，下次还能再同步上传；与上游**冲突**则更新失败，提示用 git 手动解决——**绝不自动丢弃本地改动**。
- **贡献回上游**：本地新增 / 修改 / 删除的 skill 通过「同步仓库」commit + push 回 git 远程，提交信息可编辑。
- **密钥 / 凭据保护**：上传前若检出疑似密钥文件（`.env`、`*.pem`、`id_rsa`、`.npmrc`、含 credential/secret 的文件等），弹窗标红列出并**闸住「确认」**，必须显式勾选才推；后端也强制拦截（绕过 UI 直接打 API 同样拦得住）。`.env.example` 等模板不算。
- **在线搜索并安装**：顶部搜索框同时查本地各源与两个在线市场——[skills.sh](https://skills.sh) 与 [skillsmp](https://skillsmp.com)。在线卡片按来源打徽章（skills.sh ↓下载数 / skillsmp ★星数）；安装统一走 `npx skills add`，装进 canonical `~/.agents/skills`（归「npx skills」源），更新 / 停用与其它 npx skill 一致。齿轮 ⚙ 按来源 / 排序 / 数量筛选；两源并行查询，任一源失败不影响另一源。
- **AI 资讯与 Skill 发现**：浏览 AIHOT 资讯摘要和来源链接，并从资讯查找相关 Skill。最新发现按首次收录时间展示；GitHub 增长请求受限时仍保留已验证项目资料。本页结果是发现候选，不代表质量认证。
- **Skill 本地检查**：只读检查断链、缺少 SKILL.md 和明确的 Skill 转发依赖，不执行 Skill，也不自动改写第三方内容。安装／启用状态与检查结果分开展示；工具和 MCP 是否可用仍需在 Agent 会话中确认。
- **模型榜与重置日历**：查看可用的模型榜单以及 AIHOT 重置日历记录。资讯等 AIHOT 内容会缓存在本地，页面显示更新时间供判断内容新旧。
- **主题与状态颜色**：可切换亮色和暗色主题；亮色主题下告警、冲突状态也使用更清晰的颜色区分。
- **收编 / 备份本地 skill**：把同步目录里手写、未纳管的真身 skill 移入受管存储并原位软链，成为可跨 harness 复用的来源。可选扫描插件目录并以**复制导入**方式收编（不改动插件原件）。
- **OS 垃圾自动忽略**：镜像同步把 `.DS_Store`、`._*`、`Thumbs.db`、编辑器 swap、`node_modules`、`__pycache__` 等写入各镜像 `.git/info/exclude`（本地忽略、不推上游），不会被当改动误传。
- **自动同步本地改动**：你可能在工具外直接增删 / 改动本地 skill 文件。打开期间每 15 秒后台静默探测磁盘指纹，仅在确有变化时刷新（无变化绝不重绘，空闲无感、不闪烁不跳滚动条）；打开弹窗 / 输入时与标签页不可见时暂停，切回标签页或窗口聚焦时立即探测。右上角「↻ 同步本地」按钮可随时手动重扫。
- **导出 skill 为 zip**：任意 skill 的详情弹窗可「导出 zip」，打包到 `~/.skillmanage/exports/`（解压得单个顶层 skill 文件夹）。项目目录里的 skill 多为软链，导出会先解析到真身再打包，故源详情与现状详情都可导出；只读、不改动真身（插件 skill 由 harness 管理，不导出）。
- **导入 / 导出**：导出 / 导入仓库列表，便于换机重建（manifest 不随导出，避免误删别机链接）。

## git 仓与鉴权

仓库 URL 支持 `https://…`、`ssh://…`，以及 scp 式 `git@host:org/repo.git`；出于安全拒绝明文 `http://`、本地 `file://` 和 `ext::`（git 的任意命令传输）。

运行 **Web/headless 版本**需要机器上安装 **git 并加入 PATH**（缺失时 UI 顶部会红条提示、无法同步）；macOS 和 Windows 桌面包自带便携 Git。自动更新在后台**非交互**运行——设了 `GIT_TERMINAL_PROMPT=0`、`ssh -o BatchMode=yes`、`GCM_INTERACTIVE=never`，**绝不弹窗或卡住**；因此私有仓必须预先配好免交互鉴权。

- **公开仓**：用 `https` 直接添加，无需任何配置。
- **私有仓 · SSH（推荐）**：配好该 git 主机的 SSH key 并加入 `ssh-agent`（带 passphrase 的 key 需先解锁），公钥登记到 git 服务器。
- **私有仓 · HTTPS**：点仓库卡片上的「填写凭据」，在应用内填用户名 + 个人访问令牌(PAT)，存于本机 `~/.skillmanage/credentials.yaml`（0600，不随导出离开本机），拉取时经 `GIT_ASKPASS` 自动注入；也可改用系统凭据助手（macOS 钥匙串 / Git Credential Manager）。

## 构建与分发

```sh
make build          # host 网页版二进制 ./skillmanager
make package        # dist/ 下 darwin-arm64 / darwin-amd64 / windows-amd64 / linux-amd64 网页版 zip
make desktop-dmg    # macOS 桌面 app（universal）→ dist/SkillManager-vX.Y.Z.dmg
make desktop-win    # Windows 桌面 app（交叉编译，带图标）→ dist/pkg/…windows-desktop-…zip
make winres         # 重新生成 Windows 资源（图标 + 版本信息），版本号升级后跑
make test           # go test ./...
```

UI 是手写静态资源、`//go:embed` 进二进制，无前端构建链。WSL 用 linux 构建。

- **桌面版**：Wails 原生窗口包同一 UI。Windows 用纯 Go WebView2 绑定，**无需 CGO、无需 Windows 机**，可从 macOS / Linux 交叉编译；图标与 macOS 同款（icns → png → syso，go-winres 生成）。

## 安全

- 本地 HTTP server 只绑回环，每次 API 调用需 bearer token（首次生成存 `~/.skillmanage/token`，0600，注入 SPA），并校验 `Host` 头防 DNS-rebinding。
- git 仓 URL 按白名单校验（https/ssh/git），拒 `file://`/`ext::`/元字符。
- 同步禁用仓自带 git hook 与系统 config。
- **绝不覆盖目标处的真实目录**；只动自己创建的链接（所有权 manifest + 文件系统对账）。
- **密钥不入共享仓**：贡献上传前拦截疑似密钥 / 凭据文件，需显式确认。
- Codex 的 `.system` / `vendor_imports/skills` 为守卫目录，永不写入、复制或收编。
- Windows 用目录联接（`mklink /J`），无需管理员 / 开发者模式。

## 文档

版本更新内容见 [CHANGELOG.md](CHANGELOG.md)，使用说明见应用内指南。

### v1.1.3 · 中文优先 / Chinese-first discovery

发现页优先显示已有中文简介和 Skill 文案，繁体转简体；没有中文时保留原文，原文件与安装标识不变。

Available Chinese project and Skill copy is preferred and displayed in Simplified Chinese. Original files and installation identifiers remain unchanged.
