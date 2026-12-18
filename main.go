package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func publish(src, root string) error {
	source, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	destination, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if source == destination || strings.HasPrefix(destination, source+string(os.PathSeparator)) {
		return errors.New("separe origem e destino")
	}
	info, err := os.Lstat(filepath.Join(src, "index.html"))
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("index.html ausente")
	}
	if err = os.MkdirAll(root, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(root, "build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, path)
		if e != nil {
			return e
		}
		dest := filepath.Join(stage, rel)
		if d.IsDir() {
			return os.MkdirAll(dest, 0755)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("arquivo especial: %s", rel)
		}
		in, e := os.Open(path)
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := os.Create(dest)
		if e != nil {
			return e
		}
		_, e = io.Copy(out, in)
		return errors.Join(e, out.Close())
	})
	if err != nil {
		return err
	}
	live, prev := filepath.Join(root, "current"), filepath.Join(root, "previous")
	if _, err = os.Stat(live); err == nil {
		next, hashErr := digest(stage)
		if hashErr != nil {
			return hashErr
		}
		current, hashErr := digest(live)
		if hashErr != nil {
			return hashErr
		}
		if current == next {
			return nil
		}
		if err = os.RemoveAll(prev); err != nil {
			return err
		}
		if err = os.Rename(live, prev); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(stage, live); err != nil {
		_ = os.Rename(prev, live)
	}
	return err
}
func rollback(root string) error {
	live, prev, tmp := filepath.Join(root, "current"), filepath.Join(root, "previous"), filepath.Join(root, "swap")
	if _, err := os.Stat(prev); err != nil {
		return err
	}
	if err := os.Rename(live, tmp); err != nil {
		return err
	}
	if err := os.Rename(prev, live); err != nil {
		_ = os.Rename(tmp, live)
		return err
	}
	return os.Rename(tmp, prev)
}
func main() {
	const root = ".deployhub"
	err := locked(root, func() error {
		switch {
		case len(os.Args) == 3 && os.Args[1] == "publish":
			if err := publish(os.Args[2], root); err != nil {
				return err
			}
		case len(os.Args) == 2 && os.Args[1] == "rollback":
			if err := rollback(root); err != nil {
				return err
			}
		case len(os.Args) == 2 && os.Args[1] == "status":
		default:
			return errors.New("publish <dist> | rollback | status")
		}
		return status(root)
	})
	if err != nil {
		log.Fatal(err)
	}
}
