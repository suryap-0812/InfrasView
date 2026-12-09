package cloudschema

import "testing"

func TestComputeConfigHashDeterministic(t *testing.T) {
	a1 := map[string]any{"b": 2, "a": "hello"}
	a2 := map[string]any{"a": "hello", "b": 2}
	t1 := map[string]string{"env": "dev", "team": "core"}
	t2 := map[string]string{"team": "core", "env": "dev"}

	h1 := ComputeConfigHash(a1, t1)
	h2 := ComputeConfigHash(a2, t2)

	if h1 == "" || h1 != h2 {
		t.Fatalf("expected identical non-empty hashes, got %q vs %q", h1, h2)
	}

	a3 := map[string]any{"a": "world", "b": 2}
	if ComputeConfigHash(a3, t1) == h1 {
		t.Fatal("expected different hash when attribute changes")
	}
}
