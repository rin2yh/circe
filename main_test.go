package main_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/rin2yh/circe/internal/recommend"
	"github.com/rin2yh/circe/internal/testgit"
)

func runCLI(t *testing.T, binary, dir string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = exitErr.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

func TestCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "circe")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s: %v", output, err)
	}

	t.Run("outside repository", func(t *testing.T) {
		dir := t.TempDir()
		for _, arg := range []string{"--help", "-h", "--version"} {
			stdout, stderr, code := runCLI(t, binary, dir, arg)
			if code != 0 || stdout == "" || stderr != "" {
				t.Fatalf("%s: stdout=%q stderr=%q exit=%d", arg, stdout, stderr, code)
			}
			if arg == "--version" && !strings.HasPrefix(stdout, "circe version ") {
				t.Fatalf("version: %q", stdout)
			}
			if arg != "--version" && !strings.Contains(stdout, "Usage:") {
				t.Fatalf("help: %q", stdout)
			}
		}
		stdout, stderr, code := runCLI(t, binary, dir, "git", "HEAD")
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "circe:") {
			t.Fatalf("stdout=%q stderr=%q exit=%d", stdout, stderr, code)
		}
	})

	t.Run("command routing", func(t *testing.T) {
		dir := t.TempDir()
		for _, args := range [][]string{nil, {"git", "--help"}, {"git", "-h"}, {"sbom", "--help"}} {
			stdout, stderr, code := runCLI(t, binary, dir, args...)
			if code != 0 || !strings.Contains(stdout, "Usage:") || stderr != "" {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
		}
		for _, args := range [][]string{{"HEAD"}, {"--json"}, {"sbom"}, {"sbom", "one"}, {"sbom", "one", "two", "three"}} {
			stdout, stderr, code := runCLI(t, binary, dir, args...)
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "circe:") {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
		}
	})
	t.Run("SBOM production update", func(t *testing.T) {
		dir := filepath.Join("internal", "sbom", "testdata", "production-update")
		for _, format := range []string{"txt", "json"} {
			t.Run(format, func(t *testing.T) {
				args := []string{"sbom", filepath.Join(dir, "before.json"), filepath.Join(dir, "after.json")}
				if format == "json" {
					args = append(args, "--json")
				}
				stdout, stderr, code := runCLI(t, binary, "", args...)
				if code != 0 || stderr != "" {
					t.Fatalf("stdout=%q stderr=%q exit=%d", stdout, stderr, code)
				}
				want, err := os.ReadFile(filepath.Join(dir, "output."+format+".golden"))
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(string(want), stdout); diff != "" {
					t.Fatalf("output mismatch (-want +got):\n%s", diff)
				}
			})
		}
	})

	t.Run("repository", func(t *testing.T) {
		r := testgit.New(t)
		r.Git(t, "tag", "base")
		for _, tc := range []struct {
			name string
			args []string
			want string
		}{
			{"empty JSON", []string{"git", "--json"}, "{\n  \"recommended\": false,\n  \"changes\": []\n}\n"},
			{"empty text", []string{"git"}, "No release recommended.\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runCLI(t, binary, r.Dir, tc.args...)
				if code != 0 || stdout != tc.want || stderr != "" {
					t.Fatalf("stdout=%q stderr=%q exit=%d, want %q", stdout, stderr, code, tc.want)
				}
			})
		}
		sha := r.Commit(t, "build(deps): bump goldmark (#244)", "go.mod")
		for _, args := range [][]string{{"base..HEAD", "--json"}, {"--json", "base..HEAD"}} {
			stdout, stderr, code := runCLI(t, binary, r.Dir, append([]string{"git"}, args...)...)
			if code != 0 || stderr != "" {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
			var result recommend.Result
			if err := json.Unmarshal([]byte(stdout), &result); err != nil {
				t.Fatal(err)
			}
			if !result.Recommended || len(result.Changes) != 1 || result.Changes[0].SHA != sha {
				t.Fatalf("JSON result: %+v", result)
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
				t.Fatal(err)
			}
			if len(raw) != 2 || bytes.Contains(raw["changes"], []byte("ShortSHA")) {
				t.Fatalf("unexpected JSON fields: %s", stdout)
			}
		}
		short := r.Git(t, "rev-parse", "--short", sha)
		want := short + "  deps      build(deps): bump goldmark (#244)\n\nRelease recommended.\n"
		stdout, stderr, code := runCLI(t, binary, r.Dir, "git")
		if code != 0 || stdout != want || stderr != "" {
			t.Fatalf("stdout=%q stderr=%q exit=%d, want %q", stdout, stderr, code, want)
		}
		for _, args := range [][]string{{"--unknown"}, {"HEAD", "HEAD"}, {"--output=/tmp/circe"}, {"missing..HEAD"}, {""}} {
			stdout, stderr, code := runCLI(t, binary, r.Dir, append([]string{"git"}, args...)...)
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "circe:") {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
		}
	})
}
