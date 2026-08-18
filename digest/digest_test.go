package digest_test

import (
	"testing"

	"github.com/Bz-Lxt/schemavault/digest"
	"github.com/Bz-Lxt/schemavault/types"
)

func fields(rs ...types.Field) []types.Field { return rs }

func TestSumStable(t *testing.T) {
	a := fields(types.Field{Name: "id", Type: "int", Required: true}, types.Field{Name: "name", Type: "string"})
	b := fields(types.Field{Name: "name", Type: "string"}, types.Field{Name: "id", Type: "int", Required: true})
	sa := digest.Sum(types.Schema{Fields: a})
	sb := digest.Sum(types.Schema{Fields: b})
	if sa != sb {
		t.Fatalf("order should not matter: %q != %q", sa, sb)
	}
	if len(sa) != digest.FingerprintLen {
		t.Fatalf("len = %d", len(sa))
	}
	if sa != digest.Sum(types.Schema{Fields: a}) {
		t.Fatalf("sum not stable")
	}
}

func TestSumDiffersForDifferentContent(t *testing.T) {
	a := fields(types.Field{Name: "id", Type: "int"})
	b := fields(types.Field{Name: "id", Type: "long"})
	if digest.Sum(types.Schema{Fields: a}) == digest.Sum(types.Schema{Fields: b}) {
		t.Fatalf("different types produced same sum")
	}
}

func TestEqualAndVerify(t *testing.T) {
	s := types.Schema{Fields: fields(types.Field{Name: "x", Type: "int"})}
	fp := digest.Sum(s)
	if !digest.Equal(s, s) {
		t.Fatalf("equal should be true")
	}
	if !digest.Verify(s, fp) {
		t.Fatalf("verify failed")
	}
	if digest.Verify(s, fp+"x") {
		t.Fatalf("verify should fail for bad fp")
	}
}

func TestShort(t *testing.T) {
	s := types.Schema{Fields: fields(types.Field{Name: "x", Type: "int"})}
	if len(digest.Short(s)) != 12 {
		t.Fatalf("short len = %d", len(digest.Short(s)))
	}
}

func TestHexHelpers(t *testing.T) {
	enc := digest.HexEncode([]byte{0x12, 0x34})
	if enc != "1234" {
		t.Fatalf("encode = %q", enc)
	}
	b, err := digest.HexDecode("1234")
	if err != nil || len(b) != 2 || b[0] != 0x12 {
		t.Fatalf("decode = %v %v", b, err)
	}
	if digest.IsValidHex("zz") {
		t.Fatalf("zz should be invalid")
	}
	if !digest.IsValidHex("1234") {
		t.Fatalf("1234 should be valid")
	}
	if digest.IsValidHex("123") {
		t.Fatalf("odd length should be invalid")
	}
	if digest.HexShort("abcdef", 3) != "abc" {
		t.Fatalf("hexshort wrong")
	}
}

func TestSortFieldsAndDiff(t *testing.T) {
	in := fields(types.Field{Name: "b"}, types.Field{Name: "a"})
	out := digest.SortFields(in)
	if out[0].Name != "a" || out[1].Name != "b" {
		t.Fatalf("sort wrong: %v", out)
	}
	if in[0].Name != "b" {
		t.Fatalf("original mutated")
	}
	d := digest.Diff(in, fields(types.Field{Name: "a"}))
	if len(d) != 1 || d[0] != "b" {
		t.Fatalf("diff = %v", d)
	}
}
