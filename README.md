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

## 📦 安装（3 步）

### 前置要求

- Go 1.18 或更高版本（[下载 Go](https://go.dev/dl/)）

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

---

## 🎯 使用方法

SkillKit 的核心工作流只有 3 步：**创建技能 → 路由匹配 → 执行技能**

### 第 1 步：创建技能

```bash
./skillkit create \
  --name "weekly-report" \
  --desc "生成工作周报" \
  --triggers "写周报,周报,weekly report,总结本周工作"
```

这条命令会自动：
- ✅ 创建 `skills/weekly-report/` 目录
- ✅ 生成 `manifest.yaml`（技能身份证）
- ✅ 生成 `SKILL.md`（AI 指令模板）
- ✅ 注册到 SkillKit（立即可用）

### 第 2 步：路由匹配（AI 调用）

当用户说了一句话，AI 调用 SkillKit 判断该用哪个技能：

```bash
./skillkit route "帮我写个周报"
# ✅ 匹配成功! 技能: weekly-report, 层级: L1, 置信度: 1.00
```

```bash
./skillkit route "总结一下这周做了啥"
# ✅ 匹配成功! 技能: weekly-report, 层级: L2, 置信度: 0.85
```

```bash
./skillkit route "今天天气怎么样"
# ❌ 未匹配到任何技能
```

### 第 3 步：加载并执行

```bash
# 加载技能内容（AI 读取指令）
./skillkit load weekly-report

# 执行工作流（如果技能有多步流程）
./skillkit run weekly-report
```

### 管理技能

```bash
# 查看所有已注册技能
./skillkit list

# 注销一个技能
./skillkit unregister weekly-report

# 校验技能格式是否正确
./skillkit validate ./skills/weekly-report
```

---

## ➕ 如何创建新技能

### 方式一：一条命令创建（推荐）

```bash
./skillkit create \
  --name "code-review" \
  --desc "Go 代码审查" \
  --triggers "代码审查,code review,帮我看看代码,review" \
  --tags "Go,代码质量" \
  --content "# 代码审查技能\n\n## 审查要点\n1. 命名规范\n2. 错误处理\n3. 并发安全"
```

参数说明：

| 参数 | 必须 | 说明 |
|------|------|------|
| `--name` | ✅ | 技能唯一标识（英文，用连字符） |
| `--desc` | ✅ | 一句话描述这个技能干什么 |
| `--triggers` | ✅ | 触发词，逗号分隔（用户说这些词就会匹配到） |
| `--tags` | ❌ | 分类标签，逗号分隔 |
| `--content` | ❌ | SKILL.md 的内容（不传则生成模板） |

### 方式二：手动创建（完全自定义）

**第 1 步：** 创建目录

```bash
mkdir -p skills/my-skill
```

**第 2 步：** 创建 `manifest.yaml`（技能身份证）

```yaml
# skills/my-skill/manifest.yaml
name: my-skill
version: 1.0.0
description: "这个技能是干什么的"
tags: [标签1, 标签2]
triggers: [触发词1, 触发词2, 触发词3]
deps: []  # 依赖其他技能，没有就留空
```

**第 3 步：** 创建 `SKILL.md`（告诉 AI 怎么执行）

```markdown
# My Skill

## 触发条件
当用户提到 XX 时使用本技能

## 执行步骤
1. 第一步做什么
2. 第二步做什么
3. 第三步做什么

## 注意事项
- 注意点 1
- 注意点 2
```

**第 4 步：** （可选）创建 `workflow.yaml`（多步工作流）

```yaml
# skills/my-skill/workflow.yaml
name: my-workflow
steps:
  - id: step1
    type: action
    name: "收集信息"
    instruction: "先收集需要的信息"

  - id: step2
    type: action
    name: "处理数据"
    instruction: "对信息进行处理"

  - id: step3
    type: checkpoint
    name: "用户确认"
    instruction: "展示结果给用户，等待确认"
```

**第 5 步：** 注册

```bash
./skillkit register ./skills/my-skill
```

### 方式三：批量注册

如果你有一个目录下放了很多技能：

```bash
skills/
├── code-review/
├── weekly-report/
├── deploy-check/
└── go-naming/
```

一条命令全部注册：

```bash
./skillkit register-all ./skills/
```

---

## 💡 实际例子

### 例子 1：周报技能

```bash
./skillkit create \
  --name "weekly-report" \
  --desc "生成工作周报，自动收集 Git 提交和文件变更" \
  --triggers "写周报,周报,weekly report,总结本周,本周工作总结"
```

然后编辑生成的 `skills/weekly-report/SKILL.md`，写入具体指令：

```markdown
# 周报生成

## 执行步骤
1. 运行 `git log --oneline --since="7 days ago"` 获取本周提交
2. 按项目/模块分类整理
3. 生成周报模板：【本周完成】【下周计划】【风险事项】
4. 展示给用户确认
```

### 例子 2：代码审查技能

```bash
./skillkit create \
  --name "code-review" \
  --desc "审查 Go 代码的命名、错误处理和并发安全" \
  --triggers "代码审查,code review,审查代码,帮我review,看看代码"
```

### 例子 3：部署检查技能

```bash
./skillkit create \
  --name "deploy-check" \
  --desc "部署前的检查清单" \
  --triggers "部署,上线,发布,deploy,上线检查"
```

---

## 🔍 路由是怎么工作的

SkillKit 用三层策略来匹配用户意图：

| 层级 | 方法 | 速度 | 说明 |
|------|------|------|------|
| **L1** | 关键词精确匹配 | <1ms | 用户说的话包含 triggers 里的词 → 直接命中 |
| **L2** | TF-IDF 语义匹配 | ~5ms | 用户说的话和技能描述语义相近 → 算相似度 |
| **L3** | LLM 兜底 | 预留 | 以上都没命中 → 交给大模型判断 |

实际效果：

```bash
./skillkit route "写周报"           → L1 命中（精确匹配 triggers）
./skillkit route "总结这周干了啥"    → L2 命中（语义相近）
./skillkit route "明天天气如何"      → 未命中
```

---

## 🤖 AI 怎么调用 SkillKit

AI 助手（如 CodeBuddy）的调用流程：

```
1. 用户说了一句话
2. AI 调用: ./skillkit route "用户的话" --json
3. 如果匹配到技能:
   - AI 调用: ./skillkit load <技能名> --json  ← 获取指令
   - AI 调用: ./skillkit run <技能名> --json   ← 获取工作流步骤
   - AI 按步骤执行
4. 如果没匹配到:
   - AI 用自己的通用能力回答
```

`--json` 参数让输出变成结构化 JSON，方便 AI 程序化解析。

---

## 📊 性能

| 指标 | 数值 |
|------|------|
| L1 匹配延迟 | <1ms |
| L2 匹配延迟 | ~5ms |
| 单技能 Prompt 占用 | ~200 token |
| 路由准确率 | 95%+ |
| 可承载技能数 | 500+ |

对比：不用 SkillKit，50 个技能全塞 Prompt = 3200+ token，AI 响应慢 + 容易搞混。

---

## 📁 项目结构

```
skillkit/
├── cmd/skillkit/main.go       ← 程序入口
├── pkg/                        ← 核心模块
│   ├── router/                ← 路由器（判断用哪个技能）
│   ├── registry/              ← 注册中心（管理技能列表）
│   ├── loader/                ← 加载器（按需读取+缓存）
│   └── engine/                ← 引擎（工作流编排）
├── internal/                   ← 内部实现
│   ├── commands/              ← CLI 命令
│   ├── tokenizer/             ← 中文分词
│   └── tfidf/                 ← 相似度算法
├── examples/                   ← 示例技能
├── skills/                     ← 你创建的技能放这里
├── SKILL.md                    ← AI 使用说明
└── README.md
```

---

## 🗺️ Roadmap

- [x] 三层路由（关键词 + TF-IDF）
- [x] 技能注册 / 注销 / 列表
- [x] LRU 缓存 + 依赖自动解析
- [x] 工作流编排（5 种模式）
- [x] `create` 一键创建命令
- [x] `register-all` 批量注册
- [ ] L3 LLM 路由层
- [ ] 远程技能仓库
- [ ] Web UI 管理面板

---

## 📄 License

MIT
