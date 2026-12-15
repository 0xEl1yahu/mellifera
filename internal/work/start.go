package work

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

var (
	// ErrUnknownTask means the plan has no task with that ID.
	ErrUnknownTask = errors.New("unknown task")
	// ErrNotReady means a task it depends on hasn't landed. The error is a
	// *NotReadyError naming the first one.
	ErrNotReady = errors.New("a task it depends on has not landed")
	// ErrDirtyArea means the main folder has uncommitted changes inside the
	// task's area. The error is a *DirtyAreaError listing the files.
	ErrDirtyArea = errors.New("uncommitted changes in the task's area")
	// ErrNoCommits means the repo has no commit to branch from.
	ErrNoCommits = errors.New("repository has no commits")
)

// NotReadyError names the dependency that hasn't landed.
type NotReadyError struct {
	Task       string
	Dependency string
}

func (e *NotReadyError) Error() string {
	return fmt.Sprintf("task %q depends on %q, which has not landed", e.Task, e.Dependency)
}

func (e *NotReadyError) Is(target error) bool { return target == ErrNotReady }

// DirtyAreaError lists the changed files inside the task's area.
type DirtyAreaError struct {
	Task  string
	Files []string
}

func (e *DirtyAreaError) Error() string {
	return fmt.Sprintf("task %q: uncommitted changes in its area: %s", e.Task, strings.Join(e.Files, ", "))
}

func (e *DirtyAreaError) Is(target error) bool { return target == ErrDirtyArea }

// hexID encodes a task ID for use in a ref, branch or folder name.
func hexID(id string) string { return hex.EncodeToString([]byte(id)) }

// Who names the agent starting a task, as OpenTelemetry does. Agent is the
// session ID (gen_ai.agent.id) and the claim's holder; Harness is
// gen_ai.agent.name. Worker, Provider and Model are optional.
type Who struct {
	Agent, Harness, Worker, Provider, Model string
}

// check says what Start needs of who: a session and a ref-safe harness.
func (w Who) check() error {
	if w.Agent == "" || w.Harness == "" {
		return fmt.Errorf("%w: start needs an agent and a harness", ErrBadEvent)
	}
	if !refSafe(w.Harness) {
		return fmt.Errorf("%w: harness %q (use letters, digits, '.', '_' and '-')", ErrBadEvent, w.Harness)
	}
	return nil
}

// StartAs claims the task for who.Agent in the named run and makes its worktree,
// returning the worktree's path (docs/SPEC.md, Commands: start). Claims,
// branches and worktrees are keyed by the run, not the plan, so editing the
// plan mid-run keeps them. repo is any folder inside
// the main working tree. Every refusal comes before anything is created, and
// a worktree that can't be made takes its claim with it. The same session
// (whatever its worker) starting the same task again gets the same worktree back.
func StartAs(repo, run string, p *graph.Plan, id string, who Who) (worktree string, err error) {
	if err := checkRun(run); err != nil {
		return "", err
	}
	if err := who.check(); err != nil {
		return "", err
	}
	if repo, err = mainFolder(repo); err != nil {
		return "", err
	}
	var task *graph.Planned
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			task = &p.Tasks[i]
		}
	}
	if task == nil {
		return "", fmt.Errorf("%w: %q", ErrUnknownTask, id)
	}
	head, err := Git(repo, "rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		var ge *GitError
		if errors.As(err, &ge) {
			return "", fmt.Errorf("%w: %w", ErrNoCommits, err)
		}
		return "", err
	}

	// The holder starting again gets its worktree back, before any other
	// check: those were passed when it claimed.
	h, err := History(repo, run, id)
	if err != nil {
		return "", err
	}
	if n := len(h); n > 0 && h[n-1].Agent == who.Agent && h[n-1].State == StateClaimed {
		return h[n-1].Worktree, nil
	}

	for _, dep := range task.DependsOn {
		h, err := History(repo, run, dep)
		if err != nil {
			return "", err
		}
		if len(h) == 0 || h[len(h)-1].State != StateLanded {
			return "", &NotReadyError{Task: id, Dependency: dep}
		}
	}

	if files, err := dirtyInArea(repo, task.Area); err != nil {
		return "", err
	} else if len(files) > 0 {
		return "", &DirtyAreaError{Task: id, Files: files}
	}

	// Worktrees live in .mellifera/ at the repo's root: inside .git, many
	// test tools skip them, so checks there would find nothing to run.
	key := hexID(id)
	worktree = filepath.Join(repo, worktreeDir, run, key)
	runRef := "refs/heads/mellifera-work/" + run + "/run"
	branch := "mellifera-work/" + run + "/" + key

	err = Claim(repo, run, Event{
		Task: id, Fingerprint: task.Fingerprint, Agent: who.Agent,
		Harness: who.Harness, Worker: who.Worker, Provider: who.Provider, Model: who.Model,
		Worktree: worktree, Branch: branch, Attempt: 1, State: StateClaimed,
	})
	if errors.Is(err, ErrAlreadyHeld) {
		// Another start by this agent got in first and is making the
		// worktree: its claim isn't ours to undo, and the path is the same.
		return worktree, nil
	}
	if err != nil {
		return "", err
	}

	// Create the run branch from HEAD only if it's missing. If another start
	// made it first, update-ref fails and that branch is the one we use.
	if _, err := Git(repo, "update-ref", runRef, head, ""); err != nil {
		if _, verr := Git(repo, "rev-parse", "--verify", "-q", runRef); verr != nil {
			return "", dropClaim(repo, run, id, err)
		}
	}

	if err := ignoreWorktrees(repo); err != nil {
		return "", dropClaim(repo, run, id, err)
	}

	_, hadBranch := Git(repo, "rev-parse", "--verify", "-q", "refs/heads/"+branch)
	if _, err := Git(repo, "worktree", "add", "-b", branch, worktree, runRef); err != nil {
		if hadBranch != nil {
			// Git may have made the branch before failing.
			_, _ = Git(repo, "branch", "-D", branch)
		}
		return "", dropClaim(repo, run, id, err)
	}
	return worktree, nil
}

