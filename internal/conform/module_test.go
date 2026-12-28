package conform_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestModuleContract(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, body string }{
		{"go", "go 1.26.0"},
		{"replace", "go 1.27.0\nreplace example.com/other => ../other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := repo(t, map[string]string{})
			if err := os.WriteFile(filepath.Join(r.Dir(), "go.mod"), []byte("module github.com/gatework/demo\n"+tc.body+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			issues, err := r.Check()
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range issues {
				if d.File == "go.mod" {
					return
				}
			}
			t.Fatalf("invalid module passed: %s", tc.name)
		})
	}
}

func TestOnlyTrackedWorkspacesAreRejected(t *testing.T) {
	t.Parallel()
	r := repo(t, map[string]string{"go.work": "go 1.27.0\n"})
	run := func(args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = r.Dir()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	run("init", "-q")
	check := func(want bool) {
		t.Helper()
		ds, err := r.Check()
		if err != nil {
			t.Fatal(err)
		}
		got := false
		for _, d := range ds {
			if d.File == "go.work" {
				got = true
			}
		}
		if got != want {
			t.Fatalf("go.work reported=%t want %t", got, want)
		}
	}
	check(false)
	run("add", "go.work")
	check(true)
}
