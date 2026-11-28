package recommend

import (
	"os"
	"path/filepath"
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
			result, err := Recommend(r.dir, "")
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
			if change.SHA != sha || change.Type != tc.wantType || change.Message != tc.subject || !strings.HasPrefix(sha, change.ShortSHA) {
				t.Fatalf("unexpected change: %+v", change)
			}
		})
	}
}

func TestRevisionRanges(t *testing.T) {
	r := newRepository(t)
	if _, err := Recommend(r.dir, ""); err == nil {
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
		result, err := Recommend(r.dir, tc.rangeArg)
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
	if _, err := Recommend(r.dir, "missing..HEAD"); err == nil {
		t.Fatal("expected invalid revision error")
	}
}

func TestRootAndWorkflowRename(t *testing.T) {
	r := newRepository(t)
	// Explicit ranges also work without tags and can include root commits.
	result, err := Recommend(r.dir, "HEAD")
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
	result, err = Recommend(r.dir, "")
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
	result, err := Recommend(r.dir, "")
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
	result, err := Recommend(r.dir, "")
	if err != nil || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("reachable annotated tag: %+v, %v", result, err)
	}
}

func TestRootDependency(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "commit", "--amend", "-m", "build(deps): add dependency")
	result, err := Recommend(r.dir, "HEAD")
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
	result, err := Recommend(r.dir, "")
	if err != nil || !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("subdirectory result: %+v, %v", result, err)
	}
}
