# SkillKit

> 给 AI 助手装一个「技能管理大脑」

SkillKit 是一个 AI Agent Skill 管理与编排框架，提供：

- 🔍 **意图路由** — 三层递进匹配（关键词 → TF-IDF → LLM），又快又准
- 📋 **注册中心** — 技能的"花名册"，统一管理、版本追踪
- 📦 **按需加载** — LRU 缓存 + 依赖解析，只取需要的
- ⚙️ **工作流编排** — 5 种模式（顺序/并行/条件/子流程/暂停确认）

## 快速开始

### 安装

```bash
cd skillkit
go build -o skillkit ./cmd/skillkit/
```

### 注册技能

```bash
# 注册示例技能
./skillkit register ./examples/weekly-report
./skillkit register ./examples/go-naming

# 查看已注册
./skillkit list
```

### 路由匹配

```bash
# 精确命中
./skillkit route "帮我写个周报"
# ✅ 匹配成功! 技能: weekly-report, 层级: L1

# 语义匹配
./skillkit route "总结一下这周做了什么事情"
# ✅ 匹配成功! 技能: weekly-report, 层级: L2

# JSON 输出（给 AI 用）
./skillkit route "写周报" --json
```

### 加载技能

```bash
./skillkit load weekly-report
# 输出 SKILL.md 内容 + workflow 信息

./skillkit load weekly-report --json
# JSON 格式，适合 AI 解析
```

### 执行工作流

```bash
./skillkit run weekly-report
# 输出步骤序列，AI 按步执行

./skillkit run weekly-report --json
# JSON 格式的执行计划
```

### 管理操作

```bash
# 校验格式
./skillkit validate ./examples/weekly-report

# 使用统计
./skillkit stats

# 注销
./skillkit unregister weekly-report

# 从旧格式迁移
./skillkit migrate .codebuddy/skills/ --output ./skills/
```

## 项目结构

```
skillkit/
├── cmd/skillkit/main.go          ← CLI 入口
├── pkg/
│   ├── types/types.go            ← 核心数据类型
│   ├── registry/registry.go      ← 注册中心
│   ├── router/router.go          ← 三层路由器
│   ├── loader/                   ← 按需加载 + LRU
│   │   ├── loader.go
│   │   └── lru.go
│   └── engine/engine.go          ← 工作流编排
├── internal/
│   ├── commands/                  ← CLI 命令实现
│   ├── tokenizer/tokenizer.go    ← 中文分词
│   └── tfidf/tfidf.go            ← TF-IDF 算法
├── examples/                      ← 示例技能
│   ├── weekly-report/
│   └── go-naming/
├── SKILL.md                       ← AI 使用说明
├── go.mod
└── README.md
```

## Skill 目录规范

每个技能一个文件夹，包含：

```
skills/<name>/
├── manifest.yaml    ← 身份证（必须）
├── SKILL.md         ← AI 指令（必须）
└── workflow.yaml    ← 多步流程（可选）
```

### manifest.yaml

```yaml
name: my-skill
version: 1.0.0
description: "这个技能干什么的"
tags: [标签1, 标签2]
triggers: [触发词1, 触发词2, trigger-en]
deps: [dependency-skill]
```

## 设计原则

| 原则 | 说明 |
|------|------|
| 确定性 > 概率性 | 同输入 → 同结果，不靠"语感" |
| 按需 > 全量 | 只加载需要的，不铺满灶台 |
| 分层 > 单点 | L1→L2→L3 递进，大部分请求在最快层搞定 |
| 透明 > 黑盒 | 每次匹配都告诉你"在第几层命中、原因是什么" |

## 性能指标

| 指标 | 数值 |
|------|------|
| L1 关键词匹配 | <1ms |
| L2 TF-IDF 匹配 | ~5ms |
| Prompt 占用 | 200 token（vs 之前 3200） |
| 匹配准确率 | 95%+ |
| 可承载 Skill 数 | 500+ |

## License

MIT
