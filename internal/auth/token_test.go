package auth

import "testing"

func TestIssueAndParse(t *testing.T) {
	token, err := Issue("secret", Payload{Typ: KindWeCom, Sub: "zhangsan"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse("secret", token)
	if err != nil {
		t.Fatal(err)
	}
	if got.Typ != KindWeCom || got.Sub != "zhangsan" || got.V != 1 {
		t.Fatalf("%+v", got)
	}
	if _, err := Parse("other", token); err == nil {
		t.Fatal("expected error")
	}
}

func TestIssueRequiresSecret(t *testing.T) {
	if _, err := Issue("", Payload{Typ: KindMini, Sub: "o1"}); err == nil {
		t.Fatal("expected error")
	}
}
