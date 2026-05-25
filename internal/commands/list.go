package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
)

func NewListCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "列出所有已注册的技能",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			skills := reg.List()
			if len(skills) == 0 {
				fmt.Println("暂无已注册技能。使用 `skillkit register <path>` 注册第一个。")
				return nil
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(skills, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("已注册技能 (%d 个):\n\n", len(skills))
			fmt.Printf("  %-4s %-20s %-10s %-30s %s\n", "#", "名称", "版本", "标签", "工作流")
			fmt.Printf("  %-4s %-20s %-10s %-30s %s\n", "---", "----", "----", "----", "------")
			for i, s := range skills {
				wf := ""
				if s.HasWorkflow {
					wf = "✓"
				}
				tags := ""
				if len(s.Tags) > 0 {
					for j, t := range s.Tags {
						if j > 0 {
							tags += ", "
						}
						tags += t
						if len(tags) > 28 {
							tags += "..."
							break
						}
					}
				}
				fmt.Printf("  %-4d %-20s %-10s %-30s %s\n", i+1, s.Name, s.Version, tags, wf)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	return cmd
}
