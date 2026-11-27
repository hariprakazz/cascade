package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func buildCascade(t *testing.T) string {
	t.Helper()
	srcDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	outBin := filepath.Join(t.TempDir(), "cascade-e2e")
	cmd := exec.Command("go", "build", "-o", outBin, ".")
	cmd.Dir = srcDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return outBin
}

func runCascade(t *testing.T, outBin, repo string, args ...string) ([]string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(outBin, args...)
	cmd.Dir = repo
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("cascade failed: %v\n%s", err, stderr.String())
	}
	var parsed struct {
		Affected []string `json:"affected"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("bad json: %v\n%s", err, stdout.String())
	}
	return parsed.Affected, stderr.String()
}

func makeRepo(t *testing.T, files, edits map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	gitIn(t, repo, "config", "user.email", "test@test.com")
	gitIn(t, repo, "config", "user.name", "test")
	writeTree(t, repo, files)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "initial")
	writeTree(t, repo, edits)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "change")
	return repo
}
