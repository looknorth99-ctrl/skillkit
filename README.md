# SkillKit

> 🧠 给 AI 助手装一个「技能管理大脑」

## 一句话解释

你跟 AI 说"帮我写个周报"，AI 怎么知道该用哪个技能？答案就是 SkillKit。

**没有 SkillKit 时：** 所有技能指令全塞进 System Prompt → 上下文爆炸 → AI 又慢又晕

**有了 SkillKit 后：** AI 先问 SkillKit "这句话该用哪个技能"→ 只加载需要的那一个 → 精准执行

```
用户: "帮我写个周报"
         ↓
SkillKit: 匹配到 weekly-report 技能 (1ms)
         ↓
AI: 只加载周报技能的指令，按步骤执行
```

---

## 📦 安装

### 安装 SkillKit

跟 AI 说：

> "帮我安装 skillkit，地址是 https://github.com/looknorth99-ctrl/skillkit"

AI 会自动 clone、编译、配置好一切。**你什么都不用做。**

### 安装新技能

跟 AI 说：

> "帮我安装这个技能：https://github.com/xxx/my-awesome-skill"

AI 会自动下载技能、放到 `skills/` 目录、注册到 SkillKit。

**或者直接描述你想要的技能：**

> "帮我创建一个代码审查技能，审查时关注命名规范、错误处理和并发安全"

AI 会调用 `skillkit create` 自动生成技能并注册。

### 总结：用户只需要做一件事

| 你想做的 | 跟 AI 说 |
|---------|----------|
| 安装 SkillKit | "帮我装 skillkit，地址 https://github.com/looknorth99-ctrl/skillkit" |
| 安装别人的技能 | "帮我装这个技能：<技能的 Git 地址>" |
| 创建自己的技能 | "帮我创建一个 XXX 技能，要求是 YYY" |
| 查看有哪些技能 | "我现在有哪些技能" |
| 用某个技能 | 直接说需求，如"帮我写周报"，AI 自动匹配 |

---

<details>
<summary><strong>手动安装（可选）</strong></summary>

### 前置要求

- **Go 1.18 或更高版本**

如果你还没装 Go：

```bash
# macOS（用 Homebrew）
brew install go

# Linux
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Windows：下载安装包 https://go.dev/dl/
```

验证 Go 安装成功：
```bash
go version
# go version go1.21.0 darwin/arm64（类似输出即可）
```

### 步骤

```bash
# 1. 克隆代码
git clone https://github.com/looknorth99-ctrl/skillkit.git

# 2. 进入目录
cd skillkit

# 3. 编译（生成可执行文件）
go build -o skillkit ./cmd/skillkit/
```

完成后你会得到一个 `skillkit` 可执行文件，所有操作都通过它完成。

验证安装成功：

```bash
./skillkit --version
# skillkit version 0.1.0
```

</details>

---

## 🎯 使用

安装完成后，你就可以直接跟 AI 说需求了：

```
你: "帮我写个周报"           → AI 自动匹配周报技能，收集 git log，生成周报
你: "审查一下这段代码"        → AI 自动匹配代码审查技能，按规范审查
你: "部署前帮我检查一下"      → AI 自动匹配部署检查技能，逐项检查
你: "今天天气怎么样"          → 没有匹配到技能，AI 用自己的通用能力回答
```

**你不需要知道背后的命令是什么，AI 会自动处理。**

---

## 🔍 原理（30 秒了解）

AI 收到你的请求后，背后发生了什么：

```
你: "帮我写个周报"
     │
     ▼
AI 调用 skillkit route "帮我写个周报"
     │ → 匹配到 weekly-report 技能（1ms）
     ▼
AI 调用 skillkit run weekly-report
     │ → 获取执行步骤：收集git → 分类 → 生成 → 确认
     ▼
AI 按步骤执行，输出周报给你
```

**三层匹配策略：**

