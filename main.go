package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("modaudit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	strict := flags.Bool("strict", false, "report every replace directive")
	asJSON := flags.Bool("json", false, "emit a JSON report")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	paths := flags.Args()
	if len(paths) == 0 {
		paths = []string{"."}
	}
	files, err := collect(paths)
	if err != nil {
		fmt.Fprintf(stderr, "modaudit: %v\n", err)
		return 2
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "modaudit: no go.mod files found")
		return 2
	}
	var issues []Issue
	for _, file := range files {
		issues = append(issues, Audit(file, *strict)...)
	}
	if *asJSON {
		err = WriteJSON(stdout, issues)
	} else {
		WriteText(stdout, issues, len(files))
	}
	if err != nil {
		fmt.Fprintf(stderr, "modaudit: %v\n", err)
		return 2
	}
	if len(issues) > 0 {
		return 1
	}
	return 0
}

func collect(paths []string) ([]*File, error) {
	seen := make(map[string]bool)
	var files []*File
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			file, err := OpenFile(root)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
			continue
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				switch entry.Name() {
				case ".git", "vendor", "node_modules":
					if path != root {
						return filepath.SkipDir
					}
				}
				return nil
			}
			if entry.Name() != "go.mod" || seen[path] {
				return nil
			}
			seen[path] = true
			file, openErr := OpenFile(path)
			if openErr != nil {
				return openErr
			}
			files = append(files, file)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}
