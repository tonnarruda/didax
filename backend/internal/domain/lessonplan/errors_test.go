package lessonplan

import (
	"errors"
	"testing"
)

func TestPreserveAIError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		code Code
		nil  bool
	}{
		{name: "nil", err: nil, nil: true},
		{name: "preserves invalid output", err: AIInvalidOutput("json", nil), code: CodeAIInvalidOutput},
		{name: "preserves unavailable", err: AIUnavailable(errors.New("timeout")), code: CodeAIUnavailable},
		{name: "wraps generic", err: errors.New("boom"), code: CodeAIUnavailable},
		{name: "wraps validation", err: Invalid("x"), code: CodeAIUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := PreserveAIError(tt.err)
			if tt.nil {
				if got != nil {
					t.Fatalf("got %v, want nil", got)
				}
				return
			}
			if CodeOf(got) != tt.code {
				t.Fatalf("code = %q, want %q", CodeOf(got), tt.code)
			}
		})
	}
}