| 层级 | 方法 | 速度 | 说明 |
|------|------|------|------|
| L1 | 关键词匹配 | <1ms | 你说的话包含技能的触发词 → 直接命中 |
| L2 | 语义匹配 | ~5ms | 换了说法但意思相近 → TF-IDF 算相似度 |
| L3 | LLM 兜底 | 预留 | 以上都没中 → 交给大模型判断 |

90% 的请求在 L1 就搞定了。

---

## 📊 性能

| 指标 | 数值 |
|------|------|
| 匹配延迟 | <1ms（L1）/ ~5ms（L2） |
| Prompt 占用 | ~200 token（对比不用 SkillKit 的 3200+ token） |
| 匹配准确率 | 95%+ |
| 可承载技能数 | 500+ |

---

<details>
<summary><strong>📖 技术细节（开发者点击展开）</strong></summary>

## 手动安装

```bash
# 前置：需要 Go 1.18+（brew install go）
git clone https://github.com/looknorth99-ctrl/skillkit.git
cd skillkit
go build -o skillkit ./cmd/skillkit/
./skillkit --version
```

## 手动创建技能

```bash
./skillkit create \
  --name "code-review" \
  --desc "Go 代码审查" \
  --triggers "代码审查,code review,帮我看看代码" \
  --tags "Go,代码质量"
```

## 技能目录结构

```
skillkit/skills/
├── weekly-report/
│   ├── manifest.yaml    ← 技能身份证（名称、触发词、依赖）
│   ├── SKILL.md         ← AI 执行指令
│   └── workflow.yaml    ← 多步工作流（可选）
└── code-review/
    ├── manifest.yaml
    └── SKILL.md
```

## 全部 CLI 命令

| 命令 | 功能 |
|------|------|
| `create` | 一键创建技能（目录+manifest+SKILL.md+自动注册） |
| `register` | 手动注册一个技能 |
| `register-all` | 批量注册目录下所有技能 |
| `unregister` | 注销技能 |
| `list` | 列出所有已注册技能 |
| `route` | 路由匹配（根据输入找技能） |
| `load` | 加载技能内容 |
| `run` | 执行工作流 |
| `validate` | 校验技能格式 |
| `stats` | 使用统计 |
| `migrate` | 从旧格式迁移 |

## AI 接入方式

| AI 工具 | 方法 |
|---------|------|
| CodeBuddy | 把 `skillkit/` 放项目根目录，自动识别 |
| Cursor | SKILL.md 内容复制到 `.cursorrules` |
| Windsurf | SKILL.md 内容复制到 `.windsurfrules` |
| 其他 | SKILL.md 内容加入 System Prompt |

</details>

---

## 🏗️ 技术架构

### 系统总览

```
┌─────────────────────────────────────────────────────────┐
│                    用户 / AI Agent                        │
├─────────────────────────────────────────────────────────┤
│                     CLI 层 (Cobra)                        │
│  create | register | route | load | run | list | stats   │
├──────────┬───────────┬──────────┬───────────────────────┤
│  Router  │ Registry  │  Loader  │       Engine           │
│  三层路由 │  注册中心  │ 按需加载  │     工作流编排          │
├──────────┴───────────┴──────────┴───────────────────────┤
│         Tokenizer (分词)  │  TF-IDF (语义)  │  LRU (缓存) │
├─────────────────────────────────────────────────────────┤
│               文件系统 (.skillkit/registry.json)           │
└─────────────────────────────────────────────────────────┘
```

### 四大核心模块

#### 1. Router（三层路由器）

**文件：** `pkg/router/router.go`

路由器负责判断"用户说的话应该交给哪个技能处理"，采用三层递进策略：

