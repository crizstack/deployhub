package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRelease(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	if publish(src, root) == nil || rollback(root) == nil {
		t.Fatal("missing release")
	}
	for _, v := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(src, "index.html"), []byte(v), 0644); err != nil {
			t.Fatal(err)
		}
		if err := publish(src, root); err != nil {
			t.Fatal(err)
		}
	}
	if err := rollback(root); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "current", "index.html"))
	if err != nil || string(b) != "a" {
		t.Fatal(err, string(b))
	}
	if err := publish(src, filepath.Join(src, "nested")); err == nil {
		t.Fatal("recursion")
	}
}
