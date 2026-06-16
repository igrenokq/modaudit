package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type Directive struct {
	Verb    string `json:"verb"`
	Module  string `json:"module,omitempty"`
	Target  string `json:"target,omitempty"`
	Version string `json:"version,omitempty"`
	Line    int    `json:"line"`
}

type Issue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type File struct {
	Path       string      `json:"path"`
	ModulePath string      `json:"module_path"`
	Directives []Directive `json:"directives"`
}

func OpenFile(path string) (*File, error) {
	handle, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	return Parse(path, handle)
}

func Parse(path string, r io.Reader) (*File, error) {
	file := &File{Path: path}
	scanner := bufio.NewScanner(r)
	line := 0
	block := ""
	for scanner.Scan() {
		line++
		text := stripComment(scanner.Text())
		if text == "" {
			continue
		}
		if block != "" {
			if text == ")" {
				block = ""
				continue
			}
			file.Directives = append(file.Directives, buildDirective(block, text, line))
			continue
		}
		fields := strings.Fields(text)
		switch fields[0] {
		case "module":
			if len(fields) > 1 {
				file.ModulePath = fields[1]
			}
		case "require", "replace", "exclude":
			if len(fields) == 2 && fields[1] == "(" {
				block = fields[0]
				continue
			}
			file.Directives = append(file.Directives, buildDirective(fields[0], text, line))
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return file, nil
}

func stripComment(raw string) string {
	if index := strings.Index(raw, "//"); index >= 0 {
		raw = raw[:index]
	}
	return strings.TrimSpace(raw)
}

func buildDirective(verb, text string, line int) Directive {
	directive := Directive{Verb: verb, Line: line}
	tokens := strings.Fields(strings.TrimSpace(strings.TrimPrefix(text, verb)))
	if len(tokens) == 0 {
		return directive
	}
	directive.Module = tokens[0]
	if verb == "replace" {
		for index, token := range tokens {
			if token != "=>" {
				continue
			}
			if index+1 < len(tokens) {
				directive.Target = tokens[index+1]
			}
			if index+2 < len(tokens) {
				directive.Version = tokens[index+2]
			}
			break
		}
		return directive
	}
	if len(tokens) > 1 {
		directive.Version = tokens[1]
	}
	return directive
}

func Audit(file *File, strict bool) []Issue {
	var issues []Issue
	if file.ModulePath == "" {
		issues = append(issues, Issue{File: file.Path, Kind: "missing-module", Message: "no module directive"})
	}
	for _, directive := range file.Directives {
		switch directive.Verb {
		case "require":
			if directive.Version == "" {
				issues = append(issues, Issue{File: file.Path, Line: directive.Line, Kind: "missing-version", Message: fmt.Sprintf("require %s has no version", directive.Module)})
			} else if !ValidVersion(directive.Version) {
				issues = append(issues, Issue{File: file.Path, Line: directive.Line, Kind: "bad-version", Message: fmt.Sprintf("require %s has malformed version %s", directive.Module, directive.Version)})
			}
		case "replace":
			if strict {
				issues = append(issues, Issue{File: file.Path, Line: directive.Line, Kind: "replace-directive", Message: fmt.Sprintf("replace %s => %s", directive.Module, directive.Target)})
			}
			if directive.Version == "" && !isLocalPath(directive.Target) {
				issues = append(issues, Issue{File: file.Path, Line: directive.Line, Kind: "replace-version", Message: fmt.Sprintf("replace %s => %s has no version", directive.Module, directive.Target)})
			}
		}
	}
	return issues
}

func isLocalPath(target string) bool {
	return target == "" || strings.HasPrefix(target, "./") || strings.HasPrefix(target, "../")
}

func ValidVersion(version string) bool {
	if len(version) < 2 || version[0] != 'v' {
		return false
	}
	return version[1] >= '0' && version[1] <= '9'
}
