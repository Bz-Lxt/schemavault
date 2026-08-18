package wal

import "encoding/json"

// DumpJSON 把记录切片序列化为 JSON，便于导出与调试。
func DumpJSON(recs []Record) ([]byte, error) {
	return json.MarshalIndent(recs, "", "  ")
}

// CountByOp 按操作类型统计记录数。
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// CountBySubject 按主题统计记录数。
func CountBySubject(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		if rec.Subject != "" {
			out[rec.Subject]++
		}
	}
	return out
}

// Subjects 返回记录中出现过的主题去重列表，保持首次出现顺序。
func Subjects(recs []Record) []string {
	seen := make(map[string]struct{}, len(recs))
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		if rec.Subject == "" {
			continue
		}
		if _, ok := seen[rec.Subject]; ok {
			continue
		}
		seen[rec.Subject] = struct{}{}
		out = append(out, rec.Subject)
	}
	return out
}
