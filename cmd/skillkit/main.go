package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/internal/commands"
)

var version = "0.1.0"

func main() {
	rootCmd := &cobra.Command{
		Use:   "skillkit",
		Short: "SkillKit — AI Agent Skill 管理与编排框架",
		Long: `SkillKit 是一个给 AI 助手装的「技能管理大脑」。
提供 Skill 注册、意图路由、按需加载和工作流编排能力。`,
		Version: version,
	}

	// 注册子命令
	rootCmd.AddCommand(commands.NewCreateCmd())
	rootCmd.AddCommand(commands.NewRegisterCmd())
	rootCmd.AddCommand(commands.NewRegisterAllCmd())
	rootCmd.AddCommand(commands.NewListCmd())
	rootCmd.AddCommand(commands.NewRouteCmd())
	rootCmd.AddCommand(commands.NewLoadCmd())
	rootCmd.AddCommand(commands.NewRunCmd())
	rootCmd.AddCommand(commands.NewStatsCmd())
	rootCmd.AddCommand(commands.NewValidateCmd())
	rootCmd.AddCommand(commands.NewMigrateCmd())
	rootCmd.AddCommand(commands.NewUnregisterCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
