package work

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Item is one thing clean looked at: a worktree's path or a reference's
// name, and why it was removed or kept.
type Item struct {
	Path string
	Why  string
}

// Cleaned lists what clean removed and what it kept.
type Cleaned struct {
	Removed []Item
	Kept    []Item
}

// cleaner holds one clean's state.
type cleaner struct {
	repo, run string
	force     bool
	out       *Cleaned
	hist      map[string][]Event
	errs      []error
	// unreadable holds tasks whose claim has a record that can't be read:
	// their work is kept, even with force.
	unreadable map[string]bool
}

// Clean removes what the run's finished and crashed work left behind
// (docs/SPEC.md, Commands: clean): the worktrees and branches of landed and
// released tasks, the worktrees (not branches) of tasks with no attempts
// left, leftover "-land" worktrees and landing locks. Other work that isn't
// over (claimed, or failed with an attempt left) is kept unless force. A landing lock can't
// be told from a land still running, so locks, and the "-land" worktree of a
// task with a lock, go only with force. Each crash leftover removed is
// recorded as an ERROR crashed log record naming whose it was. Only the
// named run's worktrees, branches and locks are looked at. A step that
// fails doesn't stop the rest; the errors come back joined, with what was
// cleaned.
func Clean(repo, run string, force bool) (*Cleaned, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, err
	}
	if err := noteBuild(repo, run, ""); err != nil {
		return nil, err
	}
	c := &cleaner{repo: repo, run: run, force: force, out: &Cleaned{}, hist: map[string][]Event{}, unreadable: map[string]bool{}}

	locks, err := c.refs("refs/mellifera-landing/" + run + "/")
	if err != nil {
		return nil, err
	}
	branches, err := c.refs("refs/heads/mellifera-work/" + run + "/")
	if err != nil {
		return nil, err
	}
	trees, err := c.worktrees()
	if err != nil {
		return nil, err
	}

	held := map[string]bool{} // tasks whose landing lock is still there
	runLock := runLandingRef(run)
	var owner, recovery string
	for _, lock := range locks {
		if lock == runLock {
			owner, recovery, err = c.recoverRunLanding(lock, held)
			if err != nil {
				return nil, err
			}
			break
		}
	}
	for _, lock := range locks {
		if lock == runLock {
			continue
		}
		if c.lock(lock) {
			held[lock[strings.LastIndex(lock, "/")+1:]] = true
		}
	}
	for _, wt := range trees {
		c.worktree(wt, held)
	}
	for _, b := range branches {
		c.branch(b)
	}
	if recovery != "" {
		if _, err := Git(repo, "update-ref", "-d", runLock, recovery); err != nil {
			c.errs = append(c.errs, fmt.Errorf("removing %s: %w", runLock, err))
		} else {
			c.removed(runLock, "run landing lock left by a crashed land")
			c.crashed(owner, fmt.Sprintf("run landing lock %s left behind", runLock))
		}
	}
	return c.out, errors.Join(c.errs...)
}

// refs lists the references under prefix, except the run's own branch.
func (c *cleaner) refs(prefix string) ([]string, error) {
	out, err := Git(c.repo, "for-each-ref", "--format=%(refname)", prefix)
	if err != nil {
		return nil, err
	}
	var refs []string
	for _, ref := range strings.Split(out, "\n") {
		if ref != "" && ref != "refs/heads/mellifera-work/"+c.run+"/run" {
			refs = append(refs, ref)
		}
	}
	return refs, nil
}

