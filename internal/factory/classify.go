package factory

import "strings"

var accuracyKeywords = []string{
	"精度", "对齐", "误差", "loss", "nan", "inf", "overflow", "溢出",
	"fp64", "fp16", "bf16", "allclose", "相似度", "异常值", "漂移", "基线",
}

// LooksLikeAccuracyQuery performs a lightweight symptom classification.
func LooksLikeAccuracyQuery(query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return false
	}
	for _, kw := range accuracyKeywords {
		if strings.Contains(query, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}
