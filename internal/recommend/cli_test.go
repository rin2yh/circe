package recommend

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
	build.Dir = filepath.Join("..", "..")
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
			if arg != "--version" && !strings.HasPrefix(stdout, "Usage: circe ") {
				t.Fatalf("help: %q", stdout)
			}
		}
		stdout, stderr, code := runCLI(t, binary, dir, "HEAD")
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "circe:") {
			t.Fatalf("stdout=%q stderr=%q exit=%d", stdout, stderr, code)
		}
	})

	t.Run("repository", func(t *testing.T) {
		r := newRepository(t)
		gitTest(t, r, "tag", "base")
		for _, tc := range []struct {
			name string
			args []string
			want string
		}{
			{"empty JSON", []string{"--json"}, "{\n  \"recommended\": false,\n  \"changes\": []\n}\n"},
			{"empty text", nil, "No release recommended.\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runCLI(t, binary, r.dir, tc.args...)
				if code != 0 || stdout != tc.want || stderr != "" {
					t.Fatalf("stdout=%q stderr=%q exit=%d, want %q", stdout, stderr, code, tc.want)
				}
			})
		}
		sha := commitTest(t, r, "build(deps): bump goldmark (#244)", "go.mod")
		for _, args := range [][]string{{"base..HEAD", "--json"}, {"--json", "base..HEAD"}} {
			stdout, stderr, code := runCLI(t, binary, r.dir, args...)
			if code != 0 || stderr != "" {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
			var result Result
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
		short := gitTest(t, r, "rev-parse", "--short", sha)
		want := short + "  deps      build(deps): bump goldmark (#244)\n\nRelease recommended.\n"
		stdout, stderr, code := runCLI(t, binary, r.dir)
		if code != 0 || stdout != want || stderr != "" {
			t.Fatalf("stdout=%q stderr=%q exit=%d, want %q", stdout, stderr, code, want)
		}
		for _, args := range [][]string{{"--unknown"}, {"HEAD", "HEAD"}, {"--output=/tmp/circe"}, {"missing..HEAD"}, {""}} {
			stdout, stderr, code := runCLI(t, binary, r.dir, args...)
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "circe:") {
				t.Fatalf("args %q: stdout=%q stderr=%q exit=%d", args, stdout, stderr, code)
			}
		}
	})
}
