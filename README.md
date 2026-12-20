<div align="center">

# Issue2File

**把 GitHub 仓库的全部 Issue 搬回本地：Markdown 归档 · 多维分析面板 · AI 总结 · 深度分析**

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=flat-square)](LICENSE)
[![Stars](https://img.shields.io/github/stars/ibarryyan/issue2file?style=flat-square&logo=github)](https://github.com/ibarryyan/issue2file/stargazers)
[![Issues](https://img.shields.io/github/issues/ibarryyan/issue2file?style=flat-square&logo=github)](https://github.com/ibarryyan/issue2file/issues)
[![Website](https://img.shields.io/badge/Website-%E5%9C%A8%E7%BA%BF%E9%A2%84%E8%A7%88-F59E0B?style=flat-square&logo=googlechrome&logoColor=white)](https://issue2filewb.yantongxue.work/)

[![Creator](https://img.shields.io/badge/Creator-%E9%97%AB%E5%90%8C%E5%AD%A6-blue?style=flat-square)](https://github.com/ibarryyan)
[![公众号](https://img.shields.io/badge/%E5%85%AC%E4%BC%97%E5%8F%B7-%E6%AD%AA%E7%BC%96%E7%A8%8B%E7%9A%84%E6%B7%A1-brightgreen?style=flat-square)](docs/wechat-article.md)

</div>

网页上的 Issue 是浏览对象，本地的 Issue 才是可处理的数据。**issue2file** 是一个用 Go 编写的单二进制工具：一条命令把指定 GitHub 仓库的全部 Issue（含已关闭，可选评论）导出为 Markdown，并基于同一份数据生成可直接打开的交互式分析面板。需要时还可以接入 OpenAI 兼容的大模型生成总结，或在本地 Web 工作台里勾选 Issue 做逐条深度分析。

<p align="center">
  <img src="docs/dashboard-preview.png" alt="issue2file 可视化面板预览" width="820">
</p>

<p align="center"><sub>真实运行输出：go-echarts/go-echarts，295 个 Issue 的多维画像。更多界面可访问 <a href="https://issue2filewb.yantongxue.work/">产品官网</a> 预览。</sub></p>

## 目录

- [核心能力](#核心能力)
- [快速开始](#快速开始)
- [使用指南](#使用指南)
  - [导出 Issue](#导出-issue)
  - [可视化面板](#可视化面板)
  - [Web 交互模式](#web-交互模式)
  - [以本地服务浏览产出](#以本地服务浏览产出)
  - [AI 分析](#ai-分析)
- [分析维度一览](#分析维度一览)
- [命令行参数](#命令行参数)
- [配置文件](#配置文件)
- [Token 配置](#token-配置)
- [输出结构](#输出结构)
- [常见问题](#常见问题)
- [开发与测试](#开发与测试)
- [Roadmap](#roadmap)
- [致谢与许可](#致谢与许可)

## 核心能力

- **完整导出**：分页拉取仓库全部 open + closed Issue，每个 Issue 生成一个独立 Markdown（标题、状态、作者、时间、标签、指派人、里程碑、正文、链接，可选评论）。
- **多种仓库输入**：支持 `owner/repo`、HTTPS、SSH 地址，以及 `.`（从当前 Git 仓库的 `origin` 自动解析）。
- **口径干净**：GitHub `/issues` 接口会混入 Pull Request，默认按 `IsPullRequest()` 过滤，`-includePR` 可保留。
- **多维分析面板**：默认生成单文件 `dashboard.html` 与 `issues.json`，覆盖规模、效率、趋势、问题类型、关闭原因、未关闭账龄、讨论热度、作者构成与分诊健康度。
- **本地规则引擎**：不接 AI 也能完成问题分类、优先级 P0–P3 评分、关键词抽取、初步分析报告与行动建议。
- **Web 交互工作台**：不带参数启动，浏览器里填仓库链接即可拉取、看报告、多选 Issue 做深度分析并导出 Markdown。
- **AI 可选增强**：兼容 OpenAI 接口（默认 DeepSeek），生成总结与洞察；AI 未配置或调用失败时自动回退到本地规则，不中断流程。
- **轻量交付**：单个二进制，无需数据库或额外服务；`-serve` 可在本地直接浏览所有产出。
- **安全默认**：Web 模式仅监听 `127.0.0.1` 并校验 `Host`/`Origin`；Token 只保存在内存，不写盘、不进日志。

## 快速开始

环境要求：**Go 1.23 或更高版本**。

```bash
git clone https://github.com/ibarryyan/issue2file.git
cd issue2file
go build -o issue2file .
```

30 秒跑出第一个结果：

```bash
# 1. 导出 Issue 并生成可视化面板（输出目录可自定义）
./issue2file go-echarts/go-echarts -output ./issues-go-echarts

# 2. 直接双击打开面板；macOS 也可以：
open ./issues-go-echarts/dashboard.html

# 3. 不带仓库参数，进入本地 Web 交互工作台
./issue2file
```

> 不想先编译，也可以直接 `go run . owner/repo -output ./out` 或 `go run .`。

## 使用指南

### 导出 Issue

```bash
# 从当前目录所在的 Git 仓库读取 origin
./issue2file .

# 简短格式、HTTPS、SSH 均可
./issue2file owner/repo
./issue2file https://github.com/owner/repo
./issue2file git@github.com:owner/repo.git

# 指定输出目录
./issue2file owner/repo -output ./my-issues

# 同时抓取每个 Issue 的评论（每个 Issue 额外一次 API 请求）
./issue2file owner/repo -comment

# 保留 Pull Request（默认过滤）
./issue2file owner/repo -includePR

# 额外生成 go-echarts 图表（状态 / 标签 / 时间趋势）
./issue2file owner/repo -chart

# 关闭可视化面板
./issue2file owner/repo -dashboard=false

# 导出后启动本地服务浏览产出
./issue2file owner/repo -serve -port 9000
```

参数顺序不敏感：`./issue2file owner/repo -ai` 与 `./issue2file -ai owner/repo` 等价。

### 可视化面板

`-dashboard` 默认开启，输出目录下会生成：

| 文件 | 说明 |
|---|---|
| `dashboard.html` | 单文件面板，数据已内嵌，双击即可打开。表格、搜索、筛选、排序不依赖网络；图表使用 ECharts（从 jsDelivr CDN 加载），完全离线时图表区会给出提示，其余功能不受影响 |
| `issues.json` | 与面板同源的结构化数据集，可被脚本消费或二次渲染 |

面板包含：

- **KPI 卡片**：Issue 总数、未关闭/已关闭、平均关闭耗时、未结平均存活天数、参与人数、标签数，以及分诊健康度（90 天无更新的未关闭、零评论未关闭、无指派人、无标签、平均评论数）
- **图表**：状态分布环形图、标签 TOP 10、月度新建/关闭趋势（叠加累计存量；超过 24 个月自动由柱状切换为折线）、创建者 TOP 10、问题类型分布、关闭原因分布、未关闭账龄结构、讨论热度分布、作者构成
- **Issue 明细表**：关键词搜索（标题/作者/标签）、状态筛选、标签筛选、任意列排序、分页，并展示规则引擎给出的类型列

> 需要完全离线且带图表的浏览方式时，使用 Web 交互模式：它的图表为内联 SVG，不依赖任何 CDN。

### Web 交互模式

不带任何仓库参数（或显式加 `-web`）即启动本地 Web 工作台：

```bash
./issue2file
./issue2file -web -port 9000 -noBrowser
```

页面流程：

1. **输入仓库链接**：支持 `https://github.com/owner/repo`、`git@github.com:owner/repo.git`、`owner/repo`
2. **拉取全部 Issue**：自动分页拉取 open + closed，默认过滤 Pull Request（页面可勾选保留）
3. **私有仓库**：在「高级设置」里填 GitHub Token；Token 仅用于本次进程内存，不写盘、不进日志
4. **初步分析与报告**：拉取完成后直接展示 KPI 卡片、9 张纯 SVG 图表与 Markdown 初步分析报告（可复制/下载）；勾选 AI 时追加 AI 洞察
5. **Issue 列表多选**：搜索、状态筛选、排序、按当前筛选结果全选
6. **深度分析**：对选中 Issue 逐个给出问题类型（缺陷/需求/咨询/文档/工程/其他）、优先级 P0–P3 及评分依据、关键词、参与人数、首次响应时长等，并生成深度报告与分类/优先级/关键词/耗时分布图，支持导出 Markdown

运行边界与限制：

- 仅监听 `127.0.0.1`，并校验 `Host` 与 `Origin` 拒绝跨站请求；端口被占用时自动向后尝试 20 个端口
- 会话保存在内存中：空闲 30 分钟过期，最多保留 32 个仓库会话
- 单仓库最多拉取 5000 条 Issue；单次最多分析 300 条选中 Issue；仅为前 50 条拉取评论以节省 API 配额

> 深度分析默认只使用本地规则引擎；只有填写了 AI Token（或服务端配置了 `AI_TOKEN`）且勾选使用 AI 时才调用大模型。调用失败会在页面提示并自动回退到本地规则。

### 以本地服务浏览产出

`-serve` 会在导出完成后启动一个只读本地 HTTP 服务（默认 `127.0.0.1:8080`），按 `Ctrl+C` 优雅退出：

```text
$ ./issue2file owner/repo -serve
面板已启动： http://127.0.0.1:8080/dashboard.html
数据集接口： http://127.0.0.1:8080/api/issues.json
服务目录：   /path/to/issues_owner_repo
按 Ctrl+C 退出
```

该服务是输出目录的静态文件服务，因此也可以直接浏览导出的 Markdown 文件。

### AI 分析

```bash
# 方式一：命令行参数（注意勿把 Token 留在 shell 历史中）
./issue2file owner/repo -ai -aiToken sk-xxx

# 方式二：环境变量（推荐）
export AI_TOKEN=sk-xxx
./issue2file owner/repo -ai

# 自定义模型与接口地址（任意 OpenAI 兼容服务）
./issue2file owner/repo -ai -aiModel deepseek-chat -aiBaseURL https://api.deepseek.com/v1

# 指定总结文件名（默认 summary.md）
./issue2file owner/repo -ai -filename issues-analysis.md
```

- 默认模型 `deepseek-chat`，默认 Base URL `https://api.deepseek.com/v1`
- `aiBaseURL` 推荐填写到 `/v1` 的前缀；即使误带 `/chat/completions` 也能自动归一化
- `-ai` 开启后生成 `summary.md`，包含 AI 分析正文与 Issue 列表；未提供 AI Token 时会打印警告并跳过，不影响导出
- Web 模式：初步报告的「AI 洞察」与深度分析的「AI 补充」均为可选，失败不会中断本地分析

## 分析维度一览

| 维度 | 口径与说明 | 展示位置 |
|---|---|---|
| 规模与解决率 | 总数、未关闭/已关闭、未关闭占比、关闭率 | 面板 KPI / 报告 |
| 处理耗时 | 平均关闭耗时、关闭耗时中位数、未关闭平均存活天数 | 面板 KPI / 报告 / 深度分析 |
| 月度趋势 | 每月新建、关闭、累计存量；≤24 个月并列柱状，超过切换折线 | 面板图表 / 报告 |
| 状态 / 标签 / 创建者 | 状态分布环形图、标签 TOP 10、创建者 TOP 10 | 面板图表 / 报告 |
| 问题类型 | 规则引擎综合标题、标签、正文（及评论）归为 缺陷 / 需求 / 咨询 / 文档 / 工程 / 其他 | 面板图表 / 明细表 / 报告 / 深度分析 |
| 关闭原因 | GitHub `state_reason`：已完成 / 不计划处理 / 重复 / 重新打开 / 未标注 | 面板图表 / 报告 |
| 未关闭账龄 | 未关闭 Issue 距最后一次更新的天数：30 天内 / 31-90 / 91-180 / 181-365 / 超过 365 天 | 面板图表 / 报告 |
| 讨论热度 | 评论数分桶：0 条 / 1-2 条 / 3-5 条 / 6-10 条 / 10 条以上 | 面板图表 / 报告 |
| 作者构成 | 按 `author_association` 归为 维护者 / 贡献者 / 首次贡献者 / 社区用户 | 面板图表 / 报告 |
| 分诊健康度 | 无标签、无指派人、无里程碑、零评论未关闭、90 天无更新的未关闭、平均评论数 | 面板 KPI / 报告 |
| 优先级评分 | P0–P3，依据问题类型、紧急/安全信号、积压天数、无人认领、是否附带堆栈日志等维度打分并给出理由 | Web 深度分析 |
| 首次响应时长 | 从创建到第一条非作者本人评论的小时数，给出中位数与超过 72 小时的数量（Web 深度分析会为前 50 条选中 Issue 自动拉取评论） | Web 深度分析 |

## 命令行参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-token` | 空 | GitHub API Token；未设置时回退读取 `GITHUB_TOKEN` |
| `-aiToken` | 空 | AI API Token；未设置时回退读取 `AI_TOKEN` |
| `-aiModel` | `deepseek-chat` | AI 模型名称 |
| `-aiBaseURL` | `https://api.deepseek.com/v1` | OpenAI 兼容接口前缀 |
| `-comment` | `false` | 导出 Markdown 时抓取每个 Issue 的评论 |
| `-ai` | `false` | 生成 AI 分析总结（`summary.md`） |
| `-chart` | `false` | 额外生成 go-echarts 图表到 `charts/` |
| `-dashboard` | `true` | 生成可视化面板 `dashboard.html` 与 `issues.json` |
| `-includePR` | `false` | 把 Pull Request 也当作 Issue 导出 |
| `-serve` | `false` | 导出完成后启动本地只读服务浏览产出 |
| `-port` | `8080` | `-serve` 与 Web 模式的监听端口（仅绑定 `127.0.0.1`） |
| `-output` | 空 | 输出目录；默认 `issues_<owner>_<repo>` |
| `-filename` | `summary.md` | AI 分析总结文件名 |
| `-config` | `config.example.conf` | 配置文件路径；传 `-config=` 可跳过配置文件加载 |
| `-web` | `false` | 强制启动 Web 交互模式 |
| `-noBrowser` | `false` | Web 模式启动时不自动打开浏览器 |

布尔参数支持 `-flag`、`-flag=true/false`；单横线与双横线均可。

## 配置文件

仓库提供了一个 TOML 示例配置 `config.example.conf`：

```toml
# GitHub API 令牌
gitHubToken = ""

# AI API 令牌
aiToken = ""

# AI 设置
aiModel   = "deepseek-chat"
aiBaseURL = "https://api.deepseek.com/v1"   # 填到 /v1 的前缀即可

# 功能开关（只有显式写入的项才会生效）
commentEnable   = true    # 导出时抓取 Issue 评论
aiEnable        = false   # 生成 AI 总结
chartEnable     = true    # 生成 go-echarts 图表
dashboardEnable = true    # 生成 dashboard.html + issues.json
serve           = false   # 导出后启动本地服务
includePR       = false   # 保留 Pull Request

# 本地服务
port = 8080

# 输出设置
outputDir   = "issues_output"
summaryFile = "summary.md"
```

使用自定义配置：

```bash
cp config.example.conf config.cnf
# 编辑 config.cnf 后
./issue2file -config=./config.cnf owner/repo
```

优先级与行为说明：

- **命令行优先**：只要命令行上显式写了某个参数（如 `-port`、`-output`、`-ai`），就不会被配置文件覆盖；配置文件只补齐命令行没写的项。
- **默认配置文件**：程序默认尝试读取当前目录的 `config.example.conf`。因此直接在仓库根目录运行 `./issue2file owner/repo` 时，示例里的 `commentEnable = true`、`chartEnable = true`、`outputDir = "issues_output"` 会生效，即使你没有传 `-comment`、`-chart` 或 `-output`。不想加载它可加 `-config=`。
- **布尔项仅显式声明才生效**：配置文件里没写的开关不会把命令行或默认值改成 `false`。
- **容错**：配置文件不存在时静默跳过；文件存在但解析失败时会打印警告并继续运行，不会让配置静默失效。

## Token 配置

### GitHub Token（推荐）

匿名访问 GitHub API 限额为 **60 次/小时**，配置 Token 后提升到 **5000 次/小时**，也是读取私有仓库的前提。

1. 登录 GitHub，进入 Settings → Developer settings → Personal access tokens
2. 新建 Token：
   - 经典 Token：公开仓库至少勾选 `public_repo`；私有仓库需要 `repo`
   - Fine-grained Token：选择目标仓库，授予 Issues 只读权限
3. 通过环境变量或参数配置（优先级：命令行/配置 > 环境变量）：

```bash
export GITHUB_TOKEN=your_github_token_here
# 或
./issue2file owner/repo -token your_github_token_here
```

### AI Token

```bash
export AI_TOKEN=your_ai_token_here
# 或
./issue2file owner/repo -ai -aiToken your_ai_token_here
```

Web 模式中，服务端可通过 `-token` / `-aiToken` / 环境变量预设默认 Token；页面「高级设置」里填写的 Token 仅对该浏览器请求生效并保存在进程内存，不写盘、不进日志。

## 输出结构

默认在输出目录（未指定 `-output` 且未加载配置时为 `issues_<owner>_<repo>`）生成：

```text
issues_<owner>_<repo>/
├── dashboard.html              # -dashboard=true（默认）时生成
├── issues.json                 # 同上的结构化数据集
├── issue_<编号>_<标题>.md       # 每个 Issue 一个 Markdown 文件
├── summary.md                  # 仅 -ai 生成（文件名可由 -filename 指定）
└── charts/                     # 仅 -chart 或配置 chartEnable=true 时生成
    ├── index.html
    ├── status_chart.html
    ├── labels_chart.html
    └── timeline_chart.html
```

每个 Issue 的 Markdown 文件名为 `issue_编号_标题.md`（标题会替换非法字符并截断到 50 个字符），内容包括：

- 基本信息：编号、状态、创建者、创建时间、更新时间、关闭时间
- 标签、指派人、里程碑、GitHub 原始链接
- 完整描述正文
- 评论（启用 `-comment` 或在配置中开启 `commentEnable` 时）

## 常见问题

### 为什么导出的 Issue 数量比 GitHub 页面少？

`/issues` 接口会把 Pull Request 一并返回，工具默认按 `IsPullRequest()` 过滤，过滤同时作用于 Markdown 导出、面板与图表统计。需要保留 PR 时加 `-includePR`。

### 为什么没有生成 `charts/` 目录？

`-chart` 的命令行默认值是 `false`。加上 `-chart`，或在配置文件里设置 `chartEnable = true`（仓库自带的 `config.example.conf` 默认为 `true`）。

### 为什么评论没有导出？AI 分析提示缺少 Token？

- 评论默认不抓取，需要 `-comment` 或配置 `commentEnable = true`；抓取评论会为每个 Issue 额外消耗一次 API 请求。
- AI 分析需要 `-ai` 且提供 `AI_TOKEN` / `-aiToken`，否则会打印警告并跳过，不会影响导出。
- AI 请求失败时请检查模型名、`aiBaseURL` 与网络；Base URL 推荐填到 `/v1` 前缀。

### 遇到 API 限流或 403 怎么办？

配置 GitHub Token。匿名访问每小时只有 60 次请求，拉取数百个 Issue 或抓取评论很容易触发限流；Web 模式会返回可读的限流提示与重置时间。

### 支持私有仓库吗？

支持。提供一个有该仓库读取权限的 GitHub Token（经典 Token 需 `repo`，Fine-grained Token 需 Issues 只读）即可，命令行与 Web 模式均支持。

### 为什么输出目录变成了 `issues_output`？

在仓库根目录运行时，程序会自动加载自带的 `config.example.conf`，其中 `outputDir = "issues_output"`。用 `-output ./your-dir` 可覆盖，或传 `-config=` 跳过该配置文件。

### 程序运行很慢？

大型仓库的 Issue 与评论数量多，且匿名访问限流严格。建议配置 Token、按需使用 `-comment`；Web 模式还限制单仓库最多拉取 5000 条 Issue。

### `dashboard.html` 离线打开没有图表？

面板的数据与表格逻辑都内嵌在文件里，但图表脚本 ECharts 从 jsDelivr CDN 加载。完全离线时图表区为空并给出提示，表格、搜索、筛选仍正常；如果需要离线看图，请使用 Web 交互模式（内联 SVG）或把 ECharts 脚本放到本地后修改页面引用。

## 开发与测试

```bash
go build ./...
go vet ./...
go test ./...
```

代码结构：

| 文件 | 职责 |
|---|---|
| `main.go` | 命令行参数解析与重排、导出流程、Markdown 生成 |
| `web.go` + `templates/index.html` | 本地 Web 工作台、REST API、会话与安全校验、深度分析 |
| `analysis.go` | 规则引擎（分类 / 优先级 / 关键词）、初步报告与深度报告生成 |
| `dashboard.go` + `templates/dashboard.html` | 面板数据聚合、`dashboard.html` 与 `issues.json` 生成 |
| `chart_generator.go` | go-echarts 三张图表生成 |
| `ai_analyzer.go` | OpenAI 兼容客户端与 AI 总结 |
| `config.go` | TOML 配置加载与脱敏摘要 |
| `server.go` | `-serve` 本地静态服务 |
| `git_parser.go` | 仓库地址解析与 `.git/config` 读取 |
| `site/` | 产品官网静态页（HTML / CSS / JS / 自托管字体） |
| `dashboard_dimensions_test.go` 等 `*_test.go` | 聚合口径、文件名清洗、原子写盘、参数重排、Web 路由与会话等测试 |

单元测试不依赖网络（Web 测试用 `httptest` 模拟 GitHub API），覆盖面板聚合口径、PR 过滤、月度补零与累计存量、参数重排、Token 传递链路、错误状态码映射、会话 LRU 淘汰、AI BaseURL 归一化等纯逻辑。

### 产品官网

产品官网源码位于 `site/`，纯静态、无构建步骤，字体已自托管，可直接部署到任意静态站点：

```bash
python3 -m http.server 8000 --directory site
# 浏览器打开 http://127.0.0.1:8000/
```

部署时将 `site/` 下的文件上传到 Nginx 站点根目录即可；线上地址：<https://issue2filewb.yantongxue.work/>。

## Roadmap

- [x] 优化 AI 接入，引入 LangChain 支持更多模型
- [x] 优化日志打印
- [x] 优化 AI 分析 Issue 质量与准确率
- [x] Prompt 工程化
- [x] 可视化面板（`dashboard.html` / `issues.json`）
- [x] 本地 Web 服务浏览产出（`-serve`）
- [x] Web 交互模式与逐条深度分析
- [x] 多维 Issue 画像（类型、关闭原因、账龄、热度、作者构成、分诊健康度）
- [ ] 大仓库并发拉取评论（errgroup 限流）
- [ ] GitHub API 限流重试与退避

## 致谢与许可

- 感谢 [JetBrains](https://www.jetbrains.com) 提供的 IDE 支持
- 有问题或建议欢迎提交 [Issue](https://github.com/ibarryyan/issue2file/issues/new)，或关注公众号「歪编程的淡」留言

<p>
  <img src="docs/wechat.jpg" width="240" alt="微信公众号" />
  &nbsp;&nbsp;&nbsp;
  <img src="docs/wxds.png" width="240" alt="请作者喝杯咖啡" />
</p>

本项目基于 [MIT License](LICENSE) 开源。

[![Star History Chart](https://api.star-history.com/svg?repos=ibarryyan/issue2file&type=Date)](https://www.star-history.com/#ibarryyan/issue2file&Date)
