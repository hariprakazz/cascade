package main

import (
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func skipDirName(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	return name == "testdata" || name == "vendor" || name == "node_modules"
}

func packageDeps(pkgDir, modulePrefix string) ([]string, bool) {
	files, readErr := os.ReadDir(pkgDir)
	if readErr != nil {
		return nil, false
	}

	isPkg := false
	depSet := map[string]bool{}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		src := filepath.Join(pkgDir, name)

		var found []string
		var parseErr error

		switch {
		case name == "dub.json":
			isPkg = true
			found, parseErr = parseDubDeps(src)
		case name == "Cargo.toml":
			isPkg = true
			found, parseErr = parseCargoDeps(src)
		case strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go"):
			isPkg = true
			match, matchErr := build.Default.MatchFile(pkgDir, name)
			if matchErr != nil || !match {
				continue
			}
			found, parseErr = parseImports(src, modulePrefix)
		default:
			continue
		}

		if parseErr != nil {
			continue
		}
		for _, d := range found {
			depSet[d] = true
		}
	}

	if !isPkg {
		return nil, false
	}

	deps := []string{}
	for d := range depSet {
		deps = append(deps, d)
	}
	sort.Strings(deps)
	return deps, true
}

func loadGraph(dir, modulePrefix string) (map[string][]string, error) {
	if _, err := os.ReadDir(dir); err != nil {
		return nil, err
	}

	graph := map[string][]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if !d.IsDir() || p == dir {
			return nil
		}
		if skipDirName(d.Name()) {
			return filepath.SkipDir
		}
		deps, ok := packageDeps(p, modulePrefix)
		if !ok {
			return nil
		}
		rel, relErr := filepath.Rel(dir, p)
		if relErr != nil {
			return nil
		}
		graph[filepath.ToSlash(rel)] = deps
		return nil
	})
	if err != nil {
		return nil, err
	}
	return graph, nil
}
