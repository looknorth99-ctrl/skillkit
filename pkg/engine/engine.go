package engine

import (
	"encoding/json"
	"fmt"

	"github.com/user/skillkit/pkg/types"
)

// ExecutionState 执行状态
type ExecutionState string

const (
	StateReady      ExecutionState = "ready"
	StateRunning    ExecutionState = "running"
	StateWaiting    ExecutionState = "waiting"    // checkpoint 等待确认
	StateCompleted  ExecutionState = "completed"
	StateFailed     ExecutionState = "failed"
)

// StepResult 步骤执行结果
type StepResult struct {
	StepID  string         `json:"step_id"`
	Name    string         `json:"name"`
	State   ExecutionState `json:"state"`
	Output  string         `json:"output,omitempty"`
	Error   string         `json:"error,omitempty"`
	Message string         `json:"message,omitempty"` // checkpoint 消息
}

// ExecutionPlan 执行计划（供 AI 参考执行）
type ExecutionPlan struct {
	WorkflowName string       `json:"workflow_name"`
	Description  string       `json:"description"`
	TotalSteps   int          `json:"total_steps"`
	Steps        []PlanStep   `json:"steps"`
}

// PlanStep 计划中的步骤
type PlanStep struct {
	Order       int      `json:"order"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
	Action      string   `json:"action,omitempty"`
	Message     string   `json:"message,omitempty"`
	Parallel    []string `json:"parallel,omitempty"` // 并行子步骤名称
	DependsOn   []string `json:"depends_on,omitempty"`
}

// Engine 工作流编排引擎
type Engine struct{}

// New 创建引擎实例
func New() *Engine {
	return &Engine{}
}

// GeneratePlan 解析工作流，生成可执行计划
// 这个计划是给 AI 看的，AI 按步骤执行
func (e *Engine) GeneratePlan(workflow *types.Workflow) (*ExecutionPlan, error) {
	if workflow == nil {
		return nil, fmt.Errorf("workflow 为空")
	}

	plan := &ExecutionPlan{
		WorkflowName: workflow.Name,
		Description:  workflow.Description,
		TotalSteps:   len(workflow.Steps),
	}

	for i, step := range workflow.Steps {
		planStep := e.convertStep(step, i+1)
		plan.Steps = append(plan.Steps, planStep)
	}

	return plan, nil
}

// GeneratePlanJSON 生成 JSON 格式的执行计划
func (e *Engine) GeneratePlanJSON(workflow *types.Workflow) (string, error) {
	plan, err := e.GeneratePlan(workflow)
	if err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// convertStep 将 workflow 步骤转换为计划步骤
func (e *Engine) convertStep(step types.Step, order int) PlanStep {
	ps := PlanStep{
		Order:       order,
		ID:          step.ID,
		Name:        step.Name,
		Type:        string(step.Type),
		Description: step.Description,
		Action:      step.Action,
		DependsOn:   step.Deps,
	}

	switch step.Type {
	case types.StepParallel:
		for _, p := range step.Parallel {
			ps.Parallel = append(ps.Parallel, p.Name)
		}
		ps.Description = fmt.Sprintf("并行执行 %d 个子任务", len(step.Parallel))

	case types.StepCheckpoint:
		ps.Message = step.Message
		ps.Description = "⏸ 暂停等待用户确认: " + step.Message

	case types.StepCondition:
		ps.Description = fmt.Sprintf("条件判断: %s", step.Condition)

	case types.StepSubFlow:
		ps.Description = fmt.Sprintf("执行子流程: %s", step.SubWorkflow)
	}

	return ps
}

// FormatPlanForAI 格式化计划为 AI 友好的文本
func (e *Engine) FormatPlanForAI(plan *ExecutionPlan) string {
	var result string
	result += fmt.Sprintf("## 工作流: %s\n\n", plan.WorkflowName)
	if plan.Description != "" {
		result += fmt.Sprintf("%s\n\n", plan.Description)
	}
	result += fmt.Sprintf("共 %d 个步骤，请按顺序执行：\n\n", plan.TotalSteps)

	for _, step := range plan.Steps {
		switch step.Type {
		case "action":
			result += fmt.Sprintf("### 步骤 %d: %s\n", step.Order, step.Name)
			if step.Action != "" {
				result += fmt.Sprintf("  执行: %s\n", step.Action)
			}
			if step.Description != "" {
				result += fmt.Sprintf("  说明: %s\n", step.Description)
			}

		case "parallel":
			result += fmt.Sprintf("### 步骤 %d: %s（并行）\n", step.Order, step.Name)
			result += "  同时执行以下子任务:\n"
			for _, p := range step.Parallel {
				result += fmt.Sprintf("    - %s\n", p)
			}

		case "checkpoint":
			result += fmt.Sprintf("### 步骤 %d: ⏸ %s\n", step.Order, step.Name)
			result += fmt.Sprintf("  暂停并向用户确认: %s\n", step.Message)
			result += "  等待用户确认后再继续下一步\n"

		case "condition":
			result += fmt.Sprintf("### 步骤 %d: 🔀 %s（条件分支）\n", step.Order, step.Name)
			result += fmt.Sprintf("  判断: %s\n", step.Description)

		case "subflow":
			result += fmt.Sprintf("### 步骤 %d: 📋 %s（子流程）\n", step.Order, step.Name)
			result += fmt.Sprintf("  执行子流程: %s\n", step.Description)
		}

		if len(step.DependsOn) > 0 {
			result += fmt.Sprintf("  前置依赖: %v\n", step.DependsOn)
		}
		result += "\n"
	}

	return result
}
