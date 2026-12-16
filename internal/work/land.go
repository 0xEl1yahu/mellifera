package work

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

var (
	// ErrPlanChanged means the task's fingerprint isn't the one it was
	// claimed with: the task changed since.
	ErrPlanChanged = errors.New("task changed since it was claimed")
	// ErrWrongBranch means the task's worktree isn't on the task's branch,
	// so landing would merge nothing and lose the work.
	ErrWrongBranch = errors.New("worktree isn't on the task's branch")
	// ErrAlreadyLanded means the task has landed already: another land of
	// it, perhaps at the same time, got there first.
	ErrAlreadyLanded = errors.New("task has already landed")
	// ErrLandRunning means another land of the same task is running now.
	ErrLandRunning = errors.New("a land of this task is already running")
	// ErrOutsideArea means the task changed files outside its area. The
	// error is an *OutsideAreaError listing them.
	ErrOutsideArea = errors.New("changed files outside the task's area")
	// ErrConflict means the task doesn't merge cleanly into the run's
	// branch. The error is a *ConflictError listing the files.
	ErrConflict = errors.New("conflict merging into the run's branch")
	// ErrCheckFailed means a done_when command failed on the merge. The
	// error is a *CheckFailedError.
	ErrCheckFailed = errors.New("check failed")
	// ErrRunBranchCheckedOut means the run's branch is checked out in a
	// worktree, so landing couldn't move it safely.
	ErrRunBranchCheckedOut = errors.New("the run's branch is checked out")
)

// beforeCleanup, if set, runs after landed is recorded and before the
// worktree is removed. Tests use it to make the cleanup fail.
var beforeCleanup func(repo, wt string)

// beforeLandCommit, if set, runs once the merge has passed its checks, just
// before the run's branch and the landed record are written. Tests use it to
// move the claim under a land.
var beforeLandCommit func()

// OutsideAreaError lists the changed files outside the task's area.
type OutsideAreaError struct{ Files []string }

func (e *OutsideAreaError) Error() string {
	return ErrOutsideArea.Error() + ": " + strings.Join(e.Files, ", ")
}

func (e *OutsideAreaError) Is(target error) bool { return target == ErrOutsideArea }

// ConflictError lists the files that conflicted in the merge.
type ConflictError struct{ Files []string }

func (e *ConflictError) Error() string {
	return ErrConflict.Error() + ": " + strings.Join(e.Files, ", ")
}

func (e *ConflictError) Is(target error) bool { return target == ErrConflict }

// CheckFailedError is the first done_when command that failed on the merge.
type CheckFailedError struct{ *CheckFailure }

func (e *CheckFailedError) Error() string {
	return fmt.Sprintf("%s\nexit %d\n%s", e.Command, e.ExitCode, e.Output)
}

func (e *CheckFailedError) Is(target error) bool { return target == ErrCheckFailed }

