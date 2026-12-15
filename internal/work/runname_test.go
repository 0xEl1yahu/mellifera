package work

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func planned(line string) *graph.Plan {
	return &graph.Plan{Graph: &graph.Graph{Plan: line}}
}

func TestNewRun(t *testing.T) {
	needGit(t)
	tests := []struct {
		name        string
		line        string
		harness     string
		refs        []string // runs that already have a reference
		drafts      []string // runs that already have a folder in .mellifera
		wantRun     string
		wantSession string
	}{
		{"spec example", "Add rate limiting to the API", "claude-code", nil, nil,
			"add-rate-limiting-to-the-api-1", "claude-code-add-rate-limiting-to-the-api-1"},
		{"skips a used reference", "Fix it", "codex", []string{"fix-it-1"}, nil, "fix-it-2", "codex-fix-it-2"},
		{"skips a draft folder", "Fix it", "codex", nil, []string{"fix-it-1"}, "fix-it-2", "codex-fix-it-2"},
		{"takes the lowest free number", "Fix it", "codex", []string{"fix-it-1", "fix-it-3"}, []string{"fix-it-2"}, "fix-it-4", "codex-fix-it-4"},
		{"takes a gap", "Fix it", "codex", []string{"fix-it-2"}, nil, "fix-it-1", "codex-fix-it-1"},
		{"other plans don't count", "Fix it", "codex", []string{"other-1"}, []string{"other-2"}, "fix-it-1", "codex-fix-it-1"},
		{"punctuation and runs collapse", "  Hello,   World!! (v2) -- ", "h", nil, nil, "hello-world-v2-1", "h-hello-world-v2-1"},
		{"empty line", "", "h", nil, nil, "run-1", "h-run-1"},
		{"only symbols", "!!! ???", "h", nil, nil, "run-1", "h-run-1"},
		{"non-ASCII only", "日本語 ✓", "h", nil, nil, "run-1", "h-run-1"},
		{"dots and leading dash", "..-.lock", "h", nil, nil, "lock-1", "h-lock-1"},
		{"newline and quotes", "a\nb \"c\"/d", "h", nil, nil, "a-b-c-d-1", "h-a-b-c-d-1"},
		{"cut at 40, no dash at the end", strings.Repeat("a", 39) + " bbb", "h", nil, nil,
			strings.Repeat("a", 39) + "-1", "h-" + strings.Repeat("a", 39) + "-1"},
		{"long line", strings.Repeat("word ", 30), "h", nil, nil,
			strings.Repeat("word-", 8)[:39] + "-1", "h-" + strings.Repeat("word-", 8)[:39] + "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			for _, r := range tt.refs {
				if err := Claim(repo, r, Event{Task: "T1", Agent: "a", State: StateClaimed}); err != nil {
					t.Fatal(err)
				}
			}
			for _, d := range tt.drafts {
				if err := os.MkdirAll(filepath.Join(repo, worktreeDir, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			run, session, err := NewRun(repo, planned(tt.line), tt.harness)
			if err != nil {
				t.Fatal(err)
			}
			if run != tt.wantRun || session != tt.wantSession {
				t.Errorf("got %q, %q; want %q, %q", run, session, tt.wantRun, tt.wantSession)
			}
			if err := CheckRun(run); err != nil {
				t.Errorf("run %q is not a valid run name: %v", run, err)
			}
			if len(run) > 40+len("-999") {
				t.Errorf("run %q is too long", run)
			}
			if again, _, _ := NewRun(repo, planned(tt.line), tt.harness); again != run {
				t.Errorf("not repeatable: %q then %q", run, again)
			}
		})
	}
}

func TestNewRunFolders(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	if err := os.MkdirAll(filepath.Join(repo, worktreeDir, "fix-it-1", "abc"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A file in .mellifera (the .gitignore) is not a run.
	if err := os.WriteFile(filepath.Join(repo, worktreeDir, "fix-it-2"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	run, _, err := NewRun(repo, planned("Fix it"), "h")
	if err != nil || run != "fix-it-2" {
		t.Errorf("got %q, %v; want fix-it-2", run, err)
	}
}

func TestNewRunErrors(t *testing.T) {
	needGit(t)
	tests := []struct {
		name    string
		harness string
		repo    func(*testing.T) string
		want    error
	}{
		{"empty harness", "", newRepo, ErrBadEvent},
		{"harness with a space", "my harness", newRepo, ErrBadEvent},
		{"harness with a slash", "a/b", newRepo, ErrBadEvent},
		{"not a repo", "h", func(t *testing.T) string { return t.TempDir() }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := NewRun(tt.repo(t), planned("Fix it"), tt.harness)
			if err == nil {
				t.Fatal("want an error")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
