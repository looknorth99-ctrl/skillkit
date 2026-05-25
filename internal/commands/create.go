package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/skillkit/pkg/registry"
	"gopkg.in/yaml.v3"

	"github.com/user/skillkit/pkg/types"
)

func NewCreateCmd() *cobra.Command {
	var (
		name        string
		description string
		triggers    string
		tags        string
		deps        string
		content     string
		outputDir   string
		autoReg     bool
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "一键创建并注册新技能（AI 友好）",
		Long: `通过参数直接创建技能目录、manifest.yaml 和 SKILL.md，无需手动编写文件。
适合 AI 调用，一条命令搞定创建+注册。

示例：
  skillkit create \
    --name go-review \
    --desc "Go 代码审查，检查命名、错误处理等" \
    --triggers "代码审查,code review,审查代码,review" \
    --tags "Go,审查,代码质量" \
    --content "# Go 代码审查\n\n审查时关注以下方面：\n1. 命名规范\n2. 错误处理\n3. 并发安全"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("必须指定 --name")
			}
			if description == "" {
				return fmt.Errorf("必须指定 --desc")
			}
			if triggers == "" {
				// 默认用 name 作为触发词
				triggers = name
			}

			// 解析列表参数
			triggerList := splitAndTrim(triggers)
			tagList := splitAndTrim(tags)
			depList := splitAndTrim(deps)

			// 确定输出目录
			if outputDir == "" {
				outputDir = "./skills"
			}
			skillDir := filepath.Join(outputDir, name)

			// 创建目录
			if err := os.MkdirAll(skillDir, 0755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}

			// 生成 manifest.yaml
			manifest := types.Manifest{
				Name:        name,
				Version:     "1.0.0",
				Description: description,
				Tags:        tagList,
				Triggers:    triggerList,
				Deps:        depList,
				HasWorkflow: false,
			}

			manifestData, err := yaml.Marshal(manifest)
			if err != nil {
				return fmt.Errorf("序列化 manifest 失败: %w", err)
			}
			if err := os.WriteFile(filepath.Join(skillDir, "manifest.yaml"), manifestData, 0644); err != nil {
				return fmt.Errorf("写入 manifest.yaml 失败: %w", err)
			}

			// 生成 SKILL.md
			skillContent := content
			if skillContent == "" {
				// 自动生成默认模板
				skillContent = generateDefaultSkillMd(name, description, triggerList)
			} else {
				// 处理 \n 转义
				skillContent = strings.ReplaceAll(skillContent, "\\n", "\n")
			}
			if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0644); err != nil {
				return fmt.Errorf("写入 SKILL.md 失败: %w", err)
			}

			fmt.Printf("✅ 技能文件已创建: %s/\n", skillDir)
			fmt.Printf("   ├── manifest.yaml\n")
			fmt.Printf("   └── SKILL.md\n")

			// 自动注册
			if autoReg {
				cwd, _ := os.Getwd()
				reg, err := registry.New(cwd)
				if err != nil {
					return fmt.Errorf("初始化注册中心失败: %w", err)
				}

				entry, err := reg.Register(skillDir)
				if err != nil {
					return fmt.Errorf("注册失败: %w", err)
				}

				fmt.Printf("\n✅ 已自动注册!\n")
				fmt.Printf("   名称: %s\n", entry.Name)
				fmt.Printf("   触发词: %v\n", entry.Triggers)
			} else {
				fmt.Printf("\n💡 使用以下命令注册:\n")
				fmt.Printf("   skillkit register %s\n", skillDir)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "技能名称（必填，用作目录名和 ID）")
	cmd.Flags().StringVar(&description, "desc", "", "技能描述（必填，一句话说明）")
	cmd.Flags().StringVar(&triggers, "triggers", "", "触发词列表，逗号分隔")
	cmd.Flags().StringVar(&tags, "tags", "", "标签列表，逗号分隔")
	cmd.Flags().StringVar(&deps, "deps", "", "依赖技能列表，逗号分隔")
	cmd.Flags().StringVar(&content, "content", "", "SKILL.md 内容（支持 \\n 换行）")
	cmd.Flags().StringVarP(&outputDir, "output", "o", "./skills", "输出目录")
	cmd.Flags().BoolVar(&autoReg, "register", true, "创建后自动注册")

	return cmd
}

// NewRegisterAllCmd 批量注册目录下所有技能
func NewRegisterAllCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "register-all <skills-dir>",
		Short: "批量注册目录下的所有技能",
		Long:  "扫描指定目录，将每个包含 manifest.yaml 的子目录自动注册",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skillsDir := args[0]

			entries, err := os.ReadDir(skillsDir)
			if err != nil {
				return fmt.Errorf("无法读取目录: %w", err)
			}

			cwd, _ := os.Getwd()
			reg, err := registry.New(cwd)
			if err != nil {
				return fmt.Errorf("初始化注册中心失败: %w", err)
			}

			registered := 0
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				skillDir := filepath.Join(skillsDir, entry.Name())
				manifestPath := filepath.Join(skillDir, "manifest.yaml")
				if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
					continue
				}

				result, err := reg.Register(skillDir)
				if err != nil {
					fmt.Printf("  ⚠️  %s: %v\n", entry.Name(), err)
					continue
				}
				fmt.Printf("  ✅ %s (v%s)\n", result.Name, result.Version)
				registered++
			}

			if registered == 0 {
				fmt.Println("未找到可注册的技能。")
			} else {
				fmt.Printf("\n注册完成! 共 %d 个技能。\n", registered)
			}
			return nil
		},
	}
}

func splitAndTrim(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func generateDefaultSkillMd(name, description string, triggers []string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", name))
	sb.WriteString(fmt.Sprintf("## 概述\n\n%s\n\n", description))
	sb.WriteString("## 触发场景\n\n")
	sb.WriteString("当用户说以下内容时触发此技能：\n")
	for _, t := range triggers {
		sb.WriteString(fmt.Sprintf("- %s\n", t))
	}
	sb.WriteString("\n## 执行指令\n\n")
	sb.WriteString("<!-- 在这里填写 AI 应该遵循的具体指令 -->\n\n")
	sb.WriteString("1. 第一步\n")
	sb.WriteString("2. 第二步\n")
	sb.WriteString("3. ...\n")
	return sb.String()
}
