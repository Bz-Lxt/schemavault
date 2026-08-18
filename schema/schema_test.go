package schema_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/schemavault/schema"
	"github.com/Bz-Lxt/schemavault/types"
)

func TestParseFieldsAndOrder(t *testing.T) {
	s, err := schema.Parse("s", "field id int required\nfield name string optional")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(s.Fields) != 2 {
		t.Fatalf("fields = %d", len(s.Fields))
	}
	if f := s.Fields[0]; f.Name != "id" || f.Type != "int" || !f.Required {
		t.Fatalf("field0 = %+v", f)
	}
	if f := s.Fields[1]; f.Name != "name" || f.Required {
		t.Fatalf("field1 = %+v", f)
	}
}

func TestParseRejectsBad(t *testing.T) {
	cases := []string{
		"field id notatype required",
		"field 1bad int required",
		"field id int required\nfield id long required",
		"garbage line",
		"field id int maybe",
	}
	for _, c := range cases {
		if _, err := schema.Parse("s", c); err == nil {
			t.Fatalf("expected error for %q", c)
		} else if !strings.Contains(err.Error(), "invalid") {
			t.Fatalf("expected invalid error for %q, got %v", c, err)
		}
	}
}

func TestParseIgnoresCommentsAndBlanks(t *testing.T) {
	body := "# header\n\nfield id int required\n  \n# tail"
	s, err := schema.Parse("s", body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(s.Fields) != 1 {
		t.Fatalf("fields = %d", len(s.Fields))
	}
	if s.Fields[0].Name != "id" {
		t.Fatalf("field = %+v", s.Fields[0])
	}
}

func TestCompatBackward(t *testing.T) {
	old := schema.MustParse("s", "field id int required\nfield name string optional")
	cases := []struct {
		body string
		ok   bool
	}{
		{"field id long required\nfield name string optional\nfield email string optional", true}, // 拓宽 + 新增可选
		{"field id int required\nfield name string optional", true},                               // 仅复制
		{"field id int required\nfield name string required", false},                              // 收紧可选为必填
		{"field id string required", false},                                                       // 类型变更
		{"field id int required\nfield extra int required", false},                                // 新增必填
		{"field name string optional", true},                                                      // 删除必填字段，向后兼容
	}
	for i, c := range cases {
		res, err := schema.Compat(old, c.body, schema.Backward)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if res.OK != c.ok {
			t.Fatalf("case %d body=%q ok=%v want %v reason=%q", i, c.body, res.OK, c.ok, res.Reason)
		}
		if res.OK && res.Reason != "" {
			t.Fatalf("case %d: ok but reason non-empty %q", i, res.Reason)
		}
		if !res.OK && res.Reason == "" {
			t.Fatalf("case %d: not ok but empty reason", i)
		}
	}
}

func TestCompatTransitiveNoDrop(t *testing.T) {
	old := schema.MustParse("s", "field id int required")
	// 传递级别下删除字段视为不兼容。
	res, err := schema.Compat(old, "field other string optional", schema.BackwardTransitive)
	if err != nil {
		t.Fatalf("compat: %v", err)
	}
	if res.OK {
		t.Fatalf("expected incompatible under transitive")
	}
	// 单步级别下删除字段是兼容的。
	res, err = schema.Compat(old, "field other string optional", schema.Backward)
	if err != nil {
		t.Fatalf("compat: %v", err)
	}
	if !res.OK {
		t.Fatalf("expected compatible under backward, got %q", res.Reason)
	}
}

func TestCompatEmptyLatest(t *testing.T) {
	res, err := schema.Compat(types.Schema{}, "field id int required", schema.Backward)
	if err != nil {
		t.Fatalf("compat empty: %v", err)
	}
	if !res.OK {
		t.Fatalf("expected compatible for empty latest")
	}
}

func TestKnownTypesSorted(t *testing.T) {
	got := schema.KnownTypes()
	if len(got) < 5 {
		t.Fatalf("too few types: %v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] > got[i] {
			t.Fatalf("not sorted: %v", got)
		}
	}
	if !schema.IsValidType("int") {
		t.Fatalf("int should be valid")
	}
	if schema.IsValidType("banana") {
		t.Fatalf("banana should be invalid")
	}
}

func TestCompareFields(t *testing.T) {
	old := schema.MustParse("s", "field id int required")
	cand := schema.MustParse("s", "field id long required\nfield name string optional")
	diff := schema.CompareFields(old, cand)
	if len(diff) == 0 {
		t.Fatalf("expected diffs")
	}
	found := false
	for _, d := range diff {
		if d.Kind == schema.DiffAdded && d.Name == "name" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected added name, got %+v", diff)
	}
	for _, d := range diff {
		if schema.FormatDiff(d) == "" {
			t.Fatalf("empty format for %+v", d)
		}
	}
}
