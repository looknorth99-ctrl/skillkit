package router

import (
	"strings"

	"github.com/user/skillkit/internal/tfidf"
	"github.com/user/skillkit/pkg/types"
)

const (
	L1Threshold = 1.0  // L1 精确匹配置信度
	L2Threshold = 0.25 // L2 TF-IDF 最低阈值
)

// Router 意图路由器
type Router struct {
	// L1: 关键词 → 技能 ID 的倒排索引
	keywordIndex map[string]string

	// L2: TF-IDF 引擎
	tfidfEngine *tfidf.Engine

	// 技能列表引用
	skills []types.SkillEntry
}

// New 创建路由器
func New(skills []types.SkillEntry) *Router {
	r := &Router{
		keywordIndex: make(map[string]string),
		tfidfEngine:  tfidf.New(),
		skills:       skills,
	}
	r.buildIndex()
	return r
}

// buildIndex 构建路由索引
func (r *Router) buildIndex() {
	for _, skill := range r.skills {
		// L1: 构建关键词倒排索引
		for _, trigger := range skill.Triggers {
			key := strings.ToLower(strings.TrimSpace(trigger))
			r.keywordIndex[key] = skill.ID
		}
		// 也把 tags 加入关键词索引
		for _, tag := range skill.Tags {
			key := strings.ToLower(strings.TrimSpace(tag))
			if _, exists := r.keywordIndex[key]; !exists {
				r.keywordIndex[key] = skill.ID
			}
		}

		// L2: 添加到 TF-IDF 引擎
		// 用 描述 + 触发词 + 标签 构建文档
		docText := skill.Description + " " + strings.Join(skill.Triggers, " ") + " " + strings.Join(skill.Tags, " ")
		r.tfidfEngine.AddDocument(skill.ID, docText)
	}

	// 构建 IDF
	r.tfidfEngine.Build()
}

// Route 执行路由匹配
func (r *Router) Route(query string) *types.RouteResult {
	query = strings.TrimSpace(query)
	if query == "" {
		return &types.RouteResult{Matched: false, Reason: "空查询"}
	}

	// === L1: 精确关键词匹配 ===
	if result := r.matchL1(query); result != nil {
		return result
	}

	// === L2: TF-IDF 语义匹配 ===
	if result := r.matchL2(query); result != nil {
		return result
	}

	// === L3: LLM 兜底（预留接口，当前返回未匹配）===
	return &types.RouteResult{
		Matched: false,
		Reason:  "L1/L2 均未命中，无可用 LLM 兜底",
	}
}

// matchL1 精确关键词匹配
func (r *Router) matchL1(query string) *types.RouteResult {
	queryLower := strings.ToLower(query)

	// 完整匹配
	if skillID, ok := r.keywordIndex[queryLower]; ok {
		return &types.RouteResult{
			Matched:    true,
			SkillID:    skillID,
			SkillName:  r.getSkillName(skillID),
			Confidence: L1Threshold,
			Level:      "L1",
			Reason:     "关键词精确命中: " + queryLower,
		}
	}

	// 包含匹配：检查查询中是否包含某个触发词
	for keyword, skillID := range r.keywordIndex {
		if strings.Contains(queryLower, keyword) && len(keyword) >= 2 {
			return &types.RouteResult{
				Matched:    true,
				SkillID:    skillID,
				SkillName:  r.getSkillName(skillID),
				Confidence: 0.9,
				Level:      "L1",
				Reason:     "关键词包含命中: " + keyword,
			}
		}
	}

	return nil
}

// matchL2 TF-IDF 语义匹配
func (r *Router) matchL2(query string) *types.RouteResult {
	matches := r.tfidfEngine.Query(query, 3)
	if len(matches) == 0 {
		return nil
	}

	best := matches[0]
	if best.Score < L2Threshold {
		return nil
	}

	// 构建候选列表
	var candidates []types.Candidate
	for _, m := range matches {
		if m.Score >= L2Threshold {
			candidates = append(candidates, types.Candidate{
				SkillID:   m.ID,
				SkillName: r.getSkillName(m.ID),
				Score:     m.Score,
				Level:     "L2",
			})
		}
	}

	return &types.RouteResult{
		Matched:    true,
		SkillID:    best.ID,
		SkillName:  r.getSkillName(best.ID),
		Confidence: best.Score,
		Level:      "L2",
		Reason:     "TF-IDF 语义匹配",
		Candidates: candidates,
	}
}

// getSkillName 根据 ID 获取名称
func (r *Router) getSkillName(id string) string {
	for _, s := range r.skills {
		if s.ID == id {
			return s.Name
		}
	}
	return id
}
