package output

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

type envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// PrintJSON writes {"success":true,"data":...} to w.
func PrintJSON(w io.Writer, data any) {
	b, _ := json.Marshal(envelope{Success: true, Data: data})
	fmt.Fprintln(w, string(b))
}

// PrintJSONError writes {"success":false,"error":"..."} to w.
func PrintJSONError(w io.Writer, msg string) {
	b, _ := json.Marshal(envelope{Success: false, Error: msg})
	fmt.Fprintln(w, string(b))
}

// NewTableWriter returns a tabwriter for aligned column output.
// Caller must call Flush() after writing all rows.
func NewTableWriter(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
}
