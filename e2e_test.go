package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestE2ENestedFromRepoRoot(t *testing.T) {
	outBin := buildCascade(t)
	repo := makeRepo(t, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.21\n",
		"a/a.go":        "package a\n",
		"a/b/b.go":      "package b\n\nimport _ \"example.com/m/a\"\n",
		"c/c.go":        "package c\n\nimport _ \"example.com/m/a/b\"\n",
		"d/d.go":        "package d\n",
		"docs/guide.md": "one\n",
	}, map[string]string{
		"a/a.go":        "package a\n\nvar X = 1\n",
		"docs/guide.md": "two\n",
	})

	got, stderr := runCascade(t, outBin, repo, "-base", "HEAD~1", "-packages-dir", ".", "-format", "json")

	want := []string{"a", "a/b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if strings.Contains(stderr, "warning") {
		t.Fatalf("unexpected warning: %s", stderr)
	}
}

func TestE2EDefaultPackagesLayout(t *testing.T) {
	outBin := buildCascade(t)
	repo := makeRepo(t, map[string]string{
		"go.mod":              "module example.com/m\n\ngo 1.21\n",
		"packages/auth/a.go":  "package auth\n",
		"packages/api/a.go":   "package api\n\nimport _ \"example.com/m/packages/auth\"\n",
		"packages/other/o.go": "package other\n",
		"README.md":           "one\n",
	}, map[string]string{
		"packages/auth/a.go": "package auth\n\nvar X = 1\n",
		"README.md":          "two\n",
	})

	got, stderr := runCascade(t, outBin, repo, "-base", "HEAD~1", "-format", "json")

	want := []string{"api", "auth"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if strings.Contains(stderr, "warning") {
		t.Fatalf("unexpected warning: %s", stderr)
	}
}
