package recommend

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Result struct {
	Recommended bool     `json:"recommended"`
	Changes     []Change `json:"changes"`
}

type Change struct {
	SHA      string `json:"sha"`
	Type     string `json:"type"`
	Message  string `json:"message"`
	ShortSHA string `json:"-"`
}

// Match the Conventional Commits scope, rather than dependency names or prose.
var dependencySubject = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*\((deps|deps-dev)\)!?:\s+\S`)
var dependabotEmail = regexp.MustCompile(`^(?:[0-9]+\+)?dependabot(?:\[bot\])?@users\.noreply\.github\.com$`)

type repository struct {
	dir string
}

func (r repository) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return nil, fmt.Errorf("git %s: %s", args[0], detail)
	}
	return output, nil
}

func (r repository) recommend(revision string) (Result, error) {
	result := Result{Changes: make([]Change, 0)}
	if revision == "" {
		tag, err := r.git("describe", "--tags", "--abbrev=0", "HEAD")
		if err != nil {
			return result, fmt.Errorf("cannot find the nearest reachable tag; specify a revision range: %w", err)
		}
		// Resolve the tag before constructing the range, including tags named HEAD.
		base, err := r.git("rev-parse", "--verify", "--end-of-options", "refs/tags/"+strings.TrimSpace(string(tag))+"^{commit}")
		if err != nil {
			return result, err
		}
		revision = strings.TrimSpace(string(base)) + "..HEAD"
	}
	// NUL-delimited fields preserve tabs and other whitespace in commit subjects.
	log, err := r.git("log", "--no-show-signature", "--no-color", "-z", "--format=format:%H%x00%h%x00%ae%x00%s", "--end-of-options", revision, "--")
	if err != nil {
		return result, err
	}
	if len(log) == 0 {
		return result, nil
	}
	fields := strings.Split(string(log), "\x00")
	if len(fields)%4 != 0 {
		return result, fmt.Errorf("unexpected git log output")
	}
	for i := 0; i < len(fields); i += 4 {
		sha, shortSHA, email, subject := fields[i], fields[i+1], fields[i+2], fields[i+3]
		if !dependabotEmail.MatchString(email) && email != "dependabot@github.com" {
			continue
		}
		match := dependencySubject.FindStringSubmatch(subject)
		if match == nil {
			continue
		}
		onlyWorkflows, err := r.onlyWorkflows(sha)
		if err != nil {
			return result, err
		}
		if onlyWorkflows {
			continue
		}
		result.Changes = append(result.Changes, Change{SHA: sha, ShortSHA: shortSHA, Type: match[1], Message: subject})
		if match[1] == "deps" {
			result.Recommended = true
		}
	}
	return result, nil
}

func (r repository) onlyWorkflows(sha string) (bool, error) {
	// Compare merges with their first parent. Disable rename detection so that
	// moving a dependency file into workflows still counts as an outside change.
	output, err := r.git("diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", "--no-ext-diff", "--diff-merges=first-parent", sha, "--")
	if err != nil {
		return false, err
	}
	paths := strings.SplitSeq(strings.TrimSuffix(string(output), "\x00"), "\x00")
	for path := range paths {
		if !strings.HasPrefix(path, ".github/workflows/") {
			return false, nil
		}
	}
	return true, nil
}

// Recommend inspects dependency updates in the current repository.
func Recommend(revision string) (Result, error) {
	return (repository{}).recommend(revision)
}