// Land checks the task's work and merges it into the named run's branch, as
// the agent holding its claim (docs/SPEC.md, Commands: land). nil means
// landed. A task whose fingerprint changed since its claim is refused with
// ErrPlanChanged.
// A refusal after step 1 records failed with its result and error type, keeps
// the worktree and never moves the run's branch. Every refusal before it
// writes a WARN log record and nothing else.
func Land(repo, run string, p *graph.Plan, id string, who Who) error {
	agent := who.Agent
	if err := checkRun(run); err != nil {
		return err
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return err
	}
	if err := noteBuild(repo, run, p.ID); err != nil {
		return err
	}
	var task *graph.Planned
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			task = &p.Tasks[i]
		}
	}
	if task == nil {
		return fmt.Errorf("%w: %q", ErrUnknownTask, id)
	}
	refuse := func(err error) error { return logRefusal(repo, run, id, agent, who.Harness, err) }
	unlock, err := takeLandingLock(repo, run, id)
	if errors.Is(err, ErrLandRunning) {
		return refuse(err)
	} else if err != nil {
		return err
	}
	defer unlock()

	h, err := History(repo, run, id)
	if err != nil {
		return err
	}
	if n := len(h); n > 0 && h[n-1].State == StateLanded {
		return refuse(fmt.Errorf("%w: %q", ErrAlreadyLanded, id))
	}
	if len(h) == 0 || h[len(h)-1].State != StateClaimed {
		return fmt.Errorf("%w: %q", ErrNotClaimed, id)
	}
	claim := h[len(h)-1]
	if claim.Agent != agent {
		return refuse(fmt.Errorf("%w: %q is held by %s, not %s", ErrNotHolder, id, claim.Agent, agent))
	}
	if claim.Fingerprint != task.Fingerprint {
		return refuse(fmt.Errorf("%w: %q was %s, is now %s", ErrPlanChanged, id, claim.Fingerprint, task.Fingerprint))
	}
	if files, err := dirtyInArea(repo, task.Area); err != nil {
		return err
	} else if len(files) > 0 {
		return refuse(&DirtyAreaError{Task: id, Files: files})
	}

	// fail ends the attempt as a failure of the given type, and returns the
	// refusal.
	fail := func(typ ErrorType, refusal error) error {
		e := claim
		e.State, e.Result, e.ErrorType = StateFailed, ResultFailure, typ
		e.Reason, e.Error = string(typ), refusal.Error()
		if err := appendAfter(repo, run, claim, e); err != nil {
			return errors.Join(refusal, fmt.Errorf("recording the failure: %w", err))
		}
		return refusal
	}

	wt := claim.Worktree
	branch := "refs/heads/" + claim.Branch
	runRef := "refs/heads/mellifera-work/" + run + "/run"

	// The worktree must still be on the task's branch: otherwise its work
	// isn't on the branch that gets merged, and removing the worktree would
	// lose it. Nothing is recorded, so the agent can switch back and land.
	head, err := Git(wt, "symbolic-ref", "-q", "HEAD")
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit) && exit.ExitCode() == 1: // -q: exit 1 means detached
		head = "a detached HEAD"
	case err != nil:
		return err
	}
	if head != branch {
		return refuse(fmt.Errorf("%w: %q is on %s, not %s", ErrWrongBranch, id, head, branch))
	}

	// The run's branch must not be checked out anywhere: moving it under a
	// worktree would leave that worktree's files out of step with its branch.
	if folder, err := checkedOutAt(repo, runRef); err != nil {
		return err
	} else if folder != "" {
		refusal := fmt.Errorf("%w: %q is checked out in %s", ErrRunBranchCheckedOut, runRef, folder)
		rec := LogRecord{
			SeverityNumber: SeverityWarn, SeverityText: "WARN",
			TraceID: TraceID(run), SpanID: TaskSpanID(id),
			Attributes: agentAttrs(ErrorTypeRunBranchCheckedOut, who),
			Body:       refusal.Error(),
		}
		if err := AppendLog(repo, run, rec); err != nil {
			return errors.Join(refusal, fmt.Errorf("recording the refusal: %w", err))
		}
		return refusal
	}

	// 1. Commit anything uncommitted in the worktree.
	if _, err := Git(wt, "add", "-A"); err != nil {
		return err
	}
	staged, err := Git(wt, "diff", "--cached", "--name-only")
	if err != nil {
		return err
	}
	if staged != "" {
		msg := fmt.Sprintf("%s: %s", id, task.Title)
		if _, err := GitWith(wt, identity, "", "commit", "-q", "-m", msg); err != nil {
			return err
		}
	}

	// 2. Every changed file must be inside the area. --no-renames lists both
	// sides of a rename, so moving a file in from outside counts.
	base, err := Git(repo, "merge-base", runRef, branch)
	if err != nil {
		return err
	}
	out, err := Git(repo, "diff", "--name-only", "--no-renames", "-z", base, branch)
	if err != nil {
		return err
	}
	var outside []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" && !graph.InArea(f, task.Area) {
			outside = append(outside, f)
		}
	}
	if len(outside) > 0 {
		return fail(ErrorTypeOutsideArea, &OutsideAreaError{Files: outside})
	}

	// The landed record, written in each pass once the merge is known and
	// moved into place in step 5 together with the run's branch, so neither
	// moves without the other and it names the merge that landed.
	cref := claimRef(run, id)
	claimCommit, last, err := tip(repo, cref)
	if err != nil {
		return err
	}
	if last == nil || *last != claim {
		return &movedError{task: id, last: last}
	}
	e := claim
	e.State = StateLanded

	// 3 to 5, again from 3 whenever another land moved the run's branch.
	for stuck := 0; ; {
		merge, tip, steps, refusal, err := mergeAndCheck(repo, wt+"-land", runRef, branch, task)
		if rerr := recordSteps(repo, run, id, claim.Attempt, agent, steps); rerr != nil {
			return errors.Join(err, rerr)
		}
		if err != nil {
			return err
		}
		var ce *ConflictError
		switch {
		case errors.As(refusal, &ce):
			return fail(ErrorTypeConflict, refusal)
		case refusal != nil:
			return fail(ErrorTypeCheckFailed, refusal)
		}
		landed, err := revisionWrite(repo, e, merge, claimCommit)
		if err != nil {
			return err
		}
		if beforeLandCommit != nil {
			beforeLandCommit()
		}
		// 5. Move the run's branch, only if it's still where step 3 found it,
		// and record landed, only if the claim is still the one read above:
		// one transaction, so both move or neither does.
		txn := "start\n" +
			"update " + runRef + " " + merge + " " + tip + "\n" +
			"update " + cref + " " + landed + " " + claimCommit + "\n" +
			"prepare\ncommit\n"
		_, err = GitWith(repo, nil, txn, "update-ref", "--stdin")
		if err == nil {
			break
		}
		if now, rerr := refTip(repo, cref); rerr != nil {
			return errors.Join(err, rerr)
		} else if now != claimCommit {
			return &movedError{task: id}
		}
		now, rerr := Git(repo, "rev-parse", "--verify", runRef)
		if rerr != nil {
			return errors.Join(err, rerr)
		}
		if now != tip {
			stuck = 0 // another land got in first: merge onto it
			continue
		}
		// Unmoved, so a lock race or a real failure: a few tries, then give up.
		if stuck++; stuck == 5 {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}

	// 6. Remove the worktree and the task's branch. Landed is recorded, so a cleanup problem can't undo it: it is a WARN
	// record, and land still succeeds.
	if beforeCleanup != nil {
		beforeCleanup(repo, wt)
	}
	var problems []error
	if _, err := Git(repo, "worktree", "remove", "--force", wt); err != nil {
		problems = append(problems, fmt.Errorf("couldn't remove the worktree %s: %w", wt, err))
	}
	if _, err := Git(repo, "update-ref", "-d", branch); err != nil {
		problems = append(problems, fmt.Errorf("couldn't remove the branch %s: %w", branch, err))
	}
	if len(problems) == 0 {
		return nil
	}
	return AppendLog(repo, run, LogRecord{
		SeverityNumber: SeverityWarn, SeverityText: "WARN",
		TraceID: TraceID(run), SpanID: TaskSpanID(id),
		Attributes: agentAttrs(ErrorTypeCleanupFailed, who),
		Body:       errors.Join(problems...).Error(),
	})
}

