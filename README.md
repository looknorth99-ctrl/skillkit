# SkillKit

> 🧠 给 AI 助手装一个「技能管理大脑」

[![Go](https://img.shields.io/badge/Go-1.18+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

SkillKit 是一个 **AI Agent Skill 管理与编排框架**，让 AI 助手能够动态发现、加载和执行技能，而不是把所有指令塞进 System Prompt。

## ✨ 核心能力

| 模块 | 能力 | 亮点 |
|------|------|------|
| 🔍 **意图路由** | 三层递进匹配 | L1 关键词(<1ms) → L2 TF-IDF(~5ms) → L3 LLM(预留) |
| 📋 **注册中心** | 技能统一管理 | 版本追踪、持久化存储、批量操作 |
| 📦 **按需加载** | LRU 缓存 + 依赖解析 | 只加载需要的，自动解析依赖链 |
| ⚙️ **工作流编排** | 5 种执行模式 | 顺序/并行/条件/子流程/暂停确认 |

## 🚀 快速开始

### 安装 & 编译

```bash
git clone https://github.com/looknorth99-ctrl/skillkit.git
cd skillkit
go build -o skillkit ./cmd/skillkit/
```

### 30 秒体验

```bash
# 1. 创建一个技能
./skillkit create --name "hello" --desc "打招呼技能" --triggers "你好,hello,hi"

# 2. 路由匹配
./skillkit route "你好"
# ✅ 匹配成功! 技能: hello, 层级: L1

# 3. 加载查看
./skillkit load hello
```

## 📖 命令速查

### 创建技能（推荐，AI 友好）

```bash
# 一条命令完成：创建目录 + 生成 manifest + 生成 SKILL.md + 自动注册
./skillkit create \
  --name "code-review" \
  --desc "Go 代码审查，检查命名、错误处理、并发安全" \
  --triggers "代码审查,code review,审查代码,帮我看看代码" \
  --tags "Go,审查,代码质量" \
  --content "# Go 代码审查\n\n审查时关注：\n1. 命名规范\n2. 错误处理\n3. 并发安全"

# 不传 --content 会自动生成模板
./skillkit create --name "deploy-check" --desc "部署前检查清单" --triggers "部署,上线,发布,deploy"
```

### 注册 & 管理

```bash
# 手动注册单个技能
./skillkit register ./examples/weekly-report

# 批量注册目录下所有技能
./skillkit register-all ./skills/

# 查看已注册
./skillkit list

# 注销技能
./skillkit unregister weekly-report
```

### 路由匹配

```bash
# 精确命中（L1 关键词）
./skillkit route "帮我写个周报"
# ✅ 匹配成功! 技能: weekly-report, 层级: L1

# 语义匹配（L2 TF-IDF）
./skillkit route "总结一下这周做了什么事情"
# ✅ 匹配成功! 技能: weekly-report, 层级: L2

# JSON 输出（给 AI 程序化调用）
./skillkit route "写周报" --json
```

### 加载 & 执行

```bash
# 加载技能（输出 SKILL.md + workflow）
./skillkit load weekly-report
./skillkit load weekly-report --json

# 执行工作流（输出步骤序列）
./skillkit run weekly-report
./skillkit run weekly-report --json
```

### 运维工具

```bash
# 校验技能格式
./skillkit validate ./examples/weekly-report

# 使用统计
./skillkit stats

# 从旧格式迁移（.codebuddy/skills/ → 独立目录）
./skillkit migrate .codebuddy/skills/ --output ./skills/
```

## 📋 完整命令列表

| 命令 | 用途 | 示例 |
|------|------|------|
| `create` | 一键创建技能（目录+manifest+SKILL.md+注册） | `skillkit create --name x --desc y --triggers z` |
| `register` | 注册单个技能 | `skillkit register ./path/to/skill` |
| `register-all` | 批量注册目录下所有技能 | `skillkit register-all ./skills/` |
| `unregister` | 注销技能 | `skillkit unregister skill-name` |
| `list` | 列出所有已注册技能 | `skillkit list` |
| `route` | 意图路由匹配 | `skillkit route "写周报" --json` |
| `load` | 加载技能内容 | `skillkit load weekly-report --json` |
| `run` | 执行工作流编排 | `skillkit run weekly-report --json` |
| `validate` | 校验技能目录格式 | `skillkit validate ./path/to/skill` |
| `stats` | 查看使用统计 | `skillkit stats` |
| `migrate` | 从旧格式迁移 | `skillkit migrate ./old/ --output ./new/` |

## 🏗️ 架构设计

```
┌─────────────────────────────────────────────────────┐
│                   AI Agent (用户)                      │
├─────────────────────────────────────────────────────┤
│                   CLI Interface                       │
│  create│register│route│load│run│list│stats│validate  │
├────────┬────────┬────────┬──────────────────────────┤
│ Router │Registry│ Loader │       Engine              │
│ 三层路由│注册中心 │按需加载 │      工作流编排            │
├────────┴────────┴────────┴──────────────────────────┤
│  Tokenizer(分词)  │  TF-IDF(语义)  │  LRU(缓存)     │
└─────────────────────────────────────────────────────┘
```

### 三层路由策略

```
用户输入 → L1 关键词精确匹配 (<1ms)
              ↓ 未命中
           L2 TF-IDF 语义匹配 (~5ms)
              ↓ 未命中
           L3 LLM 兜底 (预留)
```

## 📁 项目结构

```
skillkit/
├── cmd/skillkit/main.go          ← CLI 入口
├── pkg/
│   ├── types/types.go            ← 核心数据类型
│   ├── registry/registry.go      ← 注册中心（持久化到 .skillkit/registry.json）
│   ├── router/router.go          ← 三层路由器（关键词倒排+TF-IDF）
│   ├── loader/                   ← 按需加载器
│   │   ├── loader.go             ← 依赖解析 + 循环依赖检测
│   │   └── lru.go                ← LRU 缓存（双向链表+map）
│   └── engine/engine.go          ← 工作流编排引擎
├── internal/
│   ├── commands/                  ← 所有 CLI 命令实现
│   │   ├── create.go             ← create + register-all
│   │   ├── register.go           ← register
│   │   ├── unregister.go         ← unregister
│   │   ├── list.go               ← list
│   │   ├── route.go              ← route
│   │   ├── load.go               ← load
│   │   ├── run.go                ← run
│   │   ├── stats.go              ← stats
│   │   ├── validate.go           ← validate
│   │   └── migrate.go            ← migrate
│   ├── tokenizer/tokenizer.go    ← 中文 bigram 分词器
│   └── tfidf/tfidf.go            ← TF-IDF + 余弦相似度
├── examples/                      ← 示例技能
│   ├── weekly-report/            ← 周报生成（含 workflow）
│   └── go-naming/                ← Go 命名规范
├── SKILL.md                       ← AI 使用说明（教 AI 怎么用 SkillKit）
├── go.mod                         ← Go 1.18, cobra v1.6.1
└── README.md
```

## 📐 Skill 目录规范

每个技能一个文件夹，结构如下：

```
skills/<name>/
├── manifest.yaml    ← 必须：技能身份证
├── SKILL.md         ← 必须：AI 执行指令
└── workflow.yaml    ← 可选：多步工作流
```

### manifest.yaml 格式

```yaml
name: my-skill
version: 1.0.0
description: "这个技能干什么的"
tags: [标签1, 标签2]
triggers: [触发词1, 触发词2, trigger-en]
deps: [dependency-skill]  # 可选，依赖的其他技能
```

### SKILL.md 格式

```markdown
# 技能名称

## 触发条件
当用户说 XXX 时使用本技能

## 执行步骤
1. ...
2. ...

## 注意事项
- ...
```

### workflow.yaml 格式（可选）

```yaml
name: my-workflow
steps:
  - id: step1
    type: action          # action | parallel | condition | checkpoint | subflow
    name: "第一步"
    instruction: "具体指令"
  - id: step2
    type: checkpoint
    name: "确认"
    instruction: "展示结果，等用户确认"
  - id: step3
    type: parallel
    name: "并行处理"
    parallel_steps:
      - instruction: "子任务A"
      - instruction: "子任务B"
```

## 🤖 AI 集成方式

SkillKit 设计为 AI 助手的"技能后端"，典型调用流程：

```
用户: "帮我写个周报"
  ↓
AI 调用: skillkit route "帮我写个周报" --json
  ↓ 返回: {"skill": "weekly-report", "level": "L1", "confidence": 1.0}
AI 调用: skillkit run weekly-report --json
  ↓ 返回: [{step: "收集信息"}, {step: "生成周报"}, ...]
AI: 按步骤执行工作流
```

详细的 AI 集成指南见 [SKILL.md](./SKILL.md)。

## 📊 性能指标

| 指标 | 数值 |
|------|------|
| L1 关键词匹配延迟 | <1ms |
| L2 TF-IDF 匹配延迟 | ~5ms |
| 单次 Prompt 占用 | ~200 token（对比全量加载 3200+） |
| 路由匹配准确率 | 95%+ |
| 可承载技能数 | 500+ |
| LRU 缓存命中率 | 首次加载后接近 100% |

## 🎯 设计原则

| 原则 | 说明 |
|------|------|
| **确定性 > 概率性** | 同输入 → 同结果，不靠"语感" |
| **按需 > 全量** | 只加载需要的技能，不把所有 Prompt 塞进上下文 |
| **分层 > 单点** | L1→L2→L3 递进，90%+ 请求在最快层搞定 |
| **透明 > 黑盒** | 每次匹配都告诉你"在第几层命中、置信度多少" |
| **AI 友好** | 所有命令支持 `--json` 输出，方便程序化调用 |

## 🔧 开发

```bash
# 编译
go build -o skillkit ./cmd/skillkit/

# 运行测试
go test ./...

# 查看版本
./skillkit --version
```

## 🗺️ Roadmap

- [x] 三层路由（L1 关键词 + L2 TF-IDF）
- [x] 注册中心 + 持久化
- [x] LRU 缓存 + 依赖解析
- [x] 工作流编排引擎
- [x] `create` 一键创建命令
- [x] `register-all` 批量注册
- [x] `migrate` 旧格式迁移
- [ ] L3 LLM 路由层
- [ ] 远程技能仓库（类似 npm registry）
- [ ] 技能版本管理 & 升级
- [ ] Web UI 管理面板
- [ ] 技能间消息传递

## 📄 License

MIT
