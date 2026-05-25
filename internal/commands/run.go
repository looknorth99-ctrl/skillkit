package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/engine"
	"github.com/user/skillkit/pkg/loader"
	"github.com/user/skillkit/pkg/registry"
)

func NewRunCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "run <skill-id>",
		Short: "执行技能的工作流",
		Long:  "加载技能的 workflow.yaml 并生成可执行计划",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillID := args[0]

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			ld := loader.New(reg, 16)
			loadResult, err := ld.Load(skillID)
			if err != nil {
				return fmt.Errorf("加载失败: %w", err)
			}

			if loadResult.Workflow == nil {
				return fmt.Errorf("技能 %q 没有定义工作流(workflow.yaml)", skillID)
			}

			eng := engine.New()
			plan, err := eng.GeneratePlan(loadResult.Workflow)
			if err != nil {
				return fmt.Errorf("生成执行计划失败: %w", err)
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(plan, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			// 人类友好格式输出
			formatted := eng.FormatPlanForAI(plan)
			fmt.Println(formatted)
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	return cmd
}
