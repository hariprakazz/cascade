package main

import (
	"path"
	"path/filepath"
	"strings"
)

func cleanPkgsDir(pkgsDir string) string {
	return path.Clean(filepath.ToSlash(pkgsDir))
}

func buildModulePrefix(modulePath, pkgsDir string) string {
	dir := cleanPkgsDir(pkgsDir)
	if dir == "." {
		return modulePath + "/"
	}
	return modulePath + "/" + dir + "/"
}

func findPackage(filePath, pkgsDir string, graph map[string][]string) (string, bool) {
	dir := cleanPkgsDir(pkgsDir)
	rel := path.Clean(filepath.ToSlash(filePath))
	if dir != "." {
		if !strings.HasPrefix(rel, dir+"/") {
			return "", false
		}
		rel = strings.TrimPrefix(rel, dir+"/")
	}

	best := ""
	for pkg := range graph {
		if strings.HasPrefix(rel, pkg+"/") && len(pkg) > len(best) {
			best = pkg
		}
	}
	return best, best != ""
}
