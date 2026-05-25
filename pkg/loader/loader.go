package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/user/skillkit/pkg/registry"
	"github.com/user/skillkit/pkg/types"
	"gopkg.in/yaml.v3"
)

// LoadResult 加载结果
type LoadResult struct {
	SkillID     string          `json:"skill_id"`
	SkillName   string          `json:"skill_name"`
	Content     string          `json:"content"`      // SKILL.md 内容
	Workflow    *types.Workflow  `json:"workflow,omitempty"`
	Deps        []LoadResult    `json:"deps,omitempty"` // 已加载的依赖
}

// Loader 按需加载器
type Loader struct {
	registry *registry.Registry
	cache    *lruCache
	mu       sync.RWMutex
}

// New 创建 Loader
func New(reg *registry.Registry, cacheSize int) *Loader {
	if cacheSize <= 0 {
		cacheSize = 16
	}
	return &Loader{
		registry: reg,
		cache:    newLRUCache(cacheSize),
	}
}

// Load 加载指定技能（含依赖）
func (l *Loader) Load(skillID string) (*LoadResult, error) {
	return l.loadWithDepth(skillID, 0, make(map[string]bool))
}

func (l *Loader) loadWithDepth(skillID string, depth int, visited map[string]bool) (*LoadResult, error) {
	if depth > 10 {
		return nil, fmt.Errorf("依赖层级过深(>10)，可能存在循环依赖")
	}
	if visited[skillID] {
		return nil, fmt.Errorf("检测到循环依赖: %s", skillID)
	}
	visited[skillID] = true

	// 检查缓存
	l.mu.RLock()
	if cached, ok := l.cache.Get(skillID); ok {
		l.mu.RUnlock()
		return cached, nil
	}
	l.mu.RUnlock()

	// 从注册中心获取技能信息
	entry, err := l.registry.Get(skillID)
	if err != nil {
		return nil, err
	}

	// 读取 SKILL.md
	content, err := l.readSkillContent(entry.Path)
	if err != nil {
		return nil, fmt.Errorf("读取 SKILL.md 失败: %w", err)
	}

	result := &LoadResult{
		SkillID:   entry.ID,
		SkillName: entry.Name,
		Content:   content,
	}

	// 读取 workflow.yaml（如果有）
	if entry.HasWorkflow {
		workflow, err := l.readWorkflow(entry.Path)
		if err == nil {
			result.Workflow = workflow
		}
	}

	// 加载依赖
	if len(entry.Deps) > 0 {
		for _, depID := range entry.Deps {
			depResult, err := l.loadWithDepth(depID, depth+1, visited)
			if err != nil {
				// 依赖加载失败不阻断主技能，只是警告
				continue
			}
			result.Deps = append(result.Deps, *depResult)
		}
	}

	// 存入缓存
	l.mu.Lock()
	l.cache.Put(skillID, result)
	l.mu.Unlock()

	return result, nil
}

// readSkillContent 读取 SKILL.md 内容
func (l *Loader) readSkillContent(skillPath string) (string, error) {
	mdPath := filepath.Join(skillPath, "SKILL.md")
	data, err := os.ReadFile(mdPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// readWorkflow 读取 workflow.yaml
func (l *Loader) readWorkflow(skillPath string) (*types.Workflow, error) {
	wfPath := filepath.Join(skillPath, "workflow.yaml")
	data, err := os.ReadFile(wfPath)
	if err != nil {
		return nil, err
	}

	var workflow types.Workflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		return nil, err
	}
	return &workflow, nil
}

// CacheStats 返回缓存统计
func (l *Loader) CacheStats() (size, capacity int) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.cache.Len(), l.cache.Cap()
}
