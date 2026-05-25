# SkillKit — AI Agent Skill 管理与编排框架

## 概述

SkillKit 是一个给 AI 助手装的「技能管理大脑」。你（AI）通过调用 SkillKit 的命令来：
- **路由**：根据用户请求，找到最匹配的技能
- **加载**：按需获取技能指令内容
- **执行**：按工作流步骤执行复杂多步任务
- **管理**：注册、更新、统计技能

## 核心理念

**确定性的事交给 SkillKit，创造性的事留给你（AI）。**

- 你是司机，SkillKit 是导航
- 用户是乘客，不需要知道 SkillKit 的存在
- 用户感受到的是：AI 变聪明了、更可靠了

## 使用方式

### 1. 路由匹配（最常用）

当用户发起请求，先用 `skillkit route` 判断是否需要某个技能：

```bash
skillkit route "帮我写个周报" --json
```

返回：
```json
{
  "matched": true,
  "skill_id": "weekly-report",
  "skill_name": "weekly-report",
  "confidence": 1.0,
  "level": "L1",
  "reason": "关键词精确命中: 周报"
}
```

**路由三层机制**：
- **L1 关键词**（<1ms）：90% 的请求在此层搞定
- **L2 TF-IDF**（~5ms）：用户换了说法时语义匹配
- **L3 LLM 兜底**（~500ms）：复杂模糊请求（预留）

如果 `matched: false`，说明不需要特殊技能，你直接回答即可。

### 2. 加载技能内容

匹配成功后，加载该技能的完整指令：

```bash
skillkit load weekly-report --json
```

返回技能的 SKILL.md 内容 + workflow 定义 + 依赖技能内容。

你拿到内容后，按照里面的指令执行。

### 3. 执行工作流

如果技能有 workflow.yaml（多步骤流程），获取执行计划：

```bash
skillkit run weekly-report --json
```

返回步骤序列，你按顺序执行：
- `action` → 执行具体动作
- `parallel` → 同时做多件事
- `checkpoint` → 暂停，向用户确认后再继续
- `condition` → 根据条件走不同分支
- `subflow` → 嵌套执行另一个工作流

### 4. 管理命令

| 命令 | 用途 |
|------|------|
| `skillkit register <path>` | 注册新技能 |
| `skillkit unregister <id>` | 注销技能 |
| `skillkit list` | 列出所有技能 |
| `skillkit stats` | 查看使用统计 |
| `skillkit validate <path>` | 校验格式 |
| `skillkit migrate <dir>` | 从旧格式迁移 |

## 三种聚合模式

根据任务复杂度，选择对应模式：

### 模式一：简单查询（只路由，不编排）

```
用户: "帮我取个好的变量名"
你:
  1. skillkit route "取变量名" → 命中 go-naming
  2. skillkit load go-naming → 获取命名规范指令
  3. 按指令给用户建议
```

### 模式二：流程任务（路由 + 编排）

```
用户: "帮我写个周报"
你:
  1. skillkit route "写周报" → 命中 weekly-report（有工作流）
  2. skillkit run weekly-report → 获取步骤序列
  3. 按步骤逐个执行
```

### 模式三：组合任务（多技能协作）

```
用户: "审查这段代码的命名、错误处理和并发问题"
你:
  1. skillkit route "代码审查 命名 错误处理 并发" → 可能返回多个候选
  2. 依次 load 每个技能
  3. 综合所有技能的指令进行审查
```

## 关键原则

1. **先路由再行动** — 不确定用什么技能时，先问 SkillKit
2. **按需加载** — 只加载需要的技能，不要全部加载
3. **遵守工作流** — 有 workflow 就按步骤走，不自由发挥
4. **尊重 checkpoint** — 遇到暂停点一定等用户确认
5. **无匹配就直答** — route 返回 `matched: false` 就用自己的能力直接回答

## Skill 目录结构

每个 Skill 是一个文件夹：

```
skills/<skill-name>/
├── manifest.yaml   ← 身份证（名称、触发词、依赖）
├── SKILL.md        ← 操作手册（给 AI 的指令）
└── workflow.yaml   ← 流程图（可选，多步骤任务）
```

### manifest.yaml 格式

```yaml
name: weekly-report
version: 1.0.0
description: "帮用户生成周报，收集 Git 记录和会议信息"
author: team
tags:
  - 周报
  - 汇报
  - 总结
triggers:
  - 周报
  - 写周报
  - weekly report
  - 总结本周
inputs:
  - name: time_range
    description: "时间范围"
    required: false
outputs:
  - name: report
    description: "生成的周报文件"
    required: true
deps:
  - git-collector
```

### workflow.yaml 格式

```yaml
name: weekly-report-flow
description: "周报生成工作流"
steps:
  - id: collect
    name: 收集材料
    type: parallel
    parallel:
      - id: git
        name: 收集 Git 记录
        type: action
        action: "读取本周的 git log"
      - id: calendar
        name: 收集会议记录
        type: action
        action: "查看本周日历和会议"
  - id: classify
    name: 按项目分类
    type: action
    action: "将收集的材料按项目归类整理"
    deps: [collect]
  - id: generate
    name: 生成周报
    type: action
    action: "按照周报模板生成报告"
    deps: [classify]
  - id: confirm
    name: 用户确认
    type: checkpoint
    message: "周报已生成，请确认内容是否正确？"
    deps: [generate]
  - id: save
    name: 保存
    type: action
    action: "保存周报文件"
    deps: [confirm]
```