```
输入 "帮我写个周报"
    ↓
┌─ L1: 关键词匹配 ──────────────────────────────┐
│  遍历所有技能的 triggers                         │
│  精确匹配: "写周报" == triggers 中的 "写周报"     │
│  包含匹配: 输入包含 "周报" 这个 trigger          │
│  → 命中! 返回 weekly-report, confidence=1.0     │
└──────────────────────────────────────────────────┘
    ↓ 未命中时继续
┌─ L2: TF-IDF 语义匹配 ────────────────────────────┐
│  将输入分词 → 计算与每个技能描述的余弦相似度        │
│  取相似度 > 0.3 的最高分技能                       │
│  → 命中! 返回技能名 + confidence=相似度分数        │
└──────────────────────────────────────────────────┘
    ↓ 仍未命中
┌─ L3: LLM 兜底（预留）──────────────────────────────┐
│  将输入 + 技能列表发给大模型判断                     │
│  → 当前返回"未匹配"                                │
└──────────────────────────────────────────────────┘
```

**关键实现：**
- L1 使用倒排索引：`trigger词 → []技能` 的 map，O(1) 查找
- L2 使用 TF-IDF + 余弦相似度，阈值 0.3
- 90%+ 的请求在 L1 就命中，延迟 <1ms

#### 2. Registry（注册中心）

**文件：** `pkg/registry/registry.go`

注册中心是技能的"花名册"，维护所有已注册技能的元信息：

```go
// 核心数据结构
type RegistryData struct {
    Skills  map[string]SkillEntry  // 技能名 → 技能信息
    Version string                  // 注册中心版本
}

type SkillEntry struct {
    Name        string    // 唯一标识
    Path        string    // 技能目录路径
    Version     string    // 版本号
    Description string    // 描述
    Tags        []string  // 分类标签
    Triggers    []string  // 触发词
    Deps        []string  // 依赖技能
    RegisterAt  time.Time // 注册时间
}
```

**持久化：** 所有数据存储在 `.skillkit/registry.json`，每次注册/注销自动保存。

**支持的操作：**
- `Register(path)` — 读取 manifest.yaml，写入注册表
- `Unregister(name)` — 从注册表删除
- `Get(name)` — 查询单个技能
- `GetAll()` — 获取全部技能列表
- `List()` — 格式化输出

#### 3. Loader（按需加载器）

**文件：** `pkg/loader/loader.go` + `pkg/loader/lru.go`

加载器负责"只读取需要的技能内容"，避免一次性把所有技能塞进内存：

```
请求加载 weekly-report
    ↓
┌─ LRU 缓存检查 ────────────────────────┐
│  如果缓存命中 → 直接返回（O(1)）         │
│  如果缓存未命中 → 继续加载              │
└───────────────────────────────────────┘
    ↓
┌─ 依赖解析 ────────────────────────────┐
│  读取 manifest.yaml 的 deps 字段        │
│  递归加载依赖（带循环依赖检测）          │
└───────────────────────────────────────┘
    ↓
┌─ 文件读取 ────────────────────────────┐
│  读取 SKILL.md（AI 指令）              │
│  读取 workflow.yaml（工作流，可选）     │
│  写入 LRU 缓存                        │
└───────────────────────────────────────┘
```

**LRU 缓存实现：** 双向链表 + HashMap

```go
type LRUCache struct {
    capacity int
    items    map[string]*node  // O(1) 查找
    head     *node             // 最近使用
    tail     *node             // 最久未使用
}

// 淘汰策略：当缓存满时，移除 tail（最久未访问的技能）
```

- 默认容量：50 个技能
- 命中时提升到链表头部
- 未命中时从磁盘加载，插入头部，超容量则淘汰尾部

#### 4. Engine（工作流编排引擎）

**文件：** `pkg/engine/engine.go`

编排引擎将 `workflow.yaml` 转化为 AI 可执行的步骤序列，支持 5 种步骤类型：

| 类型 | 说明 | 用途 |
|------|------|------|
| `action` | 顺序执行 | 普通步骤，一步步来 |
| `parallel` | 并行执行 | 多个子任务同时进行 |
| `condition` | 条件分支 | 根据条件走不同路径 |
| `checkpoint` | 暂停确认 | 展示中间结果，等用户确认后继续 |
| `subflow` | 子工作流 | 调用另一个技能的 workflow |

**workflow.yaml 完整示例：**

