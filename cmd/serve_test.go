package cmd

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/shivaduke28/arshes-cli/v2/internal/protocol"
)

func TestPrintCompileResult(t *testing.T) {
	const (
		red    = "\033[31m"
		green  = "\033[32m"
		yellow = "\033[33m"
	)
	tests := []struct {
		name   string
		result string // raw result as sent by the app
		want   string
	}{
		{
			"no warnings member (older app)",
			`{"success":true,"durationMs":120}`,
			green + "✓ Compiled successfully (120 ms)\n",
		},
		{
			"one warning, passed through verbatim",
			`{"success":true,"durationMs":120,"warnings":["100% 端末 %s"]}`,
			green + "✓ Compiled successfully (120 ms)\n" + yellow + "WARNING: 100% 端末 %s\n",
		},
		{
			"multiple warnings in order",
			`{"success":true,"durationMs":120,"warnings":["first","second"]}`,
			green + "✓ Compiled successfully (120 ms)\n" + yellow + "WARNING: first\n" + yellow + "WARNING: second\n",
		},
		{
			"failure",
			`{"success":false,"durationMs":85.5,"errorMessage":"line 1: syntax error"}`,
			red + "✗ Compile error (85.5 ms):\nline 1: syntax error\n",
		},
		{
			"failure without a message",
			`{"success":false,"durationMs":85.5}`,
			red + "✗ Compile error (85.5 ms):\nunknown error\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result protocol.CompileShaderResult
			if err := json.Unmarshal([]byte(tt.result), &result); err != nil {
				t.Fatal(err)
			}
			var got string
			printCompileResult(func(format, color string, args ...interface{}) {
				got += color + fmt.Sprintf(format, args...)
			}, result)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
