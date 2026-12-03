package renamer

import (
	"strconv"
	"strings"

	"github.com/shiyou0130011/sda1111-image-renamer/internal/setting"
)

// BuildFileName returns the renamed file name based on the setting format and
// image metadata. Placeholders in format:
//   - { MODEL }  : model name
//   - { SEED }   : seed
//   - { PROMPT } : prompt mapped through setting.Prompt, joined by "_"
//   - { EXT }    : file extension without leading dot
func BuildFileName(s setting.Setting, model string, seed int64, prompt string, ext string) string {
	promptPart := BuildPrompt(s.Prompt, prompt)
	if s.PromptLength >= 0 {
		runes := []rune(promptPart)
		if len(runes) > s.PromptLength {
			promptPart = string(runes[:s.PromptLength])
		}
	}

	ext = strings.TrimPrefix(ext, ".")
	replacer := strings.NewReplacer(
		"{ MODEL }", model,
		"{ SEED }", strconv.FormatInt(seed, 10),
		"{ PROMPT }", promptPart,
		"{ EXT }", ext,
		"{MODEL}", model,
		"{SEED}", strconv.FormatInt(seed, 10),
		"{PROMPT}", promptPart,
		"{EXT}", ext,
	)
	return replacer.Replace(s.FileFormat)
}

// BuildPrompt converts a raw prompt into the configured prompt block.
// It scans prompt mapping entries in order; when an entry key matches a prompt
// token, its value is appended if that value has not already been emitted.
// Matched values are joined by "_".
func BuildPrompt(table setting.PromptTable, prompt string) string {
	tokens := splitPromptTokens(prompt)
	if len(tokens) == 0 || len(table) == 0 {
		return ""
	}

	seen := make(map[string]struct{}, len(table))
	var parts []string
	for _, entry := range table {
		if !containsToken(tokens, entry.Key) {
			continue
		}
		for _, value := range splitPromptTokens(entry.Value) {
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, "_")
}

func splitPromptTokens(prompt string) []string {
	raw := strings.Split(prompt, ",")
	tokens := make([]string, 0, len(raw))
	for _, t := range raw {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		tokens = append(tokens, t)
	}
	return tokens
}

func containsToken(tokens []string, key string) bool {
	key = strings.TrimSpace(key)
	if key == "" {
		return false
	}
	for _, t := range tokens {
		if strings.EqualFold(t, key) {
			return true
		}
		if containsKeyword(t, key) {
			return true
		}
	}
	return false
}

func containsKeyword(token, key string) bool {
	tokenLower := strings.ToLower(token)
	keyLower := strings.ToLower(key)
	if len(keyLower) > len(tokenLower) {
		return false
	}
	for i := 0; i <= len(tokenLower)-len(keyLower); i++ {
		if tokenLower[i:i+len(keyLower)] != keyLower {
			continue
		}
		beforeOK := i == 0 || !isWordByte(tokenLower[i-1])
		afterIdx := i + len(keyLower)
		afterOK := afterIdx == len(tokenLower) || !isWordByte(tokenLower[afterIdx])
		if beforeOK && afterOK {
			return true
		}
	}
	return false
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}
