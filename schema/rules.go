package schema

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/schemavault/types"
)

// FieldDiff 描述两个模式间单字段的差异。
type FieldDiff struct {
	Name string
	Kind DiffKind
	From string
	To   string
}

// DiffKind 枚举字段差异类型。
type DiffKind int

const (
	// DiffAdded 表示字段在候选中新增。
	DiffAdded DiffKind = iota
	// DiffRemoved 表示字段在候选中被删除。
	DiffRemoved
	// DiffType 表示字段类型变化。
	DiffType
	// DiffFlag 表示字段必填性变化。
	DiffFlag
)

// CompareFields 列出候选相对已登记版本的字段差异，便于运维页展示。
func CompareFields(old, cand types.Schema) []FieldDiff {
	var out []FieldDiff
	for _, cf := range cand.Fields {
		of := old.Lookup(cf.Name)
		switch {
		case of == nil:
			out = append(out, FieldDiff{Name: cf.Name, Kind: DiffAdded, To: cf.Type})
		case of.Type != cf.Type:
			out = append(out, FieldDiff{Name: cf.Name, Kind: DiffType, From: of.Type, To: cf.Type})
		case of.Required != cf.Required:
			out = append(out, FieldDiff{Name: cf.Name, Kind: DiffFlag, From: flagName(of.Required), To: flagName(cf.Required)})
		}
	}
	for _, of := range old.Fields {
		if cand.Lookup(of.Name) == nil {
			out = append(out, FieldDiff{Name: of.Name, Kind: DiffRemoved, From: of.Type})
		}
	}
	return out
}

// FormatDiff 把单条差异渲染为可读字符串。
func FormatDiff(d FieldDiff) string {
	switch d.Kind {
	case DiffAdded:
		return fmt.Sprintf("added %s (%s)", d.Name, d.To)
	case DiffRemoved:
		return fmt.Sprintf("removed %s", d.Name)
	case DiffType:
		return fmt.Sprintf("type %s: %s -> %s", d.Name, d.From, d.To)
	case DiffFlag:
		return fmt.Sprintf("flag %s: %s -> %s", d.Name, d.From, d.To)
	}
	return ""
}

func flagName(req bool) string {
	if req {
		return "required"
	}
	return "optional"
}

// Breakdown 返回不兼容原因列表（含多条时全部列出），便于调试与运维展示。
func Breakdown(old, cand types.Schema) []string {
	var reasons []string
	for _, cf := range cand.Fields {
		of := old.Lookup(cf.Name)
		if of == nil && cf.Required {
			reasons = append(reasons, fmt.Sprintf("new required field %q", cf.Name))
		}
		if of != nil && !typeWidens(of.Type, cf.Type) {
			reasons = append(reasons, fmt.Sprintf("type %q: %s -> %s", cf.Name, of.Type, cf.Type))
		}
		if of != nil && !of.Required && cf.Required {
			reasons = append(reasons, fmt.Sprintf("tightened %q", cf.Name))
		}
	}
	return reasons
}

// Join 把多条原因拼成一句话。
func Join(reasons []string) string {
	return strings.Join(reasons, "; ")
}
