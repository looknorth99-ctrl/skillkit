package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
)

func NewUnregisterCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unregister <skill-id>",
		Short: "注销一个已注册的技能",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillID := args[0]

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			if err := reg.Unregister(skillID); err != nil {
				return err
			}

			fmt.Printf("✅ 已注销技能: %s\n", skillID)
			return nil
		},
	}
}
