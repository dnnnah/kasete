package doctor

import "testing"

func TestCheckRuntimeReturnsExpectedTools(t *testing.T) {
	tools := CheckRuntime()
	if len(tools) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(tools))
	}

	for _, tool := range tools {
		if tool.Name == "" || tool.Hint == "" {
			t.Fatalf("expected non-empty name and hint: %+v", tool)
		}
	}
}
