package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/loader"
	"github.com/user/skillkit/pkg/registry"
)

func NewLoadCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "load <skill-id>",
		Short: "加载指定技能的完整内容",
		Long:  "按需加载技能的 SKILL.md 内容和工作流定义，自动解析依赖",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillID := args[0]

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			ld := loader.New(reg, 16)
			result, err := ld.Load(skillID)
			if err != nil {
				return fmt.Errorf("加载失败: %w", err)
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("📦 技能: %s\n", result.SkillName)
			fmt.Printf("────────────────────────────────\n")
			fmt.Println(result.Content)

			if result.Workflow != nil {
				fmt.Printf("\n────────────────────────────────\n")
				fmt.Printf("⚙️  工作流: %s\n", result.Workflow.Name)
				fmt.Printf("   步骤数: %d\n", len(result.Workflow.Steps))
			}

			if len(result.Deps) > 0 {
				fmt.Printf("\n📎 已加载依赖:\n")
				for _, dep := range result.Deps {
					fmt.Printf("   - %s\n", dep.SkillName)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	return cmd
}
