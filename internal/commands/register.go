package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
)

func NewRegisterCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "register <skill-path>",
		Short: "注册一个技能到 SkillKit",
		Long:  "读取指定目录的 manifest.yaml，校验格式，生成索引，注册到目录中",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillPath := args[0]

			// 检查路径是否存在
			if _, err := os.Stat(skillPath); os.IsNotExist(err) {
				return fmt.Errorf("路径不存在: %s", skillPath)
			}

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			entry, err := reg.Register(skillPath)
			if err != nil {
				return err
			}

			fmt.Printf("✅ 注册成功!\n")
			fmt.Printf("   名称: %s\n", entry.Name)
			fmt.Printf("   版本: %s\n", entry.Version)
			fmt.Printf("   路径: %s\n", entry.Path)
			fmt.Printf("   触发词: %v\n", entry.Triggers)
			if entry.HasWorkflow {
				fmt.Printf("   工作流: ✓\n")
			}
			return nil
		},
	}
}
