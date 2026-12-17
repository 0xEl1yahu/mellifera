package work

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// needGit skips the test when git isn't installed.
func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

// newRepo makes an empty repo in a temporary directory.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := Git(dir, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	return dir
}

var testIdentity = []string{
	"GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com",
	"GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com",
}

func TestGit(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	tests := []struct {
		name     string
		dir      string
		args     []string
		want     string // stdout, when no error
		wantErr  error  // matched with errors.Is
		wantGit  bool   // also a *GitError
		notRepo  bool   // must NOT be ErrNotRepo
		noGitErr bool   // no *GitError either
	}{
		{name: "stdout without trailing newline", dir: repo, args: []string{"rev-parse", "--is-inside-work-tree"}, want: "true"},
		{name: "runs in the given directory", dir: repo, args: []string{"rev-parse", "--is-bare-repository"}, want: "false"},
		{name: "bad command is a GitError", dir: repo, args: []string{"no-such-command"}, wantErr: nil, wantGit: true},
		{name: "outside a repo", dir: t.TempDir(), args: []string{"rev-parse", "HEAD"}, wantErr: ErrNotRepo, wantGit: true},
		// The message says "not a git repository", but dir is a repo: only
		// the check of dir counts, never the text.
		{name: "message alone isn't ErrNotRepo", dir: repo, args: []string{"-C", t.TempDir(), "rev-parse", "HEAD"}, wantGit: true, notRepo: true},
		{name: "missing directory isn't ErrNotRepo", dir: filepath.Join(t.TempDir(), "gone"), args: []string{"status"}, notRepo: true, noGitErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Git(tt.dir, tt.args...)
			if tt.notRepo {
				if err == nil {
					t.Fatalf("want an error, got stdout %q", got)
				}
				var ge *GitError
				if errors.Is(err, ErrNotRepo) || errors.As(err, &ge) == tt.noGitErr {
					t.Fatalf("err = %v: ErrNotRepo %v, GitError %v", err, errors.Is(err, ErrNotRepo), ge != nil)
				}
				return
			}
			if tt.wantErr == nil && !tt.wantGit {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tt.want {
					t.Errorf("stdout = %q, want %q", got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("want an error, got stdout %q", got)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("error %v is not %v", err, tt.wantErr)
			}
			var ge *GitError
			if tt.wantGit != errors.As(err, &ge) {
				t.Fatalf("errors.As GitError = %v, want %v (err %v)", !tt.wantGit, tt.wantGit, err)
			}
			if ge != nil {
				if ge.Stderr == "" || len(ge.Args) == 0 || ge.Args[0] != tt.args[0] {
					t.Errorf("GitError lacks command or stderr: %+v", ge)
				}
				if !strings.Contains(ge.Error(), tt.args[0]) {
					t.Errorf("message %q doesn't name the command", ge.Error())
				}
			}
		})
	}
}

func TestGitStdinAndEnv(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	// Write a blob from stdin, read it back.
	oid, err := GitWith(repo, nil, "hello\n", "hash-object", "-w", "--stdin")
	if err != nil {
		t.Fatalf("hash-object: %v", err)
	}
	got, err := Git(repo, "cat-file", "-p", oid)
	if err != nil || got != "hello" {
		t.Fatalf("cat-file = %q, %v", got, err)
	}

	// Commit with identity from the environment only.
	tree, err := Git(repo, "mktree")
	if err != nil {
		t.Fatalf("mktree: %v", err)
	}
	commit, err := GitWith(repo, testIdentity, "msg\n", "commit-tree", tree)
	if err != nil {
		t.Fatalf("commit-tree: %v", err)
	}
	if _, err := Git(repo, "update-ref", "refs/mellifera/test", commit); err != nil {
		t.Fatalf("update-ref: %v", err)
	}
	author, err := Git(repo, "log", "-1", "--format=%an <%ae>", "refs/mellifera/test")
	if err != nil || author != "T <t@example.com>" {
		t.Fatalf("author = %q, %v", author, err)
	}
}

func TestGitNoGit(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // an empty PATH: git can't be found
	_, err := Git(t.TempDir(), "status")
	if !errors.Is(err, ErrNoGit) {
		t.Fatalf("error %v is not ErrNoGit", err)
	}
}

// A repo git won't use because another user owns it is not "not a repo": it
// needs the owner, or safe.directory, not a different folder.
func TestGitUnsafeRepo(t *testing.T) {
	needGit(t)
	repo := t.TempDir()
	if _, err := Git(repo, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_TEST_ASSUME_DIFFERENT_OWNER", "1") // git's own switch for this case
	// A machine-wide safe.directory (CI runners set one) would trust every
	// repo and hide the check, so read no global or system config.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	_, err := Git(repo, "status")
	if !errors.Is(err, ErrUnsafeRepo) || errors.Is(err, ErrNotRepo) {
		t.Errorf("err = %v; want ErrUnsafeRepo, not ErrNotRepo", err)
	}
}
