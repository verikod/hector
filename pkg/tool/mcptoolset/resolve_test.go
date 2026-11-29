package mcptoolset

import "testing"

func TestResolveValueFillsMessageMetadata(t *testing.T) {
	got, ok := resolveValue("Bearer {metadata:service_token}", map[string]string{
		"service_token": "abc",
	})
	if !ok || got != "Bearer abc" {
		t.Fatalf("resolved = %q ok=%v", got, ok)
	}
}

func TestResolveValueRejectsAMissingValue(t *testing.T) {
	if _, ok := resolveValue("{metadata:mcp_url}", nil); ok {
		t.Fatal("missing metadata was accepted")
	}
}
