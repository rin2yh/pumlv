//go:build unix

package server

import (
	"os"
	"path/filepath"
	"testing"
)

// A relative input cannot be resolved once the working directory is gone.
func TestNewRegistryFailsWithoutWorkingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := os.Remove(dir); err != nil {
		t.Skip(err)
	}
	if _, err := os.Getwd(); err == nil {
		t.Skip("the working directory is known although it was removed")
	}
	if r, err := NewRegistry([]string{"."}, []string{".puml"}); err == nil {
		t.Errorf("NewRegistry = %v, nil; want an error", r)
	}
}
