package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadGraphFindsNestedPackages(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"markup/markup.go":           "package markup\n\nimport \"example.com/m/markup/goldmark\"\n",
		"markup/goldmark/convert.go": "package goldmark\n",
		"tpl/tpl.go":                 "package tpl\n",
	})

	got, err := loadGraph(dir, "example.com/m/")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string][]string{
		"markup":          {"markup/goldmark"},
		"markup/goldmark": {},
		"tpl":             {},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLoadGraphSkipsHiddenAndVendorDirs(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"root.go":             "package main\n",
		".git/hooks/x.go":     "package x\n",
		"vendor/v/v.go":       "package v\n",
		"testdata/t.go":       "package t\n",
		"_scratch/s.go":       "package s\n",
		"node_modules/n/n.go": "package n\n",
		"a/a.go":              "package a\n",
	})

	got, err := loadGraph(dir, "example.com/m/")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string][]string{
		"a": {},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFindPackage(t *testing.T) {
	graph := map[string][]string{
		"markup":          {},
		"markup/goldmark": {},
		"tpl":             {},
		"auth":            {},
		"a/b":             {},
	}

	cases := []struct {
		name    string
		file    string
		pkgsDir string
		want    string
		ok      bool
	}{
		{"nested wins", "markup/goldmark/convert.go", ".", "markup/goldmark", true},
		{"parent package", "markup/markup.go", ".", "markup", true},
		{"non package subdir", "tpl/testdata/x.txt", ".", "tpl", true},
		{"outside dir", "docs/guide.md", ".", "", false},
		{"repo root file", "go.mod", ".", "", false},
		{"default layout", "packages/auth/login.go", "packages", "auth", true},
		{"default nested", "packages/a/b/c.go", "packages", "a/b", true},
		{"default outside", "docs/guide.md", "packages", "", false},
		{"default root file", "README.md", "packages", "", false},
		{"dot slash dir", "packages/auth/login.go", "./packages", "auth", true},
		{"sibling prefix", "packages2/auth/x.go", "packages", "", false},
	}

	for _, c := range cases {
		got, ok := findPackage(c.file, c.pkgsDir, graph)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestBuildModulePrefix(t *testing.T) {
	cases := []struct {
		pkgsDir string
		want    string
	}{
		{".", "example.com/m/"},
		{"packages", "example.com/m/packages/"},
		{"./packages", "example.com/m/packages/"},
		{"packages/", "example.com/m/packages/"},
	}

	for _, c := range cases {
		got := buildModulePrefix("example.com/m", c.pkgsDir)
		if got != c.want {
			t.Errorf("pkgsDir %q: got %q, want %q", c.pkgsDir, got, c.want)
		}
	}
}
