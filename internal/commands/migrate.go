package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/user/skillkit/pkg/types"
)

func NewMigrateCmd() *cobra.Command {
	var outputDir string

	cmd := &cobra.Command{
		Use:   "migrate <source-dir>",
		Short: "从旧格式 Skill 目录迁移到 SkillKit 格式",
		Long: `扫描源目录中的 SKILL.md 文件，自动生成 manifest.yaml。
支持 .codebuddy/skills/ 格式的旧技能。`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sourceDir := args[0]
			if outputDir == "" {
				outputDir = "./skills"
			}

			entries, err := os.ReadDir(sourceDir)
			if err != nil {
				return fmt.Errorf("无法读取源目录: %w", err)
			}

			migrated := 0
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}

				skillDir := filepath.Join(sourceDir, entry.Name())
				skillMd := filepath.Join(skillDir, "SKILL.md")

				// 检查是否有 SKILL.md
				data, err := os.ReadFile(skillMd)
				if err != nil {
					continue
				}

				// 解析旧格式的 frontmatter
				name, description := parseOldFormat(entry.Name(), string(data))

				// 生成 manifest
				manifest := types.Manifest{
					Name:        name,
					Version:     "1.0.0",
					Description: description,
					Tags:        inferTags(name, description),
					Triggers:    inferTriggers(name, description),
				}

				// 创建输出目录
				outDir := filepath.Join(outputDir, name)
				if err := os.MkdirAll(outDir, 0755); err != nil {
					fmt.Printf("  ⚠️  创建目录失败 %s: %v\n", outDir, err)
					continue
				}

				// 写入 manifest.yaml
				manifestData, _ := yaml.Marshal(manifest)
				if err := os.WriteFile(filepath.Join(outDir, "manifest.yaml"), manifestData, 0644); err != nil {
					fmt.Printf("  ⚠️  写入 manifest 失败: %v\n", err)
					continue
				}

				// 复制 SKILL.md（去掉 frontmatter）
				content := stripFrontmatter(string(data))
				if err := os.WriteFile(filepath.Join(outDir, "SKILL.md"), []byte(content), 0644); err != nil {
					fmt.Printf("  ⚠️  写入 SKILL.md 失败: %v\n", err)
					continue
				}

				fmt.Printf("  ✅ %s → %s\n", entry.Name(), outDir)
				migrated++
			}

			if migrated == 0 {
				fmt.Println("未找到可迁移的技能。")
			} else {
				fmt.Printf("\n迁移完成! 共 %d 个技能。\n", migrated)
				fmt.Printf("使用 `skillkit register %s/<name>` 逐个注册。\n", outputDir)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", "./skills", "输出目录")
	return cmd
}

// parseOldFormat 解析旧格式（带 frontmatter 的 SKILL.md）
func parseOldFormat(dirName, content string) (name, description string) {
	name = dirName
	description = ""

	lines := strings.Split(content, "\n")
	inFrontmatter := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "---" {
			if !inFrontmatter {
				inFrontmatter = true
				continue
			} else {
				break
			}
		}
		if inFrontmatter {
			if strings.HasPrefix(line, "name:") {
				name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
				name = strings.Trim(name, "\"'")
			}
			if strings.HasPrefix(line, "description:") {
				description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
				description = strings.Trim(description, "\"'")
			}
		}
	}

	if description == "" {
		description = "从 " + dirName + " 迁移的技能"
	}

	return name, description
}

// stripFrontmatter 去掉 frontmatter
func stripFrontmatter(content string) string {
	lines := strings.Split(content, "\n")
	inFM := false
	fmEnd := 0
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			if !inFM {
				inFM = true
			} else {
				fmEnd = i + 1
				break
			}
		}
	}
	if fmEnd > 0 {
		return strings.Join(lines[fmEnd:], "\n")
	}
	return content
}

// inferTriggers 从名称和描述中推断触发词
func inferTriggers(name, description string) []string {
	triggers := []string{name}

	// 用 - 拆分名称
	parts := strings.Split(name, "-")
	if len(parts) > 1 {
		triggers = append(triggers, strings.Join(parts, " "))
	}

	return triggers
}

// inferTags 从名称和描述中推断标签
func inferTags(name, description string) []string {
	var tags []string
	parts := strings.Split(name, "-")
	for _, p := range parts {
		if len(p) > 1 {
			tags = append(tags, p)
		}
	}
	return tags
}
