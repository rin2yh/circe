package main

import (
	"bytes"
	"encoding/json"
	"github.com/rin2yh/circe/internal/recommend"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type repository struct{ dir string }

func (r repository) git(args ...string) ([]byte, error) {
	c := exec.Command("git", args...)
	c.Dir = r.dir
	return c.CombinedOutput()
}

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

func TestCLIOutput(t *testing.T) {
	r := newRepository(t)
	gitTest(t, r, "tag", "base")
	t.Chdir(r.dir)
	var output bytes.Buffer
	if err := run([]string{"--json"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "{\n  \"recommended\": false,\n  \"changes\": []\n}\n" {
		t.Fatalf("empty JSON: %s", &output)
	}
	output.Reset()
	if err := run(nil, &output); err != nil || output.String() != "No release recommended.\n" {
		t.Fatalf("empty text: %q, %v", &output, err)
	}
	sha := commitTest(t, r, "build(deps): bump goldmark (#244)", "go.mod")
	for _, args := range [][]string{{"base..HEAD", "--json"}, {"--json", "base..HEAD"}} {
		output.Reset()
		if err := run(args, &output); err != nil {
			t.Fatal(err)
		}
		var result recommend.Result
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
			t.Fatalf("JSON result: %+v", result)
		}
	}
	output.Reset()
	short := gitTest(t, r, "rev-parse", "--short", sha)
	if err := run(nil, &output); err != nil {
		t.Fatal(err)
	}
	want := short + "  deps      build(deps): bump goldmark (#244)\n\nRelease recommended.\n"
	if output.String() != want {
		t.Fatalf("text = %q, want %q", output.String(), want)
	}
	for _, args := range [][]string{{"--unknown"}, {"HEAD", "HEAD"}, {"--output=/tmp/circe"}, {"missing..HEAD"}} {
		output.Reset()
		if err := run(args, &output); err == nil || output.Len() != 0 {
			t.Fatalf("args %q: expected error and no stdout, got %q, %v", args, &output, err)
		}
	}
}

func TestOutsideRepository(t *testing.T) {
	t.Chdir(t.TempDir())
	var output bytes.Buffer
	if err := run([]string{"HEAD"}, &output); err == nil || output.Len() != 0 {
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
		cmd := exec.Command(binary, "--json")
		cmd.Dir = r.dir
		if output, err := cmd.Output(); err != nil || !bytes.Contains(output, []byte(`"recommended": `+map[bool]string{false: "false", true: "true"}[recommended])) {
			t.Fatalf("successful exit: %s, %v", output, err)
		}
	}
	cmd := exec.Command(binary, "invalid..HEAD")
	cmd.Dir = r.dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "circe:") {
		t.Fatalf("error exit: stdout=%q stderr=%q err=%v", &stdout, &stderr, err)
	}
}
