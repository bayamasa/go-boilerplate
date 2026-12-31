package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: create <destination> <module>")
	}
	if err := create(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func create(dest, module string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != ".git" {
			return fmt.Errorf("destination must be empty except for .git")
		}
	}

	cmd := exec.Command("git", "archive", "--format=zip", "HEAD", "--", ".",
		":(exclude).agents/skills/go-new-project", ":(exclude).github/workflows/release.yml")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	mod, err := fs.ReadFile(archive, "go.mod")
	if err != nil || !bytes.HasPrefix(mod, []byte("module github.com/bayamasa/go-boilerplate\n")) {
		return fmt.Errorf("run from the go-boilerplate repository root")
	}
	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}
		content, err := fs.ReadFile(archive, file.Name)
		if err != nil {
			return err
		}
		name := file.Name
		if strings.HasSuffix(name, ".go") {
			content = bytes.ReplaceAll(content, []byte(`"github.com/bayamasa/go-boilerplate/`), []byte(`"`+module+"/"))
		}
		switch name {
		case "cmd/go_boilerplate.go":
			name = "cmd/main.go"
		case "README.md":
			content = fmt.Appendf(nil, "# %s\n\nRun checks with `make check`.\n", path.Base(module))
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, file.Mode().Perm()); err != nil {
			return err
		}
	}
	for _, args := range [][]string{{"mod", "edit", "-module=" + module}, {"fmt", "./..."}} {
		goCmd := exec.Command("go", args...)
		goCmd.Dir = dest
		goCmd.Stdout, goCmd.Stderr = os.Stdout, os.Stderr
		if err := goCmd.Run(); err != nil {
			return err
		}
	}
	return nil
}
