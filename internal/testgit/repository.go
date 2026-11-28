package testgit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type Repository struct{ Dir string }

const BotEmail = "49699333+dependabot[bot]@users.noreply.github.com"

func New(t *testing.T) Repository {
	t.Helper()
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Dependabot")
	t.Setenv("GIT_AUTHOR_EMAIL", BotEmail)
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	r := Repository{Dir: t.TempDir()}
	r.Git(t, "init", "-b", "main")
	r.Commit(t, "initial", "README.md")
	return r
}

func (r Repository) Git(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, output, err)
	}
	return strings.TrimSpace(string(output))
}

func (r Repository) Commit(t *testing.T, message string, paths ...string) string {
	t.Helper()
	for _, path := range paths {
		filename := filepath.Join(r.Dir, path)
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(message+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r.Git(t, "add", "--all")
	r.Git(t, "commit", "--allow-empty", "-m", message)
	return r.Git(t, "rev-parse", "HEAD")
}
