package tfidf

import (
	"math"
	"sort"

	"github.com/user/skillkit/internal/tokenizer"
)

// Document 代表一个文档（技能描述）
type Document struct {
	ID     string
	Text   string
	Tokens []string
	TF     map[string]float64
}

// Engine TF-IDF 引擎
type Engine struct {
	documents []Document
	idf       map[string]float64
	vocab     map[string]int // 词 -> 词表索引
}

// New 创建 TF-IDF 引擎
func New() *Engine {
	return &Engine{
		idf:   make(map[string]float64),
		vocab: make(map[string]int),
	}
}

// AddDocument 添加文档
func (e *Engine) AddDocument(id, text string) {
	tokens := tokenizer.Tokenize(text)
	tf := computeTF(tokens)

	doc := Document{
		ID:     id,
		Text:   text,
		Tokens: tokens,
		TF:     tf,
	}
	e.documents = append(e.documents, doc)
}

// Build 构建 IDF 索引
func (e *Engine) Build() {
	n := float64(len(e.documents))
	df := make(map[string]int)

	// 计算文档频率
	for _, doc := range e.documents {
		seen := make(map[string]bool)
		for _, token := range doc.Tokens {
			if !seen[token] {
				df[token]++
				seen[token] = true
			}
		}
	}

	// 计算 IDF
	idx := 0
	for term, count := range df {
		e.idf[term] = math.Log(n/float64(count)) + 1
		if _, ok := e.vocab[term]; !ok {
			e.vocab[term] = idx
			idx++
		}
	}
}

// Query 查询最相似的文档
func (e *Engine) Query(query string, topK int) []Match {
	queryTokens := tokenizer.Tokenize(query)
	queryTF := computeTF(queryTokens)
	queryVec := e.toVector(queryTF)

	var matches []Match
	for _, doc := range e.documents {
		docVec := e.toVector(doc.TF)
		score := cosineSimilarity(queryVec, docVec)
		if score > 0 {
			matches = append(matches, Match{
				ID:    doc.ID,
				Score: score,
			})
		}
	}

	// 按分数排序
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	if topK > 0 && len(matches) > topK {
		matches = matches[:topK]
	}

	return matches
}

// Match 匹配结果
type Match struct {
	ID    string
	Score float64
}

// toVector 将 TF 转换为 TF-IDF 向量
func (e *Engine) toVector(tf map[string]float64) map[string]float64 {
	vec := make(map[string]float64)
	for term, freq := range tf {
		if idf, ok := e.idf[term]; ok {
			vec[term] = freq * idf
		}
	}
	return vec
}

// computeTF 计算词频
func computeTF(tokens []string) map[string]float64 {
	tf := make(map[string]float64)
	if len(tokens) == 0 {
		return tf
	}
	count := make(map[string]int)
	for _, t := range tokens {
		count[t]++
	}
	total := float64(len(tokens))
	for t, c := range count {
		tf[t] = float64(c) / total
	}
	return tf
}

// cosineSimilarity 计算两个稀疏向量的余弦相似度
func cosineSimilarity(a, b map[string]float64) float64 {
	var dot, normA, normB float64

	for k, v := range a {
		normA += v * v
		if bv, ok := b[k]; ok {
			dot += v * bv
		}
	}
	for _, v := range b {
		normB += v * v
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
