package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/user/skillkit/pkg/types"
	"gopkg.in/yaml.v3"
)

const (
	registryDir  = ".skillkit"
	registryFile = "registry.json"
)

// Registry 管理技能注册
type Registry struct {
	basePath string // 项目根目录
	data     *types.RegistryData
}

// New 创建 Registry 实例
func New(basePath string) (*Registry, error) {
	r := &Registry{basePath: basePath}
	if err := r.load(); err != nil {
		// 首次使用，初始化空数据
		r.data = &types.RegistryData{
			Version: "1.0.0",
			Skills:  []types.SkillEntry{},
		}
	}
	return r, nil
}

// Register 注册一个技能
func (r *Registry) Register(skillPath string) (*types.SkillEntry, error) {
	// 1. 读取 manifest.yaml
	manifest, err := r.parseManifest(skillPath)
	if err != nil {
		return nil, fmt.Errorf("解析 manifest 失败: %w", err)
	}

	// 2. 校验
	if err := r.validate(manifest); err != nil {
		return nil, fmt.Errorf("校验失败: %w", err)
	}

	// 3. 检查是否有 workflow.yaml
	workflowPath := filepath.Join(skillPath, "workflow.yaml")
	hasWorkflow := fileExists(workflowPath)
	manifest.HasWorkflow = hasWorkflow

	// 4. 构建 SkillEntry
	absPath, _ := filepath.Abs(skillPath)
	entry := types.SkillEntry{
		ID:           manifest.Name,
		Name:         manifest.Name,
		Version:      manifest.Version,
		Description:  manifest.Description,
		Path:         absPath,
		Tags:         manifest.Tags,
		Triggers:     manifest.Triggers,
		Deps:         manifest.Deps,
		HasWorkflow:  hasWorkflow,
		RegisteredAt: time.Now(),
	}

	// 5. 更新或新增
	found := false
	for i, s := range r.data.Skills {
		if s.ID == entry.ID {
			r.data.Skills[i] = entry
			found = true
			break
		}
	}
	if !found {
		r.data.Skills = append(r.data.Skills, entry)
	}

	// 6. 持久化
	if err := r.save(); err != nil {
		return nil, fmt.Errorf("保存索引失败: %w", err)
	}

	return &entry, nil
}

// Unregister 注销一个技能
func (r *Registry) Unregister(skillID string) error {
	found := false
	newSkills := make([]types.SkillEntry, 0, len(r.data.Skills))
	for _, s := range r.data.Skills {
		if s.ID == skillID {
			found = true
			continue
		}
		newSkills = append(newSkills, s)
	}
	if !found {
		return fmt.Errorf("技能 %q 未找到", skillID)
	}
	r.data.Skills = newSkills
	return r.save()
}

// List 列出所有已注册技能
func (r *Registry) List() []types.SkillEntry {
	return r.data.Skills
}

// Get 获取指定技能
func (r *Registry) Get(skillID string) (*types.SkillEntry, error) {
	for _, s := range r.data.Skills {
		if s.ID == skillID {
			return &s, nil
		}
	}
	return nil, fmt.Errorf("技能 %q 未找到", skillID)
}

// GetAll 获取所有技能（供 Router 使用）
func (r *Registry) GetAll() []types.SkillEntry {
	return r.data.Skills
}

// parseManifest 解析 manifest.yaml
func (r *Registry) parseManifest(skillPath string) (*types.Manifest, error) {
	manifestPath := filepath.Join(skillPath, "manifest.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", manifestPath, err)
	}

	var manifest types.Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}
	return &manifest, nil
}

// validate 校验 manifest 必填字段
func (r *Registry) validate(m *types.Manifest) error {
	if m.Name == "" {
		return fmt.Errorf("缺少必填字段: name")
	}
	if m.Version == "" {
		return fmt.Errorf("缺少必填字段: version")
	}
	if m.Description == "" {
		return fmt.Errorf("缺少必填字段: description")
	}
	if len(m.Triggers) == 0 {
		return fmt.Errorf("缺少必填字段: triggers（至少需要一个触发词）")
	}
	return nil
}

// load 从文件加载注册数据
func (r *Registry) load() error {
	path := filepath.Join(r.basePath, registryDir, registryFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	r.data = &types.RegistryData{}
	return json.Unmarshal(data, r.data)
}

// save 持久化注册数据
func (r *Registry) save() error {
	dir := filepath.Join(r.basePath, registryDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(r.data, "", "  ")
	if err != nil {
		return err
	}

	path := filepath.Join(dir, registryFile)
	return os.WriteFile(path, data, 0644)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
