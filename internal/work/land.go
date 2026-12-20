package work

import (
	"crypto/rand"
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
	// ErrNothingToLand means the task's branch has no work the run's branch
	// doesn't have, so its checks would only test the run's branch.
	ErrNothingToLand = errors.New("nothing to land")
	// ErrAlreadyLanded means the task has landed already: another land of
	// it, perhaps at the same time, got there first.
	ErrAlreadyLanded = errors.New("task has already landed")
	// ErrLandRunning means a landing lock is held or its owner changed.
	ErrLandRunning = errors.New("landing is already running")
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

var errLandBaseMoved = errors.New("run branch moved during land")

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
// A conflict, outside-area change, or failed check ends the attempt if its
// approval is current. A plan-changed refusal keeps the claim and worktree
// and writes a WARN log record.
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

	h, claimCommit, err := claimHistory(repo, run, id)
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
	approval, err := landApproval(repo, run, task, "")
	if err != nil {
		return refuse(err)
	}
	if files, err := dirtyInArea(repo, task.Area); err != nil {
		return err
	} else if len(files) > 0 {
		return refuse(&DirtyAreaError{Task: id, Files: files})
	}

	// Take the run's integration slot before touching the task worktree.
	// Other tasks can keep working while this merge and its checks run.
	runLock := runLandingRef(run)
	token, err := takeLandingRef(repo, runLock, id)
	if err != nil {
		return refuse(fmt.Errorf("run %q: %w", run, err))
	}
	defer func() {
		if token != "" {
			_, _ = Git(repo, "update-ref", "-d", runLock, token)
		}
	}()

	wt := claim.Worktree
	branch := "refs/heads/" + claim.Branch
	runRef := "refs/heads/mellifera-work/" + run + "/run"
	cref := claimRef(run, id)

	// Verify the approval and claim for both outcomes. A successful land
	// also moves the run's branch in the same transaction.
	publish := func(record, merge, base string) error {
		for stuck := 0; ; {
			txn := "start\nverify " + runLock + " " + token + "\nverify " + planRef(run)
			if approval != "" {
				txn += " " + approval
			}
			txn += "\nupdate " + cref + " " + record + " " + claimCommit + "\n"
			if merge != "" {
				txn += "update " + runRef + " " + merge + " " + base + "\n"
			}
			_, err := GitWith(repo, nil, txn+"prepare\ncommit\n", "update-ref", "--stdin")
			if err == nil {
				return nil
			}

			if now, rerr := refTip(repo, runLock); rerr != nil {
				return errors.Join(err, rerr)
			} else if now != token {
				return fmt.Errorf("%w: integration for run %q was interrupted", ErrLandRunning, run)
			}
			if now, rerr := refTip(repo, cref); rerr != nil {
				return errors.Join(err, rerr)
			} else if now != claimCommit {
				return &movedError{task: id}
			}
			next, rerr := landApproval(repo, run, task, approval)
			if rerr != nil {
				return rerr
			}
			if merge != "" {
				now, rerr := Git(repo, "rev-parse", "--verify", runRef)
				if rerr != nil {
					return errors.Join(err, rerr)
				}
				if now != base {
					approval = next
					return errLandBaseMoved
				}
			}
			if next != approval {
				// An unrelated edit keeps this task's checked merge valid.
				approval, stuck = next, 0
				continue
			}
			// Unmoved, so a lock race or a real failure: give it a few tries.
			if stuck++; stuck == 5 {
				return err
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	// A superseded task contract leaves its claim and attempt active.
	fail := func(typ ErrorType, refusal error) error {
		e := claim
		e.State, e.Result, e.ErrorType = StateFailed, ResultFailure, typ
		e.Reason, e.Error = string(typ), refusal.Error()
		record, err := writeEvent(repo, e, claimCommit)
		if err == nil {
			err = publish(record, "", "")
		}
		if errors.Is(err, ErrPlanChanged) || errors.Is(err, ErrLandRunning) {
			return refuse(err)
		}
		if err != nil {
			return errors.Join(refusal, fmt.Errorf("recording the failure: %w", err))
		}
		return refusal
	}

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

	// The branch must hold work the run's branch doesn't: otherwise the
	// merge is empty and the checks would only test the run's branch. Nothing
	// is recorded, so the attempt stays open for the work to be added.
	ahead, err := Git(repo, "rev-list", "--count", runRef+".."+branch)
	if err != nil {
		return err
	}
	if ahead == "0" {
		return refuse(fmt.Errorf("%w: %q has no commits that %s doesn't have", ErrNothingToLand, id, runRef))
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

	e := claim
	e.State = StateLanded

	// 3 to 5, again from 3 if another writer moved the run's branch.
	for {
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
		// 5. Publish the merge only under the approval and claim we checked.
		err = publish(landed, merge, tip)
		if errors.Is(err, errLandBaseMoved) {
			continue
		}
		if err != nil {
			return refuse(err)
		}
		break
	}

	// The checked merge is published. Cleanup touches only this task.
	if _, err := Git(repo, "update-ref", "-d", runLock, token); err == nil {
		token = ""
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

// landApproval verifies the current frozen task against the task being
// landed. It only reloads the plan after an approval change. An initially
// absent ref is allowed for callers that pass an in-memory plan directly.
func landApproval(repo, run string, task *graph.Planned, previous string) (string, error) {
	head, err := refTip(repo, planRef(run))
	if err != nil || head == previous {
		return head, err
	}
	if head == "" {
		return "", fmt.Errorf("%w: approval for %q was removed", ErrPlanChanged, task.ID)
	}
	g, err := frozenGraphAt(repo, head)
	if err != nil {
		return "", err
	}
	p, err := graph.Identify(g)
	if err != nil {
		return "", err
	}
	for _, current := range p.Tasks {
		if current.ID != task.ID {
			continue
		}
		if current.Fingerprint != task.Fingerprint {
			return "", fmt.Errorf("%w: %q was %s, is now %s", ErrPlanChanged, task.ID, task.Fingerprint, current.Fingerprint)
		}
		return head, nil
	}
	return "", fmt.Errorf("%w: %q is absent from the approved plan", ErrPlanChanged, task.ID)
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
	token, err := takeLandingRef(repo, lock, id)
	if err != nil {
		return nil, err
	}
	return func() { _, _ = Git(repo, "update-ref", "-d", lock, token) }, nil
}

func runLandingRef(run string) string {
	return "refs/mellifera-landing/" + run + "/_run"
}

// The same lock can be removed and acquired again. A unique token lets the
// old owner verify and release only its own acquisition.
func newLandingToken(repo, task string) (string, error) {
	return GitWith(repo, nil, hexID(task)+"\n"+rand.Text(), "hash-object", "-w", "--stdin")
}

func takeLandingRef(repo, ref, task string) (string, error) {
	token, err := newLandingToken(repo, task)
	if err != nil {
		return "", err
	}
	for try := 0; ; try++ {
		_, err := Git(repo, "update-ref", ref, token, "")
		if err == nil {
			return token, nil
		}
		v, readErr := refTip(repo, ref)
		if readErr != nil {
			return "", errors.Join(err, readErr)
		}
		if v != "" {
			return "", fmt.Errorf("%w: %q", ErrLandRunning, task)
		}
		// An updating process may hold Git's own ref lock before its
		// update is visible. Retry briefly as for other ref transactions.
		if try == 4 {
			return "", err
		}
		time.Sleep(10 * time.Millisecond)
	}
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
