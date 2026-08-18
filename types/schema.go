package types

// Field 是从模式定义解析出的单个字段描述。
type Field struct {
	// Name 是字段名，必须非空且在单条模式内唯一。
	Name string
	// Type 是字段类型，取自受限类型集合。
	Type string
	// Required 为 true 表示该字段必填，false 表示可选。
	Required bool
}

// Schema 是解析后的结构化模式。
type Schema struct {
	// Subject 是该模式所属主题，便于在兼容检查中携带上下文。
	Subject string
	// Fields 是按声明顺序保留的字段列表。
	Fields []Field
	// Body 是模式原文，便于回显与落盘。
	Body string
}

// Lookup 按名称查找字段，找不到返回 nil。
func (s Schema) Lookup(name string) *Field {
	for i := range s.Fields {
		if s.Fields[i].Name == name {
			return &s.Fields[i]
		}
	}
	return nil
}

// Required 返回所有必填字段的名称，按声明顺序。
func (s Schema) Required() []string {
	out := make([]string, 0, len(s.Fields))
	for _, f := range s.Fields {
		if f.Required {
			out = append(out, f.Name)
		}
	}
	return out
}

// IsEmpty 在模式没有任何字段时返回 true。
func (s Schema) IsEmpty() bool {
	return len(s.Fields) == 0
}
