package amap

import (
	"encoding/json"
	"testing"
)

func TestCascadeShape(t *testing.T) {
	raw, err := json.Marshal(Cascade([]Row{
		{Name: "上海", AdCode: "310000", Deep: 1},
		{Name: "上海市", AdCode: "310100", ParentCode: "310000", Deep: 2},
		{Name: "浦东新区", AdCode: "310115", ParentCode: "310100", Deep: 3},
		{Name: "街道", AdCode: "x", ParentCode: "310115", Deep: 4},
		{Name: "江苏", AdCode: "320000", Deep: 1},
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"text":"上海","children":[{"text":"上海市","children":[{"text":"浦东新区"}]}]},{"text":"江苏","children":[]}]`
	if string(raw) != want {
		t.Fatalf("got %s", raw)
	}
}

func TestCascadeEmpty(t *testing.T) {
	raw, err := json.Marshal(Cascade(nil))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "[]" {
		t.Fatalf("got %s", raw)
	}
}
