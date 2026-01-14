package logger

import (
	"testing"
)

func Test_SanitizeAuthHeader(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Bearer token",
			input:    "Bearer sk-test-key-12345",
			expected: "Bearer [REDACTED]",
		},
		{
			name:     "空字符串",
			input:    "",
			expected: "",
		},
		{
			name:     "其他格式",
			input:    "Basic username:password",
			expected: "[REDACTED]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeAuthHeader(tt.input)
			if result != tt.expected {
				t.Errorf("期望 %q, 实际 %q", tt.expected, result)
			}
		})
	}
}
