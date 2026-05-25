package tokenizer

import (
	"strings"
	"unicode"
)

// Tokenize 对文本进行分词
// 策略：中文按 bigram（双字）+ 单字切分，英文按空格/标点切分
func Tokenize(text string) []string {
	text = strings.ToLower(text)
	var tokens []string

	// 先将中文和英文分离
	var buf strings.Builder
	var prevIsChinese bool

	runes := []rune(text)
	for i, r := range runes {
		isChinese := unicode.Is(unicode.Han, r)
		isAlpha := unicode.IsLetter(r) && !isChinese
		isDigit := unicode.IsDigit(r)

		if isChinese {
			// 如果之前在积累英文，先提交
			if buf.Len() > 0 && !prevIsChinese {
				word := strings.TrimSpace(buf.String())
				if word != "" {
					tokens = append(tokens, word)
				}
				buf.Reset()
			}
			// 单字
			tokens = append(tokens, string(r))
			// bigram
			if i+1 < len(runes) && unicode.Is(unicode.Han, runes[i+1]) {
				tokens = append(tokens, string(runes[i:i+2]))
			}
			prevIsChinese = true
		} else if isAlpha || isDigit {
			buf.WriteRune(r)
			prevIsChinese = false
		} else {
			// 分隔符
			if buf.Len() > 0 {
				word := strings.TrimSpace(buf.String())
				if word != "" {
					tokens = append(tokens, word)
				}
				buf.Reset()
			}
			prevIsChinese = false
		}
	}

	// 提交最后一个缓冲
	if buf.Len() > 0 {
		word := strings.TrimSpace(buf.String())
		if word != "" {
			tokens = append(tokens, word)
		}
	}

	return tokens
}

// TokenizeSimple 简单分词（只按空格和标点分割，保留完整词）
func TokenizeSimple(text string) []string {
	text = strings.ToLower(text)
	var tokens []string
	var buf strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			buf.WriteRune(r)
		} else {
			if buf.Len() > 0 {
				tokens = append(tokens, buf.String())
				buf.Reset()
			}
		}
	}
	if buf.Len() > 0 {
		tokens = append(tokens, buf.String())
	}
	return tokens
}