// worktrees lists the paths of the worktrees directly inside
// .mellifera/<run>/.
func (c *cleaner) worktrees() ([]string, error) {
	out, err := Git(c.repo, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	root := realPath(filepath.Join(c.repo, worktreeDir, c.run))
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		p, ok := strings.CutPrefix(line, "worktree ")
		if ok && filepath.Dir(realPath(p)) == root {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// realPath resolves symlinks where it can, so paths compare the same
// whichever way they were written.
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	// A missing folder: resolve the folder it would be in.
	if r, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
		return filepath.Join(r, filepath.Base(p))
	}
	return p
}

// taskOf returns the task a worktree or branch name belongs to: its hex ID,
// then an optional "-n" for a later claim.
func taskOf(key string) (string, bool) {
	h, _, _ := strings.Cut(key, "-")
	b, err := hex.DecodeString(h)
	return string(b), err == nil && len(b) > 0
}

// history returns the task's events, read once.
func (c *cleaner) history(task string) []Event {
	h, ok := c.hist[task]
	if !ok {
		var err error
		switch h, err = History(c.repo, c.run, task); {
		case errors.Is(err, ErrUnreadableClaim):
			c.unreadable[task] = true
		case err != nil:
			c.errs = append(c.errs, err)
		}
		c.hist[task] = h
	}
	return h
}

// whose says who held the task's claim, as far as its history shows.
func whose(h []Event) string {
	if len(h) == 0 {
		return "no claim"
	}
	return "claimed by " + h[len(h)-1].Agent
}

// over reports whether the task's last event ends its work for good: it
// landed, or its claim was released.
func over(h []Event) (State, bool) {
	if n := len(h); n > 0 && (h[n-1].State == StateLanded || h[n-1].State == StateReleased) {
		return h[n-1].State, true
	}
	return "", false
}

// givenUp reports whether the task's last attempt failed and it has none
// left. Its worktrees can go; its branches keep the work for inspection.
func givenUp(h []Event) bool {
	n := len(h)
	return n > 0 && h[n-1].State == StateFailed && usedAttempts(h) >= maxAttempts
}

func (c *cleaner) removed(path, why string) { c.out.Removed = append(c.out.Removed, Item{path, why}) }
func (c *cleaner) kept(path, why string)    { c.out.Kept = append(c.out.Kept, Item{path, why}) }

// crashed records what a crash left behind, and whose it was.
func (c *cleaner) crashed(task, found string) {
	span, body := TraceID(c.run), found
	if task != "" {
		span, body = TaskSpanID(task), fmt.Sprintf("%s; %s", found, whose(c.history(task)))
	}
	err := AppendLog(c.repo, c.run, LogRecord{
		SeverityNumber: SeverityError, SeverityText: "ERROR",
		TraceID: TraceID(c.run), SpanID: span,
		Attributes: map[string]string{"error.type": string(ErrorTypeCrashed)},
		Body:       body,
	})
	if err != nil {
		c.errs = append(c.errs, fmt.Errorf("recording the crash: %w", err))
	}
}

// recoverRunLanding fences an interrupted land while force cleans its
// leftovers. The replacement keeps other lands out until cleanup finishes.
func (c *cleaner) recoverRunLanding(ref string, held map[string]bool) (owner, recovery string, err error) {
	token, err := refTip(c.repo, ref)
	if err != nil || token == "" {
		return "", "", err
	}
	if body, err := Git(c.repo, "cat-file", "blob", token); err == nil {
		key, _, _ := strings.Cut(body, "\n")
		if task, decodeErr := hex.DecodeString(key); decodeErr == nil {
			owner = string(task)
		}
	}
	if !c.force {
		c.kept(ref, "a land in this run may be running; use force")
		if owner == "" {
			held["_run"] = true
		} else {
			held[hexID(owner)] = true
		}
		return owner, "", nil
	}
	recovery, err = newLandingToken(c.repo, owner)
	if err != nil {
		return "", "", err
	}
	if _, err := Git(c.repo, "update-ref", ref, recovery, token); err != nil {
		return "", "", fmt.Errorf("taking over %s for cleanup: %w", ref, err)
	}
	return owner, recovery, nil
}

// lock removes a landing lock with force; it reports whether it's still there.
func (c *cleaner) lock(ref string) bool {
	task, ok := taskOf(ref[strings.LastIndex(ref, "/")+1:])
	if !ok {
		c.kept(ref, "not a task's landing lock")
		return true
	}
	if !c.force {
		c.kept(ref, "a land of "+task+" may be running; use force")
		return true
	}
	if _, err := Git(c.repo, "update-ref", "-d", ref); err != nil {
		c.errs = append(c.errs, fmt.Errorf("removing %s: %w", ref, err))
		return true
	}
	c.removed(ref, "landing lock left by a crashed land")
	c.crashed(task, fmt.Sprintf("landing lock %s left behind", ref))
	return false
}

// worktree handles one worktree in the run's folder.
func (c *cleaner) worktree(path string, held map[string]bool) {
	name := filepath.Base(path)
	key, isLand := strings.CutSuffix(name, "-land")
	task, ok := taskOf(key)
	if !ok {
		c.kept(path, "not a task's worktree")
		return
	}
	h := c.history(task)
	if c.unreadable[task] {
		c.kept(path, "claim unreadable; see mellifera log")
		return
	}
	remove := func(why string) {
		if _, err := Git(c.repo, "worktree", "remove", "--force", path); err != nil {
			c.errs = append(c.errs, fmt.Errorf("removing %s: %w", path, err))
			return
		}
		c.removed(path, why)
	}
	if _, err := os.Stat(path); err != nil {
		// Gone from disk: only git's record of it is left.
		_, _ = Git(c.repo, "worktree", "prune")
		c.removed(path, "folder already gone")
		return
	}
	switch {
	case isLand:
		if held["_run"] || held[hexID(task)] {
			c.kept(path, "a land of "+task+" may be running; use force")
			return
		}
		remove("leftover land worktree")
		c.crashed(task, fmt.Sprintf("land worktree %s left behind", path))
	case !named(h, path):
		if !c.force {
			c.kept(path, "no claim names it; use force")
			return
		}
		remove("no claim names it")
		c.crashed(task, fmt.Sprintf("worktree %s that no claim names", path))
	default:
		if state, done := over(h); done {
			remove("task " + string(state))
		} else if givenUp(h) {
			remove("no attempts left; its branch keeps the work")
		} else if c.force {
			remove("forced; " + whose(h))
		} else {
			c.kept(path, "unlanded work, "+whose(h))
		}
	}
}

// named reports whether any event of the task's history names the worktree.
func named(h []Event, path string) bool {
	for _, e := range h {
		if e.Worktree != "" && realPath(e.Worktree) == realPath(path) {
			return true
		}
	}
	return false
}

// branch handles one task branch of the run.
func (c *cleaner) branch(ref string) {
	task, ok := taskOf(strings.TrimPrefix(ref, "refs/heads/mellifera-work/"+c.run+"/"))
	if !ok {
		c.kept(ref, "not a task's branch")
		return
	}
	h := c.history(task)
	if c.unreadable[task] {
		c.kept(ref, "claim unreadable; see mellifera log")
		return
	}
	state, done := over(h)
	switch {
	case !done && !c.force:
		c.kept(ref, "unlanded work, "+whose(h))
		return
	case !done:
		c.removeBranch(ref, "forced; "+whose(h))
		return
	}
	c.removeBranch(ref, "task "+string(state))
}

// removeBranch deletes the branch reference.
func (c *cleaner) removeBranch(ref, why string) {
	if _, err := Git(c.repo, "update-ref", "-d", ref); err != nil {
		c.errs = append(c.errs, fmt.Errorf("removing %s: %w", ref, err))
		return
	}
	c.removed(ref, why)
}
