package main

import (
	"strings"
	"testing"
)

const sampleManifest = `module corp.local/sample

go 1.22

require (
	github.com/a/b v1.2.3
	github.com/c/d
)

replace github.com/a/b => ../local/b
`

func TestParse(t *testing.T) {
	file, err := Parse("go.mod", strings.NewReader(sampleManifest))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if file.ModulePath != "corp.local/sample" {
		t.Fatalf("module path = %q", file.ModulePath)
	}
	if len(file.Directives) != 3 {
		t.Fatalf("directives = %d, want 3", len(file.Directives))
	}
	if got := file.Directives[2].Target; got != "../local/b" {
		t.Fatalf("replace target = %q", got)
	}
}

func TestAudit(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		strict bool
		kinds  []string
	}{
		{"clean", "module a\n\nrequire github.com/x/y v1.0.0\n", false, nil},
		{"missing version", "module a\n\nrequire github.com/x/y\n", false, []string{"missing-version"}},
		{"bad version", "module a\n\nrequire github.com/x/y 1.0.0\n", false, []string{"bad-version"}},
		{"replace ignored", "module a\n\nreplace github.com/x/y => github.com/x/z v1.0.0\n", false, nil},
		{"replace strict", "module a\n\nreplace github.com/x/y => github.com/x/z v1.0.0\n", true, []string{"replace-directive"}},
		{"replace local", "module a\n\nreplace github.com/x/y => ../y\n", false, nil},
		{"replace remote no version", "module a\n\nreplace github.com/x/y => github.com/x/z\n", false, []string{"replace-version"}},
		{"no module", "go 1.22\n", false, []string{"missing-module"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file, err := Parse("go.mod", strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			issues := Audit(file, tc.strict)
			if len(issues) != len(tc.kinds) {
				t.Fatalf("issues = %d, want %d: %+v", len(issues), len(tc.kinds), issues)
			}
			for i, kind := range tc.kinds {
				if issues[i].Kind != kind {
					t.Fatalf("issue %d kind = %q, want %q", i, issues[i].Kind, kind)
				}
			}
		})
	}
}

func TestValidVersion(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"v1.2.3", true},
		{"v0.0.0-20240101120000-abcdef123456", true},
		{"1.2.3", false},
		{"v", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := ValidVersion(tc.in); got != tc.want {
			t.Errorf("ValidVersion(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
