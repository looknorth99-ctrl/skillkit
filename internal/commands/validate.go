package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/user/skillkit/pkg/types"
)

func NewValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <skill-path>",
		Short: "校验技能目录格式是否正确",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillPath := args[0]
			var errors []string

			// 检查目录
			if _, err := os.Stat(skillPath); os.IsNotExist(err) {
				return fmt.Errorf("路径不存在: %s", skillPath)
			}

			// 检查 manifest.yaml
			manifestPath := filepath.Join(skillPath, "manifest.yaml")
			if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
				errors = append(errors, "❌ 缺少 manifest.yaml")
			} else {
				data, err := os.ReadFile(manifestPath)
				if err != nil {
					errors = append(errors, fmt.Sprintf("❌ 无法读取 manifest.yaml: %v", err))
				} else {
					var m types.Manifest
					if err := yaml.Unmarshal(data, &m); err != nil {
						errors = append(errors, fmt.Sprintf("❌ manifest.yaml 格式错误: %v", err))
					} else {
						if m.Name == "" {
							errors = append(errors, "❌ manifest.yaml 缺少 name 字段")
						}
						if m.Version == "" {
							errors = append(errors, "❌ manifest.yaml 缺少 version 字段")
						}
						if m.Description == "" {
							errors = append(errors, "❌ manifest.yaml 缺少 description 字段")
						}
						if len(m.Triggers) == 0 {
							errors = append(errors, "❌ manifest.yaml 缺少 triggers 字段")
						}
					}
				}
			}

			// 检查 SKILL.md
			skillMdPath := filepath.Join(skillPath, "SKILL.md")
			if _, err := os.Stat(skillMdPath); os.IsNotExist(err) {
				errors = append(errors, "❌ 缺少 SKILL.md")
			} else {
				data, _ := os.ReadFile(skillMdPath)
				if len(data) == 0 {
					errors = append(errors, "⚠️  SKILL.md 为空")
				}
			}

			// 检查 workflow.yaml（可选）
			workflowPath := filepath.Join(skillPath, "workflow.yaml")
			if _, err := os.Stat(workflowPath); err == nil {
				data, err := os.ReadFile(workflowPath)
				if err != nil {
					errors = append(errors, fmt.Sprintf("⚠️  无法读取 workflow.yaml: %v", err))
				} else {
					var wf types.Workflow
					if err := yaml.Unmarshal(data, &wf); err != nil {
						errors = append(errors, fmt.Sprintf("❌ workflow.yaml 格式错误: %v", err))
					}
				}
			}

			// 输出结果
			if len(errors) == 0 {
				fmt.Printf("✅ 校验通过! 技能目录格式正确: %s\n", skillPath)
				return nil
			}

			fmt.Printf("校验结果 (%s):\n\n", skillPath)
			for _, e := range errors {
				fmt.Printf("  %s\n", e)
			}
			return fmt.Errorf("校验未通过，有 %d 个问题", len(errors))
		},
	}
}