// Start is StartAs for callers that don't name a harness: it records the
// harness "unknown".
func Start(repo, run string, p *graph.Plan, id, agent string) (string, error) {
	return StartAs(repo, run, p, id, Who{Agent: agent, Harness: "unknown"})
}

// dropClaim deletes the task's claim after a failed start, and returns cause
// (joined with the cleanup's own error, if that failed too).
func dropClaim(repo, run, task string, cause error) error {
	ref := claimRef(run, task)
	commit, _, err := tip(repo, ref)
	if err == nil && commit != "" {
		_, err = Git(repo, "update-ref", "-d", ref, commit)
	}
	if err != nil {
		return errors.Join(cause, fmt.Errorf("removing the claim: %w", err))
	}
	return cause
}

// dirtyInArea lists the files with uncommitted or untracked changes in the
// main working tree that are inside area.
func dirtyInArea(repo string, area []string) ([]string, error) {
	out, err := Git(repo, "status", "--porcelain", "-z", "-uall")
	if err != nil {
		return nil, err
	}
	var files []string
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		paths := []string{f[3:]}
		// A rename or copy is followed by the path it came from.
		if strings.ContainsAny(f[:2], "RC") && i+1 < len(fields) {
			i++
			paths = append(paths, fields[i])
		}
		for _, path := range paths {
			if graph.InArea(path, area) {
				files = append(files, path)
			}
		}
	}
	return files, nil
}

// mainFolder finds the repo's main working folder from dir, which may be
// anywhere inside it or inside one of its worktrees. Agents usually run from
// their own worktree, but the dirty-area check and HEAD must be the main
// folder's.
func mainFolder(dir string) (string, error) {
	gitDir, err := Git(dir, "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return "", err
	}
	common, err := Git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if gitDir == common {
		// dir is in the main folder itself, wherever its git folder is.
		top, err := Git(dir, "rev-parse", "--show-toplevel")
		if err != nil {
			return "", fmt.Errorf("%w: %s has no main working folder (a bare repo?)", ErrNotRepo, dir)
		}
		return top, nil
	}
	// dir is in a linked worktree. Git lists the main one first, except that
	// with a separate git folder it lists the git folder there instead.
	out, err := Git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(out, "\n\n")
	main, bare := "", false
	for _, line := range strings.Split(first, "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			main = p
		}
		bare = bare || line == "bare"
	}
	if main != "" && !bare && main != common {
		return main, nil
	}
	// Mellifera's own worktrees live in <main folder>/.mellifera/.
	top, err := Git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	for d := top; d != filepath.Dir(d); d = filepath.Dir(d) {
		if filepath.Base(d) == worktreeDir {
			return filepath.Dir(d), nil
		}
	}
	return "", fmt.Errorf("%w: can't find the main working folder from %s", ErrNotRepo, dir)
}

// worktreeDir is the folder, at the repo's root, that holds the worktrees.
const worktreeDir = ".mellifera"

// ignoreWorktrees makes git ignore worktreeDir with a .gitignore inside it
// that ignores everything, itself included, so the main folder stays clean
// and nothing in the repo's own files changes.
func ignoreWorktrees(repo string) error {
	dir := filepath.Join(repo, worktreeDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ignore := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(ignore); err == nil {
		return nil
	}
	return os.WriteFile(ignore, []byte("# Mellifera's worktrees: not part of the repo.\n*\n"), 0o644)
}
