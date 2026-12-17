// Package work holds everything that touches the repo: claims, worktrees,
// merges and running checks. It is the only package that runs commands
// (docs/SPEC.md, Architecture).
package work

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var (
	// ErrNoGit means git isn't installed (or isn't on PATH).
	ErrNoGit = errors.New("git is not installed")
	// ErrNotRepo means the directory isn't inside a git repository.
	ErrNotRepo = errors.New("not a git repository")
	// ErrUnsafeRepo means git refuses the repository because another user
	// owns it (safe.directory): it is a repository, but not usable as is.
	ErrUnsafeRepo = errors.New("git refuses this repository: another user owns it (see git's safe.directory)")
)

// GitError is a git command that ran and failed.
type GitError struct {
	Args   []string // the arguments after "git"
	Stderr string   // trimmed
	Err    error    // usually an *exec.ExitError
}

func (e *GitError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(e.Args, " "), e.Err, e.Stderr)
}

func (e *GitError) Unwrap() error { return e.Err }

// Git runs git in dir and returns its stdout with the trailing newline
// removed.
func Git(dir string, args ...string) (string, error) {
	return GitWith(dir, nil, "", args...)
}

type gitRef struct {
	name string
	oid  string
}

// listGitRefs captures names and tips in ref order, without looking up each
// ref or opening its object separately.
func listGitRefs(repo, prefix string) ([]gitRef, error) {
	out, err := Git(repo, "for-each-ref", "--format=%(refname)%09%(objectname)", prefix)
	if err != nil {
		return nil, err
	}
	var refs []gitRef
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		name, oid, ok := strings.Cut(line, "\t")
		if !ok || name == "" || oid == "" {
			return nil, fmt.Errorf("invalid ref entry %q", line)
		}
		refs = append(refs, gitRef{name: name, oid: oid})
	}
	return refs, nil
}

// GitWith is Git with extra environment ("KEY=value", added to the current
// environment) and text fed to git's stdin.
func GitWith(dir string, env []string, stdin string, args ...string) (string, error) {
	// gc.auto=0 stops git from running a background gc under us. The repo's
	// hooks and signing are for people's commits, not the ones mellifera makes
	// (claims, worktrees, merges): a failing hook or a passphrase prompt must
	// not break or hang a run. The task's own checks are its done_when.
	full := append([]string{
		"-c", "gc.auto=0",
		"-c", "core.hooksPath=/dev/null",
		"-c", "commit.gpgsign=false",
	}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	// LC_ALL=C keeps git's messages the same on every machine.
	cmd.Env = append(append(os.Environ(), "LC_ALL=C"), env...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb

	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", ErrNoGit
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		ge := &GitError{Args: args, Stderr: strings.TrimSpace(errb.String()), Err: err}
		if unsafeRepo(dir) {
			return "", fmt.Errorf("%w: %w", ErrUnsafeRepo, ge)
		}
		if notRepo(dir) {
			return "", fmt.Errorf("%w: %w", ErrNotRepo, ge)
		}
		return "", ge
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

// notRepo reports whether dir exists and git can't find a repository there.
// It goes by git's exit code on a check of dir, never by its messages (git
// exits 128 for many other fatal errors).
func notRepo(dir string) bool {
	if dir == "" {
		dir = "."
	}
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	var exit *exec.ExitError
	err := exec.Command("git", "-C", dir, "rev-parse", "--git-dir").Run()
	return errors.As(err, &exit)
}

// unsafeRepo reports whether git refuses dir's repository only because
// another user owns it: the check fails as is, and passes when safe.directory
// allows any owner for this one command. It goes by exit codes, not messages.
func unsafeRepo(dir string) bool {
	if dir == "" {
		dir = "."
	}
	if exec.Command("git", "-C", dir, "rev-parse", "--git-dir").Run() == nil {
		return false
	}
	return exec.Command("git", "-c", "safe.directory=*", "-C", dir, "rev-parse", "--git-dir").Run() == nil
}
