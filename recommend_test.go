package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const botEmail = "49699333+dependabot[bot]@users.noreply.github.com"

func newRepository(t *testing.T) repository {
	t.Helper()
	// Keep fixtures independent of the developer's Git identity and signing setup.
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"} {
		t.Setenv(key, "")
		// Git interprets an empty value as a path for some of these variables.
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Dependabot")
	t.Setenv("GIT_AUTHOR_EMAIL", botEmail)
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	r := repository{dir: t.TempDir()}
	gitTest(t, r, "init", "-b", "main")
	commitTest(t, r, "initial", "README.md")
	return r
}

func gitTest(t *testing.T, r repository, args ...string) string {
	t.Helper()
	output, err := r.git(args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(output))
}

func commitTest(t *testing.T, r repository, message string, paths ...string) string {
	t.Helper()
	for _, path := range paths {
		filename := filepath.Join(r.dir, path)
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(message+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitTest(t, r, "add", "--all")
	gitTest(t, r, "commit", "--allow-empty", "-m", message)
	return gitTest(t, r, "rev-parse", "HEAD")
}

func TestRecommendation(t *testing.T) {
	for _, tc := range []struct {
		name, subject, email, wantType string
		paths                          []string
		wantRecommended                bool
	}{
		{name: "production", subject: "build(deps): bump goldmark (#244)", email: botEmail, paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "development", subject: "build(deps-dev): bump vite (#247)", email: botEmail, paths: []string{"package.json"}, wantType: "deps-dev"},
		{name: "workflow only", subject: "chore(deps): bump checkout", email: botEmail, paths: []string{".github/workflows/ci.yml"}},
		{name: "mixed paths", subject: "chore(deps): bump dependencies", email: botEmail, paths: []string{".github/workflows/ci.yml", "go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "other github file", subject: "chore(deps): bump dependencies", email: botEmail, paths: []string{".github/action.yml"}, wantType: "deps", wantRecommended: true},
		{name: "human", subject: "build(deps): bump goldmark", email: "human@example.com", paths: []string{"go.mod"}},
		{name: "renovate", subject: "build(deps): bump goldmark", email: "renovate[bot]@users.noreply.github.com", paths: []string{"go.mod"}},
		{name: "other commit", subject: "fix: handle deps properly", email: botEmail, paths: []string{"main.go"}},
		{name: "dependency name", subject: "build(deps-dev): bump deps", email: botEmail, paths: []string{"package.json"}, wantType: "deps-dev"},
		{name: "breaking marker", subject: "build(deps)!: bump goldmark", email: botEmail, paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "legacy email", subject: "build(deps): bump goldmark", email: "dependabot@github.com", paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "unnumbered email", subject: "build(deps): bump goldmark", email: "dependabot[bot]@users.noreply.github.com", paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRepository(t)
			gitTest(t, r, "tag", "2026.11.26")
			t.Setenv("GIT_AUTHOR_EMAIL", tc.email)
			sha := commitTest(t, r, tc.subject, tc.paths...)
			result, err := r.recommend("")
			if err != nil {
				t.Fatal(err)
			}
			if result.Recommended != tc.wantRecommended {
				t.Fatalf("recommended = %v, want %v", result.Recommended, tc.wantRecommended)
			}
			if tc.wantType == "" {
				if len(result.Changes) != 0 {
					t.Fatalf("unexpected changes: %+v", result.Changes)
				}
				return
			}
			if len(result.Changes) != 1 {
				t.Fatalf("changes = %+v", result.Changes)
			}
			change := result.Changes[0]
			if change.SHA != sha || change.Type != tc.wantType || change.Message != tc.subject || !strings.HasPrefix(sha, change.shortSHA) {
				t.Fatalf("unexpected change: %+v", change)
			}
		})
	}
}

func TestRevisionRanges(t *testing.T) {
	r := newRepository(t)
	if _, err := r.recommend(""); err == nil {
		t.Fatal("expected missing tag error")
	}
	base := gitTest(t, r, "rev-parse", "HEAD")
	prod := commitTest(t, r, "build(deps): bump goldmark", "go.mod")
	gitTest(t, r, "tag", "calendar-release")
	dev := commitTest(t, r, "build(deps-dev): bump vite", "package.json")
	// A high version number on an older commit must not win over a closer tag.
	gitTest(t, r, "tag", "v99.0.0", base)
	for _, tc := range []struct {
		rangeArg string
		want     []string
	}{
		{"", []string{dev}},
		{base + "..HEAD", []string{dev, prod}},
		{base + "...HEAD", []string{dev, prod}},
		{"HEAD..HEAD", nil},
	} {
		result, err := r.recommend(tc.rangeArg)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Changes) != len(tc.want) {
			t.Fatalf("range %q: changes = %+v", tc.rangeArg, result.Changes)
		}
		for i, sha := range tc.want {
			if result.Changes[i].SHA != sha {
				t.Fatalf("range %q: unexpected order: %+v", tc.rangeArg, result.Changes)
			}
		}
	}
	if _, err := r.recommend("missing..HEAD"); err == nil {
		t.Fatal("expected invalid revision error")
	}
}

func TestRootAndWorkflowRename(t *testing.T) {
	r := newRepository(t)
	// Explicit ranges also work without tags and can include root commits.
	result, err := r.recommend("HEAD")
	if err != nil || len(result.Changes) != 0 {
		t.Fatalf("root history: %+v, %v", result, err)
	}
	base := commitTest(t, r, "build(deps): add dependency", "dependency.yml")
	gitTest(t, r, "tag", "base", base)
	if err := os.MkdirAll(filepath.Join(r.dir, ".github/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitTest(t, r, "mv", "dependency.yml", ".github/workflows/dependency.yml")
	gitTest(t, r, "commit", "-m", "build(deps): move dependency")
	result, err = r.recommend("")
	if err != nil || !result.Recommended {
		t.Fatalf("rename must include deleted source path: %+v, %v", result, err)
	}
}

func TestWorkflowMerge(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "tag", "base")
	gitTest(t, r, "checkout", "-b", "update")
	commitTest(t, r, "ci: update workflow", ".github/workflows/ci.yml")
	gitTest(t, r, "checkout", "main")
	gitTest(t, r, "merge", "--no-ff", "update", "-m", "build(deps): bump action")
	result, err := r.recommend("")
	if err != nil || len(result.Changes) != 0 {
		t.Fatalf("workflow merge should be excluded: %+v, %v", result, err)
	}
}

func TestAnnotatedAndUnreachableTags(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "tag", "-a", "release-start", "-m", "release")
	gitTest(t, r, "checkout", "-b", "other")
	commitTest(t, r, "build(deps): unrelated update", "other.mod")
	gitTest(t, r, "tag", "unreachable-release")
	gitTest(t, r, "checkout", "main")
	sha := commitTest(t, r, "build(deps): bump goldmark", "go.mod")
	result, err := r.recommend("")
	if err != nil || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("reachable annotated tag: %+v, %v", result, err)
	}
}

func TestRootDependency(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "commit", "--amend", "-m", "build(deps): add dependency")
	result, err := r.recommend("HEAD")
	if err != nil || !result.Recommended || len(result.Changes) != 1 {
		t.Fatalf("root dependency: %+v, %v", result, err)
	}
}

