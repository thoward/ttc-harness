package hujson

import (
	"encoding/json"
	"testing"
)

func TestStandardize(t *testing.T) {
	in := `{
  // a comment
  "a": [1, 2,], /* block, ] */
  "s": "keeps // and /* and ,] inside strings",
  "e": "escaped \" quote,}",
}`
	out, err := Standardize([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if v["s"] != "keeps // and /* and ,] inside strings" || v["e"] != `escaped " quote,}` {
		t.Fatalf("strings changed: %#v", v)
	}
	if len(v["a"].([]any)) != 2 {
		t.Fatalf("array: %#v", v["a"])
	}
}

func TestUnterminated(t *testing.T) {
	if _, err := Standardize([]byte(`{"a": "x`)); err == nil {
		t.Fatal("want an error for an unterminated string")
	}
}
