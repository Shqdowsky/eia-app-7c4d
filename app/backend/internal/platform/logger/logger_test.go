package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	t.Run("production writes JSON", func(t *testing.T) {
		var buf bytes.Buffer
		New(&buf, true).Info("hello", "k", "v")

		var entry map[string]any
		if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
			t.Fatalf("output is not JSON: %v", err)
		}
		if entry["msg"] != "hello" || entry["k"] != "v" {
			t.Errorf("unexpected entry: %v", entry)
		}
	})

	t.Run("development writes text", func(t *testing.T) {
		var buf bytes.Buffer
		New(&buf, false).Info("hello", "k", "v")

		if !strings.Contains(buf.String(), "msg=hello") {
			t.Errorf("unexpected output: %q", buf.String())
		}
	})
}
