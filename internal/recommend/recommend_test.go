package recommend_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rin2yh/circe/internal/recommend"
	"github.com/rin2yh/circe/internal/testgit"
)

func TestRecommendation(t *testing.T) {
	for _, tc := range []struct {
		name, subject, email, wantType string
		paths                          []string
		wantRecommended                bool
	}{
		{name: "production", subject: "build(deps): bump goldmark (#244)", email: testgit.BotEmail, paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "development", subject: "build(deps-dev): bump vite (#247)", email: testgit.BotEmail, paths: []string{"package.json"}, wantType: "deps-dev"},
		{name: "workflow only", subject: "chore(deps): bump checkout", email: testgit.BotEmail, paths: []string{".github/workflows/ci.yml"}},
		{name: "mixed paths", subject: "chore(deps): bump dependencies", email: testgit.BotEmail, paths: []string{".github/workflows/ci.yml", "go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "other github file", subject: "chore(deps): bump dependencies", email: testgit.BotEmail, paths: []string{".github/action.yml"}, wantType: "deps", wantRecommended: true},
		{name: "human", subject: "build(deps): bump goldmark", email: "human@example.com", paths: []string{"go.mod"}},
		{name: "renovate", subject: "build(deps): bump goldmark", email: "renovate[bot]@users.noreply.github.com", paths: []string{"go.mod"}},
		{name: "other commit", subject: "fix: handle deps properly", email: testgit.BotEmail, paths: []string{"main.go"}},
		{name: "dependency name", subject: "build(deps-dev): bump deps", email: testgit.BotEmail, paths: []string{"package.json"}, wantType: "deps-dev"},
		{name: "breaking marker", subject: "build(deps)!: bump goldmark", email: testgit.BotEmail, paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "legacy email", subject: "build(deps): bump goldmark", email: "dependabot@github.com", paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
		{name: "unnumbered email", subject: "build(deps): bump goldmark", email: "dependabot[bot]@users.noreply.github.com", paths: []string{"go.mod"}, wantType: "deps", wantRecommended: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := testgit.New(t)
			r.Git(t, "tag", "2026.11.26")
			t.Setenv("GIT_AUTHOR_EMAIL", tc.email)
			sha := r.Commit(t, tc.subject, tc.paths...)
			result, err := recommend.Recommend(r.Dir, "")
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
	r := testgit.New(t)
	if _, err := recommend.Recommend(r.Dir, ""); err == nil {
		t.Fatal("expected missing tag error")
	}
	base := r.Git(t, "rev-parse", "HEAD")
	prod := r.Commit(t, "build(deps): bump goldmark", "go.mod")
	r.Git(t, "tag", "calendar-release")
	dev := r.Commit(t, "build(deps-dev): bump vite", "package.json")
	r.Git(t, "tag", "v99.0.0", base)
	for _, tc := range []struct {
		rangeArg string
		want     []string
	}{
		{"", []string{dev}},
		{base + "..HEAD", []string{dev, prod}},
		{base + "...HEAD", []string{dev, prod}},
		{"HEAD..HEAD", nil},
	} {
		result, err := recommend.Recommend(r.Dir, tc.rangeArg)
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
	if _, err := recommend.Recommend(r.Dir, "missing..HEAD"); err == nil {
		t.Fatal("expected invalid revision error")
	}
}

func TestRootAndWorkflowRename(t *testing.T) {
	r := testgit.New(t)
	result, err := recommend.Recommend(r.Dir, "HEAD")
	if err != nil || len(result.Changes) != 0 {
		t.Fatalf("root history: %+v, %v", result, err)
	}
	base := r.Commit(t, "build(deps): add dependency", "dependency.yml")
	r.Git(t, "tag", "base", base)
	if err := os.MkdirAll(filepath.Join(r.Dir, ".github/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.Git(t, "mv", "dependency.yml", ".github/workflows/dependency.yml")
	r.Git(t, "commit", "-m", "build(deps): move dependency")
	result, err = recommend.Recommend(r.Dir, "")
	if err != nil || !result.Recommended {
		t.Fatalf("rename must include deleted source path: %+v, %v", result, err)
	}
}

func TestWorkflowMerge(t *testing.T) {
	r := testgit.New(t)
	r.Git(t, "tag", "base")
	r.Git(t, "checkout", "-b", "update")
	r.Commit(t, "ci: update workflow", ".github/workflows/ci.yml")
	r.Git(t, "checkout", "main")
	r.Git(t, "merge", "--no-ff", "update", "-m", "build(deps): bump action")
	result, err := recommend.Recommend(r.Dir, "")
	if err != nil || len(result.Changes) != 0 {
		t.Fatalf("workflow merge should be excluded: %+v, %v", result, err)
	}
}

func TestAnnotatedAndUnreachableTags(t *testing.T) {
	r := testgit.New(t)
	r.Git(t, "tag", "-a", "release-start", "-m", "release")
	r.Git(t, "checkout", "-b", "other")
	r.Commit(t, "build(deps): unrelated update", "other.mod")
	r.Git(t, "tag", "unreachable-release")
	r.Git(t, "checkout", "main")
	sha := r.Commit(t, "build(deps): bump goldmark", "go.mod")
	result, err := recommend.Recommend(r.Dir, "")
	if err != nil || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("reachable annotated tag: %+v, %v", result, err)
	}
}

func TestRootDependency(t *testing.T) {
	r := testgit.New(t)
	r.Git(t, "commit", "--amend", "-m", "build(deps): add dependency")
	result, err := recommend.Recommend(r.Dir, "HEAD")
	if err != nil || !result.Recommended || len(result.Changes) != 1 {
		t.Fatalf("root dependency: %+v, %v", result, err)
	}
}

func TestRepositorySubdirectory(t *testing.T) {
	r := testgit.New(t)
	r.Git(t, "tag", "base")
	sha := r.Commit(t, "build(deps): bump goldmark", "go.mod")
	r.Commit(t, "build(deps): bump checkout", ".github/workflows/ci.yml")
	r.Dir = filepath.Join(r.Dir, ".github/workflows")
	result, err := recommend.Recommend(r.Dir, "")
	if err != nil || !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
		t.Fatalf("subdirectory result: %+v, %v", result, err)
	}
}