```yaml
name: weekly-report-workflow
steps:
  - id: collect
    type: parallel
    name: "收集信息"
    parallel_steps:
      - instruction: "运行 git log --since='7 days ago' 获取提交记录"
      - instruction: "检查本周修改的文件列表"
      - instruction: "查看是否有未关闭的 Issue"

  - id: analyze
    type: action
    name: "整理分析"
    instruction: "将收集到的信息按模块分类，提取关键成果"

  - id: generate
    type: action
    name: "生成周报"
    instruction: "按【本周完成】【下周计划】【风险事项】三段式生成"

  - id: confirm
    type: checkpoint
    name: "用户确认"
    instruction: "展示周报给用户，询问是否需要修改"

  - id: save
    type: condition
    name: "保存"
    condition: "用户确认通过"
    instruction: "保存周报到文件"
```

### 内部算法

#### 中文分词器（Tokenizer）

**文件：** `internal/tokenizer/tokenizer.go`

采用 Bigram 切分 + 单字兜底策略：

```
输入: "帮我写个周报"
Bigram: ["帮我", "我写", "写个", "个周", "周报"]
单字:   ["帮", "我", "写", "个", "周", "报"]
合并去重后作为 TF-IDF 的输入
```

对英文按空格分割，对中文做 bigram，保证中文语义的基本覆盖。

#### TF-IDF 引擎

**文件：** `internal/tfidf/tfidf.go`

```
TF(词, 文档) = 该词在文档中出现的次数 / 文档总词数
IDF(词) = log(文档总数 / 包含该词的文档数)
TF-IDF(词, 文档) = TF × IDF

相似度 = 余弦相似度(用户输入向量, 技能描述向量)
       = (A·B) / (|A| × |B|)
```

构建索引时，将每个技能的 `description + triggers` 作为一个文档加入语料库。查询时计算输入与所有文档的余弦相似度，取最高分。

### 数据存储

```
.skillkit/                          ← SkillKit 工作目录
├── registry.json                   ← 注册中心数据（所有技能元信息）
└── stats.json                      ← 使用统计数据
```

`registry.json` 结构：

```json
{
  "version": "1.0.0",
  "skills": {
    "weekly-report": {
      "name": "weekly-report",
      "path": "./skills/weekly-report",
      "version": "1.0.0",
      "description": "生成工作周报",
      "tags": ["周报", "效率"],
      "triggers": ["写周报", "周报", "weekly report"],
      "deps": [],
      "registered_at": "2026-05-25T22:00:00Z"
    }
  }
}
```

### 完整命令列表

| 命令 | 功能 | 核心参数 |
|------|------|----------|
| `create` | 一键创建技能 | `--name` `--desc` `--triggers` `--tags` `--content` |
| `register` | 注册单个技能 | `<path>` 技能目录路径 |
| `register-all` | 批量注册 | `<dir>` 包含多个技能的目录 |
| `unregister` | 注销技能 | `<name>` 技能名称 |
| `list` | 列出所有技能 | 无 |
| `route` | 路由匹配 | `<query>` `--json` |
| `load` | 加载技能 | `<name>` `--json` |
| `run` | 执行工作流 | `<name>` `--json` |
| `validate` | 校验格式 | `<path>` |
| `stats` | 使用统计 | 无 |
| `migrate` | 迁移旧格式 | `<source>` `--output` |

### 详细项目结构

