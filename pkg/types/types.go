package types

import "time"

// Manifest 是技能的身份证，定义在 manifest.yaml 中
type Manifest struct {
	Name        string   `yaml:"name" json:"name"`
	Version     string   `yaml:"version" json:"version"`
	Description string   `yaml:"description" json:"description"`
	Author      string   `yaml:"author" json:"author"`
	Tags        []string `yaml:"tags" json:"tags"`
	Triggers    []string `yaml:"triggers" json:"triggers"` // 触发词列表
	Inputs      []Param  `yaml:"inputs" json:"inputs,omitempty"`
	Outputs     []Param  `yaml:"outputs" json:"outputs,omitempty"`
	Deps        []string `yaml:"deps" json:"deps,omitempty"`       // 依赖的其他技能
	HasWorkflow bool     `yaml:"has_workflow" json:"has_workflow"` // 是否有 workflow.yaml
}

// Param 描述输入/输出参数
type Param struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Required    bool   `yaml:"required" json:"required"`
}

// SkillEntry 是注册中心里的一条记录
type SkillEntry struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Path        string    `json:"path"`        // 技能文件夹路径
	Tags        []string  `json:"tags"`
	Triggers    []string  `json:"triggers"`
	Deps        []string  `json:"deps,omitempty"`
	HasWorkflow bool      `json:"has_workflow"`
	RegisteredAt time.Time `json:"registered_at"`
}

// RegistryData 是 .skillkit/registry.json 的完整结构
type RegistryData struct {
	Version string       `json:"version"`
	Skills  []SkillEntry `json:"skills"`
}

// RouteResult 是路由匹配的结果
type RouteResult struct {
	Matched    bool         `json:"matched"`
	SkillID    string       `json:"skill_id,omitempty"`
	SkillName  string       `json:"skill_name,omitempty"`
	Confidence float64      `json:"confidence"`
	Level      string       `json:"level"` // L1/L2/L3
	Reason     string       `json:"reason"`
	Candidates []Candidate  `json:"candidates,omitempty"`
}

// Candidate 是候选匹配项
type Candidate struct {
	SkillID    string  `json:"skill_id"`
	SkillName  string  `json:"skill_name"`
	Score      float64 `json:"score"`
	Level      string  `json:"level"`
}

// UsageStats 技能使用统计
type UsageStats struct {
	SkillID    string    `json:"skill_id"`
	SkillName  string    `json:"skill_name"`
	CallCount  int       `json:"call_count"`
	LastUsedAt time.Time `json:"last_used_at"`
}

// StatsData 是 .skillkit/stats.json 的完整结构
type StatsData struct {
	Stats []UsageStats `json:"stats"`
}

// === 工作流相关 ===

// Workflow 定义一个工作流
type Workflow struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Steps       []Step `yaml:"steps" json:"steps"`
}

// Step 是工作流中的一个步骤
type Step struct {
	ID          string   `yaml:"id" json:"id"`
	Name        string   `yaml:"name" json:"name"`
	Type        StepType `yaml:"type" json:"type"` // action/parallel/condition/checkpoint/subflow
	Action      string   `yaml:"action,omitempty" json:"action,omitempty"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	Deps        []string `yaml:"deps,omitempty" json:"deps,omitempty"`     // 依赖的步骤 ID
	Parallel    []Step   `yaml:"parallel,omitempty" json:"parallel,omitempty"`
	Condition   string   `yaml:"condition,omitempty" json:"condition,omitempty"`
	OnTrue      []Step   `yaml:"on_true,omitempty" json:"on_true,omitempty"`
	OnFalse     []Step   `yaml:"on_false,omitempty" json:"on_false,omitempty"`
	Message     string   `yaml:"message,omitempty" json:"message,omitempty"` // checkpoint 提示信息
	SubWorkflow string   `yaml:"sub_workflow,omitempty" json:"sub_workflow,omitempty"`
}

// StepType 步骤类型
type StepType string

const (
	StepAction     StepType = "action"
	StepParallel   StepType = "parallel"
	StepCondition  StepType = "condition"
	StepCheckpoint StepType = "checkpoint"
	StepSubFlow    StepType = "subflow"
)