func TestRepositorySubdirectory(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "tag", "base")
	sha := commitTest(t, r, "build(deps): bump goldmark", "go.mod")
	commitTest(t, r, "build(deps): bump checkout", ".github/workflows/ci.yml")
	// Running from a subdirectory must inspect paths across the entire repository.
	r.dir = filepath.Join(r.dir, ".github/workflows")
	result, err := r.recommend("")
	if err != nil || !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("subdirectory result: %+v, %v", result, err)
	}
}

func TestCLIOutput(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "tag", "base")
	t.Chdir(r.dir)
	var output bytes.Buffer
	if err := run([]string{"git", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "{\n  \"recommended\": false,\n  \"changes\": []\n}\n" {
		t.Fatalf("empty JSON: %s", &output)
	}
	output.Reset()
	if err := run([]string{"git"}, &output); err != nil || output.String() != "No release recommended.\n" {
		t.Fatalf("empty text: %q, %v", &output, err)
	}
	sha := commitTest(t, r, "build(deps): bump goldmark (#244)", "go.mod")
	for _, args := range [][]string{{"base..HEAD", "--json"}, {"--json", "base..HEAD"}} {
		output.Reset()
		if err := run(append([]string{"git"}, args...), &output); err != nil {
			t.Fatal(err)
		}
		var result Result
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
			t.Fatalf("JSON result: %+v", result)
		}
	}
	output.Reset()
	short := gitTest(t, r, "rev-parse", "--short", sha)
	if err := run([]string{"git"}, &output); err != nil {
		t.Fatal(err)
	}
	want := short + "  deps      build(deps): bump goldmark (#244)\n\nRelease recommended.\n"
	if output.String() != want {
		t.Fatalf("text = %q, want %q", output.String(), want)
	}
	for _, args := range [][]string{{"--unknown"}, {"HEAD", "HEAD"}, {"--output=/tmp/circe"}, {"missing..HEAD"}, {""}} {
		output.Reset()
		if err := run(append([]string{"git"}, args...), &output); err == nil || output.Len() != 0 {
			t.Fatalf("args %q: expected error and no stdout, got %q, %v", args, &output, err)
		}
	}
}

