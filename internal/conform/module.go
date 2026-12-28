package conform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Use the compiler's parser so multi-line directives and comments have the
// same meaning as they do in a release build. No module resolution is needed.
func (r *Repository) moduleContract() ([]Deviation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "mod", "edit", "-json")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=")
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("conform: read module metadata: %w", err)
	}
	var meta struct {
		Go      string
		Replace []json.RawMessage
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, fmt.Errorf("conform: decode module metadata: %w", err)
	}
	var out []Deviation
	if meta.Go != "1.27.0" {
		out = append(out, Deviation{"go.mod", KindModified, "MOD-1: require go 1.27.0"})
	}
	if len(meta.Replace) > 0 {
		out = append(out, Deviation{"go.mod", KindModified, "MOD-2: remove replace directives"})
	}
	// Source archives have no index. A developer's untracked go.work is allowed.
	if _, err := os.Stat(filepath.Join(r.dir, ".git")); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	} else if err != nil {
		return nil, err
	}
	git := exec.CommandContext(ctx, "git", "ls-files", "--cached", "--", "go.work", "go.work.sum")
	git.Dir = r.dir
	tracked, err := git.Output()
	if err != nil {
		return nil, fmt.Errorf("conform: check workspace files: %w", err)
	}
	for name := range strings.FieldsSeq(string(tracked)) {
		out = append(out, Deviation{name, KindModified, "MOD-2: remove tracked workspace files"})
	}
	return out, nil
}
