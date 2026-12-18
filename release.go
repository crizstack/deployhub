package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func digest(dir string) (string, error) {
	hash := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("arquivo especial: %s", path)
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		fileHash := sha256.New()
		if _, err = io.Copy(fileHash, f); err != nil {
			return err
		}
		fmt.Fprintf(hash, "%q %x\n", filepath.ToSlash(rel), fileHash.Sum(nil))
		return nil
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func locked(root string, action func() error) error {
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	lock := filepath.Join(root, "lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("operação em andamento ou trava residual")
		}
		return err
	}
	defer os.Remove(lock)
	return action()
}

func status(root string) error {
	for _, name := range []string{"current", "previous"} {
		id, err := digest(filepath.Join(root, name))
		if name == "previous" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		fmt.Printf("%s  %s\n", name, id)
	}
	return nil
}