// checkedOutAt returns the folder of the worktree that has ref checked out,
// or "" if none does.
func checkedOutAt(repo, ref string) (string, error) {
	out, err := Git(repo, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	folder := ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			folder = strings.TrimPrefix(line, "worktree ")
		case line == "branch "+ref:
			return folder, nil
		}
	}
	return "", nil
}

// mergeAndCheck does steps 3 and 4 of land in a temporary worktree at tmp,
// removed again before it returns. It returns the merge commit and the run
// tip it was made on, or a *ConflictError or *CheckFailedError as refusal,
// and the steps it took: the merge, then each check that ran.
func mergeAndCheck(repo, tmp, runRef, branch string, task *graph.Planned) (merge, tip string, steps []Step, refusal, err error) {
	tip, err = Git(repo, "rev-parse", "--verify", runRef)
	if err != nil {
		return "", "", nil, nil, err
	}
	// A crashed land may have left one behind.
	_, _ = Git(repo, "worktree", "remove", "--force", tmp)
	if _, err := Git(repo, "worktree", "add", "--detach", tmp, tip); err != nil {
		return "", "", nil, nil, err
	}
	defer func() { _, _ = Git(repo, "worktree", "remove", "--force", tmp) }()

	// 3. Merge the task into the copy of the run's branch.
	msg := fmt.Sprintf("Land %s: %s", task.ID, task.Title)
	began := time.Now()
	if _, merr := GitWith(tmp, identity, "", "merge", "--no-ff", "--no-edit", "-m", msg, branch); merr != nil {
		steps = append(steps, Step{Name: "merge", ExitCode: 1, Duration: time.Since(began)})
		out, err := Git(tmp, "diff", "--name-only", "--diff-filter=U", "-z")
		if err != nil {
			return "", "", steps, nil, errors.Join(merr, err)
		}
		var files []string
		for _, f := range strings.Split(out, "\x00") {
			if f != "" {
				files = append(files, f)
			}
		}
		if len(files) == 0 {
			return "", "", steps, nil, merr
		}
		_, _ = Git(tmp, "merge", "--abort")
		return "", "", steps, &ConflictError{Files: files}, nil
	}
	steps = append(steps, Step{Name: "merge", Duration: time.Since(began)})

	// 4. Run every done_when on the merge.
	checks, failure, err := RunCheckSteps(tmp, task.DoneWhen)
	steps = append(steps, checks...)
	if err != nil {
		return "", "", steps, nil, err
	}
	if failure != nil {
		return "", "", steps, &CheckFailedError{failure}, nil
	}
	merge, err = Git(tmp, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", "", steps, nil, err
	}
	return merge, tip, steps, nil, nil
}

// takeLandingLock takes the task's landing lock: a ref git creates only if
// it doesn't exist, like a claim. land holds it from start to end, so two
// lands of a task can't commit in the same worktree or merge the same
// branch, and release holds it too, so a claim can't end under a land.
// ErrLandRunning means somebody holds it. unlock removes it.
func takeLandingLock(repo, run, id string) (unlock func(), err error) {
	lock := "refs/mellifera-landing/" + run + "/" + hexID(id)
	empty, err := Git(repo, "mktree") // any object will do: the empty tree
	if err != nil {
		return nil, err
	}
	if _, err := Git(repo, "update-ref", lock, empty, ""); err != nil {
		if _, rerr := Git(repo, "rev-parse", "--verify", "-q", lock); rerr == nil {
			return nil, fmt.Errorf("%w: %q", ErrLandRunning, id)
		}
		return nil, err
	}
	return func() { _, _ = Git(repo, "update-ref", "-d", lock) }, nil
}

// agentAttrs are a land record's attributes: its error.type and who landed,
// with the harness when it's known.
func agentAttrs(typ ErrorType, who Who) map[string]string {
	attrs := map[string]string{"error.type": string(typ), "gen_ai.agent.id": who.Agent}
	if who.Harness != "" {
		attrs["gen_ai.agent.name"] = who.Harness
	}
	return attrs
}
