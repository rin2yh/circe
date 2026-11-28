package sbom

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadBOMMissingFilePreservesNotExistError(t *testing.T) {
	_, err := readBOM(filepath.Join(t.TempDir(), "missing"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
}
