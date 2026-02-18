package output_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/hanm8/agent-gsc/internal/output"
)

func TestPrintJSON_success(t *testing.T) {
	var buf bytes.Buffer
	output.PrintJSON(&buf, map[string]string{"key": "value"})
	var r map[string]any
	if err := json.Unmarshal(buf.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if r["success"] != true {
		t.Errorf("want success=true, got %v", r["success"])
	}
	if r["data"] == nil {
		t.Error("want data field present")
	}
}

func TestPrintJSONError(t *testing.T) {
	var buf bytes.Buffer
	output.PrintJSONError(&buf, "something failed")
	var r map[string]any
	if err := json.Unmarshal(buf.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if r["success"] != false {
		t.Errorf("want success=false, got %v", r["success"])
	}
	if r["error"] != "something failed" {
		t.Errorf("want error='something failed', got %v", r["error"])
	}
}

func TestNewTableWriter(t *testing.T) {
	var buf bytes.Buffer
	w := output.NewTableWriter(&buf)
	fmt.Fprintln(w, "SITE\tPERMISSION")
	fmt.Fprintln(w, "sc-domain:example.com\tsiteOwner")
	w.Flush()
	if !strings.Contains(buf.String(), "sc-domain:example.com") {
		t.Error("expected table output to contain site URL")
	}
}
