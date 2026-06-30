package main

import (
	"encoding/json"
	"fmt"
	"io"
)

func WriteText(w io.Writer, issues []Issue, manifests int) {
	for _, issue := range issues {
		location := issue.File
		if issue.Line > 0 {
			location = fmt.Sprintf("%s:%d", issue.File, issue.Line)
		}
		fmt.Fprintf(w, "%s: %s: %s\n", location, issue.Kind, issue.Message)
	}
	if len(issues) == 0 {
		fmt.Fprintf(w, "ok: %d manifest(s) clean\n", manifests)
		return
	}
	fmt.Fprintf(w, "%d issue(s) across %d manifest(s)\n", len(issues), manifests)
}

func WriteJSON(w io.Writer, issues []Issue) error {
	if issues == nil {
		issues = []Issue{}
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(issues)
}
