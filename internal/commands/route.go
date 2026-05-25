package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
	"github.com/user/skillkit/pkg/router"
)

func NewRouteCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "route <query>",
		Short: "根据用户请求匹配最佳技能",
		Long:  "使用三层递进路由（L1 关键词 → L2 TF-IDF → L3 LLM）匹配最相关的技能",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			skills := reg.GetAll()
			if len(skills) == 0 {
				fmt.Println("暂无已注册技能，无法路由。")
				return nil
			}

			r := router.New(skills)
			result := r.Route(query)

			if jsonOutput {
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			if !result.Matched {
				fmt.Printf("❌ 未匹配到技能\n")
				fmt.Printf("   原因: %s\n", result.Reason)
				return nil
			}

			fmt.Printf("✅ 匹配成功!\n")
			fmt.Printf("   技能: %s\n", result.SkillName)
			fmt.Printf("   置信度: %.2f\n", result.Confidence)
			fmt.Printf("   匹配层级: %s\n", result.Level)
			fmt.Printf("   原因: %s\n", result.Reason)

			if len(result.Candidates) > 1 {
				fmt.Printf("\n   其他候选:\n")
				for i, c := range result.Candidates[1:] {
					fmt.Printf("     %d. %s (score: %.2f)\n", i+2, c.SkillName, c.Score)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	return cmd
}
