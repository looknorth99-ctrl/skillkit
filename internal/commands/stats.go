package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
	"github.com/user/skillkit/pkg/types"
)

func NewStatsCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "stats",
		Short: "查看技能使用统计",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			stats := loadStats(cwd)
			skills := reg.List()

			if jsonOutput {
				data, _ := json.MarshalIndent(stats, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			if len(skills) == 0 {
				fmt.Println("暂无已注册技能。")
				return nil
			}

			fmt.Printf("技能使用统计:\n\n")
			fmt.Printf("  %-4s %-20s %-10s %-20s\n", "#", "技能", "调用次数", "上次使用")
			fmt.Printf("  %-4s %-20s %-10s %-20s\n", "---", "----", "--------", "--------")

			for i, skill := range skills {
				count := 0
				lastUsed := "从未使用"
				for _, s := range stats.Stats {
					if s.SkillID == skill.ID {
						count = s.CallCount
						if !s.LastUsedAt.IsZero() {
							lastUsed = s.LastUsedAt.Format("2006-01-02 15:04")
						}
						break
					}
				}
				fmt.Printf("  %-4d %-20s %-10d %-20s\n", i+1, skill.Name, count, lastUsed)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	return cmd
}

func loadStats(basePath string) *types.StatsData {
	path := filepath.Join(basePath, ".skillkit", "stats.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return &types.StatsData{Stats: []types.UsageStats{}}
	}
	var stats types.StatsData
	if err := json.Unmarshal(data, &stats); err != nil {
		return &types.StatsData{Stats: []types.UsageStats{}}
	}
	return &stats
}

// RecordUsage 记录一次使用（供其他命令调用）
func RecordUsage(basePath, skillID, skillName string) {
	stats := loadStats(basePath)

	found := false
	for i, s := range stats.Stats {
		if s.SkillID == skillID {
			stats.Stats[i].CallCount++
			stats.Stats[i].LastUsedAt = time.Now()
			found = true
			break
		}
	}
	if !found {
		stats.Stats = append(stats.Stats, types.UsageStats{
			SkillID:    skillID,
			SkillName:  skillName,
			CallCount:  1,
			LastUsedAt: time.Now(),
		})
	}

	dir := filepath.Join(basePath, ".skillkit")
	os.MkdirAll(dir, 0755)
	data, _ := json.MarshalIndent(stats, "", "  ")
	os.WriteFile(filepath.Join(dir, "stats.json"), data, 0644)
}
