package llmagent

import (
	"encoding/json"
	"testing"
)

func TestFormatToolResult(t *testing.T) {
	t.Run("nil returns empty", func(t *testing.T) {
		if got := formatToolResult(nil); got != "" {
			t.Fatalf("got %q, want empty", got)
		}
	})

	t.Run("streaming content string is trimmed", func(t *testing.T) {
		got := formatToolResult(map[string]any{"content": "  hello  "})
		if got != "hello" {
			t.Fatalf("got %q, want %q", got, "hello")
		}
		if got := formatToolResult(map[string]any{"content": "   "}); got != "(no output)" {
			t.Fatalf("got %q, want (no output)", got)
		}
	})

	t.Run("single mcp text result is unwrapped cleanly", func(t *testing.T) {
		raw := `{"searchId":"abc","status":"running","total":42}`
		got := formatToolResult(map[string]any{"result": raw})
		if got != raw {
			t.Fatalf("got %q, want %q", got, raw)
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(got), &parsed); err != nil {
			t.Fatalf("result is not valid JSON: %v", err)
		}
		if parsed["searchId"] != "abc" {
			t.Fatalf("searchId = %v, want abc", parsed["searchId"])
		}
	})

	t.Run("structured map marshals as valid json", func(t *testing.T) {
		got := formatToolResult(map[string]any{
			"date":     "2026-12-12",
			"weekday":  "Saturday",
			"holidays": []string{},
		})
		var parsed map[string]any
		if err := json.Unmarshal([]byte(got), &parsed); err != nil {
			t.Fatalf("expected valid JSON, got %q: %v", got, err)
		}
		if parsed["date"] != "2026-12-12" {
			t.Fatalf("date = %v, want 2026-12-12", parsed["date"])
		}
	})

	t.Run("error map marshals as valid json", func(t *testing.T) {
		got := formatToolResult(map[string]any{"error": "boom"})
		if got != `{"error":"boom"}` {
			t.Fatalf("got %q", got)
		}
	})
}