```
skillkit/
├── cmd/skillkit/main.go              ← CLI 入口，注册所有子命令
├── pkg/
│   ├── types/types.go                ← 核心类型定义
│   │                                    Manifest, SkillEntry, RouteResult,
│   │                                    Workflow, Step, StepType, UsageStats
│   ├── registry/registry.go          ← 注册中心
│   │                                    Register/Unregister/Get/GetAll/List
│   │                                    持久化到 .skillkit/registry.json
│   ├── router/router.go              ← 三层路由器
│   │                                    L1: 关键词倒排索引（精确+包含）
│   │                                    L2: TF-IDF 余弦相似度
│   │                                    L3: 预留 LLM 接口
│   ├── loader/
│   │   ├── loader.go                 ← 按需加载器
│   │   │                                依赖解析 + 循环依赖检测
│   │   └── lru.go                    ← LRU 缓存
│   │                                    双向链表 + map，容量 50
│   └── engine/engine.go              ← 工作流编排引擎
│                                        GeneratePlan / FormatPlanForAI
│                                        支持 5 种 StepType
├── internal/
│   ├── commands/
│   │   ├── create.go                 ← create + register-all 命令
│   │   ├── register.go               ← register 命令
│   │   ├── unregister.go             ← unregister 命令
│   │   ├── list.go                   ← list 命令
│   │   ├── route.go                  ← route 命令
│   │   ├── load.go                   ← load 命令
│   │   ├── run.go                    ← run 命令
│   │   ├── stats.go                  ← stats 命令
│   │   ├── validate.go              ← validate 命令
│   │   └── migrate.go               ← migrate 命令
│   ├── tokenizer/tokenizer.go        ← 中文 bigram 分词器
│   │                                    中文: bigram + 单字
│   │                                    英文: 空格分割
│   └── tfidf/tfidf.go                ← TF-IDF 引擎
│                                        AddDocument / Build / Query
│                                        余弦相似度计算
├── examples/
│   ├── weekly-report/                ← 周报技能（含 workflow.yaml）
│   │   ├── manifest.yaml
│   │   ├── SKILL.md
│   │   └── workflow.yaml
│   └── go-naming/                    ← Go 命名规范技能
│       ├── manifest.yaml
│       └── SKILL.md
├── skills/                            ← 用户创建的技能存放处
├── SKILL.md                           ← AI 使用说明
├── go.mod                             ← Go 1.18, cobra v1.6.1, yaml.v3
└── README.md
```

### AI 接入方式（开发者参考）

SkillKit 通过 `SKILL.md` 文件告诉 AI 如何调用自己。不同 AI 工具的接入方式：

| AI 工具 | 接入方法 |
|---------|---------|
| CodeBuddy | 把 `skillkit/` 放项目根目录，自动识别 SKILL.md |
| Cursor | 复制 SKILL.md 内容到 `.cursorrules` |
| Windsurf | 复制 SKILL.md 内容到 `.windsurfrules` |
| MCP/Function Calling | 注册 `skillkit route/load/run` 为可调用函数 |
| 其他 AI | 将 SKILL.md 内容加入 System Prompt |

AI 的调用链路：

```
用户输入 → route(匹配技能) → load(读取指令) → run(获取步骤) → AI 按步执行
```

### 设计原则

| 原则 | 做法 | 理由 |
|------|------|------|
| **确定性 > 概率性** | 同输入 → 同输出 | 不靠"语感"，可复现、可调试 |
| **按需 > 全量** | LRU 缓存，只加载命中技能 | 50 个技能不等于 50 份 Prompt |
| **分层 > 单点** | L1→L2→L3 递进 | 90% 请求 L1 搞定（<1ms） |
| **透明 > 黑盒** | 输出层级 + 置信度 | 知道为什么匹配/不匹配 |
| **AI 友好** | `--json` 结构化输出 | 方便程序化调用 |

---

## 🗺️ Roadmap

- [x] 三层路由（L1 关键词 + L2 TF-IDF）
- [x] 注册中心 + JSON 持久化
- [x] LRU 缓存（双向链表+map）
- [x] 依赖解析 + 循环依赖检测
- [x] 工作流编排引擎（5 种模式）
- [x] `create` 一键创建命令
- [x] `register-all` 批量注册
- [x] `validate` 格式校验
- [x] `migrate` 旧格式迁移
- [x] `stats` 使用统计
- [ ] L3 LLM 路由层
- [ ] 远程技能仓库（类似 npm registry）
- [ ] 技能版本升级 & 回滚
- [ ] Web UI 管理面板
- [ ] 技能间消息传递
- [ ] 热更新（不重启加载新技能）

---

## 📄 License

MIT
