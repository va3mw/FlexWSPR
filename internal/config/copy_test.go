package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyIfMissing(t *testing.T) {
	dir := t.TempDir()
	src, def := filepath.Join(dir, "a.yaml"), filepath.Join(dir, "data", "a.yaml")
	if err := copyIfMissing(src, def); err != nil {
		t.Fatalf("nothing saved yet: %v", err)
	}
	for _, body := range []string{"mine", "another"} { // the second must not replace the first
		os.WriteFile(src, []byte(body), 0o600)
		if err := copyIfMissing(src, def); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(def); string(b) != "mine" {
			t.Fatalf("settings are %q", b)
		}
	}
}
