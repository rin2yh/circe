package sbom

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

type failingWriter struct {
	remaining int
	err       error
}

func (w *failingWriter) Write(data []byte) (int, error) {
	if w.remaining == 0 {
		return 0, w.err
	}
	w.remaining--
	return len(data), nil
}

func TestWriteTextPreservesWriterError(t *testing.T) {
	data, err := os.ReadFile("testdata/production-update/output.json.golden")
	if err != nil {
		t.Fatal(err)
	}
	var result result
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name             string
		successfulWrites int
	}{
		{"failure while writing a change returns the writer error", 0},
		{"failure while writing the separator returns the writer error", 1},
		{"failure while writing the recommendation returns the writer error", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := errors.New("write failed")
			writer := &failingWriter{remaining: tc.successfulWrites, err: want}
			if err := writeText(writer, result); !errors.Is(err, want) {
				t.Fatalf("expected writer error, got %v", err)
			}
		})
	}
}