func TestOutsideRepository(t *testing.T) {
	t.Chdir(t.TempDir())
	var output bytes.Buffer
	if err := run([]string{"git", "HEAD"}, &output); err == nil || output.Len() != 0 {
		t.Fatalf("expected error and no stdout, got %q, %v", &output, err)
	}
}

func TestCLIExitCode(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "circe")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s: %v", output, err)
	}
	r := newRepository(t)
	gitTest(t, r, "tag", "base")
	for _, recommended := range []bool{false, true} {
		if recommended {
			commitTest(t, r, "build(deps): bump goldmark", "go.mod")
		}
		cmd := exec.Command(binary, "git", "--json")
		cmd.Dir = r.dir
		if output, err := cmd.Output(); err != nil || !bytes.Contains(output, []byte(`"recommended": `+map[bool]string{false: "false", true: "true"}[recommended])) {
			t.Fatalf("successful exit: %s, %v", output, err)
		}
	}
	cmd := exec.Command(binary, "git", "invalid..HEAD")
	cmd.Dir = r.dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "circe:") {
		t.Fatalf("error exit: stdout=%q stderr=%q err=%v", &stdout, &stderr, err)
	}
}

func TestCLICommands(t *testing.T) {
	// Help and version must work without a Git repository.
	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, "Usage:"},
		{[]string{"--help"}, "Usage:"},
		{[]string{"-h"}, "Usage:"},
		{[]string{"git", "--help"}, "circe git [revision-range]"},
		{[]string{"git", "-h"}, "circe git [revision-range]"},
	} {
		var output bytes.Buffer
		if err := run(tt.args, &output); err != nil || !strings.Contains(output.String(), tt.want) {
			t.Errorf("args %q: output=%q err=%v", tt.args, &output, err)
		}
	}
	var output bytes.Buffer
	if err := run([]string{"--version"}, &output); err != nil || !strings.HasPrefix(output.String(), "circe version ") {
		t.Fatalf("version: output=%q err=%v", &output, err)
	}
	for _, args := range [][]string{{"HEAD"}, {"--json"}, {"sbom"}} {
		output.Reset()
		if err := run(args, &output); err == nil || output.Len() != 0 {
			t.Errorf("args %q: expected error and no stdout, got %q, %v", args, &output, err)
		}
	}
}
